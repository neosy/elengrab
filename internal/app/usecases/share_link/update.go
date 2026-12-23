package sharelink

import (
	"context"
	"time"
	"uuid"
)

func (u *shareLink) UpdateOwner(ctx context.Context, fromID, toID uuid.UUID) error {
	return u.share.UpdateOwner(ctx, fromID, toID)
}

func (u *shareLink) UpdateExpiresAt(ctx context.Context, linkID uuid.UUID, expiresAt *time.Time) error {
	return u.link.UpdateExpiresAt(ctx, linkID, expiresAt)
}
