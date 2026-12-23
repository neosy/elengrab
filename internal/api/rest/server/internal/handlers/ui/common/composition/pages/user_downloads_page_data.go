package pages

// User downloads page
type UserDownloadsPageData struct {
	basePageData

	Values UserDownloadsPageValues
}

type UserDownloadsPageValues struct {
	PagesListValues

	GrabForm   MediaGrabForm
	UserHeader UserDownloadsHeader
}

type UserDownloadsHeader struct {
	ListHeader
}
