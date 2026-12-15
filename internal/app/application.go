package app

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/golang-migrate/migrate/v4/source/file"
	iconfig "github.com/neosy/elengrab/internal/config"
	fsstorage "github.com/neosy/elengrab/internal/infrastructure/storage/filesystem"
	_ "modernc.org/sqlite"

	"github.com/neosy/elengrab/internal/app/services"
	ytdlpsrv "github.com/neosy/elengrab/internal/app/services/ytdlp"
	"github.com/neosy/elengrab/internal/app/usecases"
	appworkers "github.com/neosy/elengrab/internal/app/workers"
	dconsts "github.com/neosy/elengrab/internal/domain/consts"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
	nfile "github.com/neosy/elengrab/internal/pkg/filex"
	"github.com/neosy/elengrab/internal/pkg/workerpool"
	"github.com/neosy/elengrab/internal/pkg/workers"
	"github.com/neosy/elengrab/internal/ports/persistence"
	pstorage "github.com/neosy/elengrab/internal/ports/storage"
	inmemoryrep "github.com/neosy/elengrab/internal/repository/in_memory"
	sqliterep "github.com/neosy/elengrab/internal/repository/sqlite"
	sqlitetypes "github.com/neosy/elengrab/internal/repository/sqlite/types"
)

const (
	// TTL for download state cache
	mediaDownloadCacheTTL = 5 * time.Minute
	// TTL for watch stat cache
	mediaUserWatchStatCacheTTL = 30 * time.Minute
	// TTL for watch stat cache
	mediaWatchStatCacheTTL = 30 * time.Minute
	// TTL for watch position cache
	mediaUserWatchPositionCacheTTL = 30 * time.Minute
	// TTL for channel information cache
	youtubeChannelCacheTTL = 6 * time.Hour
	// TTL for site logo information cache
	siteLogoCacheTTL = 1 * 24 * time.Hour
	// TTL for thumbnail information cache
	thumbnailCacheTTL = 1 * 24 * time.Hour
	// TTL for thumbnail file cache
	thumbnailFileCacheTTL = 60 * time.Minute
	// TTL for static file cache
	assetFileCacheTTL = 60 * time.Minute
	// TTL for uploaded file cache
	defaultUploadedFileCacheTTL = 2 * time.Hour
	// TTL for SSE event log cache
	sseEventLogCacheTTL = 30 * time.Minute

	// Update interval for site logo information
	logoUpdateInterval = 24 * time.Hour

	// Cache cleanup intervals
	cleanMediaDownloadCacheInterval         = 30 * time.Minute
	cleanMediaUserWatchStatCacheInterval    = 1 * time.Hour
	cleanMediaWatchStatCacheInterval        = 1 * time.Hour
	cleanMediaUserWatchPostionCacheInterval = 1 * time.Hour
	cleanChannelCacheInterval               = 5 * time.Hour
	cleanSiteLogoCacheInterval              = 23 * time.Hour
	cleanThumbnailCacheInterval             = 23 * time.Hour
	cleanThumbnailFileCacheInterval         = 1 * time.Hour
	cleanAssetFileCacheInterval             = 1 * time.Hour
	cleanUploadedFileCacheInterval          = 30 * time.Minute
	cleanSSEEventLogCacheInterval           = 15 * time.Minute

	// Intervals for updating metrics
	updateSystemInfoInterval = 15 * time.Minute
	updateDBMetricsInterval  = 5 * time.Minute

	// downloadWorkerIdleTimeDefault is the default idle duration before a dynamic pool worker can exit.
	downloadWorkerIdleTimeDefault  = 15 * time.Minute
	operationWorkerIdleTimeDefault = 5 * time.Minute

	// Auth session TTL and refresh interval defaults
	authSessionTTL             = 90 * 24 * time.Hour
	authSessionRefreshInterval = 10 * 24 * time.Hour

	// Directory for storing
	thumbnailsDir = "thumbnails"
	mediaDir      = "media"

	// Number of workers processing media watch events asynchronously.
	watchEventWorkers = 1
)

