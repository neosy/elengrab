package share

import (
	"context"

	"uuid"

	"github.com/neosy/elengrab/internal/app/usecases/consts"
	ddownload "github.com/neosy/elengrab/internal/domain/download"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
	"github.com/neosy/elengrab/internal/pkg/errorx"
	"github.com/neosy/elengrab/internal/pkg/errorx/exceptionx"
)

func (uc *Share) FindByLinkID(
	ctx context.Context,
	linkID uuid.UUID,
) (*ddownload.Share, error) {
	share, err := uc.shareRepo().FindByLinkID(ctx, linkID)
	if err != nil {
		uc.logger.Warn("Failed to find record", "error", err)
		return nil, err
	}

	return share, err
}

func (uc *Share) GetByLinkID(
	ctx context.Context,
	downloadID uuid.UUID,
) (*ddownload.Share, error) {
	share, err := uc.FindByLinkID(ctx, downloadID)
	if err != nil {
		return nil, errorx.NewFromError(err, exceptionx.ERROR)
	}

	if share == nil {
		uc.logger.Warn("Share not found", "linkID", downloadID)
		return nil, errorx.New("share not found", exceptionx.NOT_FOUND)
	}

	return share, nil
}

func (u *Share) IterateAll(ctx context.Context, fn func(*ddownload.Share) error) error {
	err := u.shareRepo().IterateAll(ctx, fn)
	if err != nil {
		u.logger.Warn("Failed to get share", "error", err)
		return err
	}

	return nil
}

func (u *Share) GetByResource(
	ctx context.Context,
	resourceType dtypes.ShareResourceType,
	resourceID uuid.UUID,
) ([]*ddownload.Share, error) {
	shares, err := u.shareRepo().GetByResource(ctx, resourceType, resourceID)
	if err != nil {
		u.logger.Warn("Failed to get shares by resource",
			"resourceType", resourceType,
			"resourceID", resourceID,
			"error", err,
		)
		return nil, err
	}
	return shares, nil
}

func (u *Share) GetByOwnerID(
	ctx context.Context,
	ownerID uuid.UUID,
) ([]*ddownload.Share, error) {
	repo := u.shareRepo().WithOwner(ownerID)

	var shares []*ddownload.Share

	err := repo.IterateAll(ctx,
		func(s *ddownload.Share) error {
			if s == nil {
				return nil
			}

			shares = append(shares, s)

			return nil
		},
	)
	if err != nil {
		u.logger.Warn("Failed to get shares by owner",
			"ownerId", ownerID,
			"error", err,
		)
		return nil, err
	}

	return shares, nil
}

func (u *Share) IterateLinkIDsInBatches(ctx context.Context, fn func([]uuid.UUID) error) error {
	var lastLinkID *uuid.UUID

	shareRepo := u.shareRepo().WithOptions(dtypes.QueryOptions{
		Limit: new(uint64(consts.ShareLinksBatchSize)),
	})

	for {
		batchLinkIDs, err := shareRepo.GetLinkIDsAfter(ctx, lastLinkID)
		if err != nil {
			u.logger.Warn("Failed to get link IDs after linkID",
				"lastLinkID", lastLinkID,
				"error", err,
			)
			return err
		}

		if len(batchLinkIDs) == 0 {
			return nil
		}

		err = fn(batchLinkIDs)
		if err != nil {
			return err
		}

		lastLinkID = new(batchLinkIDs[len(batchLinkIDs)-1])
	}
}
