package pages

// Share links page
type ShareLinksPageData struct {
	basePageData
	Values ShareLinksPageValues
}

type ShareLinksPageValues struct {
	BasePageValues

	Links []ShareLinksPageValueLink
}

type ShareLinksPageValueLink struct {
	Title        string
	LinkURL      string
	ThumbnailURL string
	Expired      bool
}
