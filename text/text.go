package text

func IsBasicLatinUpper(char rune) bool {
	return char >= 'A' && char <= 'Z'
}

func IsBasicLatinLower(char rune) bool {
	return char >= 'a' && char <= 'z'
}

func IsBasicLatinDigit(char rune) bool {
	return char >= '0' && char <= '9'
}

func IsBasicLatinUpperOrLowerOrDigit(char rune) bool {
	return IsBasicLatinUpper(char) || IsBasicLatinLower(char) || IsBasicLatinDigit(char)
}
