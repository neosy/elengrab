package pages

// Pages
var (
	IndexPage = page{
		key:      "index-page",
		fileName: "index.html",
	}
	UserDownloadsPage = page{
		key:      "user-downloads-page",
		fileName: "user-downloads.html",
	}
	ChannelPage = page{
		key:      "channel-page",
		fileName: "channel.html",
	}
	ShareLinksPage = page{
		key:      "share-links-page",
		fileName: "share-links.html",
	}
	AuthRegisterPage = page{
		key:      "auth-register-page",
		fileName: "auth-register.html",
	}
	AuthLoginPage = page{
		key:      "auth-login-page",
		fileName: "auth-login.html",
	}
	WatchPage = page{
		key:      "watch-page",
		fileName: "watch.html",
	}
	EditMediaPage = page{
		key:      "edit-media-page",
		fileName: "edit-media.html",
	}
	AdminPage = page{
		key:      "admin-page",
		fileName: "admin.html",
	}
	ErrorPage = page{
		key:      "error-page",
		fileName: "error.html",
	}

	pages = []page{
		IndexPage,
		UserDownloadsPage,
		ChannelPage,
		ShareLinksPage,

		AuthRegisterPage,
		AuthLoginPage,

		WatchPage,
		EditMediaPage,

		AdminPage,

		ErrorPage,
	}
)

func AllPages() []page {
	return pages
}

type page struct {
	key      string
	fileName string
}

func (p *page) Key() string {
	return p.key
}

func (p *page) FileName() string {
	return p.fileName
}
