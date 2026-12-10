package actions

import (
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages/types"
	dauth "github.com/neosy/elengrab/internal/domain/auth"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

var userDownloadsContentTypeActionOptions = map[dtypes.QueryMediaContentType][]actionOption{
	dtypes.QueryMediaContentTypeInProgress: {
		{
			action: types.ActionItem{
				Action: "in-progress-clear-queue",
				Label:  "Clear queue",
			},
			needCurrentUserPage: true,
		},
		{
			action: types.ActionItem{
				Action: "in-progress-clear-incomplete",
				Label:  "Clear All",
			},
			needCurrentUserPage: true,
		},
	},
}

func BuildUserDownloadsPageActions(
	authCtx dauth.AuthContext,
	contentType dtypes.QueryMediaContentType,
	isCurrentUserPage bool,
) []types.ActionItem {
	opts, exists := userDownloadsContentTypeActionOptions[contentType]
	if !exists {
		return nil
	}

	return buildActions(opts,
		func(action types.ActionItem, opt actionOption) bool {
			if opt.needCurrentUserPage {
				return isCurrentUserPage || authCtx.IsAdmin()
			}
			return true
		},
	)
}
