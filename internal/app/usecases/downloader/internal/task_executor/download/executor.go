package dlexecutor

import (
	"context"
	"log/slog"
	"time"

	"github.com/neosy/elengrab/internal/app/usecases/downloader/internal/channel"
	mediadownload "github.com/neosy/elengrab/internal/app/usecases/downloader/internal/media_download"
	downloadstatus "github.com/neosy/elengrab/internal/app/usecases/downloader/internal/media_download_status"
	siteicon "github.com/neosy/elengrab/internal/app/usecases/downloader/internal/site_icon"
	iconfetcher "github.com/neosy/elengrab/internal/app/usecases/downloader/internal/site_icon_fetcher"
	"github.com/neosy/elengrab/internal/app/usecases/downloader/internal/task_executor/mappers"
	"github.com/neosy/elengrab/internal/app/usecases/thumbnail"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
	pservices "github.com/neosy/elengrab/internal/ports/services"
	pstorage "github.com/neosy/elengrab/internal/ports/storage"
)

type Executor struct {
	appCtx  context.Context
	logger  *slog.Logger
	mappers *mappers.Mappers

	// Storages
	downloadsStorage pstorage.DownloadsStorage

	// Services
	downloaderSrv pservices.Downloader
	ffmpegSrv     pservices.FFMpeg

	// Usecases
	download        *mediadownload.MediaDownload
	downloadStatus  downloadstatus.StatusUpdater
	siteIcon        *siteicon.SiteIcon
	siteIconFetcher *iconfetcher.SiteIconFetcher
	channel         *channel.Channel
	thumbnail       thumbnail.Thumbnail

	// Functions
	updateSystemDiskInfo func()

	// Broadcaster
	broadcaster Broadcaster

	// Options
	logoUpdateInterval time.Duration
	storageOptions     dtypes.MediaStorageOptions
}

func NewExecutor(
	appCtx context.Context,
	logger *slog.Logger,

	// Storages
	downloadsStorage pstorage.DownloadsStorage,

	// Services
	downloaderSrv pservices.Downloader,
	ffmpegSrv pservices.FFMpeg,

	// Usecases
	download *mediadownload.MediaDownload,
	downloadStatus downloadstatus.StatusUpdater,
	siteIcon *siteicon.SiteIcon,
	channel *channel.Channel,
	thumbnail thumbnail.Thumbnail,

	// Functions
	updateSystemDiskInfo func(),

	// Broadcaster
	broadcaster Broadcaster,

	// Options
	logoUpdateInterval time.Duration,
	storageOptions dtypes.MediaStorageOptions,
) *Executor {
	return &Executor{
		appCtx:  appCtx,
		logger:  logger,
		mappers: mappers.NewMappers(),

		// Storages
		downloadsStorage: downloadsStorage,

		// Services
		downloaderSrv: downloaderSrv,
		ffmpegSrv:     ffmpegSrv,

		// Usecases
		download:        download,
		downloadStatus:  downloadStatus,
		siteIcon:        siteIcon,
		siteIconFetcher: iconfetcher.NewSiteIconFetcher(logger),
		channel:         channel,
		thumbnail:       thumbnail,

		// Functions
		updateSystemDiskInfo: updateSystemDiskInfo,

		// Broadcaster
		broadcaster: broadcaster,

		// Options
		logoUpdateInterval: logoUpdateInterval,
		storageOptions:     storageOptions,
	}
}
