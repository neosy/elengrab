package pages

import (
	"html/template"

	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/menu"
)

type BasePageValues struct {
	baseHeaderValues
	baseFooterValues

	UserAvatar UserAvatar

	ShowNavigationMenu  bool
	NavigationMenuItems menu.NavigationMenuIctions

	HasMediaDownloadCreateAccess bool
	HasWriteAccess               bool
}

type UserAvatar struct {
	Icon       template.HTML
	ActionMode string
}
