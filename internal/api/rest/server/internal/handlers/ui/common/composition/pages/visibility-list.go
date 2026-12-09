package pages

import (
	"slices"

	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages/types"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

var (
	visibilityList []types.VisibilityOption
)

func init() {
	visibilityList = newVisibilityList()
}

func VisibilityList() []types.VisibilityOption {
	return slices.Clone(visibilityList)
}

func newVisibilityList() []types.VisibilityOption {
	var list = make([]types.VisibilityOption, len(dtypes.MediaVisibilityList()))
	for i, v := range dtypes.MediaVisibilityList() {
		list[i] = types.VisibilityOption{
			Value: v.String(),
			Label: v.Label(),
		}
	}
	return list
}