type Application struct {
	logger *slog.Logger
	cfg    *iconfig.Config

	ctx    context.Context
	cancel context.CancelFunc

	// Storages
	DownloadsStorage pstorage.DownloadsStorage

	// DB repositories
	sqLiteRepositories *sqliterep.Repositories

	// Caches
	AssetFileCacheRepo    persistence.AssetFileCacheRepository
	UploadedFileCacheRepo persistence.UploadedFileCacheRepository
	SSEEventLogCacheRepo  persistence.SSEEventLogCacheRepository

	Usecases *usecases.Usecases
	Services *services.Services

	DownloadWorkerPool       workerpool.WorkerPool
	MediProcessingWorkerPool workerpool.WorkerPool
	OperationWorkerPool      workerpool.WorkerPool
	WatchEventWorkerPool     workerpool.WorkerPool

	Workers *workers.Workers

	dbAuth        *sql.DB
	dbMain        *sql.DB
	dbMedia       *sql.DB
	dbLink        *sql.DB
	dbWatchEvent  *sql.DB
	dbSearchIndex *sql.DB
}

func NewApplication(logger *slog.Logger, cfg *iconfig.Config) (*Application, error) {
	// Create a cancellable context
	ctx, cancel := context.WithCancel(context.Background())

	app := &Application{
		logger: logger,
		cfg:    cfg,
		ctx:    ctx,
		cancel: cancel,
	}

	if err := app.initialize(); err != nil {
		return nil, err
	}

	return app, nil
}

