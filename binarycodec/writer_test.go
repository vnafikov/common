package binarycodec_test

import (
	"bytes"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/vnafikov/common/binarycodec"
	"github.com/vnafikov/common/test/helpers/structhelper"
)

const rfc3339NanoTimestamp = "2006-01-02T15:04:05.999999999Z"

var parsedRFC3339Nano, _ = time.Parse(time.RFC3339, rfc3339NanoTimestamp)

func TestWriter_WriteUint64(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    uint64
		expected []byte
	}{
		"0": {
			input:    0,
			expected: []byte{0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0},
		},
		"7": {
			input:    7,
			expected: []byte{0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x7},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			writer := binarycodec.NewWriter(binarycodec.SizeUint64)
			writer.WriteUint64(test.input)
			result := writer.Bytes()
			if !bytes.Equal(result, test.expected) {
				t.Errorf("got %+v; want %+v", result, test.expected)
			}
		})
	}
}

func TestWriter_WriteInt(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    int
		expected []byte
	}{
		"0": {
			input:    0,
			expected: []byte{0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0},
		},
		"7": {
			input:    7,
			expected: []byte{0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x7},
		},
		"-9": {
			input:    -9,
			expected: []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xf7},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			writer := binarycodec.NewWriter(binarycodec.SizeInt)
			writer.WriteInt(test.input)
			result := writer.Bytes()
			if !bytes.Equal(result, test.expected) {
				t.Errorf("got %+v; want %+v", result, test.expected)
			}
		})
	}
}

func TestWriter_WriteInt64(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    int64
		expected []byte
	}{
		"0": {
			input:    0,
			expected: []byte{0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0},
		},
		"7": {
			input:    7,
			expected: []byte{0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x7},
		},
		"-9": {
			input:    -9,
			expected: []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xf7},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			writer := binarycodec.NewWriter(binarycodec.SizeInt64)
			writer.WriteInt64(test.input)
			result := writer.Bytes()
			if !bytes.Equal(result, test.expected) {
				t.Errorf("got %+v; want %+v", result, test.expected)
			}
		})
	}
}

func TestWriter_WriteFloat64(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    float64
		expected []byte
	}{
		"0": {
			input:    0,
			expected: []byte{0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0},
		},
		"7": {
			input:    7,
			expected: []byte{0x40, 0x1c, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0},
		},
		"64.1": {
			input:    64.1,
			expected: []byte{0x40, 0x50, 0x6, 0x66, 0x66, 0x66, 0x66, 0x66},
		},
		"-128.5": {
			input:    -128.5,
			expected: []byte{0xc0, 0x60, 0x10, 0x0, 0x0, 0x0, 0x0, 0x0},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			writer := binarycodec.NewWriter(binarycodec.SizeFloat64)
			writer.WriteFloat64(test.input)
			result := writer.Bytes()
			if !bytes.Equal(result, test.expected) {
				t.Errorf("got %+v; want %+v", result, test.expected)
			}
		})
	}
}

func TestWriter_WriteBool(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    bool
		expected []byte
	}{
		"true": {
			input:    true,
			expected: []byte{0x1},
		},
		"false": {
			input:    false,
			expected: []byte{0x0},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			writer := binarycodec.NewWriter(binarycodec.SizeBool)
			writer.WriteBool(test.input)
			result := writer.Bytes()
			if !bytes.Equal(result, test.expected) {
				t.Errorf("got %+v; want %+v", result, test.expected)
			}
		})
	}
}

func TestWriter_WriteString(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           string
		expected        []byte
		isErrorExpected bool
	}{
		"Empty string": {
			input:           "",
			expected:        []byte{0x0, 0x0},
			isErrorExpected: false,
		},
		"0": {
			input:           "0",
			expected:        []byte{0x0, 0x1, 0x30},
			isErrorExpected: false,
		},
		"the text": {
			input:           "the text",
			expected:        []byte{0x0, 0x8, 0x74, 0x68, 0x65, 0x20, 0x74, 0x65, 0x78, 0x74},
			isErrorExpected: false,
		},
		"Too long": {
			input:           strings.Repeat("a", math.MaxUint16+1),
			expected:        []byte{},
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			writer := binarycodec.NewWriter(binarycodec.SizeStringLen)
			err := writer.WriteString(test.input)
			if err != nil && !test.isErrorExpected {
				t.Fatalf("WriteString(%q) error = %q", test.input, err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatalf("WriteString(%q) expected error, got nil", test.input)
			}

			result := writer.Bytes()
			if !bytes.Equal(result, test.expected) {
				t.Errorf("got %+v; want %+v", result, test.expected)
			}
		})
	}
}

func TestWriter_WriteUnixTime(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input           time.Time
		expected        []byte
		isErrorExpected bool
	}{
		"RFC3339 nano": {
			input:           parsedRFC3339Nano,
			expected:        []byte{0xf, 0xc4, 0xa4, 0xd6, 0x39, 0x91, 0x7b, 0xff},
			isErrorExpected: false,
		},
		"Before min Unix time": {
			input:           time.Date(1677, 9, 21, 0, 11, 0, 0, time.UTC),
			expected:        []byte{},
			isErrorExpected: true,
		},
		"After max Unix time": {
			input:           time.Date(2262, 4, 11, 23, 48, 0, 0, time.UTC),
			expected:        []byte{},
			isErrorExpected: true,
		},
		"Zero time": {
			input:           time.Time{},
			expected:        []byte{},
			isErrorExpected: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			writer := binarycodec.NewWriter(binarycodec.SizeUnixTime)
			err := writer.WriteUnixTime(test.input)
			if err != nil && !test.isErrorExpected {
				t.Fatalf("WriteUnixTime(%+v) error = %q", test.input, err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatalf("WriteUnixTime(%+v) expected error, got nil", test.input)
			}

			result := writer.Bytes()
			if !bytes.Equal(result, test.expected) {
				t.Errorf("got %+v; want %+v", result, test.expected)
			}
		})
	}
}

func TestWriter_Encode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input    string
		expected string
	}{
		{
			input:    "",
			expected: "AAA",
		},
		{
			input:    "the text",
			expected: "AAh0aGUgdGV4dA",
		},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			t.Parallel()
			t.Log(test.input)

			writer := binarycodec.NewWriter(binarycodec.SizeStringLen)
			if err := writer.WriteString(test.input); err != nil {
				t.Fatalf("WriteString(%q) error = %q", test.input, err)
			}

			result := writer.Encode()
			if result != test.expected {
				t.Errorf("Encode() = %+v; want %+v", result, test.expected)
			}
		})
	}
}

func TestNewWriter(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    int
		expected binarycodec.Writer
	}{
		"0 capacity": {
			input: 0,
			expected: func() binarycodec.Writer {
				writer := binarycodec.Writer{}
				structhelper.SetUnexportedField(t, &writer, "buffer", []byte{})
				return writer
			}(),
		},
		"SizeInt64 capacity": {
			input: binarycodec.SizeInt64,
			expected: func() binarycodec.Writer {
				writer := binarycodec.Writer{}
				structhelper.SetUnexportedField(t, &writer, "buffer", make([]byte, 0, binarycodec.SizeInt64))
				return writer
			}(),
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			result := binarycodec.NewWriter(test.input)
			capacity := cap(test.expected.Bytes())
			if !reflect.DeepEqual(result, test.expected) || test.input != capacity {
				t.Errorf("NewWriter(%+v) = %+v; want %+v (%+v)", test.input, result, test.expected, capacity)
			}
		})
	}
}
