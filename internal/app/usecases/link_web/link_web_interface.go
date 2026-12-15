package linkweb

import (
	"context"

	"github.com/neosy/elengrab/internal/app/usecases/dto"
	dlink "github.com/neosy/elengrab/internal/domain/link"
)

type LinkWeb interface {
	GetOrCreateShareLink(ctx context.Context, req dto.CreateShareLinkRequest) (string, error)

	GetOrCreateShortLink(ctx context.Context, url string) (string, error)
	DeleteShortLinkByURL(ctx context.Context, url string) error
	DeleteByCode(ctx context.Context, code string) error

	FindLastShortURL(ctx context.Context, url string) (string, error)
	GetLastShortURL(ctx context.Context, url string) (string, error)

	GetLastByCode(ctx context.Context, code string) (*dlink.Link, error)
	CountByOriginalURL(ctx context.Context, url string) (int, error)

	ResolveShortLinkByURL(ctx context.Context, url string) (*dlink.Link, error)

	Click(
		ctx context.Context,
		shortURL string,
		ipAddress string,
		userAgent string,
		referrer string,
	) (*dlink.Link, error)
}
