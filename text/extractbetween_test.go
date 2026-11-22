package text_test

import (
	"testing"

	"github.com/vnafikov/common/text"
)

func TestExtractBetween(t *testing.T) {
	t.Parallel()

	tests := []struct {
		inputS          string
		inputOpen       rune
		inputClose      rune
		expectedContent string
		expectedFound   bool
	}{
		{inputS: "[::1]:65171, [::2]:65171", inputOpen: '[', inputClose: ']', expectedContent: "::1", expectedFound: true},
		{inputS: "]::1[:65171", inputOpen: '[', inputClose: ']', expectedContent: "", expectedFound: false},
		{inputS: "[::1:65171", inputOpen: '[', inputClose: ']', expectedContent: "", expectedFound: false},
		{inputS: "::1]:65171", inputOpen: '[', inputClose: ']', expectedContent: "", expectedFound: false},
		{inputS: "Lorem (ipsum) dolor sit amet", inputOpen: '(', inputClose: ')', expectedContent: "ipsum", expectedFound: true},
		{inputS: "до «текст» после", inputOpen: '«', inputClose: '»', expectedContent: "текст", expectedFound: true},
		{inputS: "🔓🔒", inputOpen: '🔓', inputClose: '🔒', expectedContent: "", expectedFound: true},
		{inputS: "\xff]", inputOpen: '\uFFFD', inputClose: ']', expectedContent: "", expectedFound: true},
		{inputS: "", inputOpen: '(', inputClose: ')', expectedContent: "", expectedFound: false},
	}

	for _, test := range tests {
		t.Run(test.inputS, func(t *testing.T) {
			t.Parallel()
			t.Log(test.inputS)

			resultContent, resultFound := text.ExtractBetween(test.inputS, test.inputOpen, test.inputClose)
			if resultContent != test.expectedContent || resultFound != test.expectedFound {
				t.Errorf(
					"ExtractBetween(%q, '%s', '%s') = %q, %t; want %q, %t",
					test.inputS,
					string(test.inputOpen),
					string(test.inputClose),
					resultContent,
					resultFound,
					test.expectedContent,
					test.expectedFound,
				)
			}
		})
	}
}
