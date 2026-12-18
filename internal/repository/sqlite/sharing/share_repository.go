package sharing

import (
	"context"
	"database/sql"
	"fmt"
	"uuid"

	"github.com/Masterminds/squirrel"
	ddownload "github.com/neosy/elengrab/internal/domain/download"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
	ierrors "github.com/neosy/elengrab/internal/errors"
	"github.com/neosy/elengrab/internal/pkg/dbutils"
	"github.com/neosy/elengrab/internal/ports/persistence"
	"github.com/neosy/elengrab/internal/repository/sqlite/dbexec"
	esharing "github.com/neosy/elengrab/internal/repository/sqlite/sharing/entity"
	"github.com/neosy/elengrab/internal/repository/sqlite/sharing/mappers"
)

type ShareRepository struct {
	mappers *mappers.Mappers
	dbEntry persistence.DBEntry

	// options
	retryOptions dbexec.RetryOptions
	queryOptions shareQueryOptions
}

// NewShareRepository returns a new object for the repository
func NewShareRepository(dbEntry persistence.DBEntry) persistence.ShareRepositoryFactory {
	return func() persistence.ShareRepository {
		return &ShareRepository{
			mappers: mappers.NewMappers(),
			dbEntry: dbEntry,

			queryOptions: newShareQueryOptions(),

			// Retry options
			retryOptions: dbexec.RetryOptions{
				MaxRetries: maxRetriesDefault,
				Delay:      retryDelayDefault,
			},
		}
	}
}

func (r *ShareRepository) Insert(ctx context.Context, share *ddownload.Share) error {
	return r.Save(ctx, share)
}

func (r *ShareRepository) Update(ctx context.Context, share *ddownload.Share) error {
	return r.Save(ctx, share)
}

func (r *ShareRepository) Save(ctx context.Context, share *ddownload.Share) error {
	if share == nil {
		return ierrors.ErrFuncParamNullPointer
	}

	// Convert the domain model to a database entity
	eShare, err := r.mappers.MapShareDomainToEntity(share)
	if err != nil {
		return err
	}

	// Get the list of fields and values for insertion
	fields := eShare.InsertFields()
	values := eShare.InsertValues()

	// Generate SQL query with upsert logic
	sqlQuery, args, err := squirrel.
		Insert(eShare.TableName()).
		Columns(fields...).
		Values(values...).
		Suffix(dbutils.UpsertSuffix(fields, eShare.FieldName(&eShare.ShareID))).
		PlaceholderFormat(squirrel.Dollar).
		ToSql()
	// If SQL generation failed — return an error
	if err != nil {
		return fmt.Errorf("failed to build SQL: %w", err)
	}

	// Execute the query
	err = dbexec.ExecContext(ctx, r.dbEntry, sqlQuery, args, r.retryOptions)
	if err != nil {
		return fmt.Errorf("failed to save media download: %v", err)
	}

	return nil
}

func (r *ShareRepository) UpdateOwner(ctx context.Context, fromID, toID uuid.UUID) error {
	var eShare esharing.Share

	sqlWhere := squirrel.Eq{eShare.FieldName(&eShare.OwnerID): fromID.String()}

	// Build query
	sqlBuilder := squirrel.Update(eShare.TableName()).
		Set(eShare.FieldName(&eShare.OwnerID), toID.String()).
		Where(sqlWhere).
		PlaceholderFormat(squirrel.Dollar)

	// Generate SQL and args
	sqlQuery, args, err := sqlBuilder.ToSql()
	if err != nil {
		return fmt.Errorf("error generating SQL: %v", err)
	}

	// Execute the query
	err = dbexec.ExecContext(ctx, r.dbEntry, sqlQuery, args, r.retryOptions)
	if err != nil {
		return fmt.Errorf("failed to update media download: %v", err)
	}

	return nil
}

