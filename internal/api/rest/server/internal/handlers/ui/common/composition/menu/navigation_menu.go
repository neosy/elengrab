package menu

import (
	"html/template"

	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/icons"
	httppaths "github.com/neosy/elengrab/internal/api/rest/server/internal/paths"
)

type (
	NavigationMenuAction struct {
		Title  string
		Action string
		Link   linkOptions
		IconID string
		Icon   template.HTML

		requireAuthentication bool
	}
	NavigationMenuIctions []NavigationMenuAction
)

const (
	navigationMenuActionMyDownloads = "my-downloads"
)

var navigationMenuActions = []NavigationMenuAction{
	{
		Title:  "Home",
		Action: "home",
		Link: linkOptions{
			URL:    "/",
			NewTab: false,
		},
		IconID: icons.HomeIcon.IconID(),
		Icon:   icons.HomeIcon.SpriteHTML(),
	},

	{
		Title:  "My Downloads",
		Action: navigationMenuActionMyDownloads,
		Link: linkOptions{
			NewTab: false,
		},
		IconID:                icons.ListIcon.IconID(),
		Icon:                  icons.ListIcon.SpriteHTML(),
		requireAuthentication: true,
	},

	{
		Title:  "Public Links",
		Action: "public-links",
		Link: linkOptions{
			URL:    httppaths.ShareLinksPath,
			NewTab: false,
		},
		IconID:                icons.LinkSingleHorizontalIcon.IconID(),
		Icon:                  icons.LinkSingleHorizontalIcon.SpriteHTML(),
		requireAuthentication: true,
	},
}

func NavigationMenuActions(userLogin string, isAuthenticated bool) []NavigationMenuAction {
	actions := make([]NavigationMenuAction, 0, len(navigationMenuActions))

	for _, action := range navigationMenuActions {
		if action.requireAuthentication && !isAuthenticated {
			continue
		}

		switch action.Action {
		case navigationMenuActionMyDownloads:
			if userLogin == "" {
				continue
			}

			action.Link.URL = httppaths.BuildRootUserDownloadsPath(userLogin)
		}

		actions = append(actions, action)
	}

	return actions
}
