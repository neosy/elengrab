package usecases

import (
	"context"
	"log/slog"
	"time"

	"github.com/neosy/elengrab/internal/app/services"
	"github.com/neosy/elengrab/internal/app/usecases/admin"
	"github.com/neosy/elengrab/internal/app/usecases/auth"
	authweb "github.com/neosy/elengrab/internal/app/usecases/auth_web"
	"github.com/neosy/elengrab/internal/app/usecases/downloader"
	"github.com/neosy/elengrab/internal/app/usecases/link"
	"github.com/neosy/elengrab/internal/app/usecases/maintenance"
	"github.com/neosy/elengrab/internal/app/usecases/migrations"
	sharelink "github.com/neosy/elengrab/internal/app/usecases/share_link"
	"github.com/neosy/elengrab/internal/app/usecases/thumbnail"
	uploadmedia "github.com/neosy/elengrab/internal/app/usecases/upload_media"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
	"github.com/neosy/elengrab/internal/pkg/workerpool"
	"github.com/neosy/elengrab/internal/ports/persistence"
	pstorage "github.com/neosy/elengrab/internal/ports/storage"
)

type Dependencies struct {
	Repositories DepRepositories
	Storages     DepStorages
	Services     *services.Services

	// dispetchers
	DownloadDispetcher        workerpool.JobDispatcher
	MediaProcessingDispetcher workerpool.JobDispatcher
	OperationDispatcher       workerpool.JobDispatcher
	WatchEventDispatcher      workerpool.JobDispatcher
}

type Options struct {
	AppName  string
	AppMode  dtypes.AppMode
	DemoMode bool

	AuthSessionTTL             time.Duration
	AuthSessionRefreshInterval time.Duration

	BaseURL string

	// Share link
	BaseShareURL string

	// Short link
	BaseShortURL    string
	ShortCodeLength uint8
	ShortLinkTTL    time.Duration

	DatabaseBackupsDir  string
	DatabaseBackupsKeep int

	DeleteDuplicatesUniquenessScope dtypes.UniquenessScope

	LogoUpdateInterval time.Duration

	DefaultAdminLogin    string
	DefaultAdminPassword string

	MediaStorageOptions dtypes.MediaStorageOptions
	MediaExportOptions  dtypes.MediaExportOptions
}

type DepRepositories struct {
	Repositories persistence.Repositories

	User        persistence.UserRepositoryFactory
	Role        persistence.RoleRepositoryFactory
	UserRole    persistence.UserRoleRepositoryFactory
	UserSession persistence.UserSessionRepositoryFactory

	DownloadDataMigration persistence.DownloadDataMigrationRepositoryFactory
	MediaDownload         persistence.MediaDownloadRepositoryFactory
	DownloadTask          persistence.DownloadTaskRepositoryFactory
	MediaProcessingTask   persistence.MediaProcessingTaskRepositoryFactory
	Share                 persistence.ShareRepositoryFactory

	MediaWatchEvent        persistence.MediaWatchEventRepositoryFactory
	MediaUserWatchChunk    persistence.MediaUserWatchChunkRepositoryFactory
	MediaUserWatchStat     persistence.MediaUserWatchStatRepositoryFactory
	MediaWatchStat         persistence.MediaWatchStatRepositoryFactory
	MediaUserWatchPosition persistence.MediaUserWatchPositionRepositoryFactory

	MediaSourceIndex persistence.MediaSourceIndexRepositoryFactory

	Channel   persistence.ChannelRepositoryFactory
	SiteLogo  persistence.SiteLogoRepositoryFactory
	Thumbnail persistence.ThumbnailRepositoryFactory

	Link      persistence.LinkRepositoryFactory
	LinkClick persistence.LinkClickRepositoryFactory

	// in memory
	MediaDownloadCache          persistence.MediaDownloadCacheRepository
	DownloadStateCache          persistence.DownloadStateCacheRepository
	UploadStateCache            persistence.UploadStateCacheRepository
	MediaUserWatchStatCache     persistence.MediaUserWatchStatCacheRepository
	MediaWatchStatCache         persistence.MediaWatchStatCacheRepository
	MediaUserWatchPositionCache persistence.MediaUserWatchPositionCacheRepository
	ChannelCache                persistence.ChannelCacheRepository
	SiteLogoCache               persistence.SiteLogoCacheRepository
	ThumbnailCache              persistence.ThumbnailCacheRepository
	ThumbnailFileCache          persistence.ThumbnailFileCacheRepository
}

type DepStorages struct {
	Thumbnails pstorage.ThumbnailsStorage
	Downloads  pstorage.DownloadsStorage
}

type Usecases struct {
	Auth                  auth.Auth
	AuthWeb               authweb.AuthWeb
	Admin                 admin.Admin
	Downloader            downloader.Downloader
	DownloaderAPI         downloader.DownloaderAPI
	DownloaderMaintenance downloader.DownloaderMaintenance
	DownloaderTask        downloader.DownloaderTask
	Maintenance           maintenance.Maintenance
	Link                  link.Link
	ShareLink             sharelink.ShareLink
	Thumbnail             thumbnail.Thumbnail
	Migrations            migrations.Migrations
	UploadMedia           uploadmedia.UploadMedia
}

