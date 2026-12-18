package persistence

import (
	"context"

	"uuid"

	ddownload "github.com/neosy/elengrab/internal/domain/download"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

type ShareRepositoryFactory func() ShareRepository

type ShareRepository interface {
	Transactional

	Insert(ctx context.Context, share *ddownload.Share) error
	Update(ctx context.Context, share *ddownload.Share) error
	Save(ctx context.Context, share *ddownload.Share) error

	UpdateOwner(ctx context.Context, fromID, toID uuid.UUID) error

	SoftDelete(ctx context.Context, shareID uuid.UUID) error
	SoftDeleteByLinkID(ctx context.Context, linkID uuid.UUID) error
	HardDelete(ctx context.Context, shareID uuid.UUID) error
	HardDeleteByLinkID(ctx context.Context, linkID uuid.UUID) error
	HardDeleteByResource(ctx context.Context, resourceType dtypes.ShareResourceType, resourceID uuid.UUID) error
	Restore(ctx context.Context, shareID uuid.UUID) error
	RestoreByLinkID(ctx context.Context, linkID uuid.UUID) error

	FindByLinkID(ctx context.Context, linkID uuid.UUID) (*ddownload.Share, error)
	IterateAll(ctx context.Context, fn func(*ddownload.Share) error) error
	GetByResource(ctx context.Context, resourceType dtypes.ShareResourceType, resourceID uuid.UUID) ([]*ddownload.Share, error)

	Count(ctx context.Context) (int, error)

	WithOptions(options dtypes.QueryOptions) ShareRepository
	WithFilters(filters ...dtypes.QueryFilter) ShareRepository
	WithDeleted() ShareRepository
	WithOwner(ownerID uuid.UUID) ShareRepository
}
