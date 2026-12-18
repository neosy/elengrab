package migrations

import (
	"github.com/neosy/elengrab/internal/app/usecases/downloader"
	"github.com/neosy/elengrab/internal/app/usecases/migrations/internal/dependencies"
	sharelink "github.com/neosy/elengrab/internal/app/usecases/share_link"
	"github.com/neosy/elengrab/internal/app/usecases/thumbnail"
	pstorage "github.com/neosy/elengrab/internal/ports/storage"
)

type Usecases struct {
	Downloader downloader.InternalDownloader
	Thumbnail  thumbnail.Thumbnail
	ShareLink  sharelink.ShareLinkMigrator
}
type Services = dependencies.Services

type Dependencies struct {
	DownloadsStorage pstorage.DownloadsStorage

	Usecases Usecases
	Services Services
}
