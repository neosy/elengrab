package sharelink

import (
	"net/url"
	"strings"
)

func (u *shareLink) isAbsURL(baseURL string) bool {
	if baseURL == "" {
		return false
	}

	parsedURL, err := url.Parse(baseURL)
	if err != nil {
		return false
	}

	return parsedURL.IsAbs()
}

func (u *shareLink) linkURL(code string, isShort bool) string {
	if isShort {
		return strings.TrimSuffix(u.options.BaseShortURL, "/") + "/" + code
	} else {
		return strings.TrimSuffix(u.options.BaseShareURL, "/") + "/" + code
	}
}
