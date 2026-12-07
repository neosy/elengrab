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

	// Exponential moving average speed bytes per second
	SpeedEMABytesPerSec int64
}
