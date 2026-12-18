package sharelink

import (
	"context"
	"uuid"

	ddownload "github.com/neosy/elengrab/internal/domain/download"
)

func (u *shareLink) FindShareByLinkID(ctx context.Context, linkID uuid.UUID) (*ddownload.Share, error) {
	return u.share.FindByLinkID(ctx, linkID)
}
