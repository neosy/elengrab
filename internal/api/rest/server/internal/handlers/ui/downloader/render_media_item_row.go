package downloader

import (
	"html/template"

	"uuid"

	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/icons"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/paths"
	tkeys "github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/template_keys"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/helper"
	dltypes "github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/types"
	httppaths "github.com/neosy/elengrab/internal/api/rest/server/internal/paths"
	"github.com/neosy/elengrab/internal/app/usecases/dto"
	dauth "github.com/neosy/elengrab/internal/domain/auth"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
	"github.com/neosy/elengrab/internal/pkg/errorx"
	"github.com/neosy/elengrab/internal/pkg/humanize"
	"github.com/neosy/elengrab/internal/pkg/idcodec"
	"github.com/valyala/fasthttp"
)

type renderMediaItemRowResponse struct {
	data       pages.RowFragmentData
	httpStatus int
	err        error
}

type renderMediaItemRowParams struct {
	downloadInfo    *dto.MediaDownloadInfo
	isDownloadEvent bool
	lazyLoadImages  bool
	ResultRowFade   string

	AuthCtx dauth.AuthContext
}

func (h *DownloaderHandlers) renderMediaItemRow(
	ctx *fasthttp.RequestCtx,
	params renderMediaItemRowParams,
) renderMediaItemRowResponse {
	var (
		cacheChanged = struct {
			channelID       bool
			mediaTitle      bool
			FileSize        bool
			Format          bool
			Status          bool
			ProgressPercent bool
		}{}
	)

	if params.downloadInfo == nil {
		return renderMediaItemRowResponse{
			httpStatus: fasthttp.StatusInternalServerError,
			err:        errorx.New("the request returned an empty"),
		}
	}

	var thumbnailID string
	if params.downloadInfo.MediaInfo != nil {
		if params.downloadInfo.MediaInfo.PreferredThumbnailID() != uuid.Nil() {
			thumbnailID = params.downloadInfo.MediaInfo.PreferredThumbnailID().String()
		}
	}

	downloadItemImageURL := httppaths.BuildMediaItemImagePath(
		params.downloadInfo.DownloadID,
		params.downloadInfo.ImageMetaHash(),
		[]dtypes.ImageSource{
			dtypes.ImageSourceThumbnail,
			dtypes.ImageSourceChannel,
			dtypes.ImageSourceSite,
		},
	)

	var isGrabResultItemHTMXOptionRepeat = false
	switch params.downloadInfo.Status {
	case dtypes.MediaDownloadStatusNew, dtypes.MediaDownloadStatusPending, dtypes.MediaDownloadStatusWorking:
		isGrabResultItemHTMXOptionRepeat = true
	}

	var watchURL, downloadURL, streamURL string
	if params.downloadInfo.Status.IsReady() {
		watchURL = httppaths.BuildMediaItemPath(params.downloadInfo.DownloadID)
		downloadURL = httppaths.BuildMediaItemDownloadPath(params.downloadInfo.DownloadID)
		streamURL = httppaths.BuildMediaItemStreamPath(params.downloadInfo.DownloadID)
	}

	var (
		audioNoteIcon          template.HTML
		mediaDuration          = 0
		mediaDurationFormatted = humanize.DurationClock(0)

		fileSize   = "-"
		format     = "-"
		dataFormat = "-"
	)

	isPortrait := params.downloadInfo.ThumbnalIsPortrait

	if mediaInfo := params.downloadInfo.MediaInfo; mediaInfo != nil {
		if mediaInfo.FormatType == dtypes.FormatTypeAudioOnly {
			audioNoteIcon = icons.MediaAudioNoteIcon.SpriteHTML()
		}

		if params.downloadInfo.FileSize != nil && *params.downloadInfo.FileSize > 0 {
			fileSize = humanize.Bytes(*params.downloadInfo.FileSize)
		}

		if params.downloadInfo.FileExtNoDot != "" {
			format = params.downloadInfo.FileExtNoDot
			dataFormat = params.downloadInfo.FileExtNoDot
		}

		mediaDuration = int(mediaInfo.Duration().Seconds())
		mediaDurationFormatted = mediaInfo.FormatDuration()

		if mediaInfo.VideoInfo != nil {
			isPortrait = mediaInfo.VideoInfo.IsPortrait()
		}
	}

	channelPageData := pages.Channel{}
	if params.downloadInfo.Channel != nil {
		channelPageData = h.buildChannelPageData(ctx, params.downloadInfo.Channel.ChannelID)
	}

	encodedDownloadID := idcodec.EncodeUUIDBase64URL(params.downloadInfo.DownloadID)
	visibility := helper.BuildVisibilityResponse(params.downloadInfo)

	userName := helper.UserDisplayName(
		params.downloadInfo.UserID,
		params.downloadInfo.UserLogin,
		params.downloadInfo.UserType,
		params.AuthCtx.UserID,
	)
	userInitial := helper.UserDisplayInitial(userName)

	userDownloadsURL := httppaths.BuildRootUserDownloadsPath(params.downloadInfo.UserLogin)
	userHue := helper.UserDisplayInitialHueFNV(params.downloadInfo.UserID.String())

	var (
		channelTitle   = channelPageData.Title
		channelLinkURL = channelPageData.URL
	)
	if params.downloadInfo.IsUpload() {
		channelTitle = userName
		channelLinkURL = userDownloadsURL
	}

	data := pages.RowFragmentValues{
		DownloadID:        encodedDownloadID,
		DownloadCreatedAt: params.downloadInfo.CreatedAt,

		DownloadStatus: params.downloadInfo.Status.String(),
		WorkingStatus:  dltypes.MapUsecaseWorkingStatusToUI(params.downloadInfo.WorkingStatus).String(),

		Visibility:      params.downloadInfo.Visibility.String(),
		VisibilityLabel: params.downloadInfo.Visibility.Label(),
		IsReady:         params.downloadInfo.Status.IsReady(),
		HasShareLink:    h.hasShareLink(ctx, params.downloadInfo.DownloadID) && params.downloadInfo.HasEditAccess,

		ShowDownloadLink: params.downloadInfo.Status.IsReady(),
		ShowRepeatButton: params.downloadInfo.Status == dtypes.MediaDownloadStatusFailed && params.downloadInfo.IsURLSource(),

		SourceType: params.downloadInfo.MediaDownload.SourceType.String(),
		IsUploaded: params.downloadInfo.IsUpload(),

		Channel:        channelPageData,
		ChannelTitle:   channelTitle,
		ChannelLinkURL: channelLinkURL,

		LazyLoadImages: params.lazyLoadImages,

		Thumbnail: pages.ThumbnailValues{
			ThumbnailID:  thumbnailID,
			HasThumbnail: thumbnailID != "",
			IsPortrait:   isPortrait,
			URL:          h.thumbnailURLWithFallback(params.downloadInfo.MediaInfo),
			ExternalURL:  params.downloadInfo.ExternalThumbnailURL,
		},

		MediaTitle: params.downloadInfo.MediaTitle,
		MediaURL:   params.downloadInfo.MediaURL,

		UserName:         userName,
		UserInitial:      userInitial,
		UserHue:          userHue,
		UserDownloadsURL: userDownloadsURL,

		ContentTimeAgo:   params.downloadInfo.CreatedTimeAgo,
		ContentViewCount: humanize.CompactNumber(params.downloadInfo.ViewCount),

		WatchIndicatorEnabled: params.downloadInfo.WatchIndicatorEnabled(),
		WatchPercent:          params.downloadInfo.UserWatchDisplayPercent(),
		Watched:               params.downloadInfo.UserWatched,

		ImageURL:       downloadItemImageURL,
		ImageAvatarURL: helper.BuildMediaAvatarImageURL(params.downloadInfo),
		ImageSiteURL:   helper.BuildMediaSiteImageURL(params.downloadInfo),

		DownloadRowPath:    httppaths.BuildMediaItemRowPath(params.downloadInfo.DownloadID),
		DownloadRepeatPath: httppaths.BuildMediaItemDownloadRepeatPath(params.downloadInfo.DownloadID),

		FileSize:          fileSize,
		Format:            format,
		DataFormat:        dataFormat,
		Duration:          mediaDuration,
		DurationFormatted: mediaDurationFormatted,

		FormatTitle:   params.downloadInfo.MediaInfoText,
		FormatTooltip: params.downloadInfo.MediaInfoTooltip,

		DownloadURL: downloadURL,
		WatchURL:    watchURL,
		StreamURL:   streamURL,
		DeleteURL:   httppaths.BuildMediaItemPath(params.downloadInfo.DownloadID),

		ItemID:          encodedDownloadID,
		RowID:           "row-" + encodedDownloadID,
		ProgressID:      "progress-" + encodedDownloadID,
		ProgressSpeedID: "speed-" + encodedDownloadID,

		IsItemHTMXOptionRepeat: isGrabResultItemHTMXOptionRepeat,
		IsDownloadEvent:        params.isDownloadEvent,
		ResultRowStatusTitle:   params.downloadInfo.StatusText,

		RefreshingIcon:            icons.DownloadRefreshingIcon.SpriteHTML(),
		MetaUserNameSeparatorIcon: icons.DownloadMetaUserNameSeparatorIcon.SpriteHTML(),

		VisibilityIcon: visibility.Icon,

		AudioNoteIcon: audioNoteIcon,
		ShareLinkIcon: icons.MediaShareLinkIcon.SpriteHTML(),
		WatchedIcon:   icons.MediaWatchedIcon.SpriteHTML(),

		PlayIcon: icons.PlayRoundedFilledIcon.SpriteHTML(),

		AddToQueueIcon: icons.MediaAddToQueueIcon.SpriteHTML(),

		DownloaderResultItemSourceLinkIcon: icons.DownloadSourceLinkIcon.SpriteHTML(),
		DownloaderResultItemStatusIcon:     icons.DownloaderIconByStatus(params.downloadInfo.Status).SpriteHTML(),
		DownloaderResultItemDeleteIcon:     icons.DeleteTrashIcon.SpriteHTML(),

		ResultRowFade:      params.ResultRowFade,
		ResultMediaUrlFade: "",
		ResultSizeFade:     "",
		ResultFormatFade:   "",
		IsItemSpiner:       params.downloadInfo.Status == dtypes.MediaDownloadStatusWorking,
	}

	if params.downloadInfo.Status == dtypes.MediaDownloadStatusFailed {
		data.DownloaderResultItemStatusFailedIcon = template.HTML(
			icons.DownloadRepeatIcon.SpriteHTML(),
		)
	}

	if params.downloadInfo.MediaInfo != nil {
		data.IsPortrait = isPortrait
		data.IsAudioOnly = params.downloadInfo.MediaInfo.IsAudioOnly()
		data.IsShort = params.downloadInfo.IsShort()
		data.LoopPlayback = data.IsShort || data.IsAudioOnly
	}

	if cacheChanged.mediaTitle {
		data.ResultMediaUrlFade = "fade-text"
	}
	if cacheChanged.FileSize {
		data.ResultSizeFade = "fade-text"
	}
	if cacheChanged.Format {
		data.ResultFormatFade = "fade-text"
	}

	extraData := make(map[string]any)

	if params.downloadInfo.Progress != nil {
		extraData[tkeys.DownloadingProgressPercentKey] = int(params.downloadInfo.Progress.Percent())
		extraData[tkeys.DownloadingProgressSpeedKey] = humanize.SpeedBytesPerSec(params.downloadInfo.Progress.SpeedBytesPerSec)
	}

	pageData := pages.RowFragmentData{
		BasePaths:     paths.NewHttpPaths(),
		Values:        &data,
		IconFileNames: icons.FileNamesByKey(),
		Extra:         extraData,
	}

	return renderMediaItemRowResponse{
		data:       pageData,
		httpStatus: fasthttp.StatusOK,
		err:        nil,
	}
}
