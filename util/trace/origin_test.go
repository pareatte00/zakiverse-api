package trace

import (
	stderrors "errors"
	"regexp"
	"testing"
)

func innerFail() error  { return Wrap(stderrors.New("boom")) }
func middleFail() error { return Wrap(innerFail()) }
func outerFail() error  { return Wrap(middleFail()) }

func TestOriginPicksInnermostWrap(t *testing.T) {
	// The innermost Wrap is the one standing closest to the failure, so a chain
	// three deep must report the same spot as the innermost link alone. This is
	// what makes the field worth logging: the outer wraps are in the handler,
	// which the caller field already names.
	want := Origin(innerFail())
	if got := Origin(outerFail()); got != want {
		t.Fatalf("Origin walked to the wrong frame: got %q, want %q", got, want)
	}

	// Guards the frame index: [0] is Wrap itself, so a shift would report
	// trace/trace.go instead of the caller's file.
	if !regexp.MustCompile(`^trace/origin_test\.go:\d+$`).MatchString(want) {
		t.Fatalf("Origin = %q, want trace/origin_test.go:<line>", want)
	}
}

func TestOriginEmptyWithoutStack(t *testing.T) {
	if got := Origin(nil); got != "" {
		t.Fatalf("Origin(nil) = %q, want empty", got)
	}
	if got := Origin(stderrors.New("never wrapped")); got != "" {
		t.Fatalf("Origin(unwrapped) = %q, want empty", got)
	}
}
