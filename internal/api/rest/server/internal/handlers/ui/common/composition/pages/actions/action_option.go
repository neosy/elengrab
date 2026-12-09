package actions

import "github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages/types"

type actionOption struct {
	action              types.ActionItem
	needCurrentUserPage bool
}