func (a *Application) initialize() error {
	if err := a.initEnsureDirs(); err != nil {
		return err
	}

	cookiesDir := a.cookiesDir()

	// Initialize SQLite repositories
	slRepositories, err := a.initSQLiteRepositories()
	if err != nil {
		return err
	}
	a.sqLiteRepositories = slRepositories

	// Initialize in memory repositories
	inMemoryRepositories := a.initInMemoryRepositories()
	a.AssetFileCacheRepo = inMemoryRepositories.AssetFile
	a.UploadedFileCacheRepo = inMemoryRepositories.UploadedFile
	a.SSEEventLogCacheRepo = inMemoryRepositories.SSEEventLog

	// Initialize storages
	storages, err := a.initStorages()
	if err != nil {
		return err
	}
	a.DownloadsStorage = storages.Download

	// Initialize services
	srvDeps := &services.Dependencies{
		DownloaderBinDir: a.cfg.Elengrab.DownloaderBinDir,
		Storage:          storages.Download,
		YtDlpOptions: []ytdlpsrv.ServiceOption{
			ytdlpsrv.WithCookiesDir(cookiesDir),
			ytdlpsrv.WithCookies(a.cfg.Elengrab.AllowCookies),
		},
	}
	services, err := services.New(a.logger, srvDeps)
	if err != nil {
		a.logger.Warn("Failed to initialize services", "err", err)
		return err
	}
	a.Services = services

	// Initialize workers pool
	a.DownloadWorkerPool = a.newDownloadWorkerPool()
	a.MediProcessingWorkerPool = a.newMediaProcessingWorkerPool()
	a.OperationWorkerPool = a.newOperationWorkerPool()
	a.WatchEventWorkerPool = a.newWatchEventWorkerPool()

	// Initialize usecases
	ucDeps := &usecases.Dependencies{
		Repositories: usecases.DepRepositories{
			Repositories: slRepositories,

			MediaDownload:         slRepositories.MediaDownload,
			DownloadTask:          slRepositories.DownloadTask,
			MediaProcessingTask:   slRepositories.MediaProcessingTask,
			DownloadDataMigration: slRepositories.DownloadDataMigration,

			MediaWatchEvent:     slRepositories.MediaWatchEvent,
			MediaUserWatchChunk: slRepositories.MediaUserWatchChunk,
			MediaUserWatchStat:  slRepositories.MediaUserWatchStat,

			MediaWatchStat:         slRepositories.MediaWatchStat,
			MediaUserWatchPosition: slRepositories.MediaUserWatchPosition,

			MediaSourceIndex: slRepositories.MediaSourceIndex,

			Channel:   slRepositories.Channel,
			SiteLogo:  slRepositories.SiteLogo,
			Thumbnail: slRepositories.Thumbnail,

			User:        slRepositories.User,
			Role:        slRepositories.Role,
			UserRole:    slRepositories.UserRole,
			UserSession: slRepositories.UserSession,

			Link:      slRepositories.Link,
			LinkClick: slRepositories.LickClick,

			// in memory
			MediaDownloadCache:          inMemoryRepositories.MediaDownload,
			DownloadStateCache:          inMemoryRepositories.DownloadState,
			UploadStateCache:            inMemoryRepositories.UploadState,
			MediaUserWatchStatCache:     inMemoryRepositories.MediaUserWatchStat,
			MediaWatchStatCache:         inMemoryRepositories.MediaWatchStat,
			MediaUserWatchPositionCache: inMemoryRepositories.MediaUserWatchPosition,
			ChannelCache:                inMemoryRepositories.Channel,
			SiteLogoCache:               inMemoryRepositories.SiteLogo,
			ThumbnailCache:              inMemoryRepositories.Thumbnail,
			ThumbnailFileCache:          inMemoryRepositories.ThumbnailFile,
		},

		Storages: usecases.DepStorages{
			Thumbnails: storages.Thumbnail,
			Downloads:  storages.Download,
		},

		DownloadDispetcher:        a.DownloadWorkerPool,
		MediaProcessingDispetcher: a.MediProcessingWorkerPool,
		OperationDispatcher:       a.OperationWorkerPool,
		WatchEventDispatcher:      a.WatchEventWorkerPool,
		Services:                  services,
	}

	// Options
	ucOptions := usecases.Options{
		AppName:  iconfig.AppName,
		AppMode:  dtypes.MustParseAppMode(a.cfg.Elengrab.Mode),
		DemoMode: a.cfg.Elengrab.DemoMode,

		AuthSessionTTL:             authSessionTTL,
		AuthSessionRefreshInterval: authSessionRefreshInterval,

		BaseURL: a.cfg.Elengrab.BaseURL,

		BaseShareURL: strings.TrimSuffix(a.cfg.Elengrab.BaseURL, "/") + dconsts.SharePath,

		BaseShortURL:    strings.TrimSuffix(a.cfg.Elengrab.BaseURL, "/") + a.cfg.Elengrab.ShortLink.Prefix,
		ShortCodeLength: a.cfg.Elengrab.ShortLink.Length,
		ShortLinkTTL:    time.Duration(a.cfg.Elengrab.ShortLink.TTLDays) * 24 * time.Hour,

		DatabaseBackupsDir:  absPath(a.cfg.Elengrab.RootDir, a.cfg.SQLite.BackupsDir),
		DatabaseBackupsKeep: a.cfg.Elengrab.Maintenance.DatabaseBackupsKeep,

		DeleteDuplicatesUniquenessScope: dtypes.ParseUniquenessScopeOrDefault(a.cfg.Elengrab.DeleteDuplicatesUniquenessScope),

		LogoUpdateInterval: logoUpdateInterval,

		DefaultAdminLogin:    a.cfg.Elengrab.AdminLogin,
		DefaultAdminPassword: a.cfg.Elengrab.AdminPassword,

		MediaStorageOptions: dtypes.MediaStorageOptions{
			IncludeTitleInFilename: a.cfg.Elengrab.MediaStorage.IncludeTitleInFilename,
			FilenameConversionMode: a.cfg.Elengrab.MediaStorage.FilenameMode,
		},
		MediaExportOptions: dtypes.MediaExportOptions{
			FilenameConversionMode: a.cfg.Elengrab.ExportMedia.FilenameMode,
		},
	}

	a.Usecases = usecases.NewUsecases(a.ctx, a.logger, ucDeps, ucOptions)

	// Start background use case workers.
	a.Usecases.Start(a.ctx)

	// Workers
	wsDeps := &appworkers.Dependencies{
		MediaDownloadCache:          inMemoryRepositories.MediaDownload,
		MediaUserWatchStatCache:     inMemoryRepositories.MediaUserWatchStat,
		MediaWatchStatCache:         inMemoryRepositories.MediaWatchStat,
		MediaUserWatchPositionCache: inMemoryRepositories.MediaUserWatchPosition,
		ChannelCache:                inMemoryRepositories.Channel,
		SiteLogoCache:               inMemoryRepositories.SiteLogo,
		ThumbnailCache:              inMemoryRepositories.Thumbnail,
		ThumbnailFileCache:          inMemoryRepositories.ThumbnailFile,
		AssetFileCache:              inMemoryRepositories.AssetFile,
		UploadedFileCache:           inMemoryRepositories.UploadedFile,
		SSEEventLogCache:            inMemoryRepositories.SSEEventLog,

		// runners
		DownloaderMaintenance: a.Usecases.DownloaderMaintenance,
		DBMaintenance:         a.Usecases.Maintenance,
		DBMMetrics:            slRepositories,
		DownloaderTask:        a.Usecases.DownloaderTask,
		AuthWebStartup:        a.Usecases.AuthWeb,
		DownloaderMigrations:  a.Usecases.Migrations,

		// options
		MetricsEnabled:                      a.cfg.AdminServer.Enable && a.cfg.AdminServer.DebugConfig.EnableMetrics,
		UpdateHashInterval:                  a.cfg.Elengrab.Maintenance.UpdateHashInterval,
		DeleteDuplicatesInterval:            a.cfg.Elengrab.Maintenance.DeleteDuplicatesInterval,
		DeleteMissingMediaDownloadsInterval: a.cfg.Elengrab.Maintenance.DeleteMissingMediaDownloadsInterval,
		DeleteFailedMediaDownloadsInterval:  a.cfg.Elengrab.Maintenance.DeleteFailedMediaDownloadsInterval,
		MoveUnmatchedFilesEnabled:           a.cfg.Elengrab.Maintenance.MoveUnmatchedFilesEnabled,

		CleanMediaDownloadCacheInterval:          cleanMediaDownloadCacheInterval,
		CleanMediaUserWatchStatCacheInterval:     cleanMediaUserWatchStatCacheInterval,
		CleanMediaWatchStatCacheInterval:         cleanMediaWatchStatCacheInterval,
		CleanMediaUserWatchPositionCacheInterval: cleanMediaUserWatchPostionCacheInterval,
		CleanChannelCacheInterval:                cleanChannelCacheInterval,
		CleanSiteLogoCacheInterval:               cleanSiteLogoCacheInterval,
		CleanThumbnailCacheInterval:              cleanThumbnailCacheInterval,
		CleanThumbnailFileCacheInterval:          cleanThumbnailFileCacheInterval,
		CleanAssetFileCacheInterval:              cleanAssetFileCacheInterval,
		CleanUploadedFileCacheInterval:           cleanUploadedFileCacheInterval,
		CleanSSEventLogCacheInterval:             cleanSSEEventLogCacheInterval,

		// metrics
		UpdateSystemInfoInterval: updateSystemInfoInterval,
		UpdateDBMetricsInterval:  updateDBMetricsInterval,
	}
	a.Workers = workers.NewWorkers(a.logger, "BackgroundTasks")
	appworkers.Initialize(a.logger, wsDeps, a.Workers)

	return nil
}

