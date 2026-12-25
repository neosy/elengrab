package sharelink

import (
	"context"
	"uuid"

	"github.com/neosy/elengrab/internal/app/usecases/dto"
	ddownload "github.com/neosy/elengrab/internal/domain/download"
	dlink "github.com/neosy/elengrab/internal/domain/link"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

type ShareLink interface {
	GetOrCreateShareLink(ctx context.Context, req dto.CreateShareLinkRequest) (string, error)
	GetOrCreateShortLink(ctx context.Context, req dto.CreateShortLinkRequest) (string, error)

	DeleteShortLinkByURL(ctx context.Context, url string) error
	DeleteByCode(ctx context.Context, code string) error
	DeleteByResource(ctx context.Context, resourceType dtypes.ShareResourceType, resourceID uuid.UUID) error

	FindLastShortURL(ctx context.Context, url string) (string, error)
	GetLastShortURL(ctx context.Context, url string) (string, error)

	GetLastLinkByCode(ctx context.Context, code string) (*dlink.Link, error)

	FindShareByLinkID(ctx context.Context, linkID uuid.UUID) (*ddownload.Share, error)
	CountByResource(ctx context.Context, resourceType dtypes.ShareResourceType, resourceID uuid.UUID) (int, error)
	GetByOwnerID(ctx context.Context, ownerID uuid.UUID) ([]*dto.ShareLinkInfo, error)

	ResolveShortLinkByURL(ctx context.Context, url string) (*dlink.Link, error)

	Click(
		ctx context.Context,
		shortURL string,
		ipAddress string,
		userAgent string,
		referrer string,
	) (*dlink.Link, error)

	SyncWithLinks(ctx context.Context) error
}

type ShareLinkMigrator interface {
	CreateShare(ctx context.Context, req dto.CreateShareRequest) error
	FindShareByLinkID(ctx context.Context, linkID uuid.UUID) (*ddownload.Share, error)
	IterateAllLinks(ctx context.Context, fn func(*dlink.Link) error) error
	ShortCodeLength() uint8
}
