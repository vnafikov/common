package binarycodec_test

import (
	"testing"

	"github.com/vnafikov/common/binarycodec"
	"github.com/vnafikov/common/types/nullable"
)

func TestReader_ReadNullableInt(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           []byte
		expected        nullable.Int
		isErrorExpected bool
	}{
		"0": {
			input:           []byte{0x1, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0},
			expected:        nullable.NewValidInt(0),
			isErrorExpected: false,
		},
		"7": {
			input:           []byte{0x1, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x7},
			expected:        nullable.NewValidInt(7),
			isErrorExpected: false,
		},
		"-9": {
			input:           []byte{0x1, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xf7},
			expected:        nullable.NewValidInt(-9),
			isErrorExpected: false,
		},
		"Null": {
			input:           []byte{0x0},
			expected:        nullable.Int{},
			isErrorExpected: false,
		},
		"Unexpected EOF while reading valid flag": {
			input:           []byte{},
			expected:        nullable.Int{},
			isErrorExpected: true,
		},
		"Unexpected EOF while reading data": {
			input:           []byte{0x1, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0},
			expected:        nullable.Int{},
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			reader := binarycodec.NewReader(test.input)
			result, err := reader.ReadNullableInt()
			if err != nil && !test.isErrorExpected {
				t.Fatalf("ReadNullableInt() error = %q", err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatal("ReadNullableInt() expected error, got nil")
			}

			if result != test.expected {
				t.Errorf("ReadNullableInt() = %+v; want %+v", result, test.expected)
			}
		})
	}
}

func TestReader_ReadNullableInt64(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           []byte
		expected        nullable.Int64
		isErrorExpected bool
	}{
		"0": {
			input:           []byte{0x1, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0},
			expected:        nullable.NewValidInt64(0),
			isErrorExpected: false,
		},
		"7": {
			input:           []byte{0x1, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x7},
			expected:        nullable.NewValidInt64(7),
			isErrorExpected: false,
		},
		"-9": {
			input:           []byte{0x1, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xf7},
			expected:        nullable.NewValidInt64(-9),
			isErrorExpected: false,
		},
		"Null": {
			input:           []byte{0x0},
			expected:        nullable.Int64{},
			isErrorExpected: false,
		},
		"Unexpected EOF while reading valid flag": {
			input:           []byte{},
			expected:        nullable.Int64{},
			isErrorExpected: true,
		},
		"Unexpected EOF while reading data": {
			input:           []byte{0x1, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0},
			expected:        nullable.Int64{},
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			reader := binarycodec.NewReader(test.input)
			result, err := reader.ReadNullableInt64()
			if err != nil && !test.isErrorExpected {
				t.Fatalf("ReadNullableInt64() error = %q", err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatal("ReadNullableInt64() expected error, got nil")
			}

			if result != test.expected {
				t.Errorf("ReadNullableInt64() = %+v; want %+v", result, test.expected)
			}
		})
	}
}

func TestReader_ReadNullableFloat64(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           []byte
		expected        nullable.Float64
		isErrorExpected bool
	}{
		"0": {
			input:           []byte{0x1, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0},
			expected:        nullable.NewValidFloat64(0),
			isErrorExpected: false,
		},
		"7": {
			input:           []byte{0x1, 0x40, 0x1c, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0},
			expected:        nullable.NewValidFloat64(7),
			isErrorExpected: false,
		},
		"64.1": {
			input:           []byte{0x1, 0x40, 0x50, 0x6, 0x66, 0x66, 0x66, 0x66, 0x66},
			expected:        nullable.NewValidFloat64(64.1),
			isErrorExpected: false,
		},
		"-128.5": {
			input:           []byte{0x1, 0xc0, 0x60, 0x10, 0x0, 0x0, 0x0, 0x0, 0x0},
			expected:        nullable.NewValidFloat64(-128.5),
			isErrorExpected: false,
		},
		"Null": {
			input:           []byte{0x0},
			expected:        nullable.Float64{},
			isErrorExpected: false,
		},
		"Unexpected EOF while reading valid flag": {
			input:           []byte{},
			expected:        nullable.Float64{},
			isErrorExpected: true,
		},
		"Unexpected EOF while reading data": {
			input:           []byte{0x1, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0},
			expected:        nullable.Float64{},
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			reader := binarycodec.NewReader(test.input)
			result, err := reader.ReadNullableFloat64()
			if err != nil && !test.isErrorExpected {
				t.Fatalf("ReadNullableFloat64() error = %q", err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatal("ReadNullableFloat64() expected error, got nil")
			}

			if result != test.expected {
				t.Errorf("ReadNullableFloat64() = %+v; want %+v", result, test.expected)
			}
		})
	}
}

