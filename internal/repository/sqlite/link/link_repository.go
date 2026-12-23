package link

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"uuid"

	"github.com/Masterminds/squirrel"
	dlink "github.com/neosy/elengrab/internal/domain/link"
	ierrors "github.com/neosy/elengrab/internal/errors"
	"github.com/neosy/elengrab/internal/pkg/dbutils"
	"github.com/neosy/elengrab/internal/ports/persistence"
	"github.com/neosy/elengrab/internal/repository/sqlite/dbexec"
	elink "github.com/neosy/elengrab/internal/repository/sqlite/link/entity"
	"github.com/neosy/elengrab/internal/repository/sqlite/link/mappers"
	"github.com/neosy/elengrab/internal/repository/sqlite/types"
)

type LinkRepository struct {
	mappers *mappers.Mappers
	dbEntry persistence.DBEntry

	queryOptions linkQueryOptions

	// options
	retryOptions dbexec.RetryOptions
}

// NewLinkRepository returns a new object for the repository
func NewLinkRepository(dbEntry persistence.DBEntry) persistence.LinkRepositoryFactory {
	return func() persistence.LinkRepository {
		return &LinkRepository{
			mappers: mappers.NewMappers(),
			dbEntry: dbEntry,

			queryOptions: linkQueryOptions{
				QueryOptions: types.NewQueryOptions(),
			},

			// options
			retryOptions: dbexec.RetryOptions{
				MaxRetries: maxRetriesDefault,
				Delay:      retryDelayDefault,
			},
		}
	}
}

func (r *LinkRepository) Insert(ctx context.Context, link *dlink.Link) error {
	return r.save(ctx, link)
}

func (r *LinkRepository) Update(ctx context.Context, link *dlink.Link) error {
	return r.save(ctx, link)
}

func (r *LinkRepository) save(ctx context.Context, link *dlink.Link) error {
	if link == nil {
		return ierrors.ErrFuncParamNullPointer
	}

	// Convert the domain model to a database entity
	eLink, err := r.mappers.MapLinkDomainToEntity(link)
	if err != nil {
		return err
	}

	// Get the list of fields and values for insertion
	fields := eLink.InsertFields()
	values := eLink.InsertValues()

	// Generate SQL query with upsert logic
	sqlQuery, args, err := squirrel.
		Insert(eLink.TableName()).
		Columns(fields...).
		Values(values...).
		Suffix(dbutils.UpsertSuffix(fields, eLink.FieldName(&eLink.LinkID))).
		PlaceholderFormat(squirrel.Dollar).
		ToSql()
	// If SQL generation failed — return an error
	if err != nil {
		return fmt.Errorf("failed to build SQL: %w", err)
	}

	// Execute the query
	err = dbexec.ExecContext(ctx, r.dbEntry, sqlQuery, args, r.retryOptions)
	if err != nil {
		return fmt.Errorf("failed to save link: %v", err)
	}

	return nil
}

func (r *LinkRepository) SoftDelete(ctx context.Context, linkID uuid.UUID) error {
	var eLink elink.Link

	fieldsToUpdate := map[string]interface{}{
		eLink.FieldName(&eLink.DeletedAt): squirrel.Expr("CURRENT_TIMESTAMP"),
	}

	// Generate SQL query with upsert logic
	sqlQuery, args, err := squirrel.
		Update(eLink.TableName()).
		SetMap(fieldsToUpdate).
		Where(squirrel.Eq{eLink.FieldName(&eLink.LinkID): linkID.String()}).
		PlaceholderFormat(squirrel.Dollar).
		ToSql()
	// If SQL generation failed — return an error
	if err != nil {
		return fmt.Errorf("failed to build SQL: %w", err)
	}

	// Execute the query
	err = dbexec.ExecContext(ctx, r.dbEntry, sqlQuery, args, r.retryOptions)
	if err != nil {
		return fmt.Errorf("failed to save file: %v", err)
	}

	return nil
}

func (r *LinkRepository) SoftDeleteByCode(ctx context.Context, code string) error {
	var eLink elink.Link

	fieldsToUpdate := map[string]any{
		eLink.FieldName(&eLink.DeletedAt): squirrel.Expr("CURRENT_TIMESTAMP"),
	}

	sqlWhere := squirrel.And{
		squirrel.Eq{eLink.FieldName(&eLink.ShortCode): code},
	}
	sqlWhere = append(sqlWhere, squirrel.Eq{eLink.FieldName(&eLink.DeletedAt): nil})

	// Generate SQL query with upsert logic
	sqlQuery, args, err := squirrel.
		Update(eLink.TableName()).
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
		return fmt.Errorf("failed to save file: %v", err)
	}

	return nil
}

