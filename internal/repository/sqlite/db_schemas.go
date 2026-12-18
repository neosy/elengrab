package sqliterep

import (
	"github.com/neosy/elengrab/internal/ports/persistence"
	"github.com/neosy/elengrab/internal/repository/sqlite/auth"
	"github.com/neosy/elengrab/internal/repository/sqlite/download"
	"github.com/neosy/elengrab/internal/repository/sqlite/link"
	"github.com/neosy/elengrab/internal/repository/sqlite/media"
	searchindex "github.com/neosy/elengrab/internal/repository/sqlite/search_index"
	"github.com/neosy/elengrab/internal/repository/sqlite/sharing"
	watchevent "github.com/neosy/elengrab/internal/repository/sqlite/watch_event"
)

var (
	AuthSchema        persistence.DBSchema = auth.NewDBSchema("auth")
	MainSchema        persistence.DBSchema = download.NewDBSchema("elengrab")
	MediaSchema       persistence.DBSchema = media.NewDBSchema("media")
	LinkSchema        persistence.DBSchema = link.NewDBSchema("link")
	WatchEventSchema  persistence.DBSchema = watchevent.NewDBSchema("watch_event")
	SearchIndexSchema persistence.DBSchema = searchindex.NewDBSchema("search_index")
	SharingSchema     persistence.DBSchema = sharing.NewDBSchema("sharing")
)
