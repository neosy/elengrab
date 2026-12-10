package dto

type ClearQueueRequest struct {
	Scope    string `json:"scope" validate:"omitempty,clearScope"`
	UserName string `json:"userName" validate:"omitempty"`
}
