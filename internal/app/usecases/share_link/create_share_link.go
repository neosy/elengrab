package sharelink

import (
	"context"
	"time"

	"github.com/neosy/elengrab/internal/app/usecases/dto"
)

type CreateOptions struct {
	BaseShortURL     string
	ShortCodeLength  uint8
	ShortLinkTTL     time.Duration
	RefreshThreshold time.Duration
}

func (u *shareLink) GetOrCreateShareLink(ctx context.Context, req dto.CreateShareLinkRequest) (string, error) {
	linkCode := u.generateShareCode(req.URL, req.Deterministic)

	link, err := u.findValidLastLinkByCode(ctx, linkCode)
	if err != nil {
		return "", err
	}

	if link != nil {
		return u.linkURL(link.ShortCode, false), nil
	}

	link, err = u.createLink(ctx,
		createLinkRequest{
			url:           req.URL,
			linkCode:      linkCode,
			expiresAt:     req.ExpiresAt,
			deterministic: req.Deterministic,
		},
	)
	if err != nil {
		return "", err
	}

	share, err := u.share.FindByLinkID(ctx, link.LinkID)
	if err != nil {
		u.link.HardDelete(ctx, link.LinkID)
		return "", err
	}

	shareURL := u.linkURL(link.ShortCode, false)

	if share != nil {
		return shareURL, nil
	}

	share, err = u.mappers.MapCreateShareLinkRequestToShare(req, link.LinkID)
	if err != nil {
		u.link.HardDelete(ctx, link.LinkID)
		return "", err
	}

	err = u.share.Save(ctx, share)
	if err != nil {
		u.link.HardDelete(ctx, link.LinkID)
		return "", err
	}

	return shareURL, nil
}
