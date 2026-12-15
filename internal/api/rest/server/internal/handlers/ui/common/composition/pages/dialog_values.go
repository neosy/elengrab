package pages

import (
	"html/template"

	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages/types"
)

type DialogValues struct {
	LogoIcon template.HTML
}

type AboutDialogValues struct {
	DialogValues

	DonateIcon template.HTML

	VersionLinkEnabled bool

	ShowDeveloperInAbout    bool
	ShowDonationLinkInAbout bool

	Version       string
	GoVersion     string
	YtDlpVersion  string
	FFmpegVersion string
	DenoVersion   string
}

type UploadFileDialogValues struct {
	DialogValues

	VisibilityList []types.VisibilityOption
	Visibility     string
}

type DownloadListDialogValues struct {
	DialogValues

	GetListButtonIcon template.HTML
}

type ShareLinkDialogValues struct {
	DialogValues
}
