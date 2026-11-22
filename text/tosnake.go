package text

import (
	"strings"
	"unicode"
)

const (
	approxDelimiterCount = 4
	underscore           = '_'
)

func ToSnake(s string) string {
	l := len(s)
	var sb strings.Builder
	sb.Grow(l + approxDelimiterCount)
	isDelimiter := false
	wasPreviousUpper := false
	for i, char := range s {
		var nextChar rune
		nextIndex := i + 1
		if nextIndex < l {
			nextChar = rune(s[nextIndex])
		}
		if !IsBasicLatinUpperOrLowerOrDigit(char) {
			if sb.Len() > 0 {
				isDelimiter = true
			}
			continue
		}

		if isDelimiter {
			sb.WriteByte(underscore)
		}
		if IsBasicLatinUpper(char) {
			if sb.Len() > 0 && !isDelimiter && (!wasPreviousUpper || IsBasicLatinLower(nextChar)) {
				sb.WriteByte(underscore)
			}
			char = unicode.ToLower(char)
			wasPreviousUpper = true
		} else {
			wasPreviousUpper = false
		}
		sb.WriteByte(byte(char))
		isDelimiter = false
	}
	return sb.String()
}
