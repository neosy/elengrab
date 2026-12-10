package downloader

import (
	"context"
	"net/http"
	"uuid"

	"github.com/neosy/elengrab/internal/app/usecases/consts"
	dauth "github.com/neosy/elengrab/internal/domain/auth"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
	ierrors "github.com/neosy/elengrab/internal/errors"
	"github.com/neosy/elengrab/internal/pkg/errorx"
)

func (u *downloader) ClearUserDownloadQueue(
	ctx context.Context,
	authCtx dauth.AuthContext,
	userID uuid.UUID,
) error {
	if userID == dauth.AnonymousUserID() {
		return errorx.New(
			"userID is not specified",
			errorx.WithErrorMessage("User is not specified to clear this user's download queue."),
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
				errorx.WithErrorMessage("You don't have permission to clear this user's download queue."),
				http.StatusForbidden,
			)
		}
	}

	tasks, err := u.dlTask.GetUserQueue(ctx, userID)
	if err != nil {
		return err
	}

	if len(tasks) == 0 {
		return nil
	}

	skipAnimation := len(tasks) > consts.MaxAnimatedDownloads

	for _, task := range tasks {
		download, err := u.download.FindByDownloadIDNoCache(ctx, task.DownloadID)
		if err != nil || download == nil || download.Status != dtypes.MediaDownloadStatusPending {
			continue
		}

		u.deleteDownload(ctx, authCtx, task.DownloadID, skipAnimation)
	}

	return nil
}

func (u *downloader) ClearAllDownloadQueues(
	ctx context.Context,
	authCtx dauth.AuthContext,
) error {
	if !u.authz.HasAdminFullAccess(authCtx.RoleIDs) {
		return errorx.New(
			"insufficient permissions",
			errorx.WithErrorMessage("You don't have permission to clear all users' download queues."),
			http.StatusBadRequest,
		)
	}

	tasks, err := u.dlTask.GetAllQueues(ctx)
	if err != nil {
		return err
	}

	if len(tasks) == 0 {
		return nil
	}

	skipAnimation := len(tasks) > consts.MaxAnimatedDownloads

	for _, task := range tasks {
		download, err := u.download.FindByDownloadIDNoCache(ctx, task.DownloadID)
		if err != nil || download == nil || download.Status != dtypes.MediaDownloadStatusPending {
			continue
		}

		u.deleteDownload(ctx, authCtx, task.DownloadID, skipAnimation)
	}

	return nil
}
