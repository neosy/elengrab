package icons

import (
	"regexp"
	"strings"

	"github.com/neosy/elengrab/internal/pkg/cryptox"
)

const iconIDRandomLength = 6

var (
	camelCasePattern = regexp.MustCompile(`([a-z0-9])([A-Z])`)
	acronymPattern   = regexp.MustCompile(`([A-Z])([A-Z][a-z])`)
)

func splitCamelCase(value string) []string {
	value = acronymPattern.ReplaceAllString(value, `${1} ${2}`)
	value = camelCasePattern.ReplaceAllString(value, `${1} ${2}`)

	if value == "" {
		return nil
	}

	return strings.Split(value, " ")
}

func keyToId(key string) string {
	key = strings.TrimSuffix(key, "Icon")
	key = strings.TrimSuffix(key, "icon")
	words := splitCamelCase(key)

	id := make([]byte, 0, len(key))
	id = append(id, "icon"...)

	for _, word := range words {
		id = append(id, '-')
		id = append(id, strings.ToLower(word)...)
	}

	if len(words) == 0 {
		id = append(id, '-')
		id = append(id, strings.ToLower(cryptox.GenerateRandomBase62(iconIDRandomLength))...)
	}

	return string(id)
}
