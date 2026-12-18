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

	Insert(ctx context.Context, index *ddownload.Share) error
	Update(ctx context.Context, index *ddownload.Share) error
	Save(ctx context.Context, index *ddownload.Share) error

	UpdateOwner(ctx context.Context, fromID, toID uuid.UUID) error

	SoftDelete(ctx context.Context, downloadID uuid.UUID) error
	HardDelete(ctx context.Context, downloadID uuid.UUID) error
	Restore(ctx context.Context, downloadID uuid.UUID) error

	FindByLinkID(ctx context.Context, linkID uuid.UUID) (*ddownload.Share, error)
	IterateAll(ctx context.Context, fn func(*ddownload.Share) error) error
	GetByResource(ctx context.Context, resourceType dtypes.ShareResourceType, resourceID uuid.UUID) ([]*ddownload.Share, error)

	Count(ctx context.Context) (int, error)

	WithDeleted() ShareRepository
	WithOwner(ownerID uuid.UUID) ShareRepository
}
