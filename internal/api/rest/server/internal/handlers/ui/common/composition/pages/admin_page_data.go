package pages

import (
	"html/template"

	navmenu "github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/admin/nav_menu"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/paths"
)

// Admin page
type (
	AdminPageData struct {
		BasePaths  paths.HttpPaths
		BaseValues baseValues
		BaseIcons  baseIcons
		Paths      PagePaths
		Values     AdminPageValues
		Extra      map[string]any
	}

	AdminPageValues struct {
		UserAvatar

		PageTitle        string
		PageName         string
		IsPageLogoSymbol bool
		PageLogoHTML     template.HTML
		NavMenu          []navmenu.MenuItem

		ContentTemplateName string
		ContentHTML         template.HTML
	}
)
