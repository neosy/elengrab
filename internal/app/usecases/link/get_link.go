package link

import (
	"context"

	dlink "github.com/neosy/elengrab/internal/domain/link"
)

func (u *link) FindLastByCode(ctx context.Context, code string) (*dlink.Link, error) {
	return u.link.FindLastByLinkCode(ctx, code)
}

func (u *link) GetLastByCode(ctx context.Context, code string) (*dlink.Link, error) {
	return u.link.GetLastByLinkCode(ctx, code)
}

func (u *link) CountByOriginalURL(ctx context.Context, url string) (int, error) {
	return u.link.CountByOriginalURL(ctx, url)
}
