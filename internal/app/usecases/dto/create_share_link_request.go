package dto

import "time"

type CreateShareLinkRequest struct {
	URL           string
	TTL           time.Duration
	Deterministic bool
}
