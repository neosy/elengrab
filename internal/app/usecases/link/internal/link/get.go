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

	link, err := u.linkRepo().FindByLinkID(ctx, linkID)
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
	err := u.linkRepo().IterateAll(ctx, fn)
	if err != nil {
		u.logger.Warn("Failed to iterate all links", "error", err)
		return err
	}
	return nil
}

func (u *Link) GetByIDs(ctx context.Context, linkIDs []uuid.UUID) ([]*dlink.Link, error) {
	var links []*dlink.Link

	err := u.linkRepo().IterateByLinkIDs(
		ctx, linkIDs,
		func(l *dlink.Link) error {
			links = append(links, l)
			return nil
		},
	)
	if err != nil {
		u.logger.Warn("Failed to get links",
			"count", len(linkIDs),
			"error", err,
		)
		return nil, err
	}

	return links, nil
}

func (u *Link) GetUnavailableIDs(ctx context.Context, linkIDs []uuid.UUID) ([]uuid.UUID, error) {
	unavailableIDs, err := u.linkRepo().GetUnavailableIDsByIDs(ctx, linkIDs)
	if err != nil {
		u.logger.Warn("Failed to get unavailable link IDs",
			"count", len(linkIDs),
			"error", err,
		)
		return nil, err
	}
	return unavailableIDs, nil
}

func (u *Link) CountByOriginalURL(ctx context.Context, url string) (int, error) {
	count, err := u.linkRepo().CountByOriginalURL(ctx, url)
	if err != nil {
		u.logger.Warn("Failed to count links by original URL",
			"url", url,
			"error", err,
		)
		return 0, err
	}
	return count, nil
}
