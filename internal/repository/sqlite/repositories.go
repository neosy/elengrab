package sqliterep

import (
	"github.com/neosy/elengrab/internal/ports/persistence"
	"github.com/neosy/elengrab/internal/repository/sqlite/auth"
	"github.com/neosy/elengrab/internal/repository/sqlite/download"
	"github.com/neosy/elengrab/internal/repository/sqlite/link"
	"github.com/neosy/elengrab/internal/repository/sqlite/media"
	searchindex "github.com/neosy/elengrab/internal/repository/sqlite/search_index"
	"github.com/neosy/elengrab/internal/repository/sqlite/sharing"
	"github.com/neosy/elengrab/internal/repository/sqlite/sqlutil"
	"github.com/neosy/elengrab/internal/repository/sqlite/types"
	watchevent "github.com/neosy/elengrab/internal/repository/sqlite/watch_event"
)

// Repositories groups all database repositories.
type Repositories struct {
	dbRegistry *types.DBRegistry

	User        persistence.UserRepositoryFactory
	Role        persistence.RoleRepositoryFactory
	UserRole    persistence.UserRoleRepositoryFactory
	UserSession persistence.UserSessionRepositoryFactory

	DownloadDataMigration persistence.DownloadDataMigrationRepositoryFactory
	MediaDownload         persistence.MediaDownloadRepositoryFactory
	DownloadTask          persistence.DownloadTaskRepositoryFactory
	MediaProcessingTask   persistence.MediaProcessingTaskRepositoryFactory
	Share                 persistence.ShareRepositoryFactory

	MediaSourceIndex persistence.MediaSourceIndexRepositoryFactory

	MediaWatchEvent        persistence.MediaWatchEventRepositoryFactory
	MediaUserWatchChunk    persistence.MediaUserWatchChunkRepositoryFactory
	MediaUserWatchStat     persistence.MediaUserWatchStatRepositoryFactory
	MediaWatchStat         persistence.MediaWatchStatRepositoryFactory
	MediaUserWatchPosition persistence.MediaUserWatchPositionRepositoryFactory

	Channel   persistence.ChannelRepositoryFactory
	SiteLogo  persistence.SiteLogoRepositoryFactory
	Thumbnail persistence.ThumbnailRepositoryFactory

	Link      persistence.LinkRepositoryFactory
	LickClick persistence.LinkClickRepositoryFactory
}

// New returns a new Repositories struct with database connections.
func New(dbEntries *dbEntries) *Repositories {
	return &Repositories{
		dbRegistry: types.NewRegistry(dbEntries.byNameMap),

		User:        auth.NewUserRepository(dbEntries.Auth),
		Role:        auth.NewRoleRepository(dbEntries.Auth),
		UserRole:    auth.NewUserRoleRepository(dbEntries.Auth),
		UserSession: auth.NewUserSessionRepository(dbEntries.Auth),

		DownloadDataMigration: download.NewDataMigrationRepository(dbEntries.Main),
		MediaDownload:         download.NewMediaDownloadRepository(dbEntries.Main),
		DownloadTask:          download.NewDownloadTaskRepository(dbEntries.Main),
		MediaProcessingTask:   download.NewProcessingTaskRepository(dbEntries.Main),

		Share: sharing.NewShareRepository(dbEntries.Sharing),

		MediaWatchEvent:        watchevent.NewMediaWatchEventRepository(dbEntries.WatchEvent),
		MediaUserWatchChunk:    watchevent.NewMediaUserWatchChunkRepository(dbEntries.WatchEvent),
		MediaUserWatchStat:     watchevent.NewMediaUserWatchStatRepository(dbEntries.WatchEvent),
		MediaWatchStat:         watchevent.NewMediaWatchStatRepository(dbEntries.WatchEvent),
		MediaUserWatchPosition: watchevent.NewMediaUserWatchPositionRepository(dbEntries.WatchEvent),

		MediaSourceIndex: searchindex.NewMediaSourceIndexRepository(dbEntries.SearchIndex),

		Channel:   media.NewChannelRepository(dbEntries.Media),
		SiteLogo:  media.NewSiteLogoRepository(dbEntries.Media),
		Thumbnail: media.NewThumbnailRepository(dbEntries.Media),

		Link:      link.NewLinkRepository(dbEntries.Link),
		LickClick: link.NewLinkClickRepository(dbEntries.Link),
	}
}

func (r *Repositories) Schemas() []persistence.DBSchema {
	return r.dbRegistry.Schemas()
}

func (r *Repositories) SchemasByName() map[string]persistence.DBSchema {
	return r.dbRegistry.SchemasByName()
}

func (r *Repositories) EntriesByName() map[string]persistence.DBEntry {
	return r.dbRegistry.EntriesByName()
}

func (r *Repositories) CloseAllDB() {
	for _, entry := range r.EntriesByName() {
		sqlutil.CloseDB(entry.DB())
	}
}

func (r *Repositories) FlushWAL() error {
	for _, entry := range r.EntriesByName() {
		err := sqlutil.FlushWAL(entry.DB())
		if err != nil {
			return err
		}
	}

	return nil
}

func (r *Repositories) FlushAndTruncateWAL() error {
	for _, entry := range r.EntriesByName() {
		err := sqlutil.FlushAndTruncateWAL(entry.DB())
		if err != nil {
			return err
		}
	}

	return nil
}