func (a *Application) Context() context.Context {
	return a.ctx
}

func (a *Application) Cancel() {
	a.cancel()
}

func (a *Application) Logger() *slog.Logger {
	return a.logger
}

func (a *Application) RunRequiredMigrations() error {
	a.logger.Info("Running required migrations")

	err := a.Usecases.Migrations.RunRequiredMigrations(a.ctx)
	if err != nil {
		return err
	}

	a.logger.Info("Required migrations completed")

	return nil
}

func (a *Application) StartBackground() error {
	if err := a.DownloadWorkerPool.Start(a.ctx); err != nil {
		a.logger.Warn("Failed to start download worker pool", "err", err)
		return err
	}

	if err := a.MediProcessingWorkerPool.Start(a.ctx); err != nil {
		a.logger.Warn("Failed to start media processing worker pool", "err", err)
		return err
	}

	if err := a.OperationWorkerPool.Start(a.ctx); err != nil {
		a.logger.Warn("Failed to start operation worker pool", "err", err)
		return err
	}

	if err := a.WatchEventWorkerPool.Start(a.ctx); err != nil {
		a.logger.Warn("Failed to start watch event worker pool", "err", err)
		return err
	}

	// Initialize stuck download jobs
	if err := a.Usecases.DownloaderMaintenance.ResetStuckJobs(a.ctx); err != nil {
		a.logger.Warn("Failed to init downloader", "err", err)
		return err
	}

	if err := a.Workers.StartWorkers(a.ctx); err != nil {
		a.logger.Warn("Failed to run workers", "err", err)
		return err
	}

	return nil
}

