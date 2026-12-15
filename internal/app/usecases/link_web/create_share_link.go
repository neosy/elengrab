package linkweb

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

func (u *linkWeb) GetOrCreateShareLink(ctx context.Context, req dto.CreateShareLinkRequest) (string, error) {
	link, err := u.findOrCreateLink(ctx, req.URL, u.generateShareCode(req.URL, req.Deterministic), req.TTL, req.Deterministic)
	if err != nil {
		return "", err
	}

	return u.shareURL(link.ShortCode), nil
}