func TestReader_ReadNullableBool(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           []byte
		expected        nullable.Bool
		isErrorExpected bool
	}{
		"true": {
			input:           []byte{0x1, 0x1},
			expected:        nullable.NewValidBool(true),
			isErrorExpected: false,
		},
		"false": {
			input:           []byte{0x1, 0x0},
			expected:        nullable.NewValidBool(false),
			isErrorExpected: false,
		},
		"Null": {
			input:           []byte{0x0},
			expected:        nullable.Bool{},
			isErrorExpected: false,
		},
		"Unexpected EOF while reading valid flag": {
			input:           []byte{},
			expected:        nullable.Bool{},
			isErrorExpected: true,
		},
		"Unexpected EOF while reading data": {
			input:           []byte{0x1},
			expected:        nullable.Bool{},
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			reader := binarycodec.NewReader(test.input)
			result, err := reader.ReadNullableBool()
			if err != nil && !test.isErrorExpected {
				t.Fatalf("ReadNullableBool() error = %q", err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatal("ReadNullableBool() expected error, got nil")
			}

			if result != test.expected {
				t.Errorf("ReadNullableBool() = %+v; want %+v", result, test.expected)
			}
		})
	}
}

func TestReader_ReadNullableString(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           []byte
		expected        nullable.String
		isErrorExpected bool
	}{
		"Empty string": {
			input:           []byte{0x1, 0x0, 0x0},
			expected:        nullable.NewValidString(""),
			isErrorExpected: false,
		},
		"0": {
			input:           []byte{0x1, 0x0, 0x1, 0x30},
			expected:        nullable.NewValidString("0"),
			isErrorExpected: false,
		},
		"the text": {
			input:           []byte{0x1, 0x0, 0x8, 0x74, 0x68, 0x65, 0x20, 0x74, 0x65, 0x78, 0x74},
			expected:        nullable.NewValidString("the text"),
			isErrorExpected: false,
		},
		"Null": {
			input:           []byte{0x0},
			expected:        nullable.String{},
			isErrorExpected: false,
		},
		"Unexpected EOF while reading valid flag": {
			input:           []byte{},
			expected:        nullable.String{},
			isErrorExpected: true,
		},
		"Unexpected EOF while reading size": {
			input:           []byte{0x1, 0x0},
			expected:        nullable.String{},
			isErrorExpected: true,
		},
		"Unexpected EOF while reading string": {
			input:           []byte{0x1, 0x0, 0x2, 0x0},
			expected:        nullable.String{},
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			reader := binarycodec.NewReader(test.input)
			result, err := reader.ReadNullableString()
			if err != nil && !test.isErrorExpected {
				t.Fatalf("ReadNullableString() error = %q", err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatal("ReadNullableString() expected error, got nil")
			}

			if result != test.expected {
				t.Errorf("ReadNullableString() = %+v; want %+v", result, test.expected)
			}
		})
	}
}

func TestReader_ReadNullableUnixTime(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           []byte
		expected        nullable.Time
		isErrorExpected bool
	}{
		"RFC3339 nano": {
			input:           []byte{0x1, 0xf, 0xc4, 0xa4, 0xd6, 0x39, 0x91, 0x7b, 0xff},
			expected:        nullable.NewValidTime(parsedRFC3339Nano),
			isErrorExpected: false,
		},
		"Null": {
			input:           []byte{0x0},
			expected:        nullable.Time{},
			isErrorExpected: false,
		},
		"Unexpected EOF while reading valid flag": {
			input:           []byte{},
			expected:        nullable.Time{},
			isErrorExpected: true,
		},
		"Unexpected EOF while reading data": {
			input:           []byte{0x1, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0},
			expected:        nullable.Time{},
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			reader := binarycodec.NewReader(test.input)
			result, err := reader.ReadNullableUnixTime()
			if err != nil && !test.isErrorExpected {
				t.Fatalf("ReadNullableUnixTime() error = %q", err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatal("ReadNullableUnixTime() expected error, got nil")
			}

			if result != test.expected {
				t.Errorf("ReadNullableUnixTime() = %+v; want %+v", result, test.expected)
			}
		})
	}
}
