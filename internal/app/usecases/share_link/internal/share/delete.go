package share

import (
	"context"

	"uuid"

	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

func (uc *Share) Delete(ctx context.Context, shareID uuid.UUID) error {
	err := uc.shareRepo().DeleteByShareID(ctx, shareID)
	if err != nil {
		uc.logger.Warn(
			"Failed hard delete Share",
			"shareID", shareID,
			"error", err,
		)
		return err
	}

	return nil
}

func (uc *Share) DeleteByLinkID(ctx context.Context, linkID uuid.UUID) error {
	err := uc.shareRepo().DeleteByLinkID(ctx, linkID)
	if err != nil {
		uc.logger.Warn(
			"Failed hard delete Share",
			"linkID", linkID,
			"error", err,
		)
		return err
	}

	return nil
}

func (uc *Share) DeleteByResource(
	ctx context.Context,
	resourceType dtypes.ShareResourceType,
	resourceID uuid.UUID,
) error {
	err := uc.shareRepo().DeleteByResource(ctx, resourceType, resourceID)
	if err != nil {
		uc.logger.Warn(
			"Failed hard delete Share",
			"resourceType", resourceType,
			"resourceID", resourceID,
			"error", err,
		)
		return err
	}

	return nil
}

func (u *Share) DeleteByLinkIDs(ctx context.Context, linkIDs []uuid.UUID) error {
	err := u.shareRepo().DeleteByLinkIDs(ctx, linkIDs)
	if err != nil {
		u.logger.Warn("Failed to delete shares by link IDs",
			"count", len(linkIDs),
			"error", err,
		)
		return err
	}
	return nil
}
