package sharelink

import (
	"context"

	dlink "github.com/neosy/elengrab/internal/domain/link"
)

func (u *shareLink) ResolveShortLinkByURL(ctx context.Context, url string) (*dlink.Link, error) {
	shortCode := u.generateShortCode(url)
	return u.link.ResolveLinkCode(ctx, shortCode)
}
