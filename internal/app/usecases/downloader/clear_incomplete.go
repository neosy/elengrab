package downloader

import (
	"context"
	"net/http"
	"uuid"

	"github.com/neosy/elengrab/internal/app/usecases/consts"
	dauth "github.com/neosy/elengrab/internal/domain/auth"
	ierrors "github.com/neosy/elengrab/internal/errors"
	"github.com/neosy/elengrab/internal/pkg/errorx"
)

func (u *downloader) ClearUserIncompleteDownloads(
	ctx context.Context,
	authCtx dauth.AuthContext,
	userID uuid.UUID,
) error {
	if userID == dauth.AnonymousUserID() {
		return errorx.New(
			"userID is not specified",
			errorx.WithErrorMessage("User is not specified to clear incomplete downloads."),
			http.StatusBadRequest,
		)
	}

	if !authCtx.IsAdmin() {
		if authCtx.IsAnonymous() {
			return ierrors.ErrUnauthorized
		}
		if authCtx.UserID != userID {
			return errorx.New(
				"insufficient permissions",
				errorx.WithErrorMessage("You don't have permission to clear this user's incomplete downloads."),
				http.StatusForbidden,
			)
		}
	}

	downloadIDs, err := u.download.GetUserIncompleteIDs(ctx, userID)
	if err != nil {
		return err
	}

	if len(downloadIDs) == 0 {
		return nil
	}

	skipAnimation := len(downloadIDs) > consts.MaxAnimatedDownloads

	for _, id := range downloadIDs {
		download, err := u.download.FindByDownloadIDNoCache(ctx, id)
		if err != nil || download == nil || download.Status.IsReady() {
			continue
		}

		u.deleteDownload(ctx, authCtx, id, skipAnimation)
	}

	return nil
}

func (u *downloader) ClearAllIncompleteDownloads(
	ctx context.Context,
	authCtx dauth.AuthContext,
) error {
	if !u.authz.HasAdminFullAccess(authCtx.RoleIDs) {
		return errorx.New(
			"insufficient permissions",
			errorx.WithErrorMessage("You don't have permission to clear all users' incomplete downloads."),
			http.StatusBadRequest,
		)
	}

	downloadIDs, err := u.download.GetAllIncompleteIDs(ctx)
	if err != nil {
		return err
	}

	if len(downloadIDs) == 0 {
		return nil
	}

	skipAnimation := len(downloadIDs) > consts.MaxAnimatedDownloads

	for _, id := range downloadIDs {
		download, err := u.download.FindByDownloadIDNoCache(ctx, id)
		if err != nil || download == nil || download.Status.IsReady() {
			continue
		}

		u.deleteDownload(ctx, authCtx, id, skipAnimation)
	}

	return nil
}
