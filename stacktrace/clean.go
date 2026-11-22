package stacktrace

import "strings"

const stackLineSeparator = "\n"

// Clean убирает лишние строки с функциями-обёртками из stack trace.
func Clean(stack []byte, skipFramesCount int) string {
	lines := strings.Split(string(stack), stackLineSeparator)
	skipLinesCount := skipFramesCount * 2
	lines = append(lines[:1], lines[skipLinesCount+1:]...)
	return strings.Join(lines, stackLineSeparator)
}
