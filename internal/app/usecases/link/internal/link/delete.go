package link

import (
	"context"

	"uuid"
)

func (u *Link) SoftDelete(ctx context.Context, linkID uuid.UUID) error {
	return u.linkRepo().SoftDelete(ctx, linkID)
}

func (u *Link) SoftDeleteByCode(ctx context.Context, code string) error {
	return u.linkRepo().SoftDeleteByCode(ctx, code)
}

func (u *Link) HardDelete(ctx context.Context, linkID uuid.UUID) error {
	return u.linkRepo().HardDelete(ctx, linkID)
}