func (a *Application) StopWorkerPools() {
	if a.DownloadWorkerPool != nil {
		a.DownloadWorkerPool.Stop()
	}

	if a.MediProcessingWorkerPool != nil {
		a.MediProcessingWorkerPool.Stop()
	}

	if a.OperationWorkerPool != nil {
		a.OperationWorkerPool.Stop()
	}

	if a.WatchEventWorkerPool != nil {
		a.WatchEventWorkerPool.Stop()
	}
}

func (a *Application) Shutdown() error {
	if a.Workers != nil {
		a.Workers.StopWorkers()
	}

	// Stop worker pools
	a.StopWorkerPools()

	// Close all database
	if a.sqLiteRepositories != nil {
		a.sqLiteRepositories.CloseAllDB()
	}

	return nil
}

func (a *Application) initEnsureDirs() error {
	dirs := []string{
		absPath(a.cfg.Elengrab.RootDir, a.cfg.SQLite.DataDir),
		absPath(a.cfg.Elengrab.RootDir, a.cfg.SQLite.BackupsDir),
		absPath(a.cfg.Elengrab.RootDir, a.cfg.Elengrab.DownloadsDir),
		absPath(a.cfg.Elengrab.RootDir, filepath.Join(a.cfg.Elengrab.MediaDir, thumbnailsDir)),
	}
	if !ensureDirs(dirs) {
		return errors.New("one or more required directories are missing")
	}
	return nil
}

func (a *Application) cookiesDir() string {
	cookiesDir, err := nfile.AbsPath(a.cfg.Elengrab.RootDir, a.cfg.Elengrab.CookiesDir)
	if err != nil && a.cfg.Elengrab.AllowCookies {
		a.logger.Warn(
			"Failed to get abs path for cookies directory",
			"path", a.cfg.Elengrab.CookiesDir,
			"error", err,
		)
	}
	return cookiesDir
}

func (a *Application) initSQLiteRepositories() (*sqliterep.Repositories, error) {
	var err error

	// Initialize SQLite database
	sqliteDir := absPath(a.cfg.Elengrab.RootDir, a.cfg.SQLite.DataDir)
	a.dbAuth, err = newDB(a.logger, sqliterep.AuthSchema.Path(sqliteDir))
	if err != nil {
		return nil, err
	}

	a.dbMain, err = newDB(a.logger, sqliterep.MainSchema.Path(sqliteDir))
	if err != nil {
		return nil, err
	}

	a.dbMedia, err = newDB(a.logger, sqliterep.MediaSchema.Path(sqliteDir))
	if err != nil {
		return nil, err
	}

	a.dbLink, err = newDB(a.logger, sqliterep.LinkSchema.Path(sqliteDir))
	if err != nil {
		return nil, err
	}

	a.dbWatchEvent, err = newDB(a.logger, sqliterep.WatchEventSchema.Path(sqliteDir))
	if err != nil {
		return nil, err
	}

	a.dbSearchIndex, err = newDB(a.logger, sqliterep.SearchIndexSchema.Path(sqliteDir))
	if err != nil {
		return nil, err
	}

	var (
		authEntry        = sqlitetypes.NewDBEntry(sqliterep.AuthSchema, a.dbAuth)
		mainEntry        = sqlitetypes.NewDBEntry(sqliterep.MainSchema, a.dbMain)
		mediaEntry       = sqlitetypes.NewDBEntry(sqliterep.MediaSchema, a.dbMedia)
		linkEntry        = sqlitetypes.NewDBEntry(sqliterep.LinkSchema, a.dbLink)
		watchEventEntry  = sqlitetypes.NewDBEntry(sqliterep.WatchEventSchema, a.dbWatchEvent)
		searchIndexEntry = sqlitetypes.NewDBEntry(sqliterep.SearchIndexSchema, a.dbSearchIndex)

		entries = []persistence.DBEntry{
			authEntry,
			mainEntry,
			mediaEntry,
			linkEntry,
			watchEventEntry,
			searchIndexEntry,
		}
	)

	// Apply all up migrations
	err = applyMigrations(
		a.logger, a.cfg,
		authEntry,
		mainEntry,
		mediaEntry,
		linkEntry,
		watchEventEntry,
		searchIndexEntry,
	)
	if err != nil {
		return nil, err
	}

	// Create SQLite repositories
	return sqliterep.New(entries), nil
}

