package apierrors

import (
	ierrors "github.com/neosy/elengrab/internal/errors"
	"github.com/neosy/elengrab/internal/exceptions"
	"github.com/neosy/elengrab/internal/pkg/errorx"
	"github.com/valyala/fasthttp"
)

var (
	ErrQueryReturnedEmptyResult = exceptions.QUERY_RETURNED_EMPTY_RESULT.NewErrorx(
		errorx.WithErrorMessage("Something went wrong"),
	).(errorx.Errorx)

	ErrEmptyResponse = exceptions.EMPTY_RESPONSE.NewErrorx(
		errorx.WithErrorMessage("Something went wrong"),
	).(errorx.Errorx)

	ErrHTTPSRequired = errorx.NewHTTPMessage("HTTPS is required", fasthttp.StatusUpgradeRequired)

	ErrInvalidJSONRequestBody = errorx.NewMessage("Invalid JSON request body", exceptions.INVALID_REQUEST)

	ErrFileNotFound        = ierrors.ErrFileNotFound
	ErrUserNameIsRequired  = errorx.NewMessage("user name is required", exceptions.INVALID_REQUEST)
	ErrUserNameIsIncorrect = errorx.NewMessage("user name is incorrect", exceptions.INVALID_REQUEST)

	ErrDownloadIDIsRequired  = errorx.NewMessage("downloadId is required", exceptions.INVALID_REQUEST)
	ErrDownloadIDIsIncorrect = errorx.NewMessage("downloadId is incorrect", exceptions.INVALID_REQUEST)

	ErrShareCodeIsRequired = errorx.NewMessage("shareCode is required", exceptions.INVALID_REQUEST)

	ErrFileIDIsRequired  = errorx.NewMessage("fileId is required", exceptions.INVALID_REQUEST)
	ErrFileIDIsIncorrect = errorx.NewMessage("fileId is incorrect", exceptions.INVALID_REQUEST)

	ErrChannelIDIsRequired  = errorx.NewMessage("channelId is required", exceptions.INVALID_REQUEST)
	ErrChannelIDIsIncorrect = errorx.NewMessage("channelId is incorrect", exceptions.INVALID_REQUEST)

	ErrThumbnailNotFound      = ierrors.ErrThumbnailNotFound
	ErrThumbnailIdIsRequired  = errorx.NewMessage("thumbnailId is required", exceptions.INVALID_REQUEST)
	ErrThumbnailIdIsIncorrect = errorx.NewMessage("thumbnailId is incorrect", exceptions.INVALID_REQUEST)

	ErrChannelIsRequired         = errorx.NewMessage("channelId is required", exceptions.INVALID_REQUEST)
	ErrChannelIsIncorrect        = errorx.NewMessage("channelId is incorrect", exceptions.INVALID_REQUEST)
	ErrChannelPlatformIsRequired = errorx.NewMessage("platform for channel is required", exceptions.INVALID_REQUEST)

	ErrURLIsRequired             = errorx.New("url is required", exceptions.INVALID_REQUEST, errorx.WithErrorMessage("URL is required"))
	ErrInvalidURL                = errorx.NewMessage("invalid URL", exceptions.INVALID_REQUEST)
	ErrMultipleFilesNotSupported = errorx.NewHTTPMessage("Only one file can be shared at a time", fasthttp.StatusBadRequest)

	ErrUserIDIsRequired  = errorx.NewMessage("userId is required", exceptions.INVALID_REQUEST)
	ErrUserIDIsIncorrect = errorx.NewMessage("uerId is incorrect", exceptions.INVALID_REQUEST)
)
