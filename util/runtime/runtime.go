package runtime

import (
	"fmt"
	"runtime"
)

const (
	formatFunctionName  = "[%s]"
	unknownFunctionName = "unknown"
)

func GetFuncName(addSkip *int) string {
	skip := 2
	if addSkip != nil {
		skip = skip + *addSkip
	}
	pc, _, _, success := runtime.Caller(skip)
	if !success {
		return fmt.Sprintf(formatFunctionName, unknownFunctionName)
	}
	return fmt.Sprintf(formatFunctionName, runtime.FuncForPC(pc).Name())
}
