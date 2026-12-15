package pages

import (
	"html/template"

	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages/types"
)

type PagesListValues struct {
	RowsFragmentValues

	HeaderActionsSearchButtonIcon   template.HTML
	HeaderActionsDownloadButtonIcon template.HTML
	HeaderActionsAvatarTitle        string

	UserAvatar UserAvatar

	ItemsCount int

	ShowHistorySearch   bool
	SearchBackArrowIcon template.HTML

	SearchQuery string

	UploadMenuContent template.HTML

	ActiveContentType string
	ContentTypeTabs   []types.ContentTypeTab

	ActiveViewMode string
	ViewModeTabs   []types.ViewModeTab

	HasCreateAccess         bool
	HasWriteOperationAccess bool

	VideoPreview VideoPreview

	AboutDialog        AboutDialogValues
	UploadFileDialog   UploadFileDialogValues
	DownloadListDialog DownloadListDialogValues
	ShareLinkDialog    ShareLinkDialogValues
}

type UserAvatar struct {
	Icon       template.HTML
	ActionMode string
}

type VideoPreview struct {
	SoundOnIcon    template.HTML
	SoundOffIcon   template.HTML
	PlayIcon       template.HTML
	PauseIcon      template.HTML
	AddToQueueIcon template.HTML
}
