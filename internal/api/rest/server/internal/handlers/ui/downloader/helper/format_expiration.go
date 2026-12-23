package helper

import (
	"time"

	"github.com/neosy/elengrab/internal/pkg/humanize"
)

func FormatExpirationText(now time.Time, expiresAt *time.Time) string {
	if expiresAt == nil || expiresAt.IsZero() {
		return "Never expires"
	}

	return "Expires in " + humanize.TimeElapsed(now, *expiresAt)
}
