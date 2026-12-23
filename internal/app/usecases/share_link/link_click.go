package sharelink

import (
	"context"
	"time"

	"github.com/neosy/elengrab/internal/app/usecases/dto"
	"github.com/neosy/elengrab/internal/pkg/errorx"
)

func (u *shareLink) Click(
	ctx context.Context,
	linkURL string,
	ipAddress string,
	userAgent string,
	referrer string,
) (*dto.ShareLink, error) {
	var userAgentPtr, referrerPtr *string

	if userAgent != "" {
		userAgentPtr = &userAgent
	}

	if referrer != "" {
		referrerPtr = &referrer
	}

	link, err := u.link.Click(
		ctx,
		&dto.LinkClickRequest{
			LinkURL:   linkURL,
			IPAddress: ipAddress,
			UserAgent: userAgentPtr,
			Referrer:  referrerPtr,
		},
	)
	if err != nil {
		return nil, errorx.Errorf("failed to process click on link: %w", err)
	}

	share, err := u.share.GetByLinkID(ctx, link.LinkID)
	if err != nil {
		return nil, err
	}

	shareLink := dto.NewShareLink(share, link, time.Now(), u.linkURL)

	return shareLink, nil
}
