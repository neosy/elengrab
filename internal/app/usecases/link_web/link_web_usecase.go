package linkweb

import (
	"log/slog"
	"time"

	"github.com/neosy/elengrab/internal/app/usecases/link"
)

const (
	defaultRefreshThreshold = 7 * 24 * time.Hour
)

type Dependencies struct {
	// Services
	Link link.Link
}

type Options struct {
	BaseShortURL     string
	BaseShareURL     string
	ShortCodeLength  uint8
	ShortLinkTTL     time.Duration
	RefreshThreshold time.Duration
}

type linkWeb struct {
	logger *slog.Logger

	// services
	link link.Link

	// options
	options Options
}

func NewLinkWeb(logger *slog.Logger, deps Dependencies, options Options) *linkWeb {
	if options.RefreshThreshold == 0 {
		options.RefreshThreshold = defaultRefreshThreshold
	}

	return &linkWeb{
		logger: logger,

		// services
		link: deps.Link,

		// options
		options: options,
	}
}
