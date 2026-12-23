package dto

import "time"

type PatchShareLinkRequest struct {
	TTL_Days int `json:"ttlDays" validate:"omitempty,gte=0"`
}

type PatchShareLinkResponse struct {
	ExpiresText string `json:"expiresText"`
}

func (req *PatchShareLinkRequest) TTL() time.Duration {
	return time.Duration(req.TTL_Days) * time.Hour * 24
}

func (req *PatchShareLinkRequest) ExpiresAt(now time.Time) *time.Time {
	if req == nil {
		return nil
	}

	ttl := req.TTL()
	if ttl == 0 {
		return nil
	}

	return new(now.Add(ttl))
}

func (req *PatchShareLinkRequest) IsExpired(now time.Time) bool {
	expiresAt := req.ExpiresAt(now)

	return expiresAt != nil && !expiresAt.UTC().After(now.UTC())
}
