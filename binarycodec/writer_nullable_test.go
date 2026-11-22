package binarycodec_test

import (
	"bytes"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/vnafikov/common/binarycodec"
	"github.com/vnafikov/common/types/nullable"
)

func TestWriter_WriteNullableInt(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Int
		expected []byte
	}{
		"0": {
			input:    nullable.NewValidInt(0),
			expected: []byte{0x1, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0},
		},
		"7": {
			input:    nullable.NewValidInt(7),
			expected: []byte{0x1, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x7},
		},
		"-9": {
			input:    nullable.NewValidInt(-9),
			expected: []byte{0x1, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xf7},
		},
		"Null": {
			input:    nullable.Int{},
			expected: []byte{0x0},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			writer := binarycodec.NewWriter(binarycodec.SizeInt)
			writer.WriteNullableInt(test.input)
			result := writer.Bytes()
			if !bytes.Equal(result, test.expected) {
				t.Errorf("got %+v; want %+v", result, test.expected)
			}
		})
	}
}

func TestWriter_WriteNullableInt64(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Int64
		expected []byte
	}{
		"0": {
			input:    nullable.NewValidInt64(0),
			expected: []byte{0x1, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0},
		},
		"7": {
			input:    nullable.NewValidInt64(7),
			expected: []byte{0x1, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x7},
		},
		"-9": {
			input:    nullable.NewValidInt64(-9),
			expected: []byte{0x1, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xf7},
		},
		"Null": {
			input:    nullable.Int64{},
			expected: []byte{0x0},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			writer := binarycodec.NewWriter(binarycodec.SizeInt64)
			writer.WriteNullableInt64(test.input)
			result := writer.Bytes()
			if !bytes.Equal(result, test.expected) {
				t.Errorf("got %+v; want %+v", result, test.expected)
			}
		})
	}
}

func TestWriter_WriteNullableFloat64(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Float64
		expected []byte
	}{
		"0": {
			input:    nullable.NewValidFloat64(0),
			expected: []byte{0x1, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0},
		},
		"7": {
			input:    nullable.NewValidFloat64(7),
			expected: []byte{0x1, 0x40, 0x1c, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0},
		},
		"64.1": {
			input:    nullable.NewValidFloat64(64.1),
			expected: []byte{0x1, 0x40, 0x50, 0x6, 0x66, 0x66, 0x66, 0x66, 0x66},
		},
		"-128.5": {
			input:    nullable.NewValidFloat64(-128.5),
			expected: []byte{0x1, 0xc0, 0x60, 0x10, 0x0, 0x0, 0x0, 0x0, 0x0},
		},
		"Null": {
			input:    nullable.Float64{},
			expected: []byte{0x0},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			writer := binarycodec.NewWriter(binarycodec.SizeFloat64)
			writer.WriteNullableFloat64(test.input)
			result := writer.Bytes()
			if !bytes.Equal(result, test.expected) {
				t.Errorf("got %+v; want %+v", result, test.expected)
			}
		})
	}
}

func TestWriter_WriteNullableBool(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    nullable.Bool
		expected []byte
	}{
		"true": {
			input:    nullable.NewValidBool(true),
			expected: []byte{0x1, 0x1},
		},
		"false": {
			input:    nullable.NewValidBool(false),
			expected: []byte{0x1, 0x0},
		},
		"Null": {
			input:    nullable.Bool{},
			expected: []byte{0x0},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			writer := binarycodec.NewWriter(binarycodec.SizeBool)
			writer.WriteNullableBool(test.input)
			result := writer.Bytes()
			if !bytes.Equal(result, test.expected) {
				t.Errorf("got %+v; want %+v", result, test.expected)
			}
		})
	}
}

func TestWriter_WriteNullableString(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           nullable.String
		expected        []byte
		isErrorExpected bool
	}{
		"Empty string": {
			input:           nullable.NewValidString(""),
			expected:        []byte{0x1, 0x0, 0x0},
			isErrorExpected: false,
		},
		"0": {
			input:           nullable.NewValidString("0"),
			expected:        []byte{0x1, 0x0, 0x1, 0x30},
			isErrorExpected: false,
		},
		"the text": {
			input:           nullable.NewValidString("the text"),
			expected:        []byte{0x1, 0x0, 0x8, 0x74, 0x68, 0x65, 0x20, 0x74, 0x65, 0x78, 0x74},
			isErrorExpected: false,
		},
		"Too long": {
			input:           nullable.NewValidString(strings.Repeat("a", math.MaxUint16+1)),
			expected:        []byte{},
			isErrorExpected: true,
		},
		"Null": {
			input:           nullable.String{},
			expected:        []byte{0x0},
			isErrorExpected: false,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			writer := binarycodec.NewWriter(binarycodec.SizeStringLen)
			err := writer.WriteNullableString(test.input)
			if err != nil && !test.isErrorExpected {
				t.Fatalf("WriteNullableString(%+v) error = %q", test.input, err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatalf("WriteNullableString(%+v) expected error, got nil", test.input)
			}

			result := writer.Bytes()
			if !bytes.Equal(result, test.expected) {
				t.Errorf("got %+v; want %+v", result, test.expected)
			}
		})
	}
}

func TestWriter_WriteNullableUnixTime(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           nullable.Time
		expected        []byte
		isErrorExpected bool
	}{
		"RFC3339 nano": {
			input:           nullable.NewValidTime(parsedRFC3339Nano),
			expected:        []byte{0x1, 0xf, 0xc4, 0xa4, 0xd6, 0x39, 0x91, 0x7b, 0xff},
			isErrorExpected: false,
		},
		"Before min Unix time": {
			input:           nullable.NewValidTime(time.Date(1677, 9, 21, 0, 11, 0, 0, time.UTC)),
			expected:        []byte{},
			isErrorExpected: true,
		},
		"After max Unix time": {
			input:           nullable.NewValidTime(time.Date(2262, 4, 11, 23, 48, 0, 0, time.UTC)),
			expected:        []byte{},
			isErrorExpected: true,
		},
		"Zero time": {
			input:           nullable.NewValidTime(time.Time{}),
			expected:        []byte{},
			isErrorExpected: true,
		},
		"Null": {
			input:           nullable.Time{},
			expected:        []byte{0x0},
			isErrorExpected: false,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			writer := binarycodec.NewWriter(binarycodec.SizeUnixTime)
			err := writer.WriteNullableUnixTime(test.input)
			if err != nil && !test.isErrorExpected {
				t.Fatalf("WriteNullableUnixTime(%+v) error = %q", test.input, err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatalf("WriteNullableUnixTime(%+v) expected error, got nil", test.input)
			}

			result := writer.Bytes()
			if !bytes.Equal(result, test.expected) {
				t.Errorf("got %+v; want %+v", result, test.expected)
			}
		})
	}
}
