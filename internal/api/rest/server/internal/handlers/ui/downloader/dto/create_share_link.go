package dto

type CreateShareLinkRequest struct {
	TTL_Days         int  `json:"ttlDays" validate:"omitempty"`
	NonDeterministic bool `json:"nonDeterministic,omitempty"`
}
