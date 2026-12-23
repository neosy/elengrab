package downloader

import (
	"context"
	"log/slog"
	"time"

	"github.com/neosy/elengrab/internal/app/usecases/downloader/internal/authz"
	"github.com/neosy/elengrab/internal/app/usecases/downloader/internal/broadcaster"
	uchannel "github.com/neosy/elengrab/internal/app/usecases/downloader/internal/channel"
	dlstate "github.com/neosy/elengrab/internal/app/usecases/downloader/internal/download_state_cache"
	dltask "github.com/neosy/elengrab/internal/app/usecases/downloader/internal/download_task"
	dltasktatus "github.com/neosy/elengrab/internal/app/usecases/downloader/internal/download_task_status"
	mediadownload "github.com/neosy/elengrab/internal/app/usecases/downloader/internal/media_download"
	downloadstatus "github.com/neosy/elengrab/internal/app/usecases/downloader/internal/media_download_status"
	mediawatch "github.com/neosy/elengrab/internal/app/usecases/downloader/internal/media_watch"
	processingtask "github.com/neosy/elengrab/internal/app/usecases/downloader/internal/processing_task"
	proctaskstatus "github.com/neosy/elengrab/internal/app/usecases/downloader/internal/processing_task_status"
	searchindex "github.com/neosy/elengrab/internal/app/usecases/downloader/internal/search_index"
	siteicon "github.com/neosy/elengrab/internal/app/usecases/downloader/internal/site_icon"
	taskexecutor "github.com/neosy/elengrab/internal/app/usecases/downloader/internal/task_executor"
	"github.com/neosy/elengrab/internal/app/usecases/dto"
	"github.com/neosy/elengrab/internal/app/usecases/mappers"
	sharelink "github.com/neosy/elengrab/internal/app/usecases/share_link"
	"github.com/neosy/elengrab/internal/app/usecases/thumbnail"
	iconfig "github.com/neosy/elengrab/internal/config"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
	"github.com/neosy/elengrab/internal/pkg/workerpool"
	"github.com/neosy/elengrab/internal/ports/persistence"
	pservices "github.com/neosy/elengrab/internal/ports/services"
	pstorage "github.com/neosy/elengrab/internal/ports/storage"
)

type downloader struct {
	appCtx  context.Context
	logger  *slog.Logger
	mappers *mappers.Mappers

	// Storages
	downloadsStorage pstorage.DownloadsStorage

	systemInfoStore systemInfoStore

	// dispetchers
	downloadDispatcher        workerpool.JobDispatcher
	mediaProcessingDispatcher workerpool.JobDispatcher
	operationDispatcher       workerpool.JobDispatcher

	// internal
	download             *mediadownload.MediaDownload
	dlTask               *dltask.DownloadTask
	processingTask       *processingtask.ProcessingTask
	downloadStatus       downloadstatus.StatusUpdater
	uploadStatus         downloadstatus.StatusUpdater
	dlTaskStatus         *dltasktatus.DownloadTaskStatus
	processingTaskStatus *proctaskstatus.ProcessingTaskStatus
	channel              *uchannel.Channel
	siteIcon             *siteicon.SiteIcon
	authz                *authz.Authorization
	mediaWatch           *mediawatch.MediaWatch
	searchIndex          *searchindex.SearchIndex
	taskExecutors        *taskexecutor.TaskExecutors

	// broadcasters
	broadcaster *broadcaster.Broadcaster

	// usecases
	thumbnail thumbnail.Thumbnail
	shareLink sharelink.ShareLink

	// services
	downloaderSrv pservices.Downloader
	ffmpegSrv     pservices.FFMpeg
	authSrv       pservices.AuthService

	// Options
	demoMode                        bool
	appMode                         dtypes.AppMode
	deleteDuplicatesUniquenessScope dtypes.UniquenessScope
	mediaExportOptions              dtypes.MediaExportOptions
}

type Options struct {
	DemoMode                        bool
	AppMode                         dtypes.AppMode
	DeleteDuplicatesUniquenessScope dtypes.UniquenessScope
	LogoUpdateInterval              time.Duration
	MediaStorageOptions             dtypes.MediaStorageOptions
	MediaExportOptions              dtypes.MediaExportOptions
}

