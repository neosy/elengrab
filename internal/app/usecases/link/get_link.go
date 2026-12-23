package link

import (
	"context"
	"uuid"

	dlink "github.com/neosy/elengrab/internal/domain/link"
)

func (u *link) FindByLinkID(ctx context.Context, linkID uuid.UUID) (*dlink.Link, error) {
	return u.link.FindByLinkID(ctx, linkID)
}

func (u *link) GetByLinkID(ctx context.Context, linkID uuid.UUID) (*dlink.Link, error) {
	return u.link.GetByLinkID(ctx, linkID)
}

func (u *link) FindLastByCode(ctx context.Context, code string) (*dlink.Link, error) {
	return u.link.FindLastByLinkCode(ctx, code)
}

func (u *link) GetLastByCode(ctx context.Context, code string) (*dlink.Link, error) {
	return u.link.GetLastByLinkCode(ctx, code)
}

func (u *link) IterateAll(ctx context.Context, fn func(*dlink.Link) error) error {
	return u.link.IterateAll(ctx, fn)
}

func (u *link) GetByIDs(ctx context.Context, linkIDs []uuid.UUID) ([]*dlink.Link, error) {
	return u.link.GetByIDs(ctx, linkIDs)
}

func (u *link) GetUnavailableIDs(ctx context.Context, linkIDs []uuid.UUID) ([]uuid.UUID, error) {
	return u.link.GetUnavailableIDs(ctx, linkIDs)
}

func (u *link) CountByOriginalURL(ctx context.Context, url string) (int, error) {
	return u.link.CountByOriginalURL(ctx, url)
}
