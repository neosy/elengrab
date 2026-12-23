package sharelink

import (
	"log/slog"
	"time"

	"github.com/neosy/elengrab/internal/app/usecases/link"
	"github.com/neosy/elengrab/internal/app/usecases/share_link/internal/share"
	"github.com/neosy/elengrab/internal/app/usecases/share_link/mappers"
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

type shareLink struct {
	logger  *slog.Logger
	mappers *mappers.Mappers

	// Services
	link link.Link

	// Usecases
	share *share.Share

	// Options
	options Options
}

func NewShareLink(logger *slog.Logger, deps Dependencies, options Options) *shareLink {
	if options.RefreshThreshold == 0 {
		options.RefreshThreshold = defaultRefreshThreshold
	}

	return &shareLink{
		logger:  logger,
		mappers: mappers.NewMappers(),

		// Services
		link: deps.Link,

		// Usecases
		share: share.NewShare(logger, deps.ShareRepo),

		// Options
		options: options,
	}
}

func (u *shareLink) ShortCodeLength() uint8 {
	return u.options.ShortCodeLength
}
