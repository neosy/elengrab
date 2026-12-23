package pages

import "github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/paths"

type basePageData struct {
	BasePaths  paths.HttpPaths
	BaseValues baseValues
	BaseIcons  baseIcons
	Paths      PagePaths
	Extra      map[string]any
}
