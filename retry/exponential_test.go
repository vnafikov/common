package retry_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/vnafikov/common/retry"
)

var errHandle = errors.New("handle error")

func TestExponential(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		inputContext        context.Context
		inputConfiguration  retry.ExponentialConfiguration
		inputHandle         func() error
		expectedError       error
		expectedHandleCount int
	}{
		"No error": {
			inputContext: context.Background(),
			inputConfiguration: retry.ExponentialConfiguration{
				MinDelay:   time.Nanosecond,
				MaxDelay:   time.Microsecond,
				MaxJitter:  0,
				MaxRetries: 3,
			},
			inputHandle:         func() error { return nil },
			expectedError:       nil,
			expectedHandleCount: 1,
		},
		"Handle returns error": {
			inputContext: context.Background(),
			inputConfiguration: retry.ExponentialConfiguration{
				MinDelay:   time.Nanosecond,
				MaxDelay:   time.Microsecond,
				MaxJitter:  0,
				MaxRetries: 3,
			},
			inputHandle:         func() error { return errHandle },
			expectedError:       errHandle,
			expectedHandleCount: 4,
		},
		"Context canceled": {
			inputContext: func() context.Context {
				ctx, cancelCtx := context.WithCancel(context.Background())
				cancelCtx()
				return ctx
			}(),
			inputConfiguration: retry.ExponentialConfiguration{
				MinDelay:   time.Second,
				MaxDelay:   time.Minute,
				MaxJitter:  time.Microsecond,
				MaxRetries: 3,
			},
			inputHandle:         func() error { return errHandle },
			expectedError:       context.Canceled,
			expectedHandleCount: 1,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			handleCount := 0
			err := retry.Exponential(test.inputContext, test.inputConfiguration, func() error {
				handleCount++
				return test.inputHandle()
			})
			if !errors.Is(err, test.expectedError) {
				t.Fatalf("Exponential() error = %q; want %q", err, test.expectedError)
			}

			if handleCount != test.expectedHandleCount {
				t.Errorf("Exponential() handle count = %d; want %d", handleCount, test.expectedHandleCount)
			}
		})
	}
}
