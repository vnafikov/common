package text

func ToUpperFirst(s string) string {
	if s == "" {
		return s
	}

	firstByte := s[0]
	if !IsBasicLatinLower(rune(firstByte)) {
		return s
	}

	b := []byte(s)
	b[0] = firstByte - ('a' - 'A')
	return string(b)
}
