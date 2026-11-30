package dto

import (
	"uuid"

	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

type CreateDownloadRequest struct {
	// Unique file identifier (UUID)
	DownloadID uuid.UUID

	// Associated user identifier (UUID)
	UserID uuid.UUID

	// Source of the media record: a remote URL or a file uploaded by the user
	SourceType dtypes.MediaDownloadSourceType

	// Media URL
	MediaURL string

	// Media title
	MediaTitle string

	// Original file name
	FileNameNoExt string

	// Visibility access level for media (public or private)
	Visibility dtypes.MediaVisibility

	// External thumbnail URL
	ExternalThumbnailURL string
}
