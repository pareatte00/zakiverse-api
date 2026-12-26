package binder

import (
	"encoding/json"
	"strconv"
	"testing"
	"time"
)

// The point of bindFieldErrors is that a WRONG-TYPE value explains itself as
// well as a rule violation does. Before it, the two answered the same 400 with
// completely different amounts of information.
func TestBindFieldErrors(t *testing.T) {
	type body struct {
		Lane int32 `json:"lane"`
	}

	t.Run("a wrong type names the json field and the expected type", func(t *testing.T) {
		var dest body
		err := json.Unmarshal([]byte(`{"lane":"abc"}`), &dest)
		if err == nil {
			t.Fatal("expected a type error")
		}

		fields := bindFieldErrors(err)
		if len(fields) != 1 {
			t.Fatalf("got %d fields, want 1", len(fields))
		}
		// The JSON name, not the Go name: it is what the caller sent and what a
		// form can highlight.
		if fields[0].Field != "lane" {
			t.Errorf("field = %q, want \"lane\"", fields[0].Field)
		}
		if fields[0].Rule != "type" {
			t.Errorf("rule = %q, want \"type\"", fields[0].Rule)
		}
		if fields[0].ConstraintValue != "int32" {
			t.Errorf("constraint_value = %q, want \"int32\"", fields[0].ConstraintValue)
		}
	})

	t.Run("a nested wrong type keeps the path", func(t *testing.T) {
		var dest struct {
			Items []body `json:"items"`
		}
		err := json.Unmarshal([]byte(`{"items":[{"lane":"abc"}]}`), &dest)
		if err == nil {
			t.Fatal("expected a type error")
		}

		fields := bindFieldErrors(err)
		if len(fields) != 1 {
			t.Fatalf("got %d fields, want 1", len(fields))
		}
		// Whatever encoding/json reports, it must point INTO the array rather
		// than at the request as a whole.
		if fields[0].Field == "" || fields[0].Field == "body" {
			t.Errorf("field = %q, want a path into items", fields[0].Field)
		}
	})

	t.Run("malformed json is reported against the body, not a field", func(t *testing.T) {
		var dest body
		err := json.Unmarshal([]byte(`{"lane":`), &dest)
		if err == nil {
			t.Fatal("expected a syntax error")
		}

		fields := bindFieldErrors(err)
		if len(fields) != 1 {
			t.Fatalf("got %d fields, want 1", len(fields))
		}
		if fields[0].Field != "body" || fields[0].Rule != "json" {
			t.Errorf("got %+v, want body/json", fields[0])
		}
	})

	t.Run("an unparsable number reports the value it rejected", func(t *testing.T) {
		_, err := strconv.ParseInt("abc", 10, 64)
		fields := bindFieldErrors(err)
		if len(fields) != 1 {
			t.Fatalf("got %d fields, want 1", len(fields))
		}
		if fields[0].RejectedValue != "abc" || fields[0].Rule != "type" {
			t.Errorf("got %+v, want abc/type", fields[0])
		}
		// gin does not pass the field name through for query binding, so naming
		// one would be a guess. Empty is the honest answer.
		if fields[0].Field != "" {
			t.Errorf("field = %q, want empty", fields[0].Field)
		}
	})

	t.Run("a bad timestamp reports the layout", func(t *testing.T) {
		_, err := time.Parse(time.RFC3339, "not-a-date")
		fields := bindFieldErrors(err)
		if len(fields) != 1 || fields[0].Rule != "datetime" {
			t.Fatalf("got %+v, want one datetime field", fields)
		}
	})

	t.Run("nothing extractable yields nothing rather than a guess", func(t *testing.T) {
		if fields := bindFieldErrors(nil); fields != nil {
			t.Errorf("nil error produced %+v", fields)
		}
		if fields := bindFieldErrors(errString("some transport failure")); fields != nil {
			t.Errorf("unknown error produced %+v", fields)
		}
	})
}

type errString string

func (e errString) Error() string { return string(e) }
