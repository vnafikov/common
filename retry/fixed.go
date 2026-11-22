package retry

import "context"

func Fixed(ctx context.Context, configuration FixedConfiguration, handle func() error) error {
	return Exponential(ctx, ExponentialConfiguration{
		MinDelay:   configuration.Delay,
		MaxDelay:   configuration.Delay,
		MaxJitter:  configuration.MaxJitter,
		MaxRetries: configuration.MaxRetries,
	}, handle)
}
