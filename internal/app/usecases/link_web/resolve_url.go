package linkweb

import (
	"context"

	dlink "github.com/neosy/elengrab/internal/domain/link"
)

func (u *linkWeb) ResolveShortLinkByURL(ctx context.Context, url string) (*dlink.Link, error) {
	shortCode := u.generateShortCode(url)
	return u.link.ResolveLinkCode(ctx, shortCode)
}
