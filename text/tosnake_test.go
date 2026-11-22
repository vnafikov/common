package text_test

import (
	"testing"

	"github.com/vnafikov/common/text"
)

func TestToSnake(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input    string
		expected string
	}{
		{input: "", expected: ""},
		{input: "&", expected: ""},
		{input: "a", expected: "a"},
		{input: "A", expected: "a"},
		{input: "aB", expected: "a_b"},
		{input: "Ab", expected: "ab"},
		{input: "AB", expected: "ab"},
		{input: "A-", expected: "a"},
		{input: "-B", expected: "b"},
		{input: "toSnakeCase", expected: "to_snake_case"},
		{input: "ToSnakeCase", expected: "to_snake_case"},
		{input: "ToSnakeCAsE", expected: "to_snake_c_as_e"},
		{input: "ToSnakeCaSE", expected: "to_snake_ca_se"},
		{input: "ToSnakeCAs-e", expected: "to_snake_c_as_e"},
		{input: "ToSnakeCAs-1e", expected: "to_snake_c_as_1e"},
		{input: "ToSnakeCAs-E", expected: "to_snake_c_as_e"},
		{input: "ToSnakeCAs-1E", expected: "to_snake_c_as_1_e"},
		{input: "ToHTMLSnakeCase", expected: "to_html_snake_case"},
		{input: "ToHTML5SnakeCase", expected: "to_html5_snake_case"},
		{input: "HTML5ToSnakeCase", expected: "html5_to_snake_case"},
		{input: "ToSnake77Case1", expected: "to_snake77_case1"},
		{input: "ToSnake77case1", expected: "to_snake77case1"},
		{input: "1ToSnake;case", expected: "1_to_snake_case"},
		{input: "1toSnake;case", expected: "1to_snake_case"},
		{input: "--ToSnakeCase_.", expected: "to_snake_case"},
		{input: "To-snake-case", expected: "to_snake_case"},
		{input: "To-snake-Case", expected: "to_snake_case"},
		{input: "To_snake_case", expected: "to_snake_case"},
		{input: "To__snake_.!@case", expected: "to_snake_case"},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			t.Parallel()
			t.Log(test.input)

			result := text.ToSnake(test.input)
			if result != test.expected {
				t.Errorf("ToSnake(%q) = %q; want %q", test.input, result, test.expected)
			}
		})
	}
}
