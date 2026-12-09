package pages

import (
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages/types"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

func BuildContentTypeTabs(
	contentTypeList []dtypes.QueryMediaContentType,
	activeMode dtypes.QueryMediaContentType,
) []types.ContentTypeTab {
	var tabs []types.ContentTypeTab

	for _, mode := range contentTypeList {
		tab := types.ContentTypeTab{
			Label:  mode.Label(),
			Value:  mode.String(),
			Active: mode == activeMode,
		}

		tabs = append(tabs, tab)
	}

	return tabs
}

func BuildViewModeTabs(activeMode dtypes.QueryMediaViewMode) []types.ViewModeTab {
	var tabs []types.ViewModeTab

	for _, mode := range dtypes.ViewModeList() {
		tab := types.ViewModeTab{
			Label:  mode.Label(),
			Value:  mode.String(),
			Active: mode == activeMode,
		}

		tabs = append(tabs, tab)
	}

	return tabs
}
