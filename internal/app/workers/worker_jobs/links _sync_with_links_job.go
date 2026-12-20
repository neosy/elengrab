package wjobs

import (
	"log/slog"

	"github.com/neosy/elengrab/internal/pkg/workers"
	pworkers "github.com/neosy/elengrab/internal/ports/workers"
)

func NewSharesSyncWithLinksJob(logger *slog.Logger, runner pworkers.ShareLinkMaintenanceRunner) workers.Job {
	return workers.NewJob(
		"SharesSyncWithLinks",
		workers.WrapJobExecute(logger, runner.SyncWithLinks),
	)
}
