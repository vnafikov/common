package text

func ToLowerFirst(s string) string {
	if s == "" {
		return s
	}

	firstByte := s[0]
	if !IsBasicLatinUpper(rune(firstByte)) {
		return s
	}

	b := []byte(s)
	b[0] = firstByte + ('a' - 'A')
	return string(b)
}