func (r *ShareRepository) SoftDelete(ctx context.Context, shareID uuid.UUID) error {
	var eShare esharing.Share

	fieldsToUpdate := map[string]any{
		eShare.FieldName(&eShare.DeletedAt): squirrel.Expr("CURRENT_TIMESTAMP"),
	}

	// Generate SQL query with upsert logic
	sqlQuery, args, err := squirrel.
		Update(eShare.TableName()).
		SetMap(fieldsToUpdate).
		Where(squirrel.Eq{eShare.FieldName(&eShare.ShareID): shareID.String()}).
		PlaceholderFormat(squirrel.Dollar).
		ToSql()
	// If SQL generation failed — return an error
	if err != nil {
		return fmt.Errorf("failed to build SQL: %w", err)
	}

	// Execute the query
	err = dbexec.ExecContext(ctx, r.dbEntry, sqlQuery, args, r.retryOptions)
	if err != nil {
		return fmt.Errorf("failed to save: %v", err)
	}

	return nil
}

func (r *ShareRepository) SoftDeleteByLinkID(ctx context.Context, linkID uuid.UUID) error {
	var eShare esharing.Share

	fieldsToUpdate := map[string]any{
		eShare.FieldName(&eShare.DeletedAt): squirrel.Expr("CURRENT_TIMESTAMP"),
	}

	// Generate SQL query with upsert logic
	sqlQuery, args, err := squirrel.
		Update(eShare.TableName()).
		SetMap(fieldsToUpdate).
		Where(squirrel.Eq{eShare.FieldName(&eShare.LinkID): linkID.String()}).
		PlaceholderFormat(squirrel.Dollar).
		ToSql()
	// If SQL generation failed — return an error
	if err != nil {
		return fmt.Errorf("failed to build SQL: %w", err)
	}

	// Execute the query
	err = dbexec.ExecContext(ctx, r.dbEntry, sqlQuery, args, r.retryOptions)
	if err != nil {
		return fmt.Errorf("failed to save: %v", err)
	}

	return nil
}

func (r *ShareRepository) HardDelete(ctx context.Context, shareID uuid.UUID) error {
	var eShare esharing.Share

	// Build DELETE query
	sqlBuilder := squirrel.
		Delete(eShare.TableName()).
		Where(squirrel.Eq{eShare.FieldName(&eShare.ShareID): shareID.String()}).
		PlaceholderFormat(squirrel.Dollar)

	// Generate SQL and args
	sqlStr, args, err := sqlBuilder.ToSql()
	if err != nil {
		return fmt.Errorf("error generating SQL: %v", err)
	}

	// Execute the query
	err = dbexec.ExecContext(ctx, r.dbEntry, sqlStr, args, r.retryOptions)
	if err != nil {
		return fmt.Errorf("failed to delete: %v", err)
	}

	return nil
}

func (r *ShareRepository) HardDeleteByLinkID(ctx context.Context, linkID uuid.UUID) error {
	var eShare esharing.Share

	// Build DELETE query
	sqlBuilder := squirrel.
		Delete(eShare.TableName()).
		Where(squirrel.Eq{eShare.FieldName(&eShare.LinkID): linkID.String()}).
		PlaceholderFormat(squirrel.Dollar)

	// Generate SQL and args
	sqlStr, args, err := sqlBuilder.ToSql()
	if err != nil {
		return fmt.Errorf("error generating SQL: %v", err)
	}

	// Execute the query
	err = dbexec.ExecContext(ctx, r.dbEntry, sqlStr, args, r.retryOptions)
	if err != nil {
		return fmt.Errorf("failed to delete: %v", err)
	}

	return nil
}

func (r *ShareRepository) HardDeleteByResource(
	ctx context.Context,
	resourceType dtypes.ShareResourceType,
	resourceID uuid.UUID,
) error {
	var eShare esharing.Share

	// Build DELETE query
	sqlBuilder := squirrel.
		Delete(eShare.TableName()).
		Where(squirrel.Eq{
			eShare.FieldName(&eShare.ResourceType): resourceType.String(),
			eShare.FieldName(&eShare.ResourceID):   resourceID.String(),
		}).
		PlaceholderFormat(squirrel.Dollar)

	// Generate SQL and args
	sqlStr, args, err := sqlBuilder.ToSql()
	if err != nil {
		return fmt.Errorf("error generating SQL: %v", err)
	}

	// Execute the query
	err = dbexec.ExecContext(ctx, r.dbEntry, sqlStr, args, r.retryOptions)
	if err != nil {
		return fmt.Errorf("failed to delete: %v", err)
	}

	return nil
}

