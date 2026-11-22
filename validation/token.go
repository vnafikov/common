package validation

func IsValidHexToken(token string, tokenLen int) bool {
	if len(token) != tokenLen {
		return false
	}

	for i := range tokenLen {
		if !((token[i] >= '0' && token[i] <= '9') || (token[i] >= 'a' && token[i] <= 'f')) {
			return false
		}
	}
	return true
}
