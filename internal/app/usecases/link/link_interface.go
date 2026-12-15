package link

import (
	"context"

	"uuid"

	"github.com/neosy/elengrab/internal/app/usecases/dto"
	dlink "github.com/neosy/elengrab/internal/domain/link"
)

type Link interface {
	Create(ctx context.Context, req *dto.LinkCreateRequest) (*dlink.Link, error)
	SoftDelete(ctx context.Context, linkID uuid.UUID) error
	SoftDeleteByCode(ctx context.Context, code string) error

	FindLastByCode(ctx context.Context, code string) (*dlink.Link, error)
	GetLastByCode(ctx context.Context, code string) (*dlink.Link, error)
	CountByOriginalURL(ctx context.Context, url string) (int, error)

	Click(ctx context.Context, req *dto.LinkClickRequest, opts ...LinkOption) (*dlink.Link, error)

	GenerateLinkCode(url string, uniquePrefix string, length uint8, deterministic bool) string
	ResolveLinkCode(ctx context.Context, code string) (*dlink.Link, error)
}
