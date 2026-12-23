package link

import (
	"context"
	"time"

	"uuid"

	"github.com/neosy/elengrab/internal/app/usecases/dto"
	dlink "github.com/neosy/elengrab/internal/domain/link"
)

type Link interface {
	Create(ctx context.Context, req *dto.CreateLinkRequest) (*dlink.Link, error)
	SoftDelete(ctx context.Context, linkID uuid.UUID) error
	SoftDeleteByCode(ctx context.Context, code string) error
	HardDelete(ctx context.Context, linkID uuid.UUID) error

	// UpdateExpiresAt updates the link's expiration date.
	UpdateExpiresAt(ctx context.Context, linkID uuid.UUID, expiresAt *time.Time) error

	FindByLinkID(ctx context.Context, linkID uuid.UUID) (*dlink.Link, error)
	GetByLinkID(ctx context.Context, linkID uuid.UUID) (*dlink.Link, error)
	FindLastByCode(ctx context.Context, code string) (*dlink.Link, error)
	GetLastByCode(ctx context.Context, code string) (*dlink.Link, error)
	IterateAll(ctx context.Context, fn func(*dlink.Link) error) error
	GetByIDs(ctx context.Context, linkIDs []uuid.UUID) ([]*dlink.Link, error)
	GetUnavailableIDs(ctx context.Context, linkIDs []uuid.UUID) ([]uuid.UUID, error)
	CountByOriginalURL(ctx context.Context, url string) (int, error)

	Click(ctx context.Context, req *dto.LinkClickRequest, opts ...LinkOption) (*dlink.Link, error)

	GenerateLinkCode(url string, uniquePrefix string, length uint8, deterministic bool) string
	ResolveLinkCode(ctx context.Context, code string) (*dlink.Link, error)
}
