package validation

import "uuid"

const uuidLen = 36

func IsValidUUID(value string) bool {
	if len(value) != uuidLen {
		return false
	}

	_, err := uuid.Parse(value)
	return err == nil
}
