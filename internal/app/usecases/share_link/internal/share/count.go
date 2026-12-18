package share

import (
	"context"
	"uuid"

	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

func (u *Share) CountByResource(ctx context.Context, resourceType dtypes.ShareResourceType, resourceID uuid.UUID) (int, error) {
	repo := u.shareRepo()

	filters := dtypes.NewQueryFilters()
	filters.Add(dtypes.QueryFilterNameResourceType, resourceType)
	filters.Add(dtypes.QueryFilterNameResourceID, resourceID)

	repo = repo.WithFilters(filters.List()...)

	return repo.Count(ctx)
}
