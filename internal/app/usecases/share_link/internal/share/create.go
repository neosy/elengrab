package share

import (
	"context"
	"uuid"

	apperrors "github.com/neosy/elengrab/internal/app/errors"
	ddownload "github.com/neosy/elengrab/internal/domain/download"
	"github.com/neosy/elengrab/internal/pkg/errorx"
	"github.com/neosy/elengrab/internal/pkg/errorx/exceptionx"
)

func (u *Share) Save(ctx context.Context, share *ddownload.Share) error {
	if share == nil {
		u.logger.Warn("Nil pointer in function")
		return apperrors.ErrFuncParamNullPointer
	}

	if share.ShareID == uuid.Nil() {
		share.ShareID = uuid.New()
	}

	if err := share.Validate(); err != nil {
		return err
	}

	err := u.shareRepo().Save(ctx, share)
	if err != nil {
		u.logger.Warn(
			"Failed to insert record into repository",
			"error", err,
		)
		return errorx.Errorf("failed to insert record: %w", err, exceptionx.ERROR)
	}

	return nil

}

func (u *Share) Insert(ctx context.Context, share *ddownload.Share) error {
	return u.Save(ctx, share)
}

func (u *Share) Update(ctx context.Context, share *ddownload.Share) error {
	return u.Save(ctx, share)
}
