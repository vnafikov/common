package text_test

import (
	"testing"

	"github.com/vnafikov/common/text"
)

func TestToUpperFirst(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input    string
		expected string
	}{
		{input: "", expected: ""},
		{input: "toHTML5UpperFirst", expected: "ToHTML5UpperFirst"},
		{input: "ToHTML5UpperFirst", expected: "ToHTML5UpperFirst"},
		{input: "1toHTML5UpperFirst", expected: "1toHTML5UpperFirst"},
		{input: "1ToHTML5UpperFirst", expected: "1ToHTML5UpperFirst"},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			t.Parallel()
			t.Log(test.input)

			result := text.ToUpperFirst(test.input)
			if result != test.expected {
				t.Errorf("ToUpperFirst(%q) = %q; want %q", test.input, result, test.expected)
			}
		})
	}
}
