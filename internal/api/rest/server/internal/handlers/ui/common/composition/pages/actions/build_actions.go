package actions

import (
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages/types"
)

func buildActions(
	options []actionOption,
	shouldInclude func(types.ActionItem, actionOption) bool,
) []types.ActionItem {
	actions := make([]types.ActionItem, 0, len(options))

	for _, opt := range options {
		if shouldInclude != nil && !shouldInclude(opt.action, opt) {
			continue
		}

		actions = append(actions, opt.action)
	}

	return actions
}
