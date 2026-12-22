package pages

import (
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages/types"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/paths"
)

// Edit media page
type (
	EditMediaPageData struct {
		BasePaths  paths.HttpPaths
		BaseValues baseValues
		BaseIcons  baseIcons
		Paths      PagePaths
		Values     EditMediaPageValues
		Extra      map[string]any
	}

	EditMediaPageValues struct {
		MediaTitle       string
		MediaDescription string

		PatchURL string

		Visibility     string
		VisibilityList []types.VisibilityOption
	}
)
