package linkweb

import (
	"context"
)

func (u *linkWeb) DeleteShortLinkByURL(ctx context.Context, url string) error {
	shortCode := u.generateShortCode(url)

	link, err := u.link.GetLastByCode(ctx, shortCode)
	if err != nil {
		return err
	}

	return u.link.SoftDelete(ctx, link.LinkID)
}

func (u *linkWeb) DeleteByCode(ctx context.Context, code string) error {
	return u.link.SoftDeleteByCode(ctx, code)
}