func NewDownloader(
	ctx context.Context,
	logger *slog.Logger,

	// repositories
	downloadRepo persistence.MediaDownloadRepositoryFactory,
	dlTaskRepo persistence.DownloadTaskRepositoryFactory,
	processingTaskRepo persistence.MediaProcessingTaskRepositoryFactory,
	watchEventRepo persistence.MediaWatchEventRepositoryFactory,
	userWatchChunkRepo persistence.MediaUserWatchChunkRepositoryFactory,
	userWatchStatRepo persistence.MediaUserWatchStatRepositoryFactory,
	watchStatRepo persistence.MediaWatchStatRepositoryFactory,
	userWatchPositionRepo persistence.MediaUserWatchPositionRepositoryFactory,
	sourceIndexRepo persistence.MediaSourceIndexRepositoryFactory,
	ytChannelRepo persistence.ChannelRepositoryFactory,
	siteLogoRepo persistence.SiteLogoRepositoryFactory,

	// in memory
	mediaDownloadCacheRepo persistence.MediaDownloadCacheRepository,
	downloadStateCacheRepo persistence.DownloadStateCacheRepository,
	uploadStateCacheRepo persistence.UploadStateCacheRepository,
	mediaUserWatchStatCacheRepo persistence.MediaUserWatchStatCacheRepository,
	mediaWatchStatCacheRepo persistence.MediaWatchStatCacheRepository,
	mediaUserWatchPositionCacheRepo persistence.MediaUserWatchPositionCacheRepository,
	ytChannelCacheRep persistence.ChannelCacheRepository,
	siteLogoCacheRep persistence.SiteLogoCacheRepository,

	// storages
	downloadsStorage pstorage.DownloadsStorage,

	// dispetchers
	downloadDispatcher workerpool.JobDispatcher,
	mediaProcessingDispatcher workerpool.JobDispatcher,
	operationDispatcher workerpool.JobDispatcher,
	watchEventDispatcher workerpool.JobDispatcher,

	// usecases
	thumbnail thumbnail.Thumbnail,
	shareLink sharelink.ShareLink,

	// services
	downloaderSrv pservices.Downloader,
	ffmpegSrv pservices.FFMpeg,
	authSrv pservices.AuthService,

	// options
	options Options,
) *downloader {
	dlStateCache := dlstate.NewDownloadStateCache(logger, downloadStateCacheRepo)
	dlTask := dltask.NewDownloadTask(logger, dlTaskRepo, dlStateCache)
	processingTask := processingtask.NewProcessingTask(logger, processingTaskRepo)
	dlTaskStatus := dltasktatus.NewDownloadTaskStatus(logger, dlTask)
	processingTaskStatus := proctaskstatus.NewProcessingTaskStatus(logger, processingTask)

	authz := authz.NewAuthorization(logger, options.AppMode)

	siteIcon := siteicon.NewSiteIcon(logger, siteLogoRepo, siteLogoCacheRep)
	channel := uchannel.NewChannel(logger, ytChannelRepo, ytChannelCacheRep)

	searchIndex := searchindex.NewSearchIndex(logger, sourceIndexRepo)

	downloader := &downloader{
		appCtx:  ctx,
		logger:  logger,
		mappers: mappers.NewMappers(),

		// Storages
		downloadsStorage: downloadsStorage,

		systemInfoStore: systemInfoStore{
			data: dto.SystemInfoResponse{
				AppVersion: iconfig.AppVersion,
			},
		},

		// Dispetchers
		downloadDispatcher:        downloadDispatcher,
		mediaProcessingDispatcher: mediaProcessingDispatcher,
		operationDispatcher:       operationDispatcher,

		// Internal
		dlTask:               dlTask,
		processingTask:       processingTask,
		dlTaskStatus:         dlTaskStatus,
		processingTaskStatus: processingTaskStatus,
		channel:              channel,
		siteIcon:             siteIcon,
		authz:                authz,

		// broadcasters
		broadcaster: broadcaster.NewBroadcaster(authSrv, authz),

		// usecases
		thumbnail:   thumbnail,
		shareLink:   shareLink,
		searchIndex: searchIndex,

		// services
		downloaderSrv: downloaderSrv,
		ffmpegSrv:     ffmpegSrv,
		authSrv:       authSrv,

		// Options
		demoMode:                        options.DemoMode,
		appMode:                         options.AppMode,
		deleteDuplicatesUniquenessScope: options.DeleteDuplicatesUniquenessScope,
		mediaExportOptions:              options.MediaExportOptions,
	}

	mediaWatch := mediawatch.NewMediaWatch(
		logger,

		watchEventRepo, userWatchChunkRepo, userWatchStatRepo, watchStatRepo, userWatchPositionRepo,

		mediaUserWatchStatCacheRepo,
		mediaWatchStatCacheRepo,
		mediaUserWatchPositionCacheRepo,

		watchEventDispatcher,

		downloader.onWatchStatsUpdated,
		downloader.onWatchStatsUpdatedDependencies,
		downloader.onWatchUserPositionUpdated,
	)

	download := mediadownload.NewMediaDownload(
		logger,
		mappers.NewMappers(),

		downloadRepo,
		mediaDownloadCacheRepo,
		uploadStateCacheRepo,

		dlTask,
		dlStateCache,
		processingTask,
		mediaWatch,
		searchIndex,

		thumbnail,
		shareLink,
	)

	downloadStatus := downloadstatus.NewStatusUpdater(
		logger,
		dtypes.MediaDownloadSourceTypeURL,
		download,
		dlTask, processingTask,
		dlTaskStatus, processingTaskStatus,
	)

	uploadStatus := downloadstatus.NewStatusUpdater(
		logger,
		dtypes.MediaDownloadSourceTypeUpload,
		download,
		dlTask, processingTask,
		dlTaskStatus, processingTaskStatus,
	)

	taskExecutors := taskexecutor.NewTaskExecutors(
		ctx,
		logger,

		// Storages
		downloadsStorage,

		// Services
		downloaderSrv,
		ffmpegSrv,

		// Usecases
		download,
		downloadStatus,
		uploadStatus,
		siteIcon,
		channel,
		thumbnail,

		// Functions
		downloader.UpdateSystemInfo,

		// Broadcaster
		taskexecutor.Broadcaster{
			MediaAdded:              downloader.broadcastMediaDownloadAddedForUser,
			MediaUpdated:            downloader.broadcastMediaDownloadUpdated,
			DownloadProgressUpdated: downloader.broadcastDownloadProgressUpdated,
			StartRefreshing:         downloader.broadcastMediaDownloadStartRefreshing,
			DownloadsCountUpdated:   downloader.broadcastInProgressDownloadsCountForUser,
		},

		// Options
		options.LogoUpdateInterval,
		options.MediaStorageOptions,
	)

	// Internal
	downloader.download = download
	downloader.downloadStatus = downloadStatus
	downloader.uploadStatus = uploadStatus
	downloader.mediaWatch = mediaWatch
	downloader.taskExecutors = taskExecutors

	return downloader
}

func (uc *downloader) AppMode() dtypes.AppMode {
	return uc.appMode
}

func (uc *downloader) DemoMode() bool {
	return uc.demoMode
}
