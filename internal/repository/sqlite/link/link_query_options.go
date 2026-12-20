package link

import (
	"fmt"
	"time"
	"uuid"

	"github.com/Masterminds/squirrel"
	"github.com/neosy/elengrab/internal/ports/persistence"
	elink "github.com/neosy/elengrab/internal/repository/sqlite/link/entity"
	"github.com/neosy/elengrab/internal/repository/sqlite/types"
)

type linkQueryOptions struct {
	types.QueryOptions

	includeDeleted bool
	excludeExpired bool
	linkIDs        []uuid.UUID
}

func (r *LinkRepository) applyFilters(conditions []squirrel.Sqlizer) ([]squirrel.Sqlizer, error) {
	var eLink elink.Link

	for name, filter := range r.queryOptions.Filters {
		switch name {
		case "":
			continue
		case eLink.FieldName(&eLink.LinkID):
			linkID, ok := filter.Condition().Value().(uuid.UUID)
			if !ok {
				return nil, fmt.Errorf("expected uuid.UUID, got %T", filter.Condition().Value())
			}
			conditions = append(conditions, squirrel.Eq{eLink.FieldName(&eLink.LinkID): linkID.String()})
		default:
			conditions = append(conditions, filter.PrepareForSql().SqlCondition())
		}
	}

	return conditions, nil
}

func (r *LinkRepository) applyDeletedFilter(conditions []squirrel.Sqlizer) []squirrel.Sqlizer {
	if !r.queryOptions.includeDeleted {
		var eLink elink.Link
		conditions = append(conditions, squirrel.Eq{eLink.FieldName(&eLink.DeletedAt): nil})
	}

	return conditions
}

func (r *LinkRepository) applyExpiredFilter(conditions []squirrel.Sqlizer) []squirrel.Sqlizer {
	if r.queryOptions.excludeExpired {
		var eLink elink.Link
		conditions = append(conditions, squirrel.Or{
			squirrel.Gt{eLink.FieldName(&eLink.ExpiresAt): time.Now().UTC()},
			squirrel.Eq{eLink.FieldName(&eLink.ExpiresAt): nil},
		})

	}

	return conditions
}

func (r *LinkRepository) applyLinkIDsFilter(conditions []squirrel.Sqlizer) []squirrel.Sqlizer {
	if len(r.queryOptions.linkIDs) == 0 {
		return conditions
	}

	linkIDs := make([]string, 0, len(r.queryOptions.linkIDs))
	for _, id := range r.queryOptions.linkIDs {
		linkIDs = append(linkIDs, id.String())
	}

	var eLink elink.Link

	return append(conditions, squirrel.Eq{eLink.FieldName(&eLink.LinkID): linkIDs})
}

func (r *LinkRepository) WithDeleted() persistence.LinkRepository {
	r.queryOptions.includeDeleted = true
	return r
}

func (r *LinkRepository) WithoutExpired() persistence.LinkRepository {
	r.queryOptions.excludeExpired = true
	return r
}
