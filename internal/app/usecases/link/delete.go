package link

import (
	"context"

	"uuid"
)

func (u *link) SoftDelete(ctx context.Context, linkID uuid.UUID) error {
	return u.link.SoftDelete(ctx, linkID)
}

func (u *link) SoftDeleteByCode(ctx context.Context, code string) error {
	return u.link.SoftDeleteByCode(ctx, code)
}

func (u *link) HardDelete(ctx context.Context, linkID uuid.UUID) error {
	return u.link.HardDelete(ctx, linkID)
}
