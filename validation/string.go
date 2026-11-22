package validation

import (
	"strings"
	"unicode/utf8"
)

func HasNoNUL(value string) bool {
	return strings.IndexByte(value, 0) == -1
}

func IsUTF8WithoutNUL(value string) bool {
	return utf8.ValidString(value) &&
		HasNoNUL(value)
}

/*
IsValidNonEmptyString проверяет, что строка непуста, не превышает указанную длину и не содержит NUL-байт.

Ожидает корректный UTF-8 и не проверяет кодировку.
*/
func IsValidNonEmptyString(value string, maxLen int) bool {
	return value != "" &&
		(len(value) <= maxLen || utf8.RuneCountInString(value) <= maxLen) &&
		HasNoNUL(value)
}
