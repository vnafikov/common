package text_test

import (
	"testing"

	"github.com/vnafikov/common/text"
)

func TestToCamel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input    string
		expected string
	}{
		{input: "", expected: ""},
		{input: "&", expected: ""},
		{input: "a", expected: "a"},
		{input: "A", expected: "a"},
		{input: "aB", expected: "aB"},
		{input: "Ab", expected: "ab"},
		{input: "AB", expected: "ab"},
		{input: "A-", expected: "a"},
		{input: "-B", expected: "b"},
		{input: "toCamelCase", expected: "toCamelCase"},
		{input: "ToCamelCase", expected: "toCamelCase"},
		{input: "ToCamelCAsE", expected: "toCamelCAsE"},
		{input: "ToCamelCaSE", expected: "toCamelCaSE"},
		{input: "ToCamelCAs-e", expected: "toCamelCAsE"},
		{input: "ToCamelCAs-1e", expected: "toCamelCAs1e"},
		{input: "ToCamelCAs-E", expected: "toCamelCAsE"},
		{input: "ToCamelCAs-1E", expected: "toCamelCAs1E"},
		{input: "ToHTMLCamelCase", expected: "toHTMLCamelCase"},
		{input: "ToHTML5CamelCase", expected: "toHTML5CamelCase"},
		{input: "HTML5ToCamelCase", expected: "html5ToCamelCase"},
		{input: "ToCamel77Case1", expected: "toCamel77Case1"},
		{input: "ToCamel77case1", expected: "toCamel77case1"},
		{input: "1ToCamel;case", expected: "1ToCamelCase"},
		{input: "1toCamel;case", expected: "1toCamelCase"},
		{input: "--ToCamelCase_.", expected: "toCamelCase"},
		{input: "To-camel-case", expected: "toCamelCase"},
		{input: "To-camel-Case", expected: "toCamelCase"},
		{input: "To_camel_case", expected: "toCamelCase"},
		{input: "To__camel_.!@case", expected: "toCamelCase"},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			t.Parallel()
			t.Log(test.input)

			result := text.ToCamel(test.input)
			if result != test.expected {
				t.Errorf("ToCamel(%q) = %q; want %q", test.input, result, test.expected)
			}
		})
	}
}