func (r *LinkRepository) HardDelete(ctx context.Context, linkID uuid.UUID) error {
	var eLink elink.Link

	// Build DELETE query
	sqlBuilder := squirrel.Delete(eLink.TableName()).
		Where(squirrel.Eq{eLink.FieldName(&eLink.LinkID): linkID.String()}).
		PlaceholderFormat(squirrel.Dollar)

	// Generate SQL and args
	sqlStr, args, err := sqlBuilder.ToSql()
	if err != nil {
		return fmt.Errorf("error generating SQL: %v", err)
	}

	// Execute the query
	err = dbexec.ExecContext(ctx, r.dbEntry, sqlStr, args, r.retryOptions)
	if err != nil {
		return fmt.Errorf("failed to delete file: %v", err)
	}

	return nil
}

func (r *LinkRepository) find(ctx context.Context) (*dlink.Link, error) {
	var eLink elink.Link

	sqlWhere := squirrel.And{}

	sqlWhere, err := r.applyFilters(sqlWhere)
	if err != nil {
		return nil, err
	}

	sqlWhere = r.applyDeletedFilter(sqlWhere)

	for name, filter := range r.queryOptions.Filters {
		if name != "" {
			sqlWhere = append(sqlWhere, filter.PrepareForSql().SqlCondition())
		}
	}

	sqlQuery, args, err := squirrel.Select(eLink.QueryFields()...).
		From(eLink.TableName()).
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
		row := db.QueryRowContext(ctx, sqlQuery, args...).Scan(eLink.FieldPointers()...)
		// Scan result into entity
		err := row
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
	link, err := r.mappers.MapLinkEntityToDomain(&eLink)
	if err != nil {
		return nil, err
	}

	return link, nil
}

func (r *LinkRepository) FindByLinkID(ctx context.Context, linkID uuid.UUID) (*dlink.Link, error) {
	var eLink elink.Link

	r.queryOptions.Filters.Add(eLink.FieldName(&eLink.LinkID), dbutils.NewFilterConditionEq(linkID))

	return r.find(ctx)
}

