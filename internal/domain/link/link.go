package dlink

import (
	"slices"
	"time"

	"uuid"

	linkerr "github.com/neosy/elengrab/internal/app/usecases/link/errors"
	ptrx "github.com/neosy/elengrab/internal/pkg/utils/pointer"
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

// Validate validates the link.
func (l *Link) Validate() error {
	if l == nil {
		return nil
	}

	if l.IsExpired(time.Now()) {
		return linkerr.ErrLinkExpired
	}

	return nil
}

// Clone returns a deep copy of the link.
func (l *Link) Clone() *Link {
	if l == nil {
		return nil
	}

	copyLink := *l

	copyLink.MaxClicks = ptrx.Clone(l.MaxClicks)
	copyLink.AllowedUserIDs = slices.Clone(l.AllowedUserIDs)
	copyLink.AllowedIPs = slices.Clone(l.AllowedIPs)
	copyLink.ExpiresAt = ptrx.Clone(l.ExpiresAt)
	copyLink.DeletedAt = ptrx.Clone(l.DeletedAt)

	return &copyLink
}

// IsExpired reports whether the link has expired at the specified time.
func (l *Link) IsExpired(now time.Time) bool {
	return l.ExpiresAt != nil && !l.ExpiresAt.After(now.UTC())
}

// IsChanged reports whether the link's mutable fields differ from the original.
func (l *Link) IsChanged(original *Link) bool {
	return l.OriginalURL != original.OriginalURL ||
		l.IsMatchShortURL != original.IsMatchShortURL ||
		!ptrx.Equal(l.MaxClicks, original.MaxClicks) ||
		!slices.Equal(l.AllowedUserIDs, original.AllowedUserIDs) ||
		!slices.Equal(l.AllowedIPs, original.AllowedIPs) ||
		!ptrx.Equal(l.ExpiresAt, original.ExpiresAt)
}

// Normalize normalizes the link's fields before saving.
func (l *Link) Normalize() {
	if l == nil {
		return
	}

	if l.ExpiresAt != nil && l.ExpiresAt.IsZero() {
		l.ExpiresAt = nil
	}
}
