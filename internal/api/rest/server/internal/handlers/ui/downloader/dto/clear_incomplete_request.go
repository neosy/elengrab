package dto

type ClearIncompleteRequest struct {
	Scope    string `json:"scope" validate:"omitempty,clearScope"`
	UserName string `json:"userName" validate:"omitempty"`
}