func (a *Application) initInMemoryRepositories() *inmemoryrep.Repositories {
	uploadedFileCacheTTL := a.cfg.Elengrab.Upload.TempTTL()
	if uploadedFileCacheTTL <= 0 {
		uploadedFileCacheTTL = defaultUploadedFileCacheTTL
	}

	inMemoryDeps := inmemoryrep.Dependencies{
		MediaDownloadCacheTTL:          mediaDownloadCacheTTL,
		MediaUserWatchStatCacheTTL:     mediaUserWatchStatCacheTTL,
		MediaWatchStatCacheTTL:         mediaWatchStatCacheTTL,
		MediaUserWatchPositionCacheTTL: mediaUserWatchPositionCacheTTL,
		ChannelCacheTTL:                youtubeChannelCacheTTL,
		SiteLogoCacheTTL:               siteLogoCacheTTL,
		ThumbnailCacheTTL:              thumbnailCacheTTL,
		ThumbnailFileCacheTTL:          thumbnailFileCacheTTL,
		AssetFileCacheTTL:              assetFileCacheTTL,
		UploadedFileCacheTTL:           uploadedFileCacheTTL,
		SSEEventLogCacheTTL:            sseEventLogCacheTTL,
	}
	return inmemoryrep.New(inMemoryDeps)
}

func (a *Application) newDownloadWorkerPool() workerpool.WorkerPool {
	workers := func() uint32 {
		if a.cfg.Elengrab.DemoMode {
			return 1
		}
		return a.cfg.Elengrab.DownloadWorkers
	}
	return workerpool.NewDynamicWorkerPool(
		a.logger,
		"Download",
		workerpool.WithMaxWorkers(workers()),
		workerpool.WithIdleTime(downloadWorkerIdleTimeDefault),
	)

}

func (a *Application) newMediaProcessingWorkerPool() workerpool.WorkerPool {
	return workerpool.NewDynamicWorkerPool(
		a.logger,
		"MediaProcessing",
		workerpool.WithMaxWorkers(a.cfg.Elengrab.MediaProcessingWorkers),
		workerpool.WithIdleTime(operationWorkerIdleTimeDefault),
	)
}

func (a *Application) newOperationWorkerPool() workerpool.WorkerPool {
	return workerpool.NewDynamicWorkerPool(
		a.logger,
		"Operation",
		workerpool.WithMaxWorkers(a.cfg.Elengrab.OperationWorkers),
		workerpool.WithIdleTime(operationWorkerIdleTimeDefault),
	)
}

func (a *Application) newWatchEventWorkerPool() workerpool.WorkerPool {
	return workerpool.NewWorkerPool(
		a.logger,
		"WatchEvent",
		workerpool.WithMaxWorkers(watchEventWorkers),
	)
}

func (a *Application) initStorages() (*fsstorage.Storages, error) {
	storages, err := fsstorage.NewStorages(
		absPath(a.cfg.Elengrab.RootDir, filepath.Join(a.cfg.Elengrab.MediaDir, thumbnailsDir)),
		absPath(a.cfg.Elengrab.RootDir, a.cfg.Elengrab.DownloadsDir),
		mediaDir,
	)
	if err != nil {
		a.logger.Warn("Failed to initialize Storage", "error", err)
		return nil, err
	}
	return storages, nil
}
