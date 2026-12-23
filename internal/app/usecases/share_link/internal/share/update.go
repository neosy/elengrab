package share

import (
	"context"
	"uuid"
)

func (u *Share) UpdateOwner(ctx context.Context, fromID, toID uuid.UUID) error {
	err := u.shareRepo().UpdateOwner(ctx, fromID, toID)
	if err != nil {
		u.logger.Warn("Failed to update share owner",
			"fromID", fromID,
			"toID", toID,
			"error", err,
		)
		return err
	}

	return nil
}
