package email_test

import (
	"strings"
	"testing"

	"golang.org/x/text/unicode/norm"

	"github.com/vnafikov/common/email"
)

func TestCanonical(t *testing.T) {
	t.Parallel()

	label := strings.Repeat("각", 40)
	domain := strings.Join([]string{label, label, label}, ".")
	asciiLabel := "xn--p39" + strings.Repeat("a", 40)
	asciiEmail := "u@" + strings.Join([]string{asciiLabel, asciiLabel, asciiLabel}, ".")
	localPartPrefix := strings.Repeat("a", 61)
	asciiLocalPart := strings.Repeat("a", 64)
	unicodeLocalPart := strings.Repeat("я", 32)
	asciiMaxLabel := strings.Repeat("a", 63)
	unicodeMaxLabel := strings.Repeat("é", 57)
	punycodeMaxLabel := "xn--9c" + strings.Repeat("a", 57)
	longDomain := strings.Repeat(asciiMaxLabel+".", 2) + strings.Repeat("b", 62)
	longInput := "User@" + strings.Repeat("界", 2048) + ".example"
	asciiDomain := strings.Repeat(asciiMaxLabel+".", 3) + strings.Repeat("b", 60)
	unicodeDomain := strings.Repeat("é.", 22) + "example.world"
	punycodeDomain := strings.Repeat("xn--9ca.", 22) + "example.world"
	domainWithUnicodeMaxLabels := strings.Repeat(unicodeMaxLabel+".", 2) + "example"
	domainWithPunycodeMaxLabels := strings.Repeat(punycodeMaxLabel+".", 2) + "example"
	tests := map[string]struct {
		input    string
		expected string
	}{
		"ASCII domain":           {input: "José@EXAMPLE.COM", expected: "josé@example.com"},
		"Unicode domain":         {input: "User@BÜCHER.example", expected: "user@xn--bcher-kva.example"},
		"Decomposed domain":      {input: "User@BU\u0308CHER.example", expected: "user@xn--bcher-kva.example"},
		"Long composed domain":   {input: "u@" + domain, expected: asciiEmail},
		"Long decomposed domain": {input: "u@" + norm.NFD.String(domain), expected: asciiEmail},
		"Dotted capital I":       {input: "User@İzmir.example", expected: "user@xn--izmir-7fd.example"},
		"Dotted lowercase I":     {input: "User@i\u0307zmir.example", expected: "user@xn--izmir-7fd.example"},
		"Plain lowercase I":      {input: "User@izmir.example", expected: "user@izmir.example"},
		"Mixed domain labels": {
			input:    "User@XN--BCHER-KVA.İzmir.example",
			expected: "user@xn--bcher-kva.xn--izmir-7fd.example",
		},
		"Distinct sharp S":                  {input: "User@faß.example", expected: "user@xn--fa-hia.example"},
		"Ignored character":                 {input: "User@ex\u00adample.com", expected: ""},
		"Fullwidth letter":                  {input: "User@ｅxample.com", expected: ""},
		"Punycode domain":                   {input: "User@XN--BCHER-KVA.example", expected: "user@xn--bcher-kva.example"},
		"Quoted extra @":                    {input: `"me@work"@example.com`, expected: ""},
		"Redundant quotes":                  {input: `"User"@example.com`, expected: ""},
		"Local part punctuation":            {input: "O'Connor+work@BÜCHER.example", expected: "o'connor+work@xn--bcher-kva.example"},
		"Combining mark":                    {input: "Jose\u0301@EXAMPLE.COM", expected: "josé@example.com"},
		"Cyrillic email":                    {input: "Иван@ПРИМЕР.РФ", expected: "иван@xn--e1afmkfd.xn--p1ai"},
		"NFC before lowercase":              {input: "I\u0307@example.com", expected: "i@example.com"},
		"NFC after lowercase":               {input: "J\u030c@example.com", expected: "ǰ@example.com"},
		"Fullwidth local letter":            {input: "Ａ@example.com", expected: "ａ@example.com"},
		"Local sharp S":                     {input: "Straẞe@example.com", expected: "straße@example.com"},
		"Lowercase local part at limit":     {input: localPartPrefix + "Ⱥ@example.com", expected: localPartPrefix + "ⱥ@example.com"},
		"Lowercase local part over limit":   {input: localPartPrefix + "aȺ@example.com", expected: ""},
		"Lowercase email over limit":        {input: localPartPrefix + "Ⱥ@" + longDomain, expected: ""},
		"Local part outside BMP after NFC":  {input: "\ufa6c@example.com", expected: ""},
		"Local part outside BMP before NFC": {input: "\U0002f800@example.com", expected: ""},
		"Join controls":                     {input: "a\u200cb\u200dc@EXAMPLE.COM", expected: ""},
		"ASCII local part":                  {input: "Jose@example.com", expected: "jose@example.com"},
		"Invalid Punycode":                  {input: "User@xn--a.example", expected: ""},
		"Invalid Unicode TLD":               {input: "User@example.1é", expected: ""},
		"Invalid Punycode TLD":              {input: "User@example.xn--1-bga", expected: ""},
		"Invalid local part":                {input: "Me..Work@bücher.example", expected: ""},
		"Long input":                        {input: longInput, expected: ""},
		"Valid email":                       {input: "test@example.com", expected: "test@example.com"},
		"Empty email":                       {input: "", expected: ""},
		"Empty local part":                  {input: "@example.com", expected: ""},
		"Empty domain":                      {input: "user@", expected: ""},
		"Unquoted extra @":                  {input: "first@last@example.com", expected: ""},
		"Invalid email: without @":          {input: "testexample.com", expected: ""},
		"Invalid email: without .":          {input: "test@example", expected: ""},
		"Invalid email: without @ and .":    {input: "testexamplecom", expected: ""},
		"Local part with punctuation":       {input: "first.last+tag~work@example.com", expected: "first.last+tag~work@example.com"},
		"64-byte ASCII local part":          {input: asciiLocalPart + "@example.com", expected: asciiLocalPart + "@example.com"},
		"65-byte ASCII local part":          {input: asciiLocalPart + "a@example.com", expected: ""},
		"64-byte Unicode local part":        {input: unicodeLocalPart + "@example.com", expected: unicodeLocalPart + "@example.com"},
		"65-byte Unicode local part":        {input: unicodeLocalPart + "a@example.com", expected: ""},
		"International email":               {input: "josé@café.example", expected: "josé@xn--caf-dma.example"},
		"ASCII apostrophe":                  {input: "o'connor@example.com", expected: "o'connor@example.com"},
		"Typographic apostrophe":            {input: "o’connor@example.com", expected: ""},
		"Unicode decimal digit":             {input: "user१@example.com", expected: "user१@example.com"},
		"Non-decimal number":                {input: "user²@example.com", expected: ""},
		"Combining accent":                  {input: "jose\u0301@example.com", expected: "josé@example.com"},
		"Letter outside BMP":                {input: "a\U00010400b@example.com", expected: ""},
		"Soft hyphen":                       {input: "a\u00adb@example.com", expected: ""},
		"Word joiner":                       {input: "a\u2060b@example.com", expected: ""},
		"Byte order mark":                   {input: "a\ufeffb@example.com", expected: ""},
		"Combining grapheme joiner":         {input: "a\u034fb@example.com", expected: ""},
		"Hangul filler":                     {input: "a\u3164b@example.com", expected: ""},
		"Variation selector":                {input: "a\ufe0fb@example.com", expected: ""},
		"Invalid UTF-8 in local part":       {input: "a\xff@example.com", expected: ""},
		"Invalid UTF-8 in domain":           {input: "user@a\xff.example", expected: ""},
		"Unsupported Unicode character":     {input: "user🙂@example.com", expected: ""},
		"Zero-width space":                  {input: "a\u200bb@example.com", expected: ""},
		"Line separator":                    {input: "a\u2028b@example.com", expected: ""},
		"Paragraph separator":               {input: "a\u2029b@example.com", expected: ""},
		"Directional override":              {input: "a\u202eb@example.com", expected: ""},
		"Directional isolate":               {input: "a\u2067b@example.com", expected: ""},
		"Arabic letter mark":                {input: "a\u061cb@example.com", expected: ""},
		"Persian non-joiner":                {input: "نامه\u200cای@example.com", expected: ""},
		"Devanagari joiner":                 {input: "क्\u200dष@example.com", expected: ""},
		"Devanagari without joiner":         {input: "क्ष@example.com", expected: "क्ष@example.com"},
		"Quoted space":                      {input: `"first last"@example.com`, expected: ""},
		"Empty quoted local part":           {input: `""@example.com`, expected: ""},
		"Escaped local part":                {input: `first\.last@example.com`, expected: ""},
		"Embedded quote":                    {input: `first"last@example.com`, expected: ""},
		"Space in local part":               {input: "first last@example.com", expected: ""},
		"Non-breaking space":                {input: "first\u00a0last@example.com", expected: ""},
		"Numeric and hyphenated labels":     {input: "user@123.xn--bcher-kva.example", expected: "user@123.xn--bcher-kva.example"},
		"Uppercase Unicode domain":          {input: "user@BÜCHER.Example", expected: "user@xn--bcher-kva.example"},
		"Uppercase Punycode domain":         {input: "user@XN--BCHER-KVA.Example", expected: "user@xn--bcher-kva.example"},
		"63-byte ASCII label":               {input: "user@" + asciiMaxLabel + ".example", expected: "user@" + asciiMaxLabel + ".example"},
		"64-byte ASCII label":               {input: "user@" + asciiMaxLabel + "a.example", expected: ""},
		"63-byte Punycode label": {
			input:    "user@" + unicodeMaxLabel + ".example",
			expected: "user@" + punycodeMaxLabel + ".example",
		},
		"64-byte Punycode label": {input: "user@" + unicodeMaxLabel + "é.example", expected: ""},
		"254-byte ASCII email":   {input: "a@" + asciiDomain, expected: "a@" + asciiDomain},
		"255-byte ASCII email":   {input: "a@" + asciiDomain + "b", expected: ""},
		"254-byte email with Punycode": {
			input:    unicodeLocalPart + "@" + unicodeDomain,
			expected: unicodeLocalPart + "@" + punycodeDomain,
		},
		"255-byte email with Punycode": {input: unicodeLocalPart + "@" + unicodeDomain + "s", expected: ""},
		"Shorter domain in Punycode": {
			input:    unicodeLocalPart + "@" + domainWithUnicodeMaxLabels,
			expected: unicodeLocalPart + "@" + domainWithPunycodeMaxLabels,
		},
		"Invalid Punycode label":        {input: "user@xn--a.example", expected: ""},
		"Non-breaking space in domain":  {input: "user@ex\u00a0ample.com", expected: ""},
		"Invalid joiner in domain":      {input: "user@a\u200db.example", expected: ""},
		"Persian non-joiner in domain":  {input: "user@نامه\u200cای.example", expected: ""},
		"Encoded non-joiner in domain":  {input: "user@xn--mgba3gch31f060k.example", expected: ""},
		"Devanagari joiner in TLD":      {input: "user@example.क्\u200dष", expected: ""},
		"Encoded joiner in TLD":         {input: "user@example.XN--11B2EZCW70K", expected: ""},
		"Joiner in mixed domain":        {input: "user@bücher.XN--11B2EZCW70K.example", expected: ""},
		"Encoded ignored domain mark":   {input: "user@xn--ab-x0b.example", expected: ""},
		"Persian domain without joiner": {input: "user@نامهای.example", expected: "user@xn--mgba3gch31f.example"},
		"Devanagari TLD without joiner": {input: "user@example.xn--11b2ezc", expected: "user@example.xn--11b2ezc"},
		"Final root dot":                {input: "user@example.com.", expected: ""},
		"Consecutive local dots":        {input: "first..last@example.com", expected: ""},
		"Leading local dot":             {input: ".user@example.com", expected: ""},
		"Trailing local dot":            {input: "user.@example.com", expected: ""},
		"Empty domain label":            {input: "user@a..example.com", expected: ""},
		"Leading domain dot":            {input: "user@.example.com", expected: ""},
		"Double trailing dot":           {input: "user@example.com..", expected: ""},
		"Tilde in domain":               {input: "user@a~b.example", expected: ""},
		"Tilde in final label":          {input: "user@example.c~m", expected: ""},
		"Leading label hyphen":          {input: "user@mail.-host.example", expected: ""},
		"Trailing label hyphen":         {input: "user@mail.host-.example", expected: ""},
		"Hyphen inside final label":     {input: "user@example.a-b", expected: ""},
		"Hyphen in Unicode final label": {input: "user@example.a-bé", expected: ""},
		"Hyphen in encoded final label": {input: "user@example.xn--a-b-dma", expected: ""},
		"Hyphen outside final label":    {input: "user@my-site.com", expected: "user@my-site.com"},
		"Numeric final label":           {input: "user@example.123", expected: ""},
		"Digit inside final label":      {input: "user@example.a1b", expected: ""},
		"Unicode digit in final label":  {input: "user@example.a१b", expected: ""},
		"Encoded digit in final label":  {input: "user@example.xn--ab-nuf", expected: ""},
		"Digits outside final label":    {input: "user1@mail2.рф", expected: "user1@mail2.xn--p1ai"},
		"Digit only in Punycode":        {input: "user1@mail2.xn--p1ai", expected: "user1@mail2.xn--p1ai"},
		"Leading digit in final label":  {input: "user@example.1ab", expected: ""},
		"Trailing digit in final label": {input: "user@example.ab1", expected: ""},
		"NUL":                           {input: "a\x00b@example.com", expected: ""},
		"Control character":             {input: "a\x01b@example.com", expected: ""},
		"Tab":                           {input: "a\tb@example.com", expected: ""},
		"Line break":                    {input: "a\r\n b@example.com", expected: ""},
		"DEL":                           {input: "a\x7fb@example.com", expected: ""},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			result, ok := email.Canonical(test.input)
			expectedOK := test.expected != ""
			if result != test.expected || ok != expectedOK {
				t.Fatalf("Canonical() = %q, %t; want %q, %t", result, ok, test.expected, expectedOK)
			}

			if ok {
				roundTrip, isValid := email.Canonical(email.ToUnicode(result))
				if !isValid || roundTrip != result {
					t.Errorf("Canonical(ToUnicode(%q)) = %q, %t", result, roundTrip, isValid)
				}
			}
		})
	}
}

func TestToUnicode(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    string
		expected string
	}{
		"Empty email":       {input: "", expected: ""},
		"ASCII email":       {input: "User@example.com", expected: "User@example.com"},
		"Unicode domain":    {input: "José@xn--bcher-kva.example", expected: "José@bücher.example"},
		"Local punctuation": {input: "O'Connor+work@xn--bcher-kva.example", expected: "O'Connor+work@bücher.example"},
		"Invalid Punycode":  {input: "User@xn--a.example", expected: "User@xn--a.example"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Log(name)

			result := email.ToUnicode(test.input)
			if result != test.expected {
				t.Errorf("ToUnicode(%q) = %q; want %q", test.input, result, test.expected)
			}
		})
	}
}
