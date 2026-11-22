package text

import (
	"strings"
	"unicode"
)

func ToCamel(s string) string {
	return convertToCamel(s, false)
}

func convertToCamel(s string, isUpperFirst bool) string {
	var sb strings.Builder
	sb.Grow(len(s))
	isUpper := isUpperFirst
	wasPreviousUpper := false
	for _, char := range s {
		if !IsBasicLatinUpperOrLowerOrDigit(char) {
			if sb.Len() > 0 {
				isUpper = true
			}
			continue
		}

		if !isUpperFirst {
			if (sb.Len() == 0 || wasPreviousUpper) && IsBasicLatinUpper(char) {
				sb.WriteByte(byte(unicode.ToLower(char)))
				wasPreviousUpper = true
				continue
			}

			wasPreviousUpper = false
		}
		if isUpper {
			sb.WriteByte(byte(unicode.ToUpper(char)))
			isUpper = false
			continue
		}

		sb.WriteByte(byte(char))
	}
	return sb.String()
}
