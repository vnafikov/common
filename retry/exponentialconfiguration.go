package retry

import "time"

type ExponentialConfiguration struct {
	MinDelay   time.Duration
	MaxDelay   time.Duration
	ResetDelay time.Duration
	MaxJitter  time.Duration
	MaxRetries int
}
