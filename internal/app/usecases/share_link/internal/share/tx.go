package share

import "context"

func (u *Share) Tx(ctx context.Context, fn func(ctx context.Context) error) error {
	return u.shareRepo().Tx(ctx, fn)
}

func (u *Share) TxIndependent(ctx context.Context, fn func(ctx context.Context) error) error {
	return u.shareRepo().TxIndependent(ctx, fn)
}
