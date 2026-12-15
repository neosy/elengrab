package linkweb

import (
	"context"

	dlink "github.com/neosy/elengrab/internal/domain/link"
	"github.com/neosy/elengrab/internal/pkg/errorx"
)

func (u *linkWeb) FindLastByCode(ctx context.Context, code string) (*dlink.Link, error) {
	return u.link.FindLastByCode(ctx, code)
}

func (u *linkWeb) GetLastByCode(ctx context.Context, code string) (*dlink.Link, error) {
	return u.link.GetLastByCode(ctx, code)
}

func (u *linkWeb) FindLastShortURL(ctx context.Context, url string) (string, error) {
	shortCode := u.generateShortCode(url)

	link, err := u.link.FindLastByCode(ctx, shortCode)
	if err != nil {
		return "", errorx.Errorf(
			"failed to get short link: %w", err,
			errorx.WithErrorMessage("Failed to get short link"),
		)
	}

	if link == nil {
		return "", nil
	}

	return u.shortURL(link.ShortCode), nil
}

func (u *linkWeb) GetLastShortURL(ctx context.Context, url string) (string, error) {
	shortCode := u.generateShortCode(url)

	link, err := u.link.GetLastByCode(ctx, shortCode)
	if err != nil {
		return "", errorx.Errorf(
			"failed to get short link: %w", err,
			errorx.WithErrorMessage("Failed to get short link"),
		)
	}

	return u.shortURL(link.ShortCode), nil
}

func (u *linkWeb) CountByOriginalURL(ctx context.Context, url string) (int, error) {
	return u.link.CountByOriginalURL(ctx, url)
}
