package pages

import (
	"html/template"

	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages/types"
)

type PagesListValues struct {
	BasePageValues
	RowsFragmentValues

	HeaderActionsSearchButtonIcon   template.HTML
	HeaderActionsDownloadButtonIcon template.HTML

	ItemsCount int

	ShowHistorySearch   bool
	SearchBackArrowIcon template.HTML

	SearchQuery string

	UploadMenuContent template.HTML

	ActiveContentType string
	ContentTypeTabs   []types.ContentTypeTab

	ActiveViewMode string
	ViewModeTabs   []types.ViewModeTab

	VideoPreview VideoPreview

	UploadFileDialog   UploadFileDialogValues
	DownloadListDialog DownloadListDialogValues
	ShareLinkDialog    ShareLinkDialogValues
}

type VideoPreview struct {
	SoundOnIcon    template.HTML
	SoundOffIcon   template.HTML
	PlayIcon       template.HTML
	PauseIcon      template.HTML
	AddToQueueIcon template.HTML
}
