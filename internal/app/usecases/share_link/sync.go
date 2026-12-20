package sharelink

import "context"

func (u *shareLink) SyncWithLinks(ctx context.Context) error {
	err := u.cleanupUnavailableShares(ctx)
	if err != nil {
		return err
	}

	return nil
}
