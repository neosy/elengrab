package edownload

import (
	"database/sql"

	"github.com/neosy/elengrab/internal/pkg/dbentity"
	tablenames "github.com/neosy/elengrab/internal/repository/sqlite/download/table_names"
)

type DownloadTask struct {
	dbentity.BaseEntity[DownloadTask]
	TaskID     sql.NullString `db:"task_id"`
	DownloadID sql.NullString `db:"download_id"`

	// ID of the user who initiated the download
	UserID sql.NullString `db:"user_id" pfield:"userID"`

	Status   sql.NullString `db:"task_status"`
	MediaUrl sql.NullString `db:"media_url"`

	// Thumbnail URL
	ThumbnailURL sql.NullString `db:"thumbnail_url"`

	Options   sql.NullString `db:"options"`
	WorkerID  sql.NullInt64  `db:"worker_id"`
	JobID     sql.NullString `db:"job_id"`
	CreatedAt sql.NullTime   `db:"created_at" insert:"false"`
	UpdatedAt sql.NullTime   `db:"updated_at" sqlexpr:"CURRENT_TIMESTAMP"`
}

// TableName returns the table name
func (e *DownloadTask) TableName() string {
	return tablenames.DownloadTasks
}

// FieldName returns the field name from the SQL tag using a structure field name or pointer,
// optionally prefixed with a table alias.
//
// Examples:
//
//	var entity <TableEntity>
//	entity.FieldName("created_at", "")              // "created_at"
//	entity.FieldName(&entity.CreatedAt, "")         // "created_at"
//	entity.FieldName(&entity.CreatedAt, "users")    // "users.created_at"
func (e *DownloadTask) FieldName(field any, alias ...string) string {
	return e.BaseEntity.FieldName(e, field, alias...)
}

// InsertValues returns values for fields included in insert operations.
// Fields with the `insert:"false"` tag are excluded.
func (e *DownloadTask) InsertValues() []any {
	return e.BaseEntity.InsertValues(e)
}

// FieldPointers returns a slice of pointers to all exported fields of the given struct.
func (e *DownloadTask) FieldPointers() []any {
	ptrs, _ := e.BaseEntity.FieldPointers(e)
	return ptrs
}
