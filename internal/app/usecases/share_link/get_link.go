package sharelink

import (
	"context"
	"time"
	"uuid"

	dlink "github.com/neosy/elengrab/internal/domain/link"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
	"github.com/neosy/elengrab/internal/pkg/errorx"
)

func (u *shareLink) findValidLastLinkByCode(ctx context.Context, linkCode string) (*dlink.Link, error) {
	link, err := u.link.FindLastByCode(ctx, linkCode)
	if err != nil {
		return nil, errorx.Errorf(
			"failed to get link: %w", err,
			errorx.WithErrorMessage("Failed to find link"),
		)
	}

	now := time.Now().UTC()

	if link == nil {
		return nil, nil
	}

	// if link has more than refreshThreshold remaining, reuse existing link URL
	if link.IsExpired(now.Add(u.options.RefreshThreshold)) {
		return nil, nil
	}

	return link, nil
}

func (u *shareLink) FindLastLinkByCode(ctx context.Context, code string) (*dlink.Link, error) {
	return u.link.FindLastByCode(ctx, code)
}

func (u *shareLink) GetLastLinkByCode(ctx context.Context, code string) (*dlink.Link, error) {
	return u.link.GetLastByCode(ctx, code)
}

func (u *shareLink) FindLastShortURL(ctx context.Context, url string) (string, error) {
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

	return u.linkURL(link.ShortCode, true), nil
}

func (u *shareLink) GetLastShortURL(ctx context.Context, url string) (string, error) {
	shortCode := u.generateShortCode(url)

	link, err := u.link.GetLastByCode(ctx, shortCode)
	if err != nil {
		return "", errorx.Errorf(
			"failed to get short link: %w", err,
			errorx.WithErrorMessage("Failed to get short link"),
		)
	}

	return u.linkURL(link.ShortCode, true), nil
}

func (u *shareLink) CountByResource(ctx context.Context, resourceType dtypes.ShareResourceType, resourceID uuid.UUID) (int, error) {
	return u.share.CountByResource(ctx, resourceType, resourceID)
}

func (u *shareLink) IterateAllLinks(ctx context.Context, fn func(*dlink.Link) error) error {
	return u.link.IterateAll(ctx, fn)
}
