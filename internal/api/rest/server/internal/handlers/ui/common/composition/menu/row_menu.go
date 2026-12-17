package menu

import (
	"strings"

	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/icons"
	httppaths "github.com/neosy/elengrab/internal/api/rest/server/internal/paths"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

const (
	RowMenuActionItemIDKey = "{itemId}"
	RowMenuActionURLKey    = "{url}"
)

type rowMenuAction struct {
	menuAction
	icon               icons.Icon
	visibleStatuses    []dtypes.MediaDownloadStatus
	disallowRefreshing bool

	requireVisibilityPublic bool
	requireEditAccess       bool
	requireDeleteAccess     bool
	requireSourceType       dtypes.MediaDownloadSourceType
}

const (
	rowMenuActionErrorInfo       = "error-info"
	rowMenuActionCreateShortLink = "create-short-link"
	rowMenuActionCopyShortLink   = "copy-short-link"
	rowMenuActionDeleteShortLink = "delete-short-link"
	rowMenuActionEdit            = "edit"
)

var rowMenuActions = []rowMenuAction{
	{
		RenderType: renderTypeLink,
		Action:     "watch",
		Title:      "Watch",
		Link: linkOptions{
			URLTemplate: httppaths.DownloaderGroup + httppaths.MediaItemPath,
			Placeholder: RowMenuActionItemIDKey,
			NewTab:      false,
		},

		icon:                icons.DownloaderRowMenuPlayIcon,
		visibleStatuses:     dtypes.MediaDownloadCompletedStatuses(),
		requireEditAccess:   false,
		requireDeleteAccess: false,
	},

	{
		RenderType: renderTypeLink,
		Action:     "open-original",
		Title:      "Open original in new tab",
		Link: linkOptions{
			URLTemplate: RowMenuActionURLKey,
			Placeholder: RowMenuActionURLKey,
			NewTab:      true,
		},

		icon:                icons.DownloaderRowMenuExternalLinkIcon,
		requireSourceType:   dtypes.MediaDownloadSourceTypeURL,
		requireEditAccess:   false,
		requireDeleteAccess: false,
	},

	{
		RenderType: renderTypeAction,
		Action:     rowMenuActionErrorInfo,
		Title:      "Error Information",

		icon:                icons.DownloaderRowMenuUpdateErrorInfoIcon,
		visibleStatuses:     []dtypes.MediaDownloadStatus{dtypes.MediaDownloadStatusFailed},
		requireDeleteAccess: true,
	},

	{
		RenderType: renderTypeDivider,
	},

	{
		RenderType: renderTypeAction,
		Action:     "share",
		Title:      "Share",
		Link: linkOptions{
			URLTemplate: httppaths.DownloaderGroup + httppaths.MediaItemShareLinkPath,
			Placeholder: RowMenuActionItemIDKey,
		},

		icon:              icons.DownloaderRowMenuShareIcon,
		visibleStatuses:   dtypes.MediaDownloadCompletedStatuses(),
		requireEditAccess: true,
	},

	{
		RenderType: renderTypeAction,
		Action:     "share-via",
		Title:      "Share via…",
		Link: linkOptions{
			URLTemplate: httppaths.DownloaderGroup + httppaths.MediaItemShareLinkPath,
			Placeholder: RowMenuActionItemIDKey,
		},

		icon:            icons.DownloaderRowMenuShareViaIcon,
		visibleStatuses: dtypes.MediaDownloadCompletedStatuses(),
	},

	{
		RenderType: renderTypeAction,
		Action:     rowMenuActionCreateShortLink,
		Title:      "Copy short link",
		Link: linkOptions{
			URLTemplate: httppaths.DownloaderGroup + httppaths.MediaItemShortLinkPath,
			Placeholder: RowMenuActionItemIDKey,
		},

		icon:              icons.DownloaderRowMenuCopyLinkIcon,
		visibleStatuses:   dtypes.MediaDownloadCompletedStatuses(),
		requireEditAccess: true,
	},

	{
		RenderType: renderTypeAction,
		Action:     rowMenuActionCopyShortLink,
		Title:      "Copy short link",
		Link: linkOptions{
			URLTemplate: httppaths.DownloaderGroup + httppaths.MediaItemShortLinkPath,
			Placeholder: RowMenuActionItemIDKey,
		},

		icon:            icons.DownloaderRowMenuCopyLinkIcon,
		visibleStatuses: dtypes.MediaDownloadCompletedStatuses(),
	},

	{
		RenderType: renderTypeAction,
		Action:     rowMenuActionDeleteShortLink,
		Title:      "Delete short link",
		Link: linkOptions{
			URLTemplate: httppaths.DownloaderGroup + httppaths.MediaItemShortLinkPath,
			Placeholder: RowMenuActionItemIDKey,
		},

		icon:              icons.DownloaderRowMenuDeleteLinkIcon,
		visibleStatuses:   dtypes.MediaDownloadCompletedStatuses(),
		requireEditAccess: true,
	},

	{
		RenderType: renderTypeDivider,
	},

	{
		RenderType: renderTypeAction,
		Action:     "refresh",
		Title:      "Refresh Media Information",
		Link: linkOptions{
			URLTemplate: httppaths.DownloaderGroup + httppaths.MediaItemRefreshPath,
			Placeholder: RowMenuActionItemIDKey,
			NewTab:      false,
		},

		icon:                icons.DownloaderRowMenuUpdateMetadataIcon,
		visibleStatuses:     dtypes.MediaDownloadCompletedStatuses(),
		disallowRefreshing:  true,
		requireEditAccess:   true,
		requireDeleteAccess: false,
	},

	{
		RenderType: renderTypeLink,
		Action:     "edit",
		Title:      "Edit",
		Link: linkOptions{
			URLTemplate: httppaths.DownloaderGroup + httppaths.MediaItemEditPath,
			Placeholder: RowMenuActionItemIDKey,
			NewTab:      false,
		},

		icon:                icons.DownloaderRowMenuEditIcon,
		visibleStatuses:     dtypes.MediaDownloadEditableStatuses(),
		requireEditAccess:   true,
		requireDeleteAccess: false,
	},

	{
		RenderType: renderTypeDivider,
	},

	{
		RenderType: renderTypeAction,
		Action:     "delete",
		Title:      "Delete",
		Link: linkOptions{
			URLTemplate: httppaths.DownloaderGroup + httppaths.MediaItemPath,
			Placeholder: RowMenuActionItemIDKey,
		},

		icon:                icons.DownloaderRowMenuDeleteIcon,
		visibleStatuses:     dtypes.MediaDownloadDeletableStatuses(),
		requireEditAccess:   false,
		requireDeleteAccess: true,
	},
}

func RowMenuActions(
	mapReplaceUrl map[string]string,
	status dtypes.MediaDownloadStatus,
	sourceType dtypes.MediaDownloadSourceType,
	hasEditAccess bool,
	hasDeleteAccess bool,
	opts ...MenuActionOption,
) []rowMenuAction {
	actions := make([]rowMenuAction, 0, len(rowMenuActions))
	var (
		lastRenderType renderType
		options        = NewMenuActionOptions(opts...)
	)

	for _, a := range rowMenuActions {
		if len(a.visibleStatuses) > 0 && !status.Contains(a.visibleStatuses) {
			continue
		}

		if status == dtypes.MediaDownloadStatusRefreshing && a.disallowRefreshing {
			continue
		}

		if a.requireSourceType != dtypes.MediaDownloadSourceTypeNone && a.requireSourceType != sourceType {
			continue
		}

		if a.requireEditAccess && !hasEditAccess {
			continue
		}

		if a.requireDeleteAccess && !hasDeleteAccess {
			continue
		}

		if a.requireVisibilityPublic && options.Visibility != dtypes.MediaVisibilityPublic {
			continue
		}

		switch a.Action {
		case rowMenuActionCreateShortLink:
			if options.HasShareLink {
				continue
			}
		case rowMenuActionCopyShortLink:
			if !options.HasShareLink {
				continue
			}
		case rowMenuActionDeleteShortLink:
			if !options.HasShareLink {
				continue
			}
		case rowMenuActionEdit:
			if !options.HasMetadata {
				continue
			}
		}

		if a.RenderType == renderTypeDivider {
			if len(actions) == 0 {
				continue
			}
			if lastRenderType == renderTypeDivider {
				continue
			}
		}

		lastRenderType = a.RenderType

		actions = append(actions, a)
		action := &actions[len(actions)-1]

		if action.icon.FileName() != "" {
			action.IconSvg = action.icon.FileHTML()
		}

		if key := action.Link.Placeholder; key != "" {
			value, ok := mapReplaceUrl[key]
			if ok {
				action.Link.URLTemplate = strings.Replace(action.Link.URLTemplate, key, value, 1)
			}
		}

		if action.Action == rowMenuActionErrorInfo && options.ErrorText != "" {
			action.Text = options.ErrorText
		}
	}

	if len(actions) > 0 && actions[len(actions)-1].RenderType == renderTypeDivider {
		actions = actions[:len(actions)-1]
	}

	return actions
}
