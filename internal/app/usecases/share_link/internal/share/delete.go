package share

import (
	"context"

	"uuid"

	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

func (uc *Share) SoftDelete(ctx context.Context, shareID uuid.UUID) error {
	err := uc.shareRepo().SoftDelete(ctx, shareID)
	if err != nil {
		uc.logger.Warn(
			"Failed soft delete Share",
			"shareID", shareID,
			"error", err,
		)
		return err
	}

	return nil
}

func (uc *Share) HardDelete(ctx context.Context, shareID uuid.UUID) error {
	err := uc.shareRepo().HardDelete(ctx, shareID)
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

func (uc *Share) HardDeleteByLinkID(ctx context.Context, linkID uuid.UUID) error {
	err := uc.shareRepo().HardDeleteByLinkID(ctx, linkID)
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

func (uc *Share) HardDeleteByResource(
	ctx context.Context,
	resourceType dtypes.ShareResourceType,
	resourceID uuid.UUID,
) error {
	err := uc.shareRepo().HardDeleteByResource(ctx, resourceType, resourceID)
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
