package pservices

import (
	dconsts "github.com/neosy/elengrab/internal/domain/consts"
	ddownload "github.com/neosy/elengrab/internal/domain/download"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

// DownloadOptions defines optional parameters for a download operation.
type DownloadOptions struct {
	// Type of content to download (video, audio, or both)
	FormatType dtypes.FormatType

	// Video format (orig, mp4)
	VideoFormat dtypes.VideoFormat

	// Video codec (best, h264, ...)
	VideoCodec dtypes.VideoCodec

	// Video resolution (best, 4k, 2k, 1080p, 720p, ...)
	VideoResolution dtypes.VideoResolution

	// Audio format (orig, mp3)
	AudioFormat dtypes.AudioFormat

	// Custom file name for the downloaded content
	UniqueFileNameNoExt *string

	// Desired video quality
	VideoQuality *string

	// Desired audio quality
	AudioQuality *string

	// DownloadChannelImage indicates whether to download the channel's avatar
	DownloadChannelImage bool

	// Media storage options
	MediaStorage dtypes.MediaStorageOptions
}

// NewDefaultDownloadOptions creates a DownloadOptions struct with default values.
func NewDefaultDownloadOptions() *DownloadOptions {
	return &DownloadOptions{
		DownloadChannelImage: dconsts.DefaultDownloadChannelImage,
	}
}

func (o *DownloadOptions) InitFromDomainOptions(opt ddownload.DownloadOptions) {
	o.FormatType = opt.FormatType
	o.VideoFormat = opt.VideoFormat
	o.VideoCodec = opt.VideoCodec
	o.VideoResolution = opt.VideoResolution
	o.AudioFormat = opt.AudioFormat
	o.VideoQuality = opt.VideoQuality
	o.AudioQuality = opt.AudioQuality

}
