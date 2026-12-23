package sharelink

import (
	"context"
	"time"
	"uuid"

	"github.com/neosy/elengrab/internal/app/usecases/dto"
	ddownload "github.com/neosy/elengrab/internal/domain/download"
	dlink "github.com/neosy/elengrab/internal/domain/link"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

type ShareLink interface {
	GetOrCreateShareLink(ctx context.Context, req dto.CreateShareLinkRequest) (string, error)
	GetOrCreateShortLink(ctx context.Context, req dto.CreateShortLinkRequest) (string, error)

	UpdateOwner(ctx context.Context, fromID, toID uuid.UUID) error
	UpdateExpiresAt(ctx context.Context, linkID uuid.UUID, expiresAt *time.Time) error

	DeleteShortLinkByURL(ctx context.Context, url string) error
	DeleteByCode(ctx context.Context, code string) error
	DeleteByResource(ctx context.Context, resourceType dtypes.ShareResourceType, resourceID uuid.UUID) error

	FindLastShortURL(ctx context.Context, url string) (string, error)
	GetLastShortURL(ctx context.Context, url string) (string, error)

	GetLastLinkByCode(ctx context.Context, code string) (*dlink.Link, error)

	FindShareLinkByLinkID(ctx context.Context, linkID uuid.UUID) (*dto.ShareLink, error)
	CountByResource(ctx context.Context, resourceType dtypes.ShareResourceType, resourceID uuid.UUID) (int, error)
	GetShareLinkByOwnerID(ctx context.Context, ownerID uuid.UUID) ([]*dto.ShareLink, error)
	GetShareLinkByCode(ctx context.Context, code string) (*dto.ShareLink, error)

	ResolveShortLinkByURL(ctx context.Context, url string) (*dto.ShareLink, error)

	Click(
		ctx context.Context,
		shortURL string,
		ipAddress string,
		userAgent string,
		referrer string,
	) (*dto.ShareLink, error)

	SyncWithLinks(ctx context.Context) error
}

type ShareLinkMigrator interface {
	CreateShare(ctx context.Context, req dto.CreateShareRequest) error
	FindShareByLinkID(ctx context.Context, linkID uuid.UUID) (*ddownload.Share, error)
	IterateAllLinks(ctx context.Context, fn func(*dlink.Link) error) error
	ShortCodeLength() uint8
}
