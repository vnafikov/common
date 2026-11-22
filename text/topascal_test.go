package text_test

import (
	"testing"

	"github.com/vnafikov/common/text"
)

func TestToPascal(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input    string
		expected string
	}{
		{input: "", expected: ""},
		{input: "&", expected: ""},
		{input: "a", expected: "A"},
		{input: "A", expected: "A"},
		{input: "aB", expected: "AB"},
		{input: "Ab", expected: "Ab"},
		{input: "AB", expected: "AB"},
		{input: "A-", expected: "A"},
		{input: "-B", expected: "B"},
		{input: "toPascalCase", expected: "ToPascalCase"},
		{input: "ToPascalCase", expected: "ToPascalCase"},
		{input: "ToPascalCAsE", expected: "ToPascalCAsE"},
		{input: "ToPascalCaSE", expected: "ToPascalCaSE"},
		{input: "ToPascalCAs-e", expected: "ToPascalCAsE"},
		{input: "ToPascalCAs-1e", expected: "ToPascalCAs1e"},
		{input: "ToPascalCAs-E", expected: "ToPascalCAsE"},
		{input: "ToPascalCAs-1E", expected: "ToPascalCAs1E"},
		{input: "ToHTMLPascalCase", expected: "ToHTMLPascalCase"},
		{input: "ToHTML5PascalCase", expected: "ToHTML5PascalCase"},
		{input: "HTML5ToPascalCase", expected: "HTML5ToPascalCase"},
		{input: "ToPascal77Case1", expected: "ToPascal77Case1"},
		{input: "ToPascal77case1", expected: "ToPascal77case1"},
		{input: "1ToPascal;case", expected: "1ToPascalCase"},
		{input: "1toPascal;case", expected: "1toPascalCase"},
		{input: "--ToPascalCase_.", expected: "ToPascalCase"},
		{input: "To-pascal-case", expected: "ToPascalCase"},
		{input: "To-pascal-Case", expected: "ToPascalCase"},
		{input: "To_pascal_case", expected: "ToPascalCase"},
		{input: "To__pascal_.!@case", expected: "ToPascalCase"},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			t.Parallel()
			t.Log(test.input)

			result := text.ToPascal(test.input)
			if result != test.expected {
				t.Errorf("ToPascal(%q) = %q; want %q", test.input, result, test.expected)
			}
		})
	}
}
