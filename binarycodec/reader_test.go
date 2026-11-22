package binarycodec_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/vnafikov/common/binarycodec"
	"github.com/vnafikov/common/test/helpers/structhelper"
)

func TestReader_ReadUint64(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           []byte
		expected        uint64
		isErrorExpected bool
	}{
		"0": {
			input:           []byte{0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0},
			expected:        0,
			isErrorExpected: false,
		},
		"7": {
			input:           []byte{0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x7},
			expected:        7,
			isErrorExpected: false,
		},
		"Unexpected EOF": {
			input:           []byte{0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0},
			expected:        0,
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			reader := binarycodec.NewReader(test.input)
			result, err := reader.ReadUint64()
			if err != nil && !test.isErrorExpected {
				t.Fatalf("ReadUint64() error = %q", err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatal("ReadUint64() expected error, got nil")
			}

			if result != test.expected {
				t.Errorf("ReadUint64() = %+v; want %+v", result, test.expected)
			}
		})
	}
}

func TestReader_ReadInt(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           []byte
		expected        int
		isErrorExpected bool
	}{
		"0": {
			input:           []byte{0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0},
			expected:        0,
			isErrorExpected: false,
		},
		"7": {
			input:           []byte{0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x7},
			expected:        7,
			isErrorExpected: false,
		},
		"-9": {
			input:           []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xf7},
			expected:        -9,
			isErrorExpected: false,
		},
		"Unexpected EOF": {
			input:           []byte{0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0},
			expected:        0,
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			reader := binarycodec.NewReader(test.input)
			result, err := reader.ReadInt()
			if err != nil && !test.isErrorExpected {
				t.Fatalf("ReadInt() error = %q", err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatal("ReadInt() expected error, got nil")
			}

			if result != test.expected {
				t.Errorf("ReadInt() = %+v; want %+v", result, test.expected)
			}
		})
	}
}

func TestReader_ReadInt64(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           []byte
		expected        int64
		isErrorExpected bool
	}{
		"0": {
			input:           []byte{0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0},
			expected:        0,
			isErrorExpected: false,
		},
		"7": {
			input:           []byte{0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x7},
			expected:        7,
			isErrorExpected: false,
		},
		"-9": {
			input:           []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xf7},
			expected:        -9,
			isErrorExpected: false,
		},
		"Unexpected EOF": {
			input:           []byte{0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0},
			expected:        0,
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			reader := binarycodec.NewReader(test.input)
			result, err := reader.ReadInt64()
			if err != nil && !test.isErrorExpected {
				t.Fatalf("ReadInt64() error = %q", err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatal("ReadInt64() expected error, got nil")
			}

			if result != test.expected {
				t.Errorf("ReadInt64() = %+v; want %+v", result, test.expected)
			}
		})
	}
}

func TestReader_ReadFloat64(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           []byte
		expected        float64
		isErrorExpected bool
	}{
		"0": {
			input:           []byte{0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0},
			expected:        0,
			isErrorExpected: false,
		},
		"7": {
			input:           []byte{0x40, 0x1c, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0},
			expected:        7,
			isErrorExpected: false,
		},
		"64.1": {
			input:           []byte{0x40, 0x50, 0x6, 0x66, 0x66, 0x66, 0x66, 0x66},
			expected:        64.1,
			isErrorExpected: false,
		},
		"-128.5": {
			input:           []byte{0xc0, 0x60, 0x10, 0x0, 0x0, 0x0, 0x0, 0x0},
			expected:        -128.5,
			isErrorExpected: false,
		},
		"Unexpected EOF": {
			input:           []byte{0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0},
			expected:        0,
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			reader := binarycodec.NewReader(test.input)
			result, err := reader.ReadFloat64()
			if err != nil && !test.isErrorExpected {
				t.Fatalf("ReadFloat64() error = %q", err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatal("ReadFloat64() expected error, got nil")
			}

			if result != test.expected {
				t.Errorf("ReadFloat64() = %+v; want %+v", result, test.expected)
			}
		})
	}
}

