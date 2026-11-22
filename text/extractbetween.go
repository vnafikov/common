package text

import "unicode/utf8"

func ExtractBetween(s string, opening, closing rune) (content string, found bool) {
	start, end := getIndicesBetween(s, opening, closing)
	if start > -1 && end > -1 {
		return s[start:end], true
	}
	return "", false
}

func getIndicesBetween(s string, opening, closing rune) (start, end int) {
	start = -1
	end = -1
	for i, char := range s {
		switch char {
		case opening:
			_, size := utf8.DecodeRuneInString(s[i:])
			start = i + size
		case closing:
			if start > -1 {
				end = i
			}
			return start, end
		}
	}
	return start, end
}
