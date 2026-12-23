package link

import (
	"context"
	"time"
	"uuid"

	dlink "github.com/neosy/elengrab/internal/domain/link"
)

// UpdateExpiresAt updates the link's expiration date.
func (u *link) UpdateExpiresAt(ctx context.Context, linkID uuid.UUID, expiresAt *time.Time) error {
	err := u.link.Patch(ctx, linkID,
		func(link *dlink.Link) error {
			link.ExpiresAt = expiresAt
			return nil
		},
	)

	if err != nil {
		u.logger.Warn("Failed to update link expiration date",
			"linkID", linkID,
			"error", err,
		)
		return err
	}

	return nil
}
