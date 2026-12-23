package link

import (
	"context"

	dlink "github.com/neosy/elengrab/internal/domain/link"
)

func (u *Link) Update(ctx context.Context, link *dlink.Link) error {
	if link == nil {
		return nil
	}

	link.Normalize()

	if err := link.Validate(); err != nil {
		return err
	}

	err := u.linkRepo().Update(ctx, link)
	if err != nil {
		u.logger.Warn("Failed to update link",
			"linkID", link.LinkID,
			"error", err,
		)
		return err
	}

	return nil
}
