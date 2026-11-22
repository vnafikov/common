package retry_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/vnafikov/common/retry"
)

func TestFixed(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		inputContext        context.Context
		inputConfiguration  retry.FixedConfiguration
		inputHandle         func() error
		expectedError       error
		expectedHandleCount int
	}{
		"No error": {
			inputContext: context.Background(),
			inputConfiguration: retry.FixedConfiguration{
				Delay:      time.Nanosecond,
				MaxJitter:  0,
				MaxRetries: 3,
			},
			inputHandle:         func() error { return nil },
			expectedError:       nil,
			expectedHandleCount: 1,
		},
		"Handle returns error": {
			inputContext: context.Background(),
			inputConfiguration: retry.FixedConfiguration{
				Delay:      time.Nanosecond,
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
			inputConfiguration: retry.FixedConfiguration{
				Delay:      time.Second,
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
			err := retry.Fixed(test.inputContext, test.inputConfiguration, func() error {
				handleCount++
				return test.inputHandle()
			})
			if !errors.Is(err, test.expectedError) {
				t.Fatalf("Fixed() error = %q; want %q", err, test.expectedError)
			}

			if handleCount != test.expectedHandleCount {
				t.Errorf("Fixed() handle count = %d; want %d", handleCount, test.expectedHandleCount)
			}
		})
	}
}