func (r *ShareRepository) Restore(ctx context.Context, shareID uuid.UUID) error {
	var eShare esharing.Share

	fieldsToUpdate := map[string]any{
		eShare.FieldName(&eShare.DeletedAt): nil,
	}

	sqlWhere := squirrel.And{
		squirrel.Eq{eShare.FieldName(&eShare.ShareID): shareID.String()},
		squirrel.NotEq{eShare.FieldName(&eShare.DeletedAt): nil},
	}

	// Generate SQL query with upsert logic
	sqlQuery, args, err := squirrel.
		Update(eShare.TableName()).
		SetMap(fieldsToUpdate).
		Where(sqlWhere).
		PlaceholderFormat(squirrel.Dollar).
		ToSql()
	// If SQL generation failed — return an error
	if err != nil {
		return fmt.Errorf("failed to build SQL: %w", err)
	}

	// Execute the query
	err = dbexec.ExecContext(ctx, r.dbEntry, sqlQuery, args, r.retryOptions)
	if err != nil {
		return fmt.Errorf("failed to save: %v", err)
	}

	return nil
}

func (r *ShareRepository) RestoreByLinkID(ctx context.Context, linkID uuid.UUID) error {
	var eShare esharing.Share

	fieldsToUpdate := map[string]any{
		eShare.FieldName(&eShare.DeletedAt): nil,
	}

	sqlWhere := squirrel.And{
		squirrel.Eq{eShare.FieldName(&eShare.LinkID): linkID.String()},
		squirrel.NotEq{eShare.FieldName(&eShare.DeletedAt): nil},
	}

	// Generate SQL query with upsert logic
	sqlQuery, args, err := squirrel.
		Update(eShare.TableName()).
		SetMap(fieldsToUpdate).
		Where(sqlWhere).
		PlaceholderFormat(squirrel.Dollar).
		ToSql()
	// If SQL generation failed — return an error
	if err != nil {
		return fmt.Errorf("failed to build SQL: %w", err)
	}

	// Execute the query
	err = dbexec.ExecContext(ctx, r.dbEntry, sqlQuery, args, r.retryOptions)
	if err != nil {
		return fmt.Errorf("failed to save: %v", err)
	}

	return nil
}

func (r *ShareRepository) FindByLinkID(
	ctx context.Context,
	linkID uuid.UUID,
) (*ddownload.Share, error) {
	var eShare esharing.Share

	sqlWhere := squirrel.And{}

	sqlWhere = append(sqlWhere,
		squirrel.Eq{
			eShare.FieldName(&eShare.LinkID): linkID.String(),
		},
	)

	sqlWhere = r.applyDeletedFilter(sqlWhere)

	sqlQuery, args, err := squirrel.Select(eShare.QueryFields()...).
		From(eShare.TableName()).
		Where(sqlWhere).
		PlaceholderFormat(squirrel.Dollar).
		Limit(1).
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("error generating SQL: %v", err)
	}

	// Execute the query
	var notFound bool
	db := dbexec.Resolve(ctx, r.dbEntry)
	execQuery := func() error {
		row := db.QueryRowContext(ctx, sqlQuery, args...)
		// Scan result into entity
		err := row.Scan(eShare.FieldPointers()...)
		if err == sql.ErrNoRows {
			notFound = true
			return nil
		}
		return err
	}
	err = dbexec.ExecRetry(ctx, r.retryOptions, execQuery)
	if err != nil {
		return nil, err
	}
	if notFound {
		return nil, nil
	}

	// Map entity to domain model
	index, err := r.mappers.MapShareEntityToDomain(&eShare)
	if err != nil {
		return nil, err
	}

	return index, nil
}