func TestReader_ReadBool(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           []byte
		expected        bool
		isErrorExpected bool
	}{
		"true": {
			input:           []byte{0x1},
			expected:        true,
			isErrorExpected: false,
		},
		"false": {
			input:           []byte{0x0},
			expected:        false,
			isErrorExpected: false,
		},
		"Unexpected EOF": {
			input:           []byte{},
			expected:        false,
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			reader := binarycodec.NewReader(test.input)
			result, err := reader.ReadBool()
			if err != nil && !test.isErrorExpected {
				t.Fatalf("ReadBool() error = %q", err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatal("ReadBool() expected error, got nil")
			}

			if result != test.expected {
				t.Errorf("ReadBool() = %+v; want %+v", result, test.expected)
			}
		})
	}
}

func TestReader_ReadString(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           []byte
		expected        string
		isErrorExpected bool
	}{
		"Empty string": {
			input:           []byte{0x0, 0x0},
			expected:        "",
			isErrorExpected: false,
		},
		"0": {
			input:           []byte{0x0, 0x1, 0x30},
			expected:        "0",
			isErrorExpected: false,
		},
		"the text": {
			input:           []byte{0x0, 0x8, 0x74, 0x68, 0x65, 0x20, 0x74, 0x65, 0x78, 0x74},
			expected:        "the text",
			isErrorExpected: false,
		},
		"Unexpected EOF while reading size": {
			input:           []byte{0x0},
			expected:        "",
			isErrorExpected: true,
		},
		"Unexpected EOF while reading string": {
			input:           []byte{0x0, 0x2, 0x0},
			expected:        "",
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			reader := binarycodec.NewReader(test.input)
			result, err := reader.ReadString()
			if err != nil && !test.isErrorExpected {
				t.Fatalf("ReadString() error = %q", err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatal("ReadString() expected error, got nil")
			}

			if result != test.expected {
				t.Errorf("ReadString() = %+v; want %+v", result, test.expected)
			}
		})
	}
}

func TestReader_ReadUnixTime(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           []byte
		expected        time.Time
		isErrorExpected bool
	}{
		"RFC3339 nano": {
			input:           []byte{0xf, 0xc4, 0xa4, 0xd6, 0x39, 0x91, 0x7b, 0xff},
			expected:        parsedRFC3339Nano,
			isErrorExpected: false,
		},
		"Unexpected EOF": {
			input:           []byte{0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0},
			expected:        time.Time{},
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			reader := binarycodec.NewReader(test.input)
			result, err := reader.ReadUnixTime()
			if err != nil && !test.isErrorExpected {
				t.Fatalf("ReadUnixTime() error = %q", err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatal("ReadUnixTime() expected error, got nil")
			}

			if result != test.expected {
				t.Errorf("ReadUnixTime() = %+v; want %+v", result, test.expected)
			}
		})
	}
}

func TestNewReader(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    []byte
		expected binarycodec.Reader
	}{
		"nil": {
			input:    nil,
			expected: func() binarycodec.Reader { return binarycodec.Reader{} }(),
		},
		"Raw bytes": {
			input: []byte{0x0, 0x0},
			expected: func() binarycodec.Reader {
				reader := binarycodec.Reader{}
				structhelper.SetUnexportedField(t, &reader, "buffer", []byte{0x0, 0x0})
				return reader
			}(),
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			result := binarycodec.NewReader(test.input)
			if !reflect.DeepEqual(result, test.expected) {
				t.Errorf("NewReader(%+v) = %+v; want %+v", test.input, result, test.expected)
			}
		})
	}
}

func TestNewReaderFromEncoded(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           string
		expected        binarycodec.Reader
		isErrorExpected bool
	}{
		"Empty string": {
			input: "",
			expected: func() binarycodec.Reader {
				reader := binarycodec.Reader{}
				structhelper.SetUnexportedField(t, &reader, "buffer", []byte{})
				return reader
			}(),
			isErrorExpected: false,
		},
		"Encoded string": {
			input: "AAA",
			expected: func() binarycodec.Reader {
				reader := binarycodec.Reader{}
				structhelper.SetUnexportedField(t, &reader, "buffer", []byte{0x0, 0x0})
				return reader
			}(),
			isErrorExpected: false,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			result, err := binarycodec.NewReaderFromEncoded(test.input)
			if err != nil && !test.isErrorExpected {
				t.Fatalf("NewReaderFromEncoded() error = %q", err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatal("NewReaderFromEncoded() expected error, got nil")
			}

			if !reflect.DeepEqual(result, test.expected) {
				t.Errorf("NewReaderFromEncoded(%+v) = %+v; want %+v", test.input, result, test.expected)
			}
		})
	}
}
