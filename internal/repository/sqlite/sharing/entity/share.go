package esharing

import (
	"time"

	"uuid"

	"github.com/neosy/elengrab/internal/pkg/dbentity"
	tablenames "github.com/neosy/elengrab/internal/repository/sqlite/sharing/table_names"
)

type Share struct {
	dbentity.BaseEntity[Share]

	// Unique share identifier.
	ShareID uuid.UUID `db:"share_id"`

	// Unique identifier of the link in the Link service.
	LinkID uuid.UUID `db:"link_id"`

	// Type of the shared resource (e.g. download, playlist).
	ResourceType string `db:"resource_type" pfield:"resourceType"`

	// Identifier of the shared resource.
	ResourceID uuid.UUID `db:"resource_id" pfield:"resourceId"`

	// Indicates whether the share uses a short link.
	IsShort bool `db:"is_short"`

	// Indicates whether the share code is generated deterministically.
	IsDeterministic bool `db:"is_deterministic"`

	// ID of the user who created the share.
	OwnerID *uuid.UUID `db:"owner_id"`

	// Share creation timestamp (Unix timestamp).
	CreatedAt time.Time `db:"created_at" insert:"false" pfield:"createdAt"`

	// Timestamp when the record was last updated
	UpdatedAt time.Time `db:"updated_at" sqlexpr:"CURRENT_TIMESTAMP"`
}

var shareMeta dbentity.EntityMetadata

func init() {
	shareMeta = dbentity.NewEntityMetadata(Share{}.BaseEntity)
}

// TableName returns the table name
func (e *Share) TableName() string {
	return tablenames.Shares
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
func (e *Share) FieldName(field any, alias ...string) string {
	return e.BaseEntity.FieldName(e, field, alias...)
}

// FieldPointers returns a slice of pointers to all exported fields of the given struct.
func (e *Share) FieldPointers() []any {
	ptrs, _ := e.BaseEntity.FieldPointers(e)
	return ptrs
}

// FieldPointer returns a pointer to the field of the given struct specified by tag.
func (e *Share) FieldPointer(fieldName string) any {
	ptr, _ := e.BaseEntity.FieldPointer(e, fieldName)
	return ptr
}

// PaginateFieldNameFromPointer returns the field name with alias from the pagination tag.
// Example:
//
//	var ent <TableEntity>
//	fieldName := ent.PaginateFieldName(&view.SomeField)
func (e *Share) PaginateFieldNameFromPointer(fieldPtr any) string {
	return e.BaseEntity.PaginateFieldNameFromPointer(e, fieldPtr)
}

// InsertFields returns fields included in insert operations.
// Fields with the `insert:"false"` tag are excluded.
func (e *Share) InsertFields() []string {
	return shareMeta.InsertFields()
}

// QueryFields returns a list of fields that will be used for queries
func (e *Share) QueryFields() []string {
	return shareMeta.QueryFields()
}

// QueryFieldsWithAlias returns a list of fields with alias that will be used for queries
func (e *Share) QueryFieldsWithAlias(alias string) []string {
	return e.BaseEntity.FieldsWithAlias(e.QueryFields(), alias)
}

// PaginationFieldNames returns a map from pagination field names to their corresponding database column names.
// It uses the `pfield` tag to determine the pagination field names.
func (e *Share) PaginationFieldNames() map[string]string {
	return shareMeta.PaginationFieldNames()
}

// InsertValues returns values for fields included in insert operations.
// Fields with the `insert:"false"` tag are excluded.
func (e *Share) InsertValues() []any {
	return e.BaseEntity.InsertValues(e)
}

// FieldValues returns a map of field names to their corresponding values
func (e *Share) InsertFieldValues() map[string]any {
	return e.FieldValues(e.InsertFields(), e.InsertValues())
}
