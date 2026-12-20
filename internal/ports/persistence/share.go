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

	DeleteByShareID(ctx context.Context, shareID uuid.UUID) error
	DeleteByLinkID(ctx context.Context, linkID uuid.UUID) error
	DeleteByResource(ctx context.Context, resourceType dtypes.ShareResourceType, resourceID uuid.UUID) error
	DeleteByLinkIDs(ctx context.Context, linkIDs []uuid.UUID) error

	// FindByLinkID returns a share by its link ID
	FindByLinkID(ctx context.Context, linkID uuid.UUID) (*ddownload.Share, error)
	// IterateAll iterates over all shares
	IterateAll(ctx context.Context, fn func(*ddownload.Share) error) error
	// GetByResource returns all shares for a given resource
	GetByResource(ctx context.Context, resourceType dtypes.ShareResourceType, resourceID uuid.UUID) ([]*ddownload.Share, error)
	// GetLinkIDsAfter returns link IDs from shares with a linkID greater than lastLinkID,
	// ordered by linkID in ascending order. The number of returned records is controlled by query options.
	GetLinkIDsAfter(ctx context.Context, lastLinkID *uuid.UUID) ([]uuid.UUID, error)

	Count(ctx context.Context) (int, error)

	WithOptions(options dtypes.QueryOptions) ShareRepository
	WithFilters(filters ...dtypes.QueryFilter) ShareRepository
	WithOwner(ownerID uuid.UUID) ShareRepository
}
