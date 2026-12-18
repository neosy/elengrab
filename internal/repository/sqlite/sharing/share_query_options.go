package sharing

import (
	"fmt"
	"uuid"

	"github.com/Masterminds/squirrel"
	dauth "github.com/neosy/elengrab/internal/domain/auth"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
	"github.com/neosy/elengrab/internal/pkg/dbutils"
	"github.com/neosy/elengrab/internal/ports/persistence"
	esharing "github.com/neosy/elengrab/internal/repository/sqlite/sharing/entity"
	"github.com/neosy/elengrab/internal/repository/sqlite/types"
)

type shareQueryOptions struct {
	types.QueryOptions

	includeDeleted bool
}

func newShareQueryOptions() shareQueryOptions {
	return shareQueryOptions{
		QueryOptions: types.NewQueryOptions(),
	}
}

func (r *ShareRepository) WithOptions(options dtypes.QueryMediaOptions) persistence.ShareRepository {
	r.queryOptions.Offset = options.Offset
	r.queryOptions.Limit = options.Limit

	if options.Filters != nil && options.Filters.Len() > 0 {
		r.WithFilters(options.Filters.List()...)
	}

	return r
}

func (r *ShareRepository) WithDeleted() persistence.ShareRepository {
	r.queryOptions.includeDeleted = true
	return r
}

func (r *ShareRepository) WithOwner(ownerID uuid.UUID) persistence.ShareRepository {
	var eShare esharing.Share

	fieldName := eShare.FieldName(&eShare.OwnerID)

	if ownerID == dauth.AnonymousUserID() {
		r.queryOptions.Filters.Append(dbutils.NewFieldFilterEq(fieldName, nil))
	} else {
		r.queryOptions.Filters.Append(dbutils.NewFieldFilterEq(fieldName, ownerID))
	}

	return r
}

func (r *ShareRepository) WithFilters(filters ...dtypes.QueryFilter) persistence.ShareRepository {
	var (
		eShare esharing.Share

		fieldNameByAllowedFilter = eShare.PaginationFieldNames()
	)

	for _, filter := range filters {
		fieldName, exists := fieldNameByAllowedFilter[filter.Name.String()]
		if !exists {
			continue
		}

		switch fieldName {
		default:
			r.queryOptions.Filters.Append(dbutils.NewFieldFilterWithCondition(fieldName, filter.Condition()))
		}
	}

	return r
}

func (r *ShareRepository) applyDeletedFilter(conditions []squirrel.Sqlizer) []squirrel.Sqlizer {
	if !r.queryOptions.includeDeleted {
		var eShare esharing.Share
		conditions = append(conditions, squirrel.Eq{eShare.FieldName(&eShare.DeletedAt): nil})
	}

	return conditions
}

func (r *ShareRepository) applyFilters(conditions []squirrel.Sqlizer) ([]squirrel.Sqlizer, error) {
	var eShare esharing.Share

	for name, filter := range r.queryOptions.Filters {
		switch name {
		case "":
			continue
		case eShare.FieldName(&eShare.LinkID):
			linkID, ok := filter.Condition().Value().(uuid.UUID)
			if !ok {
				return nil, fmt.Errorf("expected uuid.UUID, got %T", filter.Condition().Value())
			}
			conditions = append(conditions, squirrel.Eq{eShare.FieldName(&eShare.LinkID): linkID.String()})
		case eShare.FieldName(&eShare.OwnerID):
			ownerID, ok := filter.Condition().Value().(uuid.UUID)
			if !ok {
				return nil, fmt.Errorf("expected uuid.UUID, got %T", filter.Condition().Value())
			}
			if ownerID != uuid.Nil() {
				conditions = append(conditions, squirrel.Eq{eShare.FieldName(&eShare.OwnerID): ownerID.String()})
			} else {
				conditions = append(conditions, squirrel.Eq{eShare.FieldName(&eShare.OwnerID): nil})
			}
		case eShare.FieldName(&eShare.ResourceType):
			resourceType, ok := filter.Condition().Value().(dtypes.ShareResourceType)
			if !ok {
				return nil, fmt.Errorf("expected shareResourceType, got %T", filter.Condition().Value())
			}
			conditions = append(conditions, squirrel.Eq{eShare.FieldName(&eShare.ResourceType): resourceType.String()})
		case eShare.FieldName(&eShare.ResourceID):
			resourceID, ok := filter.Condition().Value().(uuid.UUID)
			if !ok {
				return nil, fmt.Errorf("expected uuid.UUID, got %T", filter.Condition().Value())
			}
			conditions = append(conditions, squirrel.Eq{eShare.FieldName(&eShare.ResourceID): resourceID.String()})
		default:
			conditions = append(conditions, filter.PrepareForSql().SqlCondition())
		}
	}

	return conditions, nil
}
