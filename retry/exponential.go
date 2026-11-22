package retry

import (
	"context"
	"math/rand/v2"
	"time"
)

func Exponential(ctx context.Context, configuration ExponentialConfiguration, handle func() error) error {
	timer := time.NewTimer(0)
	delay := configuration.MinDelay
	resetDelay := configuration.ResetDelay
	if resetDelay == 0 {
		resetDelay = configuration.MaxDelay
	}
	for {
		startTime := time.Now()
		err := handle()
		if err == nil {
			return nil
		}
		if configuration.MaxRetries == 0 {
			return err
		}

		configuration.MaxRetries--
		if time.Since(startTime) >= resetDelay {
			delay = configuration.MinDelay
		}
		var jitter time.Duration
		if configuration.MaxJitter > 0 {
			jitter = rand.N(configuration.MaxJitter)
		}
		timer.Reset(delay + jitter)
		select {
		case <-timer.C:
		case <-ctx.Done():
			_ = timer.Stop()
			return ctx.Err()
		}

		delay *= 2
		if delay > configuration.MaxDelay {
			delay = configuration.MaxDelay
		}
	}
}
