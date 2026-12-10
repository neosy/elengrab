package download

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"uuid"

	"github.com/Masterminds/squirrel"
	apperrors "github.com/neosy/elengrab/internal/app/errors"
	ddownload "github.com/neosy/elengrab/internal/domain/download"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
	ierrors "github.com/neosy/elengrab/internal/errors"
	"github.com/neosy/elengrab/internal/pkg/dbutils"
	"github.com/neosy/elengrab/internal/ports/persistence"
	"github.com/neosy/elengrab/internal/repository/sqlite/dbexec"
	edownload "github.com/neosy/elengrab/internal/repository/sqlite/download/entity"
	"github.com/neosy/elengrab/internal/repository/sqlite/download/mappers"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

type MediaDownloadRepository struct {
	mappers *mappers.Mappers
	dbEntry persistence.DBEntry

	// query options and filters
	queryOptions mediaDownloadQueryOptions

	// options
	retryOptions dbexec.RetryOptions
}

// NewMediaDownloadRepository returns a factory for creating media download repositories.
func NewMediaDownloadRepository(dbEntry persistence.DBEntry) persistence.MediaDownloadRepositoryFactory {
	return func() persistence.MediaDownloadRepository {
		return &MediaDownloadRepository{
			mappers: mappers.NewMappers(),
			dbEntry: dbEntry,

			queryOptions: newMediaDownloadQueryOptions(),

			// options
			retryOptions: dbexec.RetryOptions{
				MaxRetries: maxRetriesDefault,
				Delay:      retryDelayDefault,
			},
		}
	}
}

func (r *MediaDownloadRepository) downloadStatusesToStrings(statuses []dtypes.MediaDownloadStatus) []string {
	var statuseStrings = make([]string, 0, len(statuses))
	for _, status := range statuses {
		statuseStrings = append(statuseStrings, status.String())
	}
	return statuseStrings
}

func (r *MediaDownloadRepository) Insert(ctx context.Context, download *ddownload.MediaDownload) error {
	return r.Save(ctx, download)
}

func (r *MediaDownloadRepository) Update(ctx context.Context, download *ddownload.MediaDownload) error {
	return r.Save(ctx, download)
}

func (r *MediaDownloadRepository) Save(ctx context.Context, download *ddownload.MediaDownload) error {
	if download == nil {
		return ierrors.ErrFuncParamNullPointer
	}

	// Convert the domain model to a database entity
	eDownload, err := r.mappers.MapDownloadDomainToEntity(download)
	if err != nil {
		return err
	}

	// Get the list of fields and values for insertion
	fields := eDownload.InsertFields()
	values := eDownload.InsertValues()

	// If this is an update — add the UpdatedAt field with the current time
	// if isUpd {
	// 	fields = append(fields, eDownload.FieldName(&eDownload.UpdatedAt))
	// 	values = append(values, squirrel.Expr("CURRENT_TIMESTAMP"))
	// }

	// Generate SQL query with upsert logic
	sqlQuery, args, err := squirrel.
		Insert(eDownload.TableName()).
		Columns(fields...).
		Values(values...).
		Suffix(dbutils.UpsertSuffix(fields, eDownload.FieldName(&eDownload.DownloadID))).
		PlaceholderFormat(squirrel.Dollar).
		ToSql()
	// If SQL generation failed — return an error
	if err != nil {
		var sqliteErr *sqlite.Error
		if errors.As(err, &sqliteErr) &&
			sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE {
			return apperrors.ErrIDConflict
		}

		return fmt.Errorf("failed to build SQL: %w", err)
	}

	// Execute the query
	err = dbexec.ExecContext(ctx, r.dbEntry, sqlQuery, args, r.retryOptions)
	if err != nil {
		return fmt.Errorf("failed to save media download: %v", err)
	}

	return nil
}

