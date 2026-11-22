package text_test

import (
	"testing"

	"github.com/vnafikov/common/text"
)

func TestToLowerFirst(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input    string
		expected string
	}{
		{input: "", expected: ""},
		{input: "toHTML5LowerFirst", expected: "toHTML5LowerFirst"},
		{input: "ToHTML5LowerFirst", expected: "toHTML5LowerFirst"},
		{input: "1toHTML5LowerFirst", expected: "1toHTML5LowerFirst"},
		{input: "1ToHTML5LowerFirst", expected: "1ToHTML5LowerFirst"},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			t.Parallel()
			t.Log(test.input)

			result := text.ToLowerFirst(test.input)
			if result != test.expected {
				t.Errorf("ToLowerFirst(%q) = %q; want %q", test.input, result, test.expected)
			}
		})
	}
}
