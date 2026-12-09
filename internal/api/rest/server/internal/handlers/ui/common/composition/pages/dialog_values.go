package pages

import (
	"html/template"

	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages/types"
)

type AboutDialogValues struct {
	LogoIcon   template.HTML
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
	LogoIcon template.HTML

	VisibilityList []types.VisibilityOption
	Visibility     string
}

type DownloadListDialogValues struct {
	LogoIcon          template.HTML
	GetListButtonIcon template.HTML
}
