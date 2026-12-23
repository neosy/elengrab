package downloader

import (
	"slices"

	apperrors "github.com/neosy/elengrab/internal/app/errors"
	"github.com/neosy/elengrab/internal/app/usecases/downloader/internal/authz"
	"github.com/neosy/elengrab/internal/app/usecases/types"
	iconfig "github.com/neosy/elengrab/internal/config"
	dauth "github.com/neosy/elengrab/internal/domain/auth"
	ddownload "github.com/neosy/elengrab/internal/domain/download"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
	ierrors "github.com/neosy/elengrab/internal/errors"
	"github.com/neosy/elengrab/internal/exceptions"
)

// HasMediaDownloadCreateAccess reports whether the user is allowed to create media downloads,
// including anonymous users when guest access is enabled.
func (uc *downloader) HasCreateMediaDownloadAccess(authCtx dauth.AuthContext) bool {
	return uc.authz.HasMediaDownloadCreateAccess(authCtx.RoleIDs)
}

// validateWriteAccessAndNotify returns an error if the caller has no access to write operations
// in the current app mode and broadcasts a notification about the access restriction.
func (uc *downloader) validateWriteAccessAndNotify(
	authCtx dauth.AuthContext,
	broadcastNotificationModule types.BroadcastNotificationModule,
) error {
	broadcastTextError := func(text string) {
		if broadcastNotificationModule == types.BroadcastNotificationModuleNone {
			return
		}

		uc.broadcastNotification(
			authCtx.EventKey(),
			broadcastNotificationModule,
			types.BroadcastNotificationTypeError,
			text,
		)
	}

	if uc.demoMode {
		broadcastTextError("Operation not allowed in demo mode")
		return exceptions.DEMO_MODE_RESTRICTION.NewErrorx()
	}

	if !uc.authz.HasWriteAccess(authCtx.RoleIDs) {
		broadcastTextError("You must be authenticated to perform this action")
		return exceptions.UNAUTHORIZED.NewErrorx()
	}

	return nil
}

func (uc *downloader) validateDownloadEditableStatus(download *ddownload.MediaDownload) error {
	if !slices.Contains(dtypes.MediaDownloadEditableStatuses(), download.Status) {
		return ierrors.ErrMediaDownloadNotEditable
	}

	return nil
}

func (uc *downloader) validateDownloadDeletableStatus(download *ddownload.MediaDownload) error {
	if !slices.Contains(dtypes.MediaDownloadDeletableStatuses(), download.Status) {
		return ierrors.ErrDeleteAccessDenied
	}

	return nil
}

func (uc *downloader) validateDownloadViewAccess(
	authCtx dauth.AuthContext,
	download *ddownload.MediaDownload,
) error {
	if !uc.authz.HasMediaDownloadViewAccess(authCtx, download) {
		return ierrors.ErrAccessDenied
	}

	return nil
}

func (uc *downloader) validateDownloadEditAccess(
	authCtx dauth.AuthContext,
	download *ddownload.MediaDownload,
) error {
	if download == nil {
		return apperrors.ErrFuncParamNullPointer
	}

	if iconfig.DemoMode() {
		return ierrors.ErrDemoModeAccessDenied
	}

	if err := uc.validateDownloadEditableStatus(download); err != nil {
		return err
	}

	if err := uc.validateDownloadViewAccess(authCtx, download); err != nil {
		return err
	}

	if uc.authz.HasFullAccess(authCtx.RoleIDs) {
		return nil
	}

	if download.UserID == nil || authz.IsAnonymous(authCtx.RoleIDs) {
		return ierrors.ErrAccessDenied
	}

	if *download.UserID == authCtx.UserID {
		return nil
	}

	return ierrors.ErrAccessDenied
}

func (uc *downloader) validateDownloadDeleteAccess(authCtx dauth.AuthContext, download *ddownload.MediaDownload) error {
	if download == nil {
		return apperrors.ErrFuncParamNullPointer
	}

	if iconfig.DemoMode() {
		return ierrors.ErrDemoModeAccessDenied
	}

	if err := uc.validateDownloadDeletableStatus(download); err != nil {
		return err
	}

	if err := uc.validateDownloadViewAccess(authCtx, download); err != nil {
		return err
	}

	if uc.authz.HasFullAccess(authCtx.RoleIDs) {
		return nil
	}

	if download.UserID == nil || authCtx.IsAnonymous() {
		return ierrors.ErrAccessDenied
	}

	if *download.UserID == authCtx.UserID {
		return nil
	}

	return ierrors.ErrAccessDenied
}

func (uc *downloader) validateDownloadRetryAccess(authCtx dauth.AuthContext, download *ddownload.MediaDownload) error {
	if iconfig.DemoMode() {
		return ierrors.ErrDemoModeAccessDenied
	}

	if download.Status != dtypes.MediaDownloadStatusFailed {
		return ierrors.ErrMediaDownloadNotRetryable
	}

	return uc.validateDownloadDeleteAccess(authCtx, download)
}

// HasWriteAccess reports whether the user is allowed to perform operations other than read-only access.
func (uc *downloader) HasWriteAccess(authCtx dauth.AuthContext) bool {
	return uc.validateWriteAccessAndNotify(authCtx, types.BroadcastNotificationModuleNone) == nil
}

// HasDownloadEditAccess reports whether the user is allowed to edit the specified download.
func (uc *downloader) HasDownloadEditAccess(authCtx dauth.AuthContext, download *ddownload.MediaDownload) bool {
	return uc.validateDownloadEditAccess(authCtx, download) == nil
}

// HasDownloadDeleteAccess reports whether the user is allowed to delete the specified download.
func (uc *downloader) HasDownloadDeleteAccess(authCtx dauth.AuthContext, download *ddownload.MediaDownload) bool {
	return uc.validateDownloadDeleteAccess(authCtx, download) == nil
}

func (uc *downloader) validateGetShareLinksAccess(authCtx dauth.AuthContext) error {
	if uc.demoMode {
		return exceptions.DEMO_MODE_RESTRICTION.NewErrorx()
	}

	if authCtx.IsAnonymous() {
		return exceptions.UNAUTHORIZED.NewErrorx()
	}

	return nil
}
