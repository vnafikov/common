package text_test

import (
	"testing"

	"github.com/vnafikov/common/text"
)

func TestTemplate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		inputName       string
		inputTpl        string
		inputData       any
		expected        string
		isErrorExpected bool
	}{
		{
			inputName:       "Simple template",
			inputTpl:        "Greetings, {{.}}!",
			inputData:       "program",
			expected:        "Greetings, program!",
			isErrorExpected: false,
		},
		{
			inputName:       "Template with map",
			inputTpl:        "Greetings, {{.Who}}!",
			inputData:       map[string]string{"Who": "program"},
			expected:        "Greetings, program!",
			isErrorExpected: false,
		},
		{
			inputName:       "Template with struct",
			inputTpl:        "Greetings, {{.Who}}!",
			inputData:       struct{ Who string }{"program"},
			expected:        "Greetings, program!",
			isErrorExpected: false,
		},
		{
			inputName:       "Invalid template syntax",
			inputTpl:        "Greetings, {{.Who!",
			inputData:       map[string]string{"Who": "Invalid"},
			expected:        "",
			isErrorExpected: true,
		},
		{
			inputName:       "Missing field in struct",
			inputTpl:        "Greetings, {{.NoField}}!",
			inputData:       struct{ Who string }{"program"},
			expected:        "",
			isErrorExpected: true,
		},
	}

	for _, test := range tests {
		t.Run(test.inputName, func(t *testing.T) {
			t.Parallel()
			t.Log(test.inputName)

			result, err := text.Template(test.inputName, test.inputTpl, test.inputData)
			if err != nil && !test.isErrorExpected {
				t.Fatalf("Template() error = %q", err)
			}

			if err == nil && test.isErrorExpected {
				t.Fatal("Template() expected error, got nil")
			}

			if result != test.expected {
				t.Errorf("Template() = %q; want %q", result, test.expected)
			}
		})
	}
}
