package pagesdata

import (
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/icons"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/menu"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages"
	"github.com/neosy/elengrab/internal/app/usecases/dto"
	dauth "github.com/neosy/elengrab/internal/domain/auth"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
	"github.com/neosy/elengrab/internal/pkg/humanize"
)

func BuildBasePageValues(
	authCtx dauth.AuthContext,
	demoMode bool,
	systemInfo dto.SystemInfoResponse,
	hasMediaDownloadCreateAccess func(authCtx dauth.AuthContext) bool,
	hasWriteAccess func(authCtx dauth.AuthContext) bool,
) pages.BasePageValues {
	var (
		userAvatarActionMode = "none"
		userMenuAvatarTitle  = ""
	)
	if !demoMode {
		if authCtx.UserType() < dtypes.UserTypeUser {
			userAvatarActionMode = "login"
			userMenuAvatarTitle = "Login"
		} else {
			userAvatarActionMode = "menu"
			userMenuAvatarTitle = "Account menu"
		}
	}

	return pages.BasePageValues{
		UserMenuAvatarTitle: userMenuAvatarTitle,

		UserAvatar: pages.UserAvatar{
			Icon:       icons.UserAvatarIconByType(authCtx.UserType()).HTML(),
			ActionMode: userAvatarActionMode,
		},

		ShowNavigationMenu:  true,
		NavigationMenuItems: menu.NavigationMenuActions(authCtx.Login, hasWriteAccess(authCtx)),

		HasMediaDownloadCreateAccess: hasMediaDownloadCreateAccess(authCtx),
		HasWriteAccess:               hasWriteAccess(authCtx),

		DiskFree: humanize.Bytes(int64(systemInfo.DiskFree)),
		DiskUsed: humanize.Bytes(int64(systemInfo.DiskUsed)),
	}
}
