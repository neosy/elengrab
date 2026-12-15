package linkweb

import (
	"context"
)

func (u *linkWeb) GetOrCreateShortLink(ctx context.Context, url string) (string, error) {
	link, err := u.findOrCreateLink(ctx, url, u.generateShortCode(url), u.options.ShortLinkTTL, true)
	if err != nil {
		return "", err
	}

	return u.shortURL(link.ShortCode), nil
}
