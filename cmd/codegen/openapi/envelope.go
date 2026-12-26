package main

func envelopeComponents() map[string]*Schema {
	return map[string]*Schema{
		"HttpResponse": {
			Type: "object",
			Properties: map[string]*Schema{
				"timestamp": {Type: "string", Format: "date-time"},
				"payload":   {Description: "Endpoint-specific payload"},
				"meta":      {Description: "Optional metadata (pagination, etc.)"},
				"debug":     {Type: "string", Description: "Dev-mode debug info"},
				"version":   {Type: "string"},
			},
			Required: []string{"timestamp", "version"},
		},
		"ErrorResponse": {
			Type: "object",
			Properties: map[string]*Schema{
				"timestamp": {Type: "string", Format: "date-time"},
				"trace_id":  {Type: "string"},
				"error":     {Ref: "#/components/schemas/ErrorDetail"},
				"debug":     {Type: "string", Description: "Dev-mode debug info"},
				"version":   {Type: "string"},
			},
			Required: []string{"timestamp", "trace_id", "error", "version"},
		},
		"ErrorDetail": {
			Type: "object",
			Properties: map[string]*Schema{
				"code":    {Type: "string", Description: "Stable error code identifier"},
				"message": {Type: "string"},
				"fields": {
					Type:        "array",
					Description: "Rejected request input. Present only when the caller sent something invalid — render these as field-level failures.",
					Items:       &Schema{Ref: "#/components/schemas/ValidationFieldError"},
				},
				"context": {
					Type:                 "object",
					Description:          "Identifies the record the failure is about, when it is not a rejected input (e.g. which companion blocked an upgrade-rule edit). Keep showing `message`; use these values only to name the record. Never render them as field errors — the caller did not submit them.",
					AdditionalProperties: &Schema{Type: "string"},
				},
			},
			Required: []string{"code", "message"},
		},
		"ValidationFieldError": {
			Type: "object",
			Properties: map[string]*Schema{
				"field":            {Type: "string"},
				"rejected_value":   {Description: "Submitted value that failed validation"},
				"rule":             {Type: "string", Description: "Validation rule that failed"},
				"constraint_value": {Type: "string", Description: "Validation rule parameter, when present"},
			},
			// `rule` and `constraint_value` are BOTH optional: the Go struct marks
			// them omitempty and plenty of call sites set only the field and the
			// value it rejected. Declaring rule required made every generated
			// client type it as always-present, which is false on a real response.
			Required: []string{"field", "rejected_value"},
		},
	}
}

func errorEnvelopeContent() map[string]MediaType {
	return map[string]MediaType{
		"application/json": {Schema: &Schema{Ref: "#/components/schemas/ErrorResponse"}},
	}
}

// errorEnvelopeContentWithCodes builds an inline ErrorResponse schema
// constrained to the given error code values via allOf + nested enum on
// error.code. The schema is inlined into each response (no shared component).
func errorEnvelopeContentWithCodes(codeValues []string) map[string]MediaType {
	overlay := &Schema{
		Type: "object",
		Properties: map[string]*Schema{
			"error": {
				Type: "object",
				Properties: map[string]*Schema{
					"code": {Type: "string", Enum: stringEnum(codeValues)},
				},
			},
		},
	}
	return map[string]MediaType{
		"application/json": {
			Schema: &Schema{
				AllOf: []*Schema{
					{Ref: "#/components/schemas/ErrorResponse"},
					overlay,
				},
			},
		},
	}
}

func successEnvelopeContent(payloadSchema *Schema, metaSchema *Schema) map[string]MediaType {
	envelope := &Schema{
		Type: "object",
		Properties: map[string]*Schema{
			"timestamp": {Type: "string", Format: "date-time"},
			"meta":      {Description: "Optional metadata"},
			"debug":     {Type: "string"},
			"version":   {Type: "string"},
		},
		Required: []string{"timestamp", "version"},
	}
	if payloadSchema != nil {
		envelope.Properties["payload"] = payloadSchema
	}
	if metaSchema != nil {
		envelope.Properties["meta"] = metaSchema
	}
	return map[string]MediaType{
		"application/json": {Schema: envelope},
	}
}
