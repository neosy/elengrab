package mediadownload

import (
	"context"

	"uuid"
)

func (uc *MediaDownload) UpdateOwner(ctx context.Context, fromID, toID uuid.UUID) error {
	err := uc.downloadRepo().Tx(ctx, func(ctx context.Context) error {
		err := uc.downloadRepo().UpdateOwner(ctx, fromID, toID)
		if err != nil {
			uc.logger.Warn("Update owner error", "fromID", fromID, "toID", toID, "error", err)
			return err
		}

		err = uc.searchIndex.UpdateOwner(ctx, fromID, toID)
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return err
	}

	// Update share link owners separately because the sharing database uses a separate transaction.
	// If this update fails, share links will remain assigned to the previous owner.
	// Errors are logged inside UpdateOwner.
	_ = uc.shareLink.UpdateOwner(ctx, fromID, toID)

	return nil
}

func (uc *MediaDownload) UpdateChannelID(ctx context.Context, oldChannelID string, newChannelID uuid.UUID) error {
	return uc.downloadRepo().UpdateChannelID(ctx, oldChannelID, newChannelID)
}
