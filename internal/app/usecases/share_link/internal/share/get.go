package share

import (
	"context"

	"uuid"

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

func (uc *Share) GetByResource(
	ctx context.Context,
	resourceType dtypes.ShareResourceType,
	resourceID uuid.UUID,
) ([]*ddownload.Share, error) {
	return uc.shareRepo().GetByResource(ctx, resourceType, resourceID)
}
