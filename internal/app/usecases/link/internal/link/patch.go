package link

import (
	"context"
	"uuid"

	dlink "github.com/neosy/elengrab/internal/domain/link"
)

func (u *Link) Patch(
	ctx context.Context,
	linkID uuid.UUID,
	mutate func(*dlink.Link) error,
) error {
	return u.Tx(ctx, func(ctx context.Context) error {
		link, err := u.GetByLinkID(ctx, linkID)
		if err != nil {
			return err
		}

		originalLink := link.Clone()

		if err := mutate(link); err != nil {
			return err
		}

		if !link.IsChanged(originalLink) {
			return nil
		}

		return u.Update(ctx, link)
	})
}