func (r *LinkRepository) ExistsByLinkID(ctx context.Context, linkID uuid.UUID) (bool, error) {
	var eLink elink.Link

	sqlWhere := squirrel.And{}
	sqlWhere = append(sqlWhere, squirrel.Eq{eLink.FieldName(&eLink.LinkID): linkID.String()})
	sqlWhere = r.applyDeletedFilter(sqlWhere)

	for name, filter := range r.queryOptions.Filters {
		if name != "" {
			sqlWhere = append(sqlWhere, filter.PrepareForSql().SqlCondition())
		}
	}

	// Build SQL query: SELECT 1 FROM table WHERE <id> = $1 LIMIT 1
	query, args, err := squirrel.Select("1").
		From(eLink.TableName()).
		Where(sqlWhere).
		PlaceholderFormat(squirrel.Dollar).
		Limit(1).
		ToSql()

	if err != nil {
		return false, fmt.Errorf("error generating SQL: %v", err)
	}

	// Execute the query
	db := dbexec.Resolve(ctx, r.dbEntry)

	// Execute query and check if any row exists
	var exists int
	err = db.QueryRowContext(ctx, query, args...).Scan(&exists)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

func (r *LinkRepository) FindLastByShortCode(ctx context.Context, shortCode string) (*dlink.Link, error) {
	var eLink elink.Link

	sqlWhere := squirrel.And{}
	sqlWhere = append(sqlWhere, squirrel.Eq{eLink.FieldName(&eLink.ShortCode): shortCode})
	sqlWhere = r.applyDeletedFilter(sqlWhere)

	for name, filter := range r.queryOptions.Filters {
		if name != "" {
			sqlWhere = append(sqlWhere, filter.PrepareForSql().SqlCondition())
		}
	}

	orderBy := dbutils.SortBy(eLink.FieldName(&eLink.CreatedAt), dbutils.OrderDescending)

	sqlQuery, args, err := squirrel.Select(eLink.QueryFields()...).
		From(eLink.TableName()).
		Where(sqlWhere).
		OrderBy(orderBy.Query()).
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
		err := row.Scan(eLink.FieldPointers()...)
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
	link, err := r.mappers.MapLinkEntityToDomain(&eLink)
	if err != nil {
		return nil, err
	}

	return link, nil
}

func (r *LinkRepository) ExistsActiveShortCode(ctx context.Context, shortCode string) (bool, error) {
	var eLink elink.Link

	sqlWhere := squirrel.And{
		squirrel.Eq{eLink.FieldName(&eLink.ShortCode): shortCode},
		squirrel.Or{
			squirrel.Eq{eLink.FieldName(&eLink.ExpiresAt): nil},
			squirrel.Gt{eLink.FieldName(&eLink.ExpiresAt): time.Now().UTC()},
		},
	}
	sqlWhere = r.applyDeletedFilter(sqlWhere)

	for name, filter := range r.queryOptions.Filters {
		if name != "" {
			sqlWhere = append(sqlWhere, filter.PrepareForSql().SqlCondition())
		}
	}

	query, args, err := squirrel.Select("1").
		From(eLink.TableName()).
		Where(sqlWhere).
		PlaceholderFormat(squirrel.Dollar).
		Limit(1).
		ToSql()

	if err != nil {
		return false, fmt.Errorf("error generating SQL: %v", err)
	}

	// Execute the query
	db := dbexec.Resolve(ctx, r.dbEntry)

	// Execute query and check if any row exists
	var exists int
	err = db.QueryRowContext(ctx, query, args...).Scan(&exists)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

func (r *LinkRepository) iterateAll(ctx context.Context, fn func(*dlink.Link) error) error {
	var eLink elink.Link

	sqlWhere := squirrel.And{}

	for name, filter := range r.queryOptions.Filters {
		if name != "" {
			sqlWhere = append(sqlWhere, filter.PrepareForSql().SqlCondition())
		}
	}

	sqlWhere = r.applyLinkIDsFilter(sqlWhere)
	sqlWhere = r.applyExpiredFilter(sqlWhere)
	sqlWhere = r.applyDeletedFilter(sqlWhere)

	var orderByQuery []string
	var orderBys dbutils.OrderByList

	if len(r.queryOptions.OrderBys) > 0 {
		orderBys = append(orderBys, r.queryOptions.OrderBys...)
	}

	orderByQuery = orderBys.QueryList()

	if len(orderBys) == 0 {
		orderByQuery = []string{
			eLink.FieldName(&eLink.ExpiresAt) + " IS NULL ASC",
			eLink.FieldName(&eLink.ExpiresAt) + " ASC",
		}
	}

	qb := squirrel.Select(eLink.QueryFields()...).
		From(eLink.TableName()).
		Where(sqlWhere).
		OrderBy(orderByQuery...).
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
			err := rows.Scan(eLink.FieldPointers()...)
			if err != nil {
				return err
			}

			link, err := r.mappers.MapLinkEntityToDomain(&eLink)
			if err != nil {
				return err
			}

			err = fn(link)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func (r *LinkRepository) IterateAll(ctx context.Context, fn func(*dlink.Link) error) error {
	return r.iterateAll(ctx, fn)
}

// IterateByLinkIDs iterates over links by link IDs
func (r *LinkRepository) IterateByLinkIDs(ctx context.Context, linkIDs []uuid.UUID, fn func(*dlink.Link) error) error {
	r.queryOptions.linkIDs = linkIDs
	return r.iterateAll(ctx, fn)
}

func (r *LinkRepository) CountByOriginalURL(ctx context.Context, url string) (int, error) {
	var eLink elink.Link

	sqlWhere := squirrel.And{}

	sqlWhere = append(sqlWhere, squirrel.Eq{eLink.FieldName(&eLink.OriginalURL): url})
	sqlWhere = r.applyDeletedFilter(sqlWhere)

	sqlQuery, args, err := squirrel.Select("COUNT(*)").
		From(eLink.TableName()).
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

// GetDeletedIDsByIDs returns the IDs of soft-deleted or non-existent links.
func (r *LinkRepository) GetDeletedIDsByIDs(ctx context.Context, linkIDs []uuid.UUID) ([]uuid.UUID, error) {
	existingLinkIDs := make(map[uuid.UUID]struct{}, len(linkIDs))

	err := r.IterateByLinkIDs(
		ctx, linkIDs,
		func(link *dlink.Link) error {
			existingLinkIDs[link.LinkID] = struct{}{}
			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	var deletedLinkIDs []uuid.UUID
	for _, id := range linkIDs {
		if _, exists := existingLinkIDs[id]; !exists {
			deletedLinkIDs = append(deletedLinkIDs, id)
		}
	}

	return deletedLinkIDs, nil
}

// GetUnavailableIDsByIDs returns the IDs of expired, soft-deleted, or non-existent links.
func (r *LinkRepository) GetUnavailableIDsByIDs(ctx context.Context, linkIDs []uuid.UUID) ([]uuid.UUID, error) {
	if len(linkIDs) == 0 {
		return nil, nil
	}

	validLinkIDs := make(map[uuid.UUID]struct{}, len(linkIDs))

	// Enable expired link filtering for this query
	r.queryOptions.excludeExpired = true

	err := r.IterateByLinkIDs(
		ctx, linkIDs,
		func(link *dlink.Link) error {
			validLinkIDs[link.LinkID] = struct{}{}
			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	var expiredLinkIDs []uuid.UUID
	for _, id := range linkIDs {
		if _, exists := validLinkIDs[id]; !exists {
			expiredLinkIDs = append(expiredLinkIDs, id)
		}
	}

	return expiredLinkIDs, nil
}

func (r *LinkRepository) Tx(ctx context.Context, fn func(ctx context.Context) error) error {
	return dbexec.Tx(ctx, r.dbEntry, fn)
}

func (r *LinkRepository) TxIndependent(ctx context.Context, fn func(ctx context.Context) error) error {
	return dbexec.TxIndependent(ctx, r.dbEntry, fn)
}
