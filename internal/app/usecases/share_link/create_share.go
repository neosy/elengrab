package sharelink

import (
	"context"

	"github.com/neosy/elengrab/internal/app/usecases/dto"
)

func (u *shareLink) CreateShare(ctx context.Context, req dto.CreateShareRequest) error {
	share := u.mappers.MapCreateShareRequestToShare(req)

	return u.share.Insert(ctx, share)
}
