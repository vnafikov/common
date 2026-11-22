package validation

import "github.com/vnafikov/common/types/nullable"

const (
	secondsPerMinute = 60
	minUTCOffset     = -12 * 60 * secondsPerMinute
	maxUTCOffset     = 14 * 60 * secondsPerMinute
)

func IsValidUTCOffset(utcOffset nullable.Int) bool {
	if !utcOffset.IsValid {
		return true
	}
	return utcOffset.Int >= minUTCOffset &&
		utcOffset.Int <= maxUTCOffset &&
		utcOffset.Int%secondsPerMinute == 0
}
