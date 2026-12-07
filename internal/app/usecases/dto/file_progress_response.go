package dto

import (
	"uuid"
)

type MediaDownloadProgressResponse struct {
	DownloadID uuid.UUID

	// Progress percentage
	Percent int

	// ETA Seconds remaining
	ETASeconds *int

	// Speed bytes per second
	SpeedBytesPerSec int64
}
