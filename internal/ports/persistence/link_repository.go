package persistence

import (
	"context"

	"uuid"

	dlink "github.com/neosy/elengrab/internal/domain/link"
)

type LinkRepositoryFactory func() LinkRepository

type LinkRepository interface {
	Transactional

	// Insert inserting a record
	Insert(ctx context.Context, link *dlink.Link) error
	// Update updating a record
	Update(ctx context.Context, link *dlink.Link) error
	// Delete soft deleting a record
	SoftDelete(ctx context.Context, linkId uuid.UUID) error
	// Delete soft deleting a records
	SoftDeleteByCode(ctx context.Context, code string) error
	// Delete hard deleting a record
	HardDelete(ctx context.Context, linkId uuid.UUID) error

	// FindByLinkID link by linkId
	FindByLinkID(ctx context.Context, linkId uuid.UUID) (*dlink.Link, error)
	// ExistsByLinkID link by linkId
	ExistsByLinkID(ctx context.Context, linkId uuid.UUID) (bool, error)
	// FindLastByShortCode link by shortCode
	FindLastByShortCode(ctx context.Context, shortCode string) (*dlink.Link, error)
	// ExistsActiveShortCode exists link by active shortCode
	ExistsActiveShortCode(ctx context.Context, shortCode string) (bool, error)
	// IterateAll
	IterateAll(ctx context.Context, fn func(*dlink.Link) error) error
	// IterateByLinkIDs iterates over links by link IDs
	IterateByLinkIDs(ctx context.Context, linkIDs []uuid.UUID, fn func(*dlink.Link) error) error
	// GetDeletedIDsByIDs returns the IDs of soft-deleted or non-existent links.
	GetDeletedIDsByIDs(ctx context.Context, linkIDs []uuid.UUID) ([]uuid.UUID, error)
	// GetUnavailableIDsByIDs returns the IDs of expired, soft-deleted, or non-existent links.
	GetUnavailableIDsByIDs(ctx context.Context, linkIDs []uuid.UUID) ([]uuid.UUID, error)
	// CountByOriginalURL
	CountByOriginalURL(ctx context.Context, url string) (int, error)

	WithDeleted() LinkRepository
}
