package dto

type ClearQueueRequest struct {
	Scope    string `json:"scope" validate:"omitempty,clearQueueScope"`
	UserName string `json:"userName" validate:"omitempty"`
}
