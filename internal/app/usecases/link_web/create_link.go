package linkweb

import (
	"context"
	"time"

	"github.com/neosy/elengrab/internal/app/usecases/dto"
	dlink "github.com/neosy/elengrab/internal/domain/link"
	"github.com/neosy/elengrab/internal/pkg/errorx"
)

func (u *linkWeb) findOrCreateLink(
	ctx context.Context,
	url string,
	linkCode string,
	ttl time.Duration,
	deterministic bool,
) (*dlink.Link, error) {
	link, err := u.link.FindLastByCode(ctx, linkCode)
	if err != nil {
		return nil, errorx.Errorf(
			"failed to get link: %w", err,
			errorx.WithErrorMessage("Failed to find link"),
		)
	}

	now := time.Now().UTC()

	if link != nil {
		if link.ExpiresAt == nil {
			return link, nil
		}

		// if link has more than refreshThreshold remaining, reuse existing link URL
		if !link.IsExpired(now.Add(u.options.RefreshThreshold)) {
			return link, nil
		}
	}

	var expiresAt *time.Time
	if ttl > 0 {
		expiresAt = new(now.Add(ttl))
	}

	link, err = u.link.Create(
		ctx,
		&dto.LinkCreateRequest{
			OriginalURL:    url,
			ExpiresAt:      expiresAt,
			LinkCodeLength: new(uint8(len(linkCode))),
			Deterministic:  &deterministic,
		},
	)
	if err != nil {
		return nil, errorx.Errorf(
			"failed to create link: %w", err,
			errorx.WithErrorMessage("Failed to create link"),
		)
	}

	return link, nil
}