func (r *ShareRepository) iterateAll(ctx context.Context, fn func(*ddownload.Share) error) error {
	var eShare esharing.Share

	sqlWhere := squirrel.And{}

	sqlWhere, err := r.applyFilters(sqlWhere)
	if err != nil {
		return err
	}

	sqlWhere = r.applyDeletedFilter(sqlWhere)

	var orderBys dbutils.OrderByList

	if len(r.queryOptions.OrderBys) > 0 {
		orderBys = append(orderBys, r.queryOptions.OrderBys...)
	}

	if len(orderBys) == 0 {
		orderBys = dbutils.SortBy(eShare.FieldName(&eShare.CreatedAt), dbutils.OrderAscending).List()
	}

	qb := squirrel.Select(eShare.QueryFields()...).
		From(eShare.TableName()).
		Where(sqlWhere).
		OrderBy(orderBys.Query()).
		PlaceholderFormat(squirrel.Dollar)

	if r.queryOptions.Limit != nil && *r.queryOptions.Limit > 0 {
		qb = qb.Limit(*r.queryOptions.Limit)
	}

	sqlQuery, args, err := qb.ToSql()

	if err != nil {
		return fmt.Errorf("error generating SQL: %v", err)
	}

	// Execute the query
	db := dbexec.Resolve(ctx, r.dbEntry)
	rows, err := db.QueryContext(ctx, sqlQuery, args...)
	if err != nil {
		return err
	}
	defer rows.Close()

	if rows != nil {
		for rows.Next() {
			err := rows.Scan(eShare.FieldPointers()...)
			if err != nil {
				return err
			}

			index, err := r.mappers.MapShareEntityToDomain(&eShare)
			if err != nil {
				return err
			}

			err = fn(index)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func (r *ShareRepository) IterateAll(ctx context.Context, fn func(*ddownload.Share) error) error {
	return r.iterateAll(ctx, fn)
}

func (r *ShareRepository) GetByResource(
	ctx context.Context,
	resourceType dtypes.ShareResourceType,
	resourceID uuid.UUID,
) ([]*ddownload.Share, error) {
	var eShare esharing.Share

	r.queryOptions.Filters.Append(dbutils.NewFieldFilterWithCondition(
		eShare.FieldName(&eShare.ResourceType),
		dbutils.NewFilterConditionEq(resourceType),
	))
	r.queryOptions.Filters.Append(dbutils.NewFieldFilterWithCondition(
		eShare.FieldName(&eShare.ResourceID),
		dbutils.NewFilterConditionEq(resourceID),
	))

	var shares []*ddownload.Share

	err := r.iterateAll(ctx,
		func(share *ddownload.Share) error {
			if share == nil {
				return nil
			}

			shares = append(shares, share)

			return nil
		},
	)

	return shares, err
}

func (r *ShareRepository) Count(ctx context.Context) (int, error) {
	var eShare esharing.Share

	sqlWhere := squirrel.And{}

	sqlWhere, err := r.applyFilters(sqlWhere)
	if err != nil {
		return 0, err
	}

	sqlWhere = r.applyDeletedFilter(sqlWhere)

	sqlQuery, args, err := squirrel.Select("COUNT(*)").
		From(eShare.TableName()).
		Where(sqlWhere).
		PlaceholderFormat(squirrel.Dollar).
		ToSql()

	if err != nil {
		return 0, fmt.Errorf("error generating SQL: %v", err)
	}

	// Execute the query
	var count int
	db := dbexec.Resolve(ctx, r.dbEntry)
	execQuery := func() error {
		err := db.QueryRowContext(ctx, sqlQuery, args...).Scan(&count)
		if err == sql.ErrNoRows {
			return nil
		}
		return err
	}
	err = dbexec.ExecRetry(ctx, r.retryOptions, execQuery)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (r *ShareRepository) Tx(ctx context.Context, fn func(ctx context.Context) error) error {
	return dbexec.Tx(ctx, r.dbEntry, fn)
}

func (r *ShareRepository) TxIndependent(ctx context.Context, fn func(ctx context.Context) error) error {
	return dbexec.TxIndependent(ctx, r.dbEntry, fn)
}
