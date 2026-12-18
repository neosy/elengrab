package sharelink

import (
	"context"
	"time"

	"github.com/neosy/elengrab/internal/app/usecases/dto"
	dlink "github.com/neosy/elengrab/internal/domain/link"
	"github.com/neosy/elengrab/internal/pkg/errorx"
)

type createLinkRequest struct {
	url           string
	linkCode      string
	ttl           time.Duration
	deterministic bool
}

func (u *shareLink) createLink(ctx context.Context, req createLinkRequest) (*dlink.Link, error) {
	var expiresAt *time.Time
	if req.ttl > 0 {
		expiresAt = new(time.Now().Add(req.ttl))
	}

	link, err := u.link.Create(
		ctx,
		&dto.CreateLinkRequest{
			OriginalURL:    req.url,
			ExpiresAt:      expiresAt,
			LinkCodeLength: new(uint8(len(req.linkCode))),
			Deterministic:  &req.deterministic,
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
