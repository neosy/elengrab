package share

import (
	"log/slog"

	"github.com/neosy/elengrab/internal/ports/persistence"
)

type Share struct {
	logger *slog.Logger

	// Repositories
	shareRepo persistence.ShareRepositoryFactory
}

func NewShare(
	logger *slog.Logger,
	shareRepo persistence.ShareRepositoryFactory,
) *Share {
	return &Share{
		logger:    logger,
		shareRepo: shareRepo,
	}
}
