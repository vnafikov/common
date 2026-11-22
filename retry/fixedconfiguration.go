package retry

import "time"

type FixedConfiguration struct {
	Delay      time.Duration
	MaxJitter  time.Duration
	MaxRetries int
}
