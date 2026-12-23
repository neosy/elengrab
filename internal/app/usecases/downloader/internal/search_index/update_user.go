package searchindex

import (
	"context"

	"uuid"
)

func (uc *SearchIndex) UpdateOwner(ctx context.Context, fromID, toID uuid.UUID) error {
	err := uc.sourceIndex.UpdateOwner(ctx, fromID, toID)
	if err != nil {
		return err
	}
	return nil
}
