package adminmcp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"
)

// maxReplyBytes caps what one tool call hands back to the AI. A reply stays in
// its context for the rest of the chat, so an oversized one crowds out the work.
const maxReplyBytes = 60_000

const noteKey = "mcp_note"

// envelopeOrder keeps the API's own key order when an envelope is re-encoded.
var envelopeOrder = []string{"timestamp", "payload", "meta", "version", "error"}

// shapeBody keeps only the asked fields of each payload item, then makes the
// body fit limit without ever cutting JSON: whole items are dropped from the
// end of a payload list first, then long text values are shortened.
func shapeBody(body string, fields []string, limit int) string {
	if len(fields) == 0 && len(body) <= limit {
		return body
	}
	var env map[string]json.RawMessage
	if err := json.Unmarshal([]byte(body), &env); err != nil || env["payload"] == nil {
		if len(body) <= limit {
			return body
		}
		return cutText(body, limit)
	}

	var notes []string
	var items []json.RawMessage
	isList := json.Unmarshal(env["payload"], &items) == nil

	if len(fields) > 0 {
		var missing []string
		if isList {
			found := map[string]bool{}
			for i, item := range items {
				items[i] = pick(item, fields, found)
			}
			if len(items) > 0 {
				missing = notFound(fields, found)
			}
		} else {
			found := map[string]bool{}
			env["payload"] = pick(env["payload"], fields, found)
			missing = notFound(fields, found)
		}
		if len(missing) > 0 {
			notes = append(notes, "fields not in this response: "+strings.Join(missing, ", "))
		}
	}

	if isList {
		env["payload"] = joinList(items)
	}
	out := encodeEnvelope(env, notes)
	if len(out) <= limit {
		return out
	}

	if isList && len(items) > 1 {
		empty := map[string]json.RawMessage{}
		for k, v := range env {
			empty[k] = v
		}
		empty["payload"] = json.RawMessage("[]")
		budget := limit - len(encodeEnvelope(empty, notes)) - 300
		n, used := 0, 0
		for _, item := range items {
			if used+len(item)+1 > budget {
				break
			}
			used += len(item) + 1
			n++
		}
		if n > 0 {
			env["payload"] = joinList(items[:n])
			notes = append(notes, fmt.Sprintf(
				"showing the first %d of %d items on this page; the rest did not fit in one reply. "+
					"Pass fields to return only what you need, or ask for a smaller page_size.", n, len(items)))
			return encodeEnvelope(env, notes)
		}
		env["payload"] = joinList(items[:1])
		notes = append(notes, fmt.Sprintf("showing 1 of %d items on this page; one item alone is too big. Pass fields or page_size=1.", len(items)))
	}

	for _, maxRunes := range []int{2000, 500, 200, 80} {
		short, changed := shortenStrings(env, maxRunes)
		if !changed {
			continue
		}
		withNote := append(slices.Clone(notes), fmt.Sprintf("text values longer than %d characters were shortened; pass fields to see them in full.", maxRunes))
		if out := encodeEnvelope(short, withNote); len(out) <= limit {
			return out
		}
	}
	return cutText(encodeEnvelope(env, notes), limit)
}

// pick keeps the asked keys of one JSON object, in the asked order, plus id.
// Anything that is not an object comes back unchanged.
func pick(raw json.RawMessage, fields []string, found map[string]bool) json.RawMessage {
	var obj map[string]json.RawMessage
	if json.Unmarshal(raw, &obj) != nil || obj == nil {
		return raw
	}
	keys := fields
	if _, hasID := obj["id"]; hasID && !slices.Contains(fields, "id") {
		keys = append([]string{"id"}, fields...)
	}
	var b bytes.Buffer
	b.WriteByte('{')
	first := true
	for _, key := range keys {
		value, ok := obj[key]
		if !ok {
			continue
		}
		found[key] = true
		if !first {
			b.WriteByte(',')
		}
		first = false
		name, _ := json.Marshal(key)
		b.Write(name)
		b.WriteByte(':')
		b.Write(value)
	}
	b.WriteByte('}')
	return b.Bytes()
}

func notFound(fields []string, found map[string]bool) []string {
	var missing []string
	for _, f := range fields {
		if !found[f] {
			missing = append(missing, f)
		}
	}
	return missing
}

func joinList(items []json.RawMessage) json.RawMessage {
	var b bytes.Buffer
	b.WriteByte('[')
	for i, item := range items {
		if i > 0 {
			b.WriteByte(',')
		}
		b.Write(item)
	}
	b.WriteByte(']')
	return b.Bytes()
}

func encodeEnvelope(env map[string]json.RawMessage, notes []string) string {
	keys := make([]string, 0, len(env))
	for _, k := range envelopeOrder {
		if _, ok := env[k]; ok {
			keys = append(keys, k)
		}
	}
	var rest []string
	for k := range env {
		if !slices.Contains(envelopeOrder, k) {
			rest = append(rest, k)
		}
	}
	sort.Strings(rest)
	keys = append(keys, rest...)

	var b bytes.Buffer
	b.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			b.WriteByte(',')
		}
		name, _ := json.Marshal(k)
		b.Write(name)
		b.WriteByte(':')
		b.Write(env[k])
	}
	if len(notes) > 0 {
		if len(keys) > 0 {
			b.WriteByte(',')
		}
		note, _ := json.Marshal(strings.Join(notes, " "))
		b.WriteString(`"` + noteKey + `":`)
		b.Write(note)
	}
	b.WriteByte('}')
	return b.String()
}

// shortenStrings returns a copy of env with every string longer than maxRunes
// cut to maxRunes and marked.
func shortenStrings(env map[string]json.RawMessage, maxRunes int) (map[string]json.RawMessage, bool) {
	out := make(map[string]json.RawMessage, len(env))
	changed := false
	for k, raw := range env {
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		var v any
		if dec.Decode(&v) != nil {
			out[k] = raw
			continue
		}
		v, c := shortenValue(v, maxRunes)
		if !c {
			out[k] = raw
			continue
		}
		changed = true
		data, err := json.Marshal(v)
		if err != nil {
			out[k] = raw
			continue
		}
		out[k] = data
	}
	return out, changed
}

func shortenValue(v any, maxRunes int) (any, bool) {
	switch val := v.(type) {
	case string:
		if utf8.RuneCountInString(val) <= maxRunes {
			return val, false
		}
		return string([]rune(val)[:maxRunes]) + "…[shortened]", true
	case []any:
		changed := false
		for i, item := range val {
			var c bool
			val[i], c = shortenValue(item, maxRunes)
			changed = changed || c
		}
		return val, changed
	case map[string]any:
		changed := false
		for k, item := range val {
			var c bool
			val[k], c = shortenValue(item, maxRunes)
			changed = changed || c
		}
		return val, changed
	}
	return v, false
}

// cutText is the last resort for a body that is not a JSON envelope: cut on a
// character boundary and say so.
func cutText(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	cut := limit
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + fmt.Sprintf("\n…[cut at %d of %d bytes; ask for fewer fields or a smaller page_size]", cut, len(s))
}
