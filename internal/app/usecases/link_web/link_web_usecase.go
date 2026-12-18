package linkweb

import (
	"log/slog"
	"time"

	"github.com/neosy/elengrab/internal/app/usecases/link"
	"github.com/neosy/elengrab/internal/app/usecases/link_web/internal/share"
	"github.com/neosy/elengrab/internal/app/usecases/link_web/mappers"
	"github.com/neosy/elengrab/internal/ports/persistence"
)

const (
	defaultRefreshThreshold = 7 * 24 * time.Hour
)

type Dependencies struct {
	// Services
	Link link.Link

	// Repositories
	ShareRepo persistence.ShareRepositoryFactory
}

type Options struct {
	BaseShortURL     string
	BaseShareURL     string
	ShortCodeLength  uint8
	ShortLinkTTL     time.Duration
	RefreshThreshold time.Duration
}

type linkWeb struct {
	logger  *slog.Logger
	mappers *mappers.Mappers

	// services
	link link.Link

	// usecases
	share *share.Share

	// options
	options Options
}

func NewLinkWeb(logger *slog.Logger, deps Dependencies, options Options) *linkWeb {
	if options.RefreshThreshold == 0 {
		options.RefreshThreshold = defaultRefreshThreshold
	}

	return &linkWeb{
		logger:  logger,
		mappers: mappers.NewMappers(),

		// services
		link: deps.Link,

		// usecases
		share: share.NewShare(logger, deps.ShareRepo),

		// options
		options: options,
	}
}
