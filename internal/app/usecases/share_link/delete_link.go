package sharelink

import (
	"context"
	"uuid"

	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

func (u *shareLink) DeleteShortLinkByURL(ctx context.Context, url string) error {
	shortCode := u.generateShortCode(url)

	link, err := u.link.GetLastByCode(ctx, shortCode)
	if err != nil {
		return err
	}

	err = u.share.HardDeleteByLinkID(ctx, link.LinkID)
	if err != nil {
		return err
	}

	return u.link.SoftDelete(ctx, link.LinkID)
}

func (u *shareLink) DeleteByCode(ctx context.Context, code string) error {
	link, err := u.link.FindLastByCode(ctx, code)
	if err != nil {
		return err
	}

	if link == nil {
		return nil
	}

	err = u.share.HardDeleteByLinkID(ctx, link.LinkID)
	if err != nil {
		return err
	}

	return u.link.SoftDeleteByCode(ctx, code)
}

func (u *shareLink) DeleteByResource(ctx context.Context, resourceType dtypes.ShareResourceType, resourceID uuid.UUID) error {
	shares, err := u.share.GetByResource(ctx, resourceType, resourceID)
	if err != nil {
		return err
	}

	if len(shares) == 0 {
		return nil
	}

	err = u.share.HardDeleteByResource(ctx, resourceType, resourceID)
	if err != nil {
		return err
	}

	for _, share := range shares {
		u.link.SoftDelete(ctx, share.LinkID)
	}

	return nil
}
