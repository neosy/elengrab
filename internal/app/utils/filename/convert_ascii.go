package filename

import (
	"strings"
	"unicode"

	anyascii "github.com/anyascii/go"
	"golang.org/x/text/unicode/norm"
)

func convertToASCII(name string) string {
	name = norm.NFKD.String(name)

	var result strings.Builder
	result.Grow(len(name))

	for _, r := range name {
		if r > unicode.MaxASCII {
			continue
		}

		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '-' || r == '_' {
			result.WriteRune(r)
			continue
		}

		result.WriteByte('_')
	}

	converted := strings.Trim(result.String(), "_")
	return strings.Join(strings.FieldsFunc(converted, func(r rune) bool {
		return r == '_'
	}), "_")
}

func convertToASCIIByTransliteration(name string) string {
	return convertToASCII(anyascii.Transliterate(name))
}
