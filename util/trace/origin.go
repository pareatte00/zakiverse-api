package trace

import (
	stderrors "errors"
	"runtime"
	"strconv"
	"strings"

	"github.com/pkg/errors"
)

type stackTracer interface {
	StackTrace() errors.StackTrace
}

// Origin is the file:line of the INNERMOST Wrap in err's chain — our code
// standing closest to where the failure actually happened.
//
// Every Wrap already snapshots a stack. Error() then flattens the chain to
// function names and drops them, so the one thing a reader wants — which line —
// is the one thing the logged string cannot say. zap's own stacktrace cannot
// stand in: it is captured where the log call happens, by which point the
// frames that failed have returned.
//
// Empty when nothing in the chain carries a stack, which is any error that
// never went through Wrap.
func Origin(err error) string {
	var st errors.StackTrace
	// Outermost to innermost, so the last one found is the deepest Wrap.
	for e := err; e != nil; e = stderrors.Unwrap(e) {
		if s, ok := e.(stackTracer); ok {
			st = s.StackTrace()
		}
	}
	// [0] is Wrap itself, always trace.go; [1] is whoever called it.
	if len(st) < 2 {
		return ""
	}

	pc := uintptr(st[1]) - 1
	fn := runtime.FuncForPC(pc)
	if fn == nil {
		return ""
	}
	file, line := fn.FileLine(pc)
	return trimPath(file) + ":" + strconv.Itoa(line)
}

// trimPath keeps the last two segments, so origin reads the same shape as the
// caller field zap renders beside it.
func trimPath(p string) string {
	end := strings.LastIndexByte(p, '/')
	if end < 0 {
		return p
	}
	start := strings.LastIndexByte(p[:end], '/')
	if start < 0 {
		return p
	}
	return p[start+1:]
}
