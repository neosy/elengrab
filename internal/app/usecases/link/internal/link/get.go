package link

import (
	"context"

	"uuid"

	dlink "github.com/neosy/elengrab/internal/domain/link"
	"github.com/neosy/elengrab/internal/pkg/errorx"
	"github.com/neosy/elengrab/internal/pkg/errorx/exceptionx"
)

func (u *Link) FindByLinkID(ctx context.Context, linkID uuid.UUID) (*dlink.Link, error) {
	if linkID == uuid.Nil() {
		return nil, nil
	}

	link, err := u.linkRepo().Find(ctx, linkID)
	if err != nil {
		u.logger.Warn("Failed get link", "error", err)
		return nil, errorx.NewFromError(err, exceptionx.ERROR)
	}

	return link, nil
}

func (u *Link) GetByLinkID(ctx context.Context, linkID uuid.UUID) (*dlink.Link, error) {
	link, err := u.FindByLinkID(ctx, linkID)
	if err != nil {
		return nil, err
	}

	if link == nil {
		u.logger.Debug("Link not found", "linkID", linkID)
		return nil, errorx.New("link not found", exceptionx.NOT_FOUND)
	}

	return link, nil
}

func (u *Link) FindLastByLinkCode(ctx context.Context, linkCode string) (*dlink.Link, error) {
	if linkCode == "" {
		return nil, nil
	}

	link, err := u.linkRepo().FindLastByShortCode(ctx, linkCode)
	if err != nil {
		u.logger.Warn("Failed get link", "linkCode", linkCode, "error", err)
		return nil, errorx.NewFromError(err, exceptionx.ERROR)
	}

	return link, nil
}

func (u *Link) GetLastByLinkCode(ctx context.Context, linkCode string) (*dlink.Link, error) {
	link, err := u.FindLastByLinkCode(ctx, linkCode)
	if err != nil {
		return nil, err
	}

	if link == nil {
		u.logger.Debug("Link not found", "linkCode", linkCode)
		return nil, errorx.New(
			"link not found",
			exceptionx.NOT_FOUND,
			errorx.WithErrorMessage("Link not found"),
		)
	}

	return link, nil
}

func (u *Link) IterateAll(ctx context.Context, fn func(*dlink.Link) error) error {
	return u.linkRepo().IterateAll(ctx, fn)
}

func (u *Link) CountByOriginalURL(ctx context.Context, url string) (int, error) {
	return u.linkRepo().CountByOriginalURL(ctx, url)
}
