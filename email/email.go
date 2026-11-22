package email

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/idna"
	"golang.org/x/text/unicode/norm"

	"github.com/vnafikov/common/text"
)

const (
	// MaxSize задаёт максимальный размер канонического email в байтах.
	MaxSize = 254
	/*
		inputMaxSize ограничивает размер исходного email в байтах до канонизации.

		Запас учитывает запись домена в NFD: до четырёх кодовых точек на символ, до utf8.UTFMax байт на каждую.
	*/
	inputMaxSize = MaxSize * 4 * utf8.UTFMax
	atSign       = "@"

	localPartMaxSize = 64
	dot              = "."
	atomSpecials     = "!#$%&'*+-/=?^_`{|}~"

	maxBMP = '\uffff'

	punycodePrefix = "xn--"
	joinControls   = "\u200c\u200d"
)

var domainProfile = idna.New(idna.MapForLookup(), idna.BidiRule(), idna.VerifyDNSLength(true))

// Canonical проверяет email, приводит часть до @ к нижнему регистру в форме NFC, а домен к строчному ASCII.
func Canonical(email string) (string, bool) {
	if len(email) > inputMaxSize {
		return "", false
	}

	localPart, domain, found := strings.Cut(email, atSign)
	if !found || !isValidLocalPart(localPart) {
		return "", false
	}

	// Приводит часть до @ к NFC до смены регистра.
	canonicalLocalPart := norm.NFC.String(localPart)
	canonicalLocalPart = strings.ToLower(canonicalLocalPart)
	// После перевода в нижний регистр повторяет нормализацию, потому что результат может быть уже не в NFC.
	canonicalLocalPart = norm.NFC.String(canonicalLocalPart)
	if canonicalLocalPart != localPart && !isValidLocalPart(canonicalLocalPart) {
		return "", false
	}

	asciiDomain := domainToASCII(domain)
	if asciiDomain == "" {
		return "", false
	}

	canonicalSize := len(canonicalLocalPart) + len(atSign) + len(asciiDomain)
	if canonicalSize > MaxSize {
		return "", false
	}
	if localPart == canonicalLocalPart && domain == asciiDomain {
		return email, true
	}

	canonicalEmail := canonicalLocalPart + atSign + asciiDomain
	return canonicalEmail, true
}

func isValidLocalPart(localPart string) bool {
	if len(localPart) > localPartMaxSize {
		return false
	}

	for atom := range strings.SplitSeq(localPart, dot) {
		if atom == "" {
			return false
		}

		for _, char := range atom {
			if !text.IsBasicLatinUpperOrLowerOrDigit(char) &&
				!isValidNonASCIIAtomChar(char) &&
				!strings.ContainsRune(atomSpecials, char) {
				return false
			}
		}
	}
	return true
}

func isValidNonASCIIAtomChar(char rune) bool {
	if char <= unicode.MaxASCII || char > maxBMP {
		return false
	}
	return unicode.In(char, unicode.L, unicode.M, unicode.Nd) && !isIgnorableAtomChar(char)
}

// isIgnorableAtomChar проверяет свойство Default_Ignorable_Code_Point у букв, комбинируемых знаков и десятичных цифр.
// Для этих категорий достаточно проверить Other_Default_Ignorable_Code_Point и Variation_Selector.
func isIgnorableAtomChar(char rune) bool {
	return unicode.In(char, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector)
}

func domainToASCII(domain string) string {
	asciiDomain, err := domainProfile.ToASCII(domain)
	if err != nil {
		return ""
	}

	var unicodeDomain string
	if strings.Contains(asciiDomain, punycodePrefix) {
		unicodeDomain, err = idna.Registration.ToUnicode(asciiDomain)
		// Из Default_Ignorable_Code_Point после проверки IDNA в домене могут остаться только ZWNJ и ZWJ.
		if err != nil || strings.ContainsAny(unicodeDomain, joinControls) {
			return ""
		}
	} else {
		unicodeDomain = asciiDomain
	}
	if domain != asciiDomain && !isValidDomainMapping(domain, asciiDomain, unicodeDomain) {
		return ""
	}

	_, tld, found := strings.CutLast(unicodeDomain, dot)
	if !found || tld == "" {
		return ""
	}

	for _, char := range tld {
		if char == '-' || unicode.IsDigit(char) {
			return ""
		}
	}
	return asciiDomain
}

// isValidDomainMapping разрешает смену регистра и формы Unicode, но не удаление или замену других символов при IDNA-преобразовании.
func isValidDomainMapping(domain, asciiDomain, unicodeDomain string) bool {
	for label := range strings.SplitSeq(domain, dot) {
		var (
			asciiLabel   string
			unicodeLabel string
		)
		asciiLabel, asciiDomain, _ = strings.Cut(asciiDomain, dot)
		unicodeLabel, unicodeDomain, _ = strings.Cut(unicodeDomain, dot)
		if strings.EqualFold(label, asciiLabel) {
			continue
		}

		normalizedLabel := norm.NFD.String(label)
		normalizedUnicodeLabel := norm.NFD.String(unicodeLabel)
		if !strings.EqualFold(normalizedLabel, normalizedUnicodeLabel) {
			return false
		}
	}
	return asciiDomain == ""
}

// ToUnicode принимает канонический адрес и возвращает его с доменом в Unicode.
func ToUnicode(email string) string {
	localPart, domain, found := strings.Cut(email, atSign)
	if !found || !strings.Contains(domain, punycodePrefix) {
		return email
	}

	unicodeDomain, err := domainProfile.ToUnicode(domain)
	if err != nil || domain == unicodeDomain {
		return email
	}
	return localPart + atSign + unicodeDomain
}