func NewUsecases(ctx context.Context, logger *slog.Logger, deps *Dependencies, options Options) *Usecases {
	auth := auth.NewAuth(
		logger,
		deps.Repositories.User,
		deps.Repositories.Role,
		deps.Repositories.UserRole,
		deps.Repositories.UserSession,
		auth.WithSessionTTL(options.AuthSessionTTL),
		auth.WithSessionRefreshInterval(options.AuthSessionRefreshInterval),
	)

	link := link.NewLink(
		logger,
		deps.Repositories.Link,
		deps.Repositories.LinkClick,
		link.WithBaseURL(options.BaseShortURL),
	)

	thumbnail := thumbnail.NewThumbnail(
		logger,
		deps.Repositories.Thumbnail,
		deps.Repositories.ThumbnailCache,
		deps.Repositories.ThumbnailFileCache,
		deps.Storages.Thumbnails,
	)

	shareLink := sharelink.NewShareLink(
		logger,
		sharelink.Dependencies{
			Link: link,

			// Repositories
			ShareRepo: deps.Repositories.Share,
		},
		sharelink.Options{
			BaseShareURL:    options.BaseShareURL,
			BaseShortURL:    options.BaseShortURL,
			ShortCodeLength: options.ShortCodeLength,
			ShortLinkTTL:    options.ShortLinkTTL,
		},
	)

	downloader := downloader.NewDownloader(
		ctx,
		logger,

		// repositories
		deps.Repositories.MediaDownload,
		deps.Repositories.DownloadTask,
		deps.Repositories.MediaProcessingTask,
		deps.Repositories.MediaWatchEvent,
		deps.Repositories.MediaUserWatchChunk,
		deps.Repositories.MediaUserWatchStat,
		deps.Repositories.MediaWatchStat,
		deps.Repositories.MediaUserWatchPosition,
		deps.Repositories.MediaSourceIndex,
		deps.Repositories.Channel,
		deps.Repositories.SiteLogo,

		// in memory
		deps.Repositories.MediaDownloadCache,
		deps.Repositories.DownloadStateCache,
		deps.Repositories.UploadStateCache,
		deps.Repositories.MediaUserWatchStatCache,
		deps.Repositories.MediaWatchStatCache,
		deps.Repositories.MediaUserWatchPositionCache,
		deps.Repositories.ChannelCache,
		deps.Repositories.SiteLogoCache,

		// storages
		deps.Storages.Downloads,

		// dispetchers
		deps.DownloadDispetcher,
		deps.MediaProcessingDispetcher,
		deps.OperationDispatcher,
		deps.WatchEventDispatcher,

		// usecases
		thumbnail,
		shareLink,

		// services
		deps.Services.Downloader,
		deps.Services.FFMpeg,
		auth,

		// options
		downloader.Options{
			DemoMode:                        options.DemoMode,
			AppMode:                         options.AppMode,
			DeleteDuplicatesUniquenessScope: options.DeleteDuplicatesUniquenessScope,
			LogoUpdateInterval:              options.LogoUpdateInterval,
			MediaStorageOptions:             options.MediaStorageOptions,
			MediaExportOptions:              options.MediaExportOptions,
		},
	)

	return &Usecases{
		Auth: auth,
		AuthWeb: authweb.NewAuthWeb(
			logger,
			auth,
			options.DefaultAdminLogin,
			options.DefaultAdminPassword,
		),
		Admin:                 admin.NewAdmin(logger, auth),
		Downloader:            downloader,
		DownloaderAPI:         downloader,
		DownloaderMaintenance: downloader,
		DownloaderTask:        downloader,
		Maintenance: maintenance.NewMaintenance(
			logger,
			deps.Repositories.Repositories,

			// options
			options.AppName,
			options.DatabaseBackupsDir,
			options.DatabaseBackupsKeep,
		),
		Link:      link,
		ShareLink: shareLink,
		Thumbnail: thumbnail,
		Migrations: migrations.NewMigrations(
			logger, deps.Repositories.DownloadDataMigration,
			migrations.Dependencies{
				DownloadsStorage: deps.Storages.Downloads,
				Usecases: migrations.Usecases{
					Downloader: downloader,
					Thumbnail:  thumbnail,
					ShareLink:  shareLink,
				},
				Services: migrations.Services{
					Downloader: deps.Services.Downloader,
					FFMpeg:     deps.Services.FFMpeg,
				},
			},
		),
		UploadMedia: uploadmedia.NewUploadMedia(
			logger,
			deps.Storages.Downloads.BasePath(),
			uploadmedia.Dependencies{
				FFmpegService: deps.Services.FFMpeg,
			},
		),
	}
}
