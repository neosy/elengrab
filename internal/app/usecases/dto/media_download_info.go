package dto

import (
	"fmt"
	"math"
	"time"

	"uuid"

	"github.com/neosy/elengrab/internal/app/usecases/consts"
	"github.com/neosy/elengrab/internal/app/usecases/types"
	"github.com/neosy/elengrab/internal/app/utils/hash"
	hostdetect "github.com/neosy/elengrab/internal/app/utils/host_detect"
	dauth "github.com/neosy/elengrab/internal/domain/auth"
	ddownload "github.com/neosy/elengrab/internal/domain/download"
	dmedia "github.com/neosy/elengrab/internal/domain/media"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
	ierrors "github.com/neosy/elengrab/internal/errors"
	"github.com/neosy/elengrab/internal/pkg/humanize"
	"github.com/neosy/elengrab/internal/pkg/stringx"
)

type MediaDownloadInfo struct {
	DownloadID    uuid.UUID
	SourceType    dtypes.MediaDownloadSourceType
	Status        dtypes.MediaDownloadStatus
	WorkingStatus types.WorkingStatus

	Channel      *dmedia.Channel
	ChannelTitle string

	MediaURL         string
	MediaTitle       string
	MediaDescription string

	ExternalThumbnailURL string

	HasSiteIcon        bool
	ThumbnalIsPortrait bool

	CreatedTimeAgo string

	ViewCount uint32

	UserLastWatchPosition time.Duration
	UserWatched           bool

	FileNameNoExt    string
	FileExtNoDot     string
	FileName         string
	FileSize         *int64
	SafeReadableName string
	StatusText       string
	Progress         *dtypes.DownloadProgress

	MediaInfo        *dtypes.MediaInfo
	MediaInfoText    string
	MediaInfoTooltip string

	UserID    uuid.UUID
	UserType  dtypes.UserType
	UserLogin string

	Visibility dtypes.MediaVisibility

	CreatedAt time.Time
	UpdatedAt time.Time

	HasEditAccess   bool
	HasDeleteAccess bool

	MediaDownload *ddownload.MediaDownload
}

func (downloadInfo *MediaDownloadInfo) IsYouTube() bool {
	if downloadInfo.MediaURL == "" {
		return false
	}

	return hostdetect.YouTube(downloadInfo.MediaURL)
}

func (downloadInfo *MediaDownloadInfo) ImageMetaHash(withValues ...any) string {
	values := []any{
		downloadInfo.DownloadID,
		downloadInfo.UpdatedAt,
		downloadInfo.Status.String(),
		downloadInfo.WorkingStatus.String(),
	}

	if downloadInfo.Channel != nil {
		values = append(values, downloadInfo.Channel.ExternalID)
		values = append(values, downloadInfo.Channel.Platform)
	}

	if downloadInfo.MediaInfo != nil {
		values = append(values, downloadInfo.MediaInfo.ThumbnailID)
		values = append(values, downloadInfo.MediaInfo.FrameThumbnailID)
	}

	if len(withValues) > 0 {
		values = append(values, withValues...)
	}

	return hash.MetaHashHex32(values)
}

func (info *MediaDownloadInfo) MediaDescriptionUI() string {
	description := stringx.SanitizeForMetaPreview(info.MediaDescription, 160, "...")

	if len(description) == 0 {
		description = info.MediaTitle + fmt.Sprintf(" [%s]", info.MediaInfoText)
	}

	return description
}

func (info *MediaDownloadInfo) IsReady() bool {
	return info.Status == dtypes.MediaDownloadStatusDone ||
		info.Status == dtypes.MediaDownloadStatusRefreshing
}

// IsUpload reports whether the media was uploaded by a user.
// It returns false if info or its MediaDownload is nil.
func (info *MediaDownloadInfo) IsUpload() bool {
	if info == nil {
		return false
	}
	return info.SourceType == dtypes.MediaDownloadSourceTypeUpload
}

// IsURLSource reports whether the media was downloaded from a URL.
// It returns false if info or its MediaDownload is nil.
func (info *MediaDownloadInfo) IsURLSource() bool {
	if info == nil {
		return false
	}
	return info.SourceType == dtypes.MediaDownloadSourceTypeURL
}

// WatchIndicatorEnabled reports whether the watch indicator
// is enabled for this media.
func (info *MediaDownloadInfo) WatchIndicatorEnabled() bool {
	if info.MediaInfo == nil {
		return false
	}

	// The watch start indicator is disabled for short videos.
	if info.MediaInfo.Duration() <= consts.MinDurationMediaWatchStartIndicator {
		return false
	}

	return true
}

// ShouldShowWatchStartIndicator reports whether the watch start indicator
// should be shown based on the user's current watch position.
func (info *MediaDownloadInfo) ShouldShowWatchStartIndicator() bool {
	if !info.WatchIndicatorEnabled() {
		return false
	}

	return info.UserLastWatchPosition >= consts.MediaWatchStartThreshold
}

func (info *MediaDownloadInfo) UserWatchPercent() float64 {
	if info.MediaInfo == nil || info.MediaInfo.Duration() <= 0 {
		return 0
	}
	return math.Round(float64(info.UserLastWatchPosition)/float64(info.MediaInfo.Duration())*100*100) / 100
}

func (info *MediaDownloadInfo) UserWatchDisplayPercent() float64 {
	if !info.ShouldShowWatchStartIndicator() {
		return 0
	}

	return info.UserWatchPercent()
}

func (info *MediaDownloadInfo) IsShort() bool {
	if info == nil || info.MediaInfo == nil {
		return false
	}

	return info.MediaInfo.IsShort()
}

func (info *MediaDownloadInfo) IsAudioOnly() bool {
	if info.MediaInfo == nil {
		return false
	}

	return info.MediaInfo.IsAudioOnly()
}

func (info *MediaDownloadInfo) ViewCountText() string {
	return fmt.Sprintf("%s views", humanize.CompactNumber(info.ViewCount))
}

// HasRegisteredUser returns true if the download is associated with a registered user.
func (info *MediaDownloadInfo) HasRegisteredUser() bool {
	return info != nil && dauth.IsRegisteredUserID(info.UserID)
}

func (info *MediaDownloadInfo) FileExt() string {
	if info.FileExtNoDot == "" {
		return ""
	}
	return "." + info.FileExtNoDot
}

func (info *MediaDownloadInfo) ValidateEditAccess() error {
	if !info.HasEditAccess {
		return ierrors.ErrAccessDenied
	}

	return nil
}
