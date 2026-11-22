package stacktrace

import (
	"fmt"
	"runtime/debug"
)

const panicMessageFormat = `panic: %+v

%s`

func PanicMessage(err any, skipFramesCount int) string {
	stackTrace := Clean(debug.Stack(), skipFramesCount)
	return fmt.Sprintf(panicMessageFormat, err, stackTrace)
}
