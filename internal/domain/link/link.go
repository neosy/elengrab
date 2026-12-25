package dlink

import (
	"time"

	"uuid"
)

type Link struct {
	// Unique identifier of the link
	LinkID uuid.UUID

	// Original (long) URL to be shortened
	OriginalURL string

	// Generated short code used in the shortened URL, e.g., "abc123
	ShortCode string

	// Indicates if the full short URL should be used for exact match
	IsMatchShortURL bool

	// Maximum number of allowed clicks; nil means unlimited
	MaxClicks *uint16

	// Array of user IDs allowed to access the link; nil means no restrictions
	AllowedUserIDs []string

	// Array of IP addresses allowed to access the link; nil means no restrictions
	AllowedIPs []string

	// Expiration date and time for the link; nil means no expiration
	ExpiresAt *time.Time

	// Timestamp when the link was created
	CreatedAt time.Time

	// Timestamp when the link was last updated
	UpdatedAt time.Time

	// Timestamp when the link was soft-deleted
	DeletedAt *time.Time
}

// IsExpired reports whether the link has expired at the specified time.
func (l *Link) IsExpired(now time.Time) bool {
	return l.ExpiresAt != nil && !l.ExpiresAt.After(now.UTC())
}
