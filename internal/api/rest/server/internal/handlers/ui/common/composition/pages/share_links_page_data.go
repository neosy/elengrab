package pages

import "html/template"

// Share links page
type ShareLinksPageData struct {
	basePageData
	Values ShareLinksPageValues
}

type ShareLinksPageValues struct {
	BasePageValues

	Links []ShareLinksPageValueLink

	ShareLinkDialog ShareLinkDialogValues
}

type ShareLinksPageValueLink struct {
	Title string

	LinkURL     string
	ExpiresText string
	Expired     bool

	ThumbnailURL string

	TypeLabel string
	OwnerName string

	EditIcon   template.HTML
	CopyIcon   template.HTML
	CopiedIcon template.HTML
	DeleteIcon template.HTML

	EditDisabled bool
}
