package dto

type SearchRequest struct {
	QueryText   string `json:"query" validate:"max=100"`
	ContentType string `json:"contentType" validate:"omitempty,contentType"`
	ViewMode    string `json:"viewMode" validate:"omitempty,viewMode"`

	PagePath  string `json:"pagePath" validate:"omitempty"`
	UserName  string `json:"userName" validate:"omitempty"`
	ChannelID string `json:"channelId" validate:"omitempty"`
}
