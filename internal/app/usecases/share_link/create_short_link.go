package sharelink

import (
	"context"
	"time"

	"github.com/neosy/elengrab/internal/app/usecases/dto"
)

func (u *shareLink) GetOrCreateShortLink(ctx context.Context, req dto.CreateShortLinkRequest) (string, error) {
	linkCode := u.generateShortCode(req.URL)

	link, err := u.findValidLastLinkByCode(ctx, linkCode)
	if err != nil {
		return "", err
	}

	if link != nil {
		return u.linkURL(link.ShortCode, true), nil
	}

	var expiresAt *time.Time
	if u.options.ShortLinkTTL > 0 {
		expiresAt = new(time.Now().Add(u.options.ShortLinkTTL))
	}

	link, err = u.createLink(ctx,
		createLinkRequest{
			url:           req.URL,
			linkCode:      linkCode,
			expiresAt:     expiresAt,
			deterministic: true,
		},
	)
	if err != nil {
		return "", err
	}

	share, err := u.share.FindByLinkID(ctx, link.LinkID)
	if err != nil {
		u.link.SoftDelete(ctx, link.LinkID)
		return "", err
	}

	shareURL := u.linkURL(link.ShortCode, true)

	if share != nil {
		return shareURL, nil
	}

	share, err = u.mappers.MapCreateShortLinkRequestToShare(req, link.LinkID)
	if err != nil {
		u.link.SoftDelete(ctx, link.LinkID)
		return "", err
	}

	err = u.share.Save(ctx, share)
	if err != nil {
		u.link.SoftDelete(ctx, link.LinkID)
		return "", err
	}

	return shareURL, nil
}
