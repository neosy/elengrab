package link

import "context"

func (u *Link) Tx(ctx context.Context, fn func(ctx context.Context) error) error {
	return u.linkRepo().Tx(ctx, fn)
}
