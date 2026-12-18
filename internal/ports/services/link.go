package pservices

import "time"

type LinkClickRequest struct {
	LinkURL string

	ClickedBy *string

	IPAddress string
	UserAgent *string
	Referrer  *string
}

type CreateLinkRequest struct {
	OriginalURL    string
	LinkCodeLength *uint8
	MatchLinkURL   bool
	MaxClicks      *uint16
	AllowedUserIDs []string
	AllowedIPs     []string
	ExpiresAt      *time.Time
	Deterministic  *bool
}