// UpdateStatus updates all jobs with status [Working or Pending to New], [Refreshing to Donw].
func (r *MediaDownloadRepository) UpdateStatus(
	ctx context.Context,
	fromStatuses []dtypes.MediaDownloadStatus,
	newStatus dtypes.MediaDownloadStatus,
) error {
	if len(fromStatuses) == 0 {
		return nil
	}

	allowNewStatuses := []dtypes.MediaDownloadStatus{
		dtypes.MediaDownloadStatusNew,
		dtypes.MediaDownloadStatusDone,
	}

	if !slices.Contains(allowNewStatuses, newStatus) {
		return fmt.Errorf("cannot change status to %q: status is not allowed", newStatus)
	}

	statusStrings := r.downloadStatusesToStrings(fromStatuses)

	var ent edownload.MediaDownload

	sqlWhere := squirrel.And{
		squirrel.Eq{ent.FieldName(&ent.Status): statusStrings},
		squirrel.Eq{ent.FieldName(&ent.DeletedAt): nil},
	}

	// Build query
	sqlBuilder := squirrel.Update(ent.TableName()).
		Set(ent.FieldName(&ent.Status), newStatus.String()).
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

func (r *MediaDownloadRepository) UpdateOwner(ctx context.Context, fromID, toID uuid.UUID) error {
	var eDownload edownload.MediaDownload

	sqlWhere := squirrel.Eq{eDownload.FieldName(&eDownload.UserID): fromID.String()}

	// Build query
	sqlBuilder := squirrel.Update(eDownload.TableName()).
		Set(eDownload.FieldName(&eDownload.UserID), toID.String()).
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

func (r *MediaDownloadRepository) UpdateChannelID(ctx context.Context, oldChannelID string, newChannelID uuid.UUID) error {
	if oldChannelID == newChannelID.String() {
		return nil
	}

	var eDownload edownload.MediaDownload

	// Generate SQL query with upsert logic
	sqlQuery, args, err := squirrel.
		Update(eDownload.TableName()).
		Set(eDownload.FieldName(&eDownload.ChannelID), newChannelID.String()).
		Where(squirrel.Eq{eDownload.FieldName(&eDownload.ChannelID): oldChannelID}).
		PlaceholderFormat(squirrel.Dollar).
		ToSql()
	// If SQL generation failed — return an error
	if err != nil {
		return fmt.Errorf("failed to build SQL: %w", err)
	}

	// Execute the query
	err = dbexec.ExecContext(ctx, r.dbEntry, sqlQuery, args, r.retryOptions)
	if err != nil {
		return fmt.Errorf("failed to save Channel: %v", err)
	}

	return nil
}

func (r *MediaDownloadRepository) SoftDelete(ctx context.Context, downloadID uuid.UUID) error {
	var eDownload edownload.MediaDownload

	fieldsToUpdate := map[string]interface{}{
		eDownload.FieldName(&eDownload.DeletedAt): squirrel.Expr("CURRENT_TIMESTAMP"),
	}

	// Generate SQL query with upsert logic
	sqlQuery, args, err := squirrel.
		Update(eDownload.TableName()).
		SetMap(fieldsToUpdate).
		Where(squirrel.Eq{eDownload.FieldName(&eDownload.DownloadID): downloadID.String()}).
		PlaceholderFormat(squirrel.Dollar).
		ToSql()
	// If SQL generation failed — return an error
	if err != nil {
		return fmt.Errorf("failed to build SQL: %w", err)
	}

	// Execute the query
	err = dbexec.ExecContext(ctx, r.dbEntry, sqlQuery, args, r.retryOptions)
	if err != nil {
		return fmt.Errorf("failed to save mediaDownlaod: %v", err)
	}

	return nil
}

func (r *MediaDownloadRepository) HardDelete(ctx context.Context, downloadID uuid.UUID) error {
	var ent edownload.MediaDownload

	// Build DELETE query
	sqlBuilder := squirrel.
		Delete(ent.TableName()).
		Where(squirrel.Eq{ent.FieldName(&ent.DownloadID): downloadID.String()}).
		PlaceholderFormat(squirrel.Dollar)

	// Generate SQL and args
	sqlStr, args, err := sqlBuilder.ToSql()
	if err != nil {
		return fmt.Errorf("error generating SQL: %v", err)
	}

	// Execute the query
	err = dbexec.ExecContext(ctx, r.dbEntry, sqlStr, args, r.retryOptions)
	if err != nil {
		return fmt.Errorf("failed to delete mediaDownload: %v", err)
	}

	return nil
}

func (r *MediaDownloadRepository) Restore(ctx context.Context, downloadID uuid.UUID) error {
	var eDownload edownload.MediaDownload

	fieldsToUpdate := map[string]any{
		eDownload.FieldName(&eDownload.DeletedAt): nil,
	}

	sqlWhere := squirrel.And{
		squirrel.Eq{eDownload.FieldName(&eDownload.DownloadID): downloadID.String()},
		squirrel.NotEq{eDownload.FieldName(&eDownload.DeletedAt): nil},
	}

	// Generate SQL query with upsert logic
	sqlQuery, args, err := squirrel.
		Update(eDownload.TableName()).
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
		return fmt.Errorf("failed to save mediaDownload: %v", err)
	}

	return nil
}

func (r *MediaDownloadRepository) FindByDownloadID(ctx context.Context, downloadID uuid.UUID) (*ddownload.MediaDownload, error) {
	var eDownload edownload.MediaDownload
	return r.findByUniqueField(ctx, eDownload.FieldName(&eDownload.DownloadID), downloadID.String())
}

func (r *MediaDownloadRepository) FindByDownloadCode(ctx context.Context, downloadCode string) (*ddownload.MediaDownload, error) {
	var eDownload edownload.MediaDownload
	return r.findByUniqueField(ctx, eDownload.FieldName(&eDownload.DownloadCode), downloadCode)
}

func (r *MediaDownloadRepository) findByUniqueField(ctx context.Context, fieldName, value string) (*ddownload.MediaDownload, error) {
	var (
		eDownload       edownload.MediaDownload
		eDownloadTask   edownload.DownloadTask
		eProcessingTask edownload.MediaProcessingTask

		aliasDownloads       = "f"
		aliasDownloadTasks   = "dt"
		aliasProcessingTasks = "pt"
	)

	selectFields := eDownload.QueryFieldsWithAlias(aliasDownloads)
	selectFields = append(selectFields, eDownloadTask.QueryFieldsWithAlias(aliasDownloadTasks)...)
	selectFields = append(selectFields, eProcessingTask.QueryFieldsWithAlias(aliasProcessingTasks)...)

	sqlWhere := squirrel.And{}
	sqlWhere = append(sqlWhere, squirrel.Eq{eDownload.FieldName(fieldName, aliasDownloads): value})

	if !r.queryOptions.includeDeleted {
		sqlWhere = append(sqlWhere, squirrel.Eq{eDownload.FieldName(&eDownload.DeletedAt, aliasDownloads): nil})
	}

	for name, filter := range r.queryOptions.Filters {
		if name != "" {
			sqlWhere = append(sqlWhere, filter.PrepareForSql().SqlConditionWithAlias(aliasDownloads))
		}
	}

	sqlQuery, args, err := squirrel.Select(selectFields...).
		From(eDownload.TableName() + " AS " + aliasDownloads).
		LeftJoin(
			eDownloadTask.TableName() + " AS " + aliasDownloadTasks +
				" ON " + aliasDownloadTasks + "." + eDownloadTask.FieldName(&eDownloadTask.DownloadID) +
				" = " + aliasDownloads + "." + eDownload.FieldName(&eDownload.DownloadID),
		).
		LeftJoin(
			eProcessingTask.TableName() + " AS " + aliasProcessingTasks +
				" ON " + aliasProcessingTasks + "." + eProcessingTask.FieldName(&eProcessingTask.DownloadID) +
				" = " + aliasDownloads + "." + eDownload.FieldName(&eDownload.DownloadID),
		).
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

		fieldPointers := eDownload.FieldPointers()
		fieldPointers = append(fieldPointers, eDownloadTask.FieldPointers()...)
		fieldPointers = append(fieldPointers, eProcessingTask.FieldPointers()...)

		// Scan result into entity
		err := row.Scan(fieldPointers...)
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
	download, err := r.mappers.MapDownloadEntityToDomain(&eDownload, &eDownloadTask, &eProcessingTask)
	if err != nil {
		return nil, err
	}

	return download, nil
}

func (r *MediaDownloadRepository) ExistsByDownloadID(ctx context.Context, downloadID uuid.UUID) (bool, error) {
	var eDownload edownload.MediaDownload
	return r.existsByUniqueField(ctx, eDownload.FieldName(&eDownload.DownloadID), downloadID.String())
}

func (r *MediaDownloadRepository) ExistsByDownloadCode(ctx context.Context, downloadCode string) (bool, error) {
	var eDownload edownload.MediaDownload
	return r.existsByUniqueField(ctx, eDownload.FieldName(&eDownload.DownloadCode), downloadCode)
}

func (r *MediaDownloadRepository) existsByUniqueField(ctx context.Context, fieldName, value string) (bool, error) {
	var eDownload edownload.MediaDownload

	sqlWhere := squirrel.And{}

	sqlWhere = append(sqlWhere, squirrel.Eq{eDownload.FieldName(fieldName): value})

	for name, filter := range r.queryOptions.Filters {
		if name != "" {
			sqlWhere = append(sqlWhere, filter.PrepareForSql().SqlCondition())
		}
	}

	sqlQuery, args, err := squirrel.Select("1").
		From(eDownload.TableName()).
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
	err = db.QueryRowContext(ctx, sqlQuery, args...).Scan(&exists)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

func (r *MediaDownloadRepository) iterateAll(
	ctx context.Context,
	fn func(*ddownload.MediaDownload) error,
) error {
	var (
		eDownload       edownload.MediaDownload
		eDownloadTask   edownload.DownloadTask
		eProcessingTask edownload.MediaProcessingTask

		aliasDownloads       = "f"
		aliasDownloadTasks   = "dt"
		aliasProcessingTasks = "pt"
	)

	selectFields := eDownload.QueryFieldsWithAlias(aliasDownloads)
	selectFields = append(selectFields, eDownloadTask.QueryFieldsWithAlias(aliasDownloadTasks)...)
	selectFields = append(selectFields, eProcessingTask.QueryFieldsWithAlias(aliasProcessingTasks)...)

	var conditions = squirrel.And{}
	if len(r.queryOptions.statuses) > 0 {
		statusStrings := r.downloadStatusesToStrings(r.queryOptions.statuses)
		conditions = append(conditions, squirrel.Eq{
			eDownload.FieldName(&eDownload.Status, aliasDownloads): statusStrings,
		})
	}

	if len(r.queryOptions.downloadIDs) > 0 {
		downloadIDs := make([]string, 0, len(r.queryOptions.downloadIDs))
		for _, id := range r.queryOptions.downloadIDs {
			downloadIDs = append(downloadIDs, id.String())
		}

		conditions = append(conditions, squirrel.Eq{
			eDownload.FieldName(&eDownload.DownloadID, aliasDownloads): downloadIDs,
		})
	}

	for name, filter := range r.queryOptions.Filters {
		switch name {
		case "":
			continue
		case eDownload.FieldName(&eDownload.UserID):
			userID, ok := filter.Condition().Value().(uuid.UUID)
			if !ok {
				return fmt.Errorf("expected uuid.UUID, got %T", filter.Condition().Value())
			}
			conditions = append(conditions, squirrel.Eq{eDownload.FieldName(&eDownload.UserID, aliasDownloads): userID.String()})
		default:
			conditions = append(conditions, filter.PrepareForSql().SqlConditionWithAlias(aliasDownloads))
		}
	}

	if r.queryOptions.Visibility != nil {
		queryVisibility := *r.queryOptions.Visibility
		if queryVisibility > dtypes.QueryMediaVisibilityAll {
			sqlOr := squirrel.Or{
				squirrel.Eq{eDownload.FieldName(&eDownload.UserID, aliasDownloads): nil},
				squirrel.Eq{eDownload.FieldName(&eDownload.UserID, aliasDownloads): uuid.Nil().String()},
				squirrel.Eq{eDownload.FieldName(&eDownload.Visibility, aliasDownloads): dtypes.MediaVisibilityPublic.String()},
			}

			if queryVisibility == dtypes.QueryMediaVisibilityAuthenticated {
				sqlOr = append(sqlOr, squirrel.Eq{eDownload.FieldName(&eDownload.Visibility): dtypes.MediaVisibilityAuthenticated.String()})
			}

			if r.queryOptions.VisibilityUserID != nil {
				sqlOr = append(sqlOr, squirrel.Eq{eDownload.FieldName(&eDownload.UserID): r.queryOptions.VisibilityUserID.String()})
			}

			conditions = append(conditions, sqlOr)
		}
	}

	if r.queryOptions.partialHash != nil {
		fieldName := eDownload.FieldName(&eDownload.PartialHash, aliasDownloads)
		if *r.queryOptions.partialHash == nil {
			conditions = append(conditions, squirrel.Expr(fieldName+" IS NULL"))
		} else {
			conditions = append(conditions, squirrel.Eq{fieldName: **r.queryOptions.partialHash})
		}
	}

	if !r.queryOptions.includeDeleted {
		conditions = append(conditions, squirrel.Eq{eDownload.FieldName(&eDownload.DeletedAt, aliasDownloads): nil})
	}

	orderBys := r.queryOptions.OrderBys
	if len(orderBys) == 0 {
		orderBys = dbutils.SortBy(eDownload.FieldName(&eDownload.CreatedAt), dbutils.OrderDescending).List()
	}
	orderBys = orderBys.WithAlias(aliasDownloads)

	sqlWhere := conditions

	qb := squirrel.Select(selectFields...).
		From(eDownload.TableName() + " AS " + aliasDownloads).
		Where(sqlWhere).
		OrderBy(orderBys.Query()).
		LeftJoin(
			eDownloadTask.TableName() + " AS " + aliasDownloadTasks +
				" ON " + eDownloadTask.FieldName(&eDownloadTask.DownloadID, aliasDownloadTasks) +
				" = " + eDownload.FieldName(&eDownload.DownloadID, aliasDownloads),
		).
		LeftJoin(
			eProcessingTask.TableName() + " AS " + aliasProcessingTasks +
				" ON " + eProcessingTask.FieldName(&eProcessingTask.DownloadID, aliasProcessingTasks) +
				" = " + eDownload.FieldName(&eDownload.DownloadID, aliasDownloads),
		).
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
		fieldPointers := eDownload.FieldPointers()
		fieldPointers = append(fieldPointers, eDownloadTask.FieldPointers()...)
		fieldPointers = append(fieldPointers, eProcessingTask.FieldPointers()...)

		for rows.Next() {
			err := rows.Scan(fieldPointers...)
			if err != nil {
				return err
			}

			download, err := r.mappers.MapDownloadEntityToDomain(&eDownload, &eDownloadTask, &eProcessingTask)
			if err != nil {
				return err
			}

			err = fn(download)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func (r *MediaDownloadRepository) IterateAll(ctx context.Context, fn func(*ddownload.MediaDownload) error) error {
	return r.iterateAll(ctx, fn)
}

func (r *MediaDownloadRepository) IterateByIDs(ctx context.Context, ids []uuid.UUID, fn func(*ddownload.MediaDownload) error) error {
	r.queryOptions.downloadIDs = ids
	return r.iterateAll(ctx, fn)
}

func (r *MediaDownloadRepository) GetByIDs(ctx context.Context, ids []uuid.UUID) ([]*ddownload.MediaDownload, error) {
	downloads := make([]*ddownload.MediaDownload, 0)

	err := r.IterateByIDs(ctx, ids,
		func(download *ddownload.MediaDownload) error {
			downloads = append(downloads, download)
			return nil
		})
	if err != nil {
		return nil, err
	}

	downloadsByID := make(map[uuid.UUID]*ddownload.MediaDownload, len(downloads))
	for _, download := range downloads {
		downloadsByID[download.DownloadID] = download
	}

	downloadsSorted := make([]*ddownload.MediaDownload, 0, len(downloads))
	for _, id := range ids {
		download, exists := downloadsByID[id]
		if !exists {
			continue
		}
		downloadsSorted = append(downloadsSorted, download)
	}

	return downloadsSorted, nil
}

func (r *MediaDownloadRepository) GetAllFileNames(ctx context.Context, includeDeleted bool) (map[string]struct{}, error) {
	names := make(map[string]struct{})
	r.IterateFileNames(ctx, includeDeleted, func(name string) error {
		names[name] = struct{}{}
		return nil
	})
	return names, nil
}

func (r *MediaDownloadRepository) IterateFileNames(ctx context.Context, includeDeleted bool, fn func(string) error) error {
	var eDownload edownload.MediaDownload

	sqlWhere := squirrel.And{}

	if !includeDeleted {
		sqlWhere = append(sqlWhere, squirrel.Eq{eDownload.FieldName(&eDownload.DeletedAt): nil})
	}

	for name, filter := range r.queryOptions.Filters {
		switch name {
		case "":
			continue
		default:
			sqlWhere = append(sqlWhere, filter.PrepareForSql().SqlCondition())
		}
	}

	sqlQuery, args, err := squirrel.Select(eDownload.FieldName(&eDownload.FileName)).
		From(eDownload.TableName()).
		Where(sqlWhere).
		PlaceholderFormat(squirrel.Dollar).
		ToSql()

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

	for rows.Next() {
		var fileName string
		err = rows.Scan(&fileName)
		if err != nil {
			return err
		}

		if fileName == "" {
			continue
		}

		if err := fn(fileName); err != nil {
			return err
		}
	}

	return nil
}

func (r *MediaDownloadRepository) GetByStatus(ctx context.Context, status dtypes.MediaDownloadStatus) ([]*ddownload.MediaDownload, error) {
	return r.GetByStatuses(ctx, []dtypes.MediaDownloadStatus{status})
}

func (r *MediaDownloadRepository) GetByStatuses(ctx context.Context, statuses []dtypes.MediaDownloadStatus) ([]*ddownload.MediaDownload, error) {
	var downloads = make([]*ddownload.MediaDownload, 0)

	r.queryOptions.statuses = statuses
	r.queryOptions.includeDeleted = false

	err := r.iterateAll(
		ctx,
		func(f *ddownload.MediaDownload) error {
			downloads = append(downloads, f)
			return nil
		})
	if err != nil {
		return nil, err
	}

	return downloads, nil
}

func (r *MediaDownloadRepository) GetByPartialHash(ctx context.Context, hash string) ([]*ddownload.MediaDownload, error) {
	var (
		h         = &hash
		downloads = make([]*ddownload.MediaDownload, 0)
	)

	r.queryOptions.statuses = []dtypes.MediaDownloadStatus{dtypes.MediaDownloadStatusDone}
	r.queryOptions.partialHash = &h
	r.queryOptions.includeDeleted = false

	err := r.iterateAll(
		ctx,
		func(f *ddownload.MediaDownload) error {
			downloads = append(downloads, f)
			return nil
		})
	if err != nil {
		return nil, err
	}

	return downloads, nil
}

func (r *MediaDownloadRepository) GetWithoutPartialHash(ctx context.Context) ([]*ddownload.MediaDownload, error) {
	var (
		h         *string
		downloads = make([]*ddownload.MediaDownload, 0)
		eDownload edownload.MediaDownload
	)

	r.queryOptions.partialHash = &h
	r.queryOptions.includeDeleted = false
	r.queryOptions.OrderBys = dbutils.SortBy(
		eDownload.FieldName(&eDownload.CreatedAt),
		dbutils.OrderAscending,
	).List()

	err := r.iterateAll(
		ctx,
		func(f *ddownload.MediaDownload) error {
			downloads = append(downloads, f)
			return nil
		})
	if err != nil {
		return nil, err
	}

	return downloads, nil
}

func (r *MediaDownloadRepository) GetDuplicateHashes(ctx context.Context, scope dtypes.UniquenessScope) ([]ddownload.DuplicateHashRow, error) {
	var eDownload edownload.MediaDownload

	sqlWhere := squirrel.And{
		squirrel.Expr(eDownload.FieldName(&eDownload.PartialHash) + " IS NOT NULL"),
		squirrel.NotEq{eDownload.FieldName(&eDownload.FileName): ""},
		squirrel.Eq{
			eDownload.FieldName(&eDownload.Status):    dtypes.MediaDownloadStatusDone.String(),
			eDownload.FieldName(&eDownload.DeletedAt): nil,
		},
	}

	for name, filter := range r.queryOptions.Filters {
		switch name {
		case "":
			continue
		default:
			sqlWhere = append(sqlWhere, filter.PrepareForSql().SqlCondition())
		}
	}

	fields := make([]string, 0, 2)
	groupByFields := make([]string, 0, 2)

	fields = append(fields, eDownload.FieldName(&eDownload.PartialHash))
	groupByFields = append(groupByFields, eDownload.FieldName(&eDownload.PartialHash))

	if scope == dtypes.UniquenessScopePerUser {
		fields = append(fields, eDownload.FieldName(&eDownload.UserID))
		groupByFields = append(groupByFields, eDownload.FieldName(&eDownload.UserID))
	} else {
		fields = append(fields, "NULL AS "+eDownload.FieldName(&eDownload.UserID))
	}

	// SELECT partial_hash
	// FROM media_downloads
	// WHERE partial_hash IS NOT NULL
	// GROUP BY partial_hash
	// HAVING COUNT(*) > 1;
	sqlQuery, args, err := squirrel.Select(fields...).
		From(eDownload.TableName()).
		Where(sqlWhere).
		GroupBy(groupByFields...).
		Having("COUNT(*) > 1").
		PlaceholderFormat(squirrel.Dollar).
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("error generating SQL: %v", err)
	}

	var hashRows []ddownload.DuplicateHashRow

	// Execute the query
	db := dbexec.Resolve(ctx, r.dbEntry)
	rows, err := db.QueryContext(ctx, sqlQuery, args...)
	if err != nil {
		if err == sql.ErrNoRows {
			return hashRows, nil
		}
		return nil, err
	}
	defer rows.Close()

	if rows != nil {
		for rows.Next() {
			var (
				hashRow ddownload.DuplicateHashRow
				userID  sql.NullString
			)
			err := rows.Scan(&hashRow.Hash, &userID)
			if err != nil {
				continue
			}
			if userID.Valid {
				uid, err := uuid.Parse(userID.String)
				if err != nil {
					return nil, err
				}
				hashRow.UserID = &uid
			}
			hashRows = append(hashRows, hashRow)
		}
	}

	return hashRows, nil
}

func (r *MediaDownloadRepository) GetDeleted(ctx context.Context, from, to *time.Time) ([]*ddownload.MediaDownload, error) {
	var eDownload edownload.MediaDownload

	sqlWhere := squirrel.And{
		squirrel.NotEq{eDownload.FieldName(&eDownload.DeletedAt): nil},
	}

	for name, filter := range r.queryOptions.Filters {
		switch name {
		case "":
			continue
		default:
			sqlWhere = append(sqlWhere, filter.PrepareForSql().SqlCondition())
		}
	}

	if from != nil {
		sqlWhere = append(sqlWhere, squirrel.GtOrEq{
			eDownload.FieldName(&eDownload.DeletedAt): *from,
		})
	}

	if to != nil {
		sqlWhere = append(sqlWhere, squirrel.LtOrEq{
			eDownload.FieldName(&eDownload.DeletedAt): *to,
		})
	}

	orderBys := r.queryOptions.OrderBys
	if len(orderBys) == 0 {
		orderBys = dbutils.SortBy(
			eDownload.FieldName(&eDownload.DeletedAt),
			dbutils.OrderAscending,
		).List()
	}

	sqlQuery, args, err := squirrel.Select(eDownload.QueryFields()...).
		From(eDownload.TableName()).
		Where(sqlWhere).
		OrderBy(orderBys.Query()).
		PlaceholderFormat(squirrel.Dollar).
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("error generating SQL: %v", err)
	}

	var downloads []*ddownload.MediaDownload

	// Execute the query
	db := dbexec.Resolve(ctx, r.dbEntry)
	rows, err := db.QueryContext(ctx, sqlQuery, args...)
	if err != nil {
		if err == sql.ErrNoRows {
			return downloads, nil
		}
		return nil, err
	}
	defer rows.Close()

	if rows != nil {
		downloads, err = r.mappers.MapRowsToDownloads(rows)
		if err != nil {
			return nil, err
		}
	}

	return downloads, nil
}

func (r *MediaDownloadRepository) GetAllIDs(ctx context.Context) ([]uuid.UUID, error) {
	var eDownload edownload.MediaDownload

	var sqlWhere = squirrel.And{}
	if len(r.queryOptions.statuses) > 0 {
		statusStrings := r.downloadStatusesToStrings(r.queryOptions.statuses)
		sqlWhere = append(sqlWhere, squirrel.Eq{
			eDownload.FieldName(&eDownload.Status): statusStrings,
		})
	}

	for name, filter := range r.queryOptions.Filters {
		switch name {
		case "":
			continue
		case eDownload.FieldName(&eDownload.UserID):
			userID, ok := filter.Condition().Value().(uuid.UUID)
			if !ok {
				return nil, fmt.Errorf("expected uuid.UUID, got %T", filter.Condition().Value())
			}
			sqlWhere = append(sqlWhere, squirrel.Eq{eDownload.FieldName(&eDownload.UserID): userID.String()})
		default:
			sqlWhere = append(sqlWhere, filter.PrepareForSql().SqlCondition())
		}
	}

	if r.queryOptions.partialHash != nil {
		fieldName := eDownload.FieldName(&eDownload.PartialHash)
		if *r.queryOptions.partialHash == nil {
			sqlWhere = append(sqlWhere, squirrel.Expr(fieldName+" IS NULL"))
		} else {
			sqlWhere = append(sqlWhere, squirrel.Eq{fieldName: **r.queryOptions.partialHash})
		}
	}

	if !r.queryOptions.includeDeleted {
		sqlWhere = append(sqlWhere, squirrel.Eq{eDownload.FieldName(&eDownload.DeletedAt): nil})
	}

	orderBys := r.queryOptions.OrderBys
	if len(orderBys) == 0 {
		orderBys = dbutils.SortBy(eDownload.FieldName(&eDownload.CreatedAt), dbutils.OrderDescending).List()
	}

	qb := squirrel.Select(eDownload.FieldName(&eDownload.DownloadID)).
		From(eDownload.TableName()).
		Where(sqlWhere).
		OrderBy(orderBys.Query()).
		PlaceholderFormat(squirrel.Dollar)

	if r.queryOptions.Limit != nil && *r.queryOptions.Limit > 0 {
		qb = qb.Limit(*r.queryOptions.Limit)
	}

	sqlQuery, args, err := qb.ToSql()
	if err != nil {
		return nil, fmt.Errorf("error generating SQL: %v", err)
	}

	// Execute the query
	db := dbexec.Resolve(ctx, r.dbEntry)
	rows, err := db.QueryContext(ctx, sqlQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []uuid.UUID

	if rows != nil {
		var downloadID uuid.UUID

		for rows.Next() {
			err := rows.Scan(&downloadID)
			if err != nil {
				return nil, err
			}

			ids = append(ids, downloadID)
		}
	}

	return ids, nil
}

func (r *MediaDownloadRepository) Tx(ctx context.Context, fn func(ctx context.Context) error) error {
	return dbexec.Tx(ctx, r.dbEntry, fn)
}

func (r *MediaDownloadRepository) TxIndependent(ctx context.Context, fn func(ctx context.Context) error) error {
	return dbexec.TxIndependent(ctx, r.dbEntry, fn)
}
