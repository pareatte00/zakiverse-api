package middleware

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestReadBody(t *testing.T) {
	r, _ := http.NewRequest(http.MethodPut, "/", strings.NewReader("abc"))
	first := readBody(r)
	if again, err := io.ReadAll(r.Body); string(first) != "abc" || string(again) != "abc" || err != nil {
		t.Fatalf("first %q, then read %q %v", first, again, err)
	}

	r, _ = http.NewRequest(http.MethodDelete, "/", nil)
	if r.Body != nil || readBody(r) != nil {
		t.Fatal("a request without a body has nothing to read")
	}
}

func TestCreatedID(t *testing.T) {
	const id = "01a2b42a-7596-7c8d-8602-e8d8df7523b4"
	if got := createdID([]byte(`{"payload":{"id":"` + id + `"}}`)); got == nil || got.String() != id {
		t.Errorf("got %v", got)
	}
	for _, body := range []string{"", `{"payload":null}`, `{"payload":[{"id":"` + id + `"}]}`, `{"payload":{}}`} {
		if got := createdID([]byte(body)); got != nil {
			t.Errorf("%s: got %v", body, got)
		}
	}
}
