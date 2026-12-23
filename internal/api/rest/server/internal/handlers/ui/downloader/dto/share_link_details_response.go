package dto

type ShareLinkDetailsResponse struct {
	Code      string  `json:"code"`
	LinkURL   string  `json:"linkUrl"`
	ExpiresAt *string `json:"expiresAt"`
}
