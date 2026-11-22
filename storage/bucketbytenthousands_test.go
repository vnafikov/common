package storage_test

import (
	"strconv"
	"testing"

	"github.com/vnafikov/common/storage"
)

func TestBucketByTenThousands(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input    int64
		expected string
	}{
		{input: 0, expected: "00000"},
		{input: 1, expected: "00000"},
		{input: 10, expected: "00000"},
		{input: 9999, expected: "00000"},
		{input: 10_000, expected: "00001"},
		{input: 19_999, expected: "00001"},
		{input: 99_999, expected: "00009"},
		{input: 100_000, expected: "00010"},
		{input: 100_007, expected: "00010"},
		{input: 999_990_000, expected: "99999"},
		{input: 999_999_999, expected: "99999"},
		{input: 1_000_000_000, expected: "100000"},
		{input: 1_000_000_099, expected: "100000"},
		{input: 21_000_000_099, expected: "2100000"},
	}

	for _, test := range tests {
		name := strconv.FormatInt(test.input, 10)
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(test.input)

			result := storage.BucketByTenThousands(test.input)
			if result != test.expected {
				t.Errorf("BucketByTenThousands(%d) = %s; want %s", test.input, result, test.expected)
			}
		})
	}
}
