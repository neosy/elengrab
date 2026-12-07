package pservices

import (
	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

const (
	speedEMAAlpha = 0.3
	speedEMABeta  = 1 - speedEMAAlpha
)

type DownloadResult struct {
	Error error

	MediaTitle       string
	MediaDescription *string

	// full path to the downloaded file
	FilePath string

	// file name
	FileNameNoExt string

	// file ext
	FileExtNoDot string

	// file name
	FileName string

	// file size (byte)
	Filesize *int64

	// Fast partial file hash (combined hash of multiple sampled blocks; not a full-file checksum)
	PartialHash *string

	// Channel
	Channel *dtypes.ChannelSource

	// MediaInfo holds media metadata.
	MediaInfo *MediaInfo

	// Thumbnail is the thumbnail image for the media, if available.
	Thumbnail *dtypes.ImageData

	// ThumbnailVideoFrame holds the best video frame extracted from the media file, if available.
	ThumbnailVideoFrame *dtypes.ImageData

	// Download progress
	Progress *dtypes.DownloadProgress
}

func (r *DownloadResult) ProgressChanged(before *DownloadResult) bool {
	return r.ProgressPercentChanged(before) || r.SpeedChanged(before)
}

func (r *DownloadResult) ProgressPercentChanged(before *DownloadResult) bool {
	if r == nil || before == nil || r == before {
		return false
	}

	return (r.Progress != nil && before.Progress == nil && r.Progress.Percent() > 0) ||
		(r.Progress != nil && before.Progress != nil &&
			int(r.Progress.Percent())-int(before.Progress.Percent()) > 1 &&
			int(r.Progress.Percent()) < 100)
}

func (r *DownloadResult) SpeedChanged(before *DownloadResult) bool {
	if r == nil || r.Progress == nil || before == nil || before.Progress == nil || r.Progress == before.Progress {
		return false
	}

	return r.Progress.SpeedBytesPerSec != before.Progress.SpeedBytesPerSec
}

func (r *DownloadResult) SpeedEMAChanged(before *DownloadResult) bool {
	if r == nil || r.Progress == nil || before == nil || before.Progress == nil || r.Progress == before.Progress {
		return false
	}

	return r.Progress.SpeedEMABytesPerSec != before.Progress.SpeedEMABytesPerSec
}

func (r *DownloadResult) MetadataChanged(before *DownloadResult) bool {
	if r == nil {
		return false
	}

	if before == nil {
		return true
	}

	isChanged := false

	isChanged = isChanged ||
		(r.Channel != nil && before.Channel == nil) ||
		(r.MediaTitle != before.MediaTitle) ||
		(r.MediaDescription != nil && before.MediaDescription == nil) ||
		(r.MediaDescription != nil && before.MediaDescription != nil && *r.MediaDescription != *before.MediaDescription) ||
		(r.Filesize != nil && before.Filesize == nil) ||
		(r.Filesize != nil && before.Filesize != nil && *r.Filesize != *before.Filesize) ||
		(r.MediaInfo != nil && before.MediaInfo == nil) ||
		(r.MediaInfo != nil && before.MediaInfo != nil && r.MediaInfo.Format != before.MediaInfo.Format) ||
		(r.Progress != nil && before.Progress == nil) ||
		(r.Progress != nil && before.Progress != nil &&
			int(r.Progress.Percent()) != int(before.Progress.Percent()) &&
			int(r.Progress.Percent()) >= 100) ||
		(r.Thumbnail != nil && before.Thumbnail == nil) ||
		(r.ThumbnailVideoFrame != nil && before.ThumbnailVideoFrame == nil)

	return isChanged
}

func (r *DownloadResult) CalcSpeedEMABytesPerSec(beforeResult *DownloadResult) int64 {
	if r == nil || r.Progress == nil {
		return 0
	}

	current := r.Progress.SpeedBytesPerSec
	before := int64(0)

	if beforeResult != nil && beforeResult.Progress != nil {
		before = beforeResult.Progress.SpeedEMABytesPerSec
	}

	if current == 0 {
		return before
	}

	if before == 0 {
		return current
	}

	return int64(speedEMAAlpha*float64(current) + speedEMABeta*float64(before))
}
