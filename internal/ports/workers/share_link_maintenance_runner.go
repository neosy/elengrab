package pworkers

import (
	"context"
)

// ShareLinkMaintenanceRunner
type ShareLinkMaintenanceRunner interface {
	SyncWithLinks(ctx context.Context) error
}
