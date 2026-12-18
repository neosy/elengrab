package mediadownload

import (
	"log/slog"

	dlstate "github.com/neosy/elengrab/internal/app/usecases/downloader/internal/download_state_cache"
	dltask "github.com/neosy/elengrab/internal/app/usecases/downloader/internal/download_task"
	mediawatch "github.com/neosy/elengrab/internal/app/usecases/downloader/internal/media_watch"
	processingtask "github.com/neosy/elengrab/internal/app/usecases/downloader/internal/processing_task"
	searchindex "github.com/neosy/elengrab/internal/app/usecases/downloader/internal/search_index"
	"github.com/neosy/elengrab/internal/app/usecases/mappers"
	sharelink "github.com/neosy/elengrab/internal/app/usecases/share_link"
	"github.com/neosy/elengrab/internal/app/usecases/thumbnail"
	"github.com/neosy/elengrab/internal/ports/persistence"
)

type MediaDownload struct {
	logger *slog.Logger
	mapper *mappers.Mappers

	// repositories
	downloadRepo persistence.MediaDownloadRepositoryFactory

	// caches
	downloadCacheRep     persistence.MediaDownloadCacheRepository
	uploadStateCacheRepo persistence.UploadStateCacheRepository

	// internal
	dlTask         *dltask.DownloadTask
	dlStateCache   *dlstate.DownloadStateCache
	processingTask *processingtask.ProcessingTask
	mediaWatch     *mediawatch.MediaWatch
	searchIndex    *searchindex.SearchIndex

	// usecases
	thumbnail thumbnail.Thumbnail
	shareLink sharelink.ShareLink
}

func NewMediaDownload(
	logger *slog.Logger,
	mapper *mappers.Mappers,

	// repositories
	downloadRepo persistence.MediaDownloadRepositoryFactory,

	// caches
	downloadCacheRep persistence.MediaDownloadCacheRepository,
	uploadStateCacheRepo persistence.UploadStateCacheRepository,

	// internal
	dlTask *dltask.DownloadTask,
	dlStateCache *dlstate.DownloadStateCache,
	processingTask *processingtask.ProcessingTask,
	mediaWatch *mediawatch.MediaWatch,
	searchIndex *searchindex.SearchIndex,

	// usecases
	thumbnail thumbnail.Thumbnail,
	shareLink sharelink.ShareLink,
) *MediaDownload {
	return &MediaDownload{
		logger: logger,
		mapper: mapper,

		// Repositories
		downloadRepo: downloadRepo,

		// Caches in memory
		downloadCacheRep:     downloadCacheRep,
		uploadStateCacheRepo: uploadStateCacheRepo,

		// internal
		dlTask:         dlTask,
		processingTask: processingTask,
		dlStateCache:   dlStateCache,
		mediaWatch:     mediaWatch,
		searchIndex:    searchIndex,

		// usecases
		thumbnail: thumbnail,
		shareLink: shareLink,
	}
}
