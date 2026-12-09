package edownload

import (
	"time"

	"uuid"

	"github.com/neosy/elengrab/internal/pkg/dbentity"
	tablenames "github.com/neosy/elengrab/internal/repository/sqlite/download/table_names"
)

type MediaDownload struct {
	dbentity.BaseEntity[MediaDownload]

	// Unique media download identifier (UUID)
	DownloadID uuid.UUID `db:"download_id"`

	// Unique short download code
	DownloadCode string `db:"download_code"`

	// ID of the user who initiated the download
	UserID *uuid.UUID `db:"user_id" pfield:"userID"`

	// Source of the media record: a remote URL or a file uploaded by the user
	SourceType string `db:"source_type"`

	Status                   string     `db:"file_status"`
	MediaURL                 *string    `db:"media_url"`
	MediaTitleOriginal       string     `db:"media_title_original"`
	MediaTitle               string     `db:"media_title"`
	MediaDescriptionOriginal *string    `db:"media_description_original"`
	MediaDescription         *string    `db:"media_description"`
	ChannelID                *string    `db:"channel_id"`
	FileNameNoExt            string     `db:"file_name"`
	FileExtNoDot             string     `db:"ext"`
	FileName                 string     `db:"full_name"`
	FileSize                 *int64     `db:"file_size"`
	PartialHash              *string    `db:"partial_hash"`
	SafeReadableFileName     string     `db:"safe_readable_full_name"`
	MediaInfo                *string    `db:"media_info"`
	ErrorMessage             *string    `db:"error_message"`
	Visibility               string     `db:"visibility"`
	DownloadedAt             *string    `db:"downloaded_at"`
	CreatedAt                time.Time  `db:"created_at" insert:"false" pfield:"createdAt"`
	UpdatedAt                time.Time  `db:"updated_at" sqlexpr:"CURRENT_TIMESTAMP"`
	DeletedAt                *time.Time `db:"deleted_at" insert:"false"`
}

var mediaDownloadMeta dbentity.EntityMetadata

func init() {
	mediaDownloadMeta = dbentity.NewEntityMetadata(MediaDownload{}.BaseEntity)
}

// TableName returns the table name
func (e *MediaDownload) TableName() string {
	return tablenames.Files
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
func (e *MediaDownload) FieldName(field any, alias ...string) string {
	return e.BaseEntity.FieldName(e, field, alias...)
}

// FieldPointers returns a slice of pointers to all exported fields of the given struct.
func (e *MediaDownload) FieldPointers() []any {
	ptrs, _ := e.BaseEntity.FieldPointers(e)
	return ptrs
}

// FieldPointer returns a pointer to the field of the given struct specified by tag.
func (e *MediaDownload) FieldPointer(fieldName string) any {
	ptr, _ := e.BaseEntity.FieldPointer(e, fieldName)
	return ptr
}

// PaginateFieldNameFromPointer returns the field name with alias from the pagination tag.
// Example:
//
//	var ent <TableEntity>
//	fieldName := ent.PaginateFieldName(&view.SomeField)
func (e *MediaDownload) PaginateFieldNameFromPointer(fieldPtr any) string {
	return e.BaseEntity.PaginateFieldNameFromPointer(e, fieldPtr)
}

// InsertFields returns fields included in insert operations.
// Fields with the `insert:"false"` tag are excluded.
func (e *MediaDownload) InsertFields() []string {
	return mediaDownloadMeta.InsertFields()
}

// QueryFields returns a list of fields that will be used for queries
func (e *MediaDownload) QueryFields() []string {
	return mediaDownloadMeta.QueryFields()
}

// QueryFieldsWithAlias returns a list of fields with alias that will be used for queries
func (e *MediaDownload) QueryFieldsWithAlias(alias string) []string {
	return e.BaseEntity.FieldsWithAlias(e.QueryFields(), alias)
}

// InsertValues returns values for fields included in insert operations.
// Fields with the `insert:"false"` tag are excluded.
func (e *MediaDownload) InsertValues() []any {
	return e.BaseEntity.InsertValues(e)
}

// FieldValues returns a map of field names to their corresponding values
func (e *MediaDownload) InsertFieldValues() map[string]any {
	return e.FieldValues(e.InsertFields(), e.InsertValues())
}
