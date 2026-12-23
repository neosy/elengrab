package dto

import "time"

type CreateShareLinkRequest struct {
	TTL_Days         int  `json:"ttlDays" validate:"omitempty,gte=0"`
	NonDeterministic bool `json:"nonDeterministic,omitempty"`
}

func (req *CreateShareLinkRequest) TTL() time.Duration {
	return time.Duration(req.TTL_Days) * time.Hour * 24
}

func (req *CreateShareLinkRequest) ExpiresAt() *time.Time {
	if req == nil {
		return nil
	}

	ttl := req.TTL()
	if ttl == 0 {
		return nil
	}

	return new(time.Now().Add(ttl))
}
