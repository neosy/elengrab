package dto

import (
	"time"

	dmedia "github.com/neosy/elengrab/internal/domain/media"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

type MediaDownloadInfoMappingData struct {
	UserType  dtypes.UserType
	UserLogin string

	SafeReadableFileName string

	ViewCount uint32

	UserLastWatchPosition time.Duration
	UserWatched           bool

	ExternalThumbnailURL string

	HasSiteIcon         bool
	ThumbnailIsPortrait bool

	Channel      *dmedia.Channel
	ChannelTitle string

	Progress *dtypes.DownloadProgress
}
