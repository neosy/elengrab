package sharelink

import (
	"context"
	"uuid"

	"github.com/neosy/elengrab/internal/app/usecases/consts"
)

func (u *shareLink) cleanupUnavailableShares(ctx context.Context) error {
	var needDeleteLinkIDs []uuid.UUID

	err := u.share.IterateLinkIDsInBatches(ctx,
		func(linkIDs []uuid.UUID) error {
			unavailableIDs, err := u.link.GetUnavailableIDs(ctx, linkIDs)
			if err != nil {
				return err
			}

			needDeleteLinkIDs = append(needDeleteLinkIDs, unavailableIDs...)

			return nil
		},
	)
	if err != nil {
		return err
	}

	for i := range divCeil(len(needDeleteLinkIDs), consts.ShareLinksBatchSize) {
		from := i * consts.ShareLinksBatchSize
		to := min((i+1)*consts.ShareLinksBatchSize, len(needDeleteLinkIDs))

		if to-from == 0 {
			break
		}

		err := u.share.DeleteByLinkIDs(ctx, needDeleteLinkIDs[from:to])
		if err != nil {
			return err
		}
	}

	return nil
}

func divCeil(a, b int) int {
	return (a + b - 1) / b
}
