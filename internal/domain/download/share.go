package ddownload

import (
	"time"

	"uuid"

	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

type Share struct {
	// Unique share identifier.
	ShareID uuid.UUID

	// Unique identifier of the link in the Link service.
	LinkID uuid.UUID

	// Type of the shared resource (e.g. download, playlist).
	ResourceType dtypes.ShareResourceType

	// Identifier of the shared resource.
	ResourceID uuid.UUID

	// ID of the user who created the share.
	OwnerID *uuid.UUID

	// Share creation timestamp (Unix timestamp).
	CreatedAt time.Time

	// Timestamp when the record was last updated
	UpdatedAt time.Time

	// Record delete timestamp
	DeletedAt *time.Time
}
