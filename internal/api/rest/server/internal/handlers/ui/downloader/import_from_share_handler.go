package downloader

import (
	"errors"
	"io"
	"net/url"
	"strings"
	"uuid"

	apierrors "github.com/neosy/elengrab/internal/api/errors"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/policy"
	qkeys "github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/query_keys.go"
	httppaths "github.com/neosy/elengrab/internal/api/rest/server/internal/paths"
	dauth "github.com/neosy/elengrab/internal/domain/auth"
	ddownload "github.com/neosy/elengrab/internal/domain/download"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
	"github.com/neosy/elengrab/internal/exceptions"
	"github.com/neosy/elengrab/internal/pkg/errorx"
	"github.com/neosy/elengrab/internal/pkg/fasthttpx"
	"github.com/neosy/elengrab/internal/pkg/idcodec"
	"github.com/valyala/fasthttp"
)

func (h *DownloaderHandlers) ImportFromShareHandler(ctx *fasthttp.RequestCtx) {
	ctxUser, err := policy.ResolveUserOrFallback(ctx, h.appMode)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	if ctx.IsGet() {
		h.importFromShareGet(ctx, ctxUser)
		return
	}

	if ctx.IsPost() {
		h.importFromSharePost(ctx, ctxUser)
		return
	}

	ctx.SetStatusCode(fasthttp.StatusMethodNotAllowed)
}

func (h *DownloaderHandlers) importFromShareGet(ctx *fasthttp.RequestCtx, ctxUser dauth.AuthContext) {
	args := ctx.QueryArgs()

	url := string(args.Peek(qkeys.UrlKey.String()))
	if url == "" {
		url = string(args.Peek(qkeys.TextKey.String()))
	}

	url = strings.TrimSpace(url)
	if url == "" {
		fasthttpx.WriteErrorx(ctx, apierrors.ErrURLIsRequired)
		return
	}

	if err := h.validators.Validate.Var(url, "url"); err != nil {
		fasthttpx.WriteErrorx(ctx, apierrors.ErrInvalidURL.Wrap(err))
		return
	}

	resp, err := h.downloader.ScheduleDownload(
		ctx,
		ctxUser,
		url,
		&ddownload.DownloadOptions{
			FormatType:      dtypes.FormatTypeVideoAudio,
			VideoCodec:      dtypes.VideoCodecH264,
			VideoResolution: dtypes.VideoResolution1080p,
			VideoFormat:     dtypes.VideoFormatAuto,
		},
	)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	if resp == nil {
		fasthttpx.WriteErrorx(ctx, apierrors.ErrEmptyResponse)
		return
	}

	ctx.Redirect(httppaths.IndexPath, fasthttp.StatusFound)
}

func (h *DownloaderHandlers) importFromSharePost(ctx *fasthttp.RequestCtx, ctxUser dauth.AuthContext) {
	writeError := func(err error) {
		var message string

		errx := errorx.OuterErrorx(err)
		if errx != nil {
			message = errx.PublicMessage()
		}

		if message == "" {
			message = "Something went wrong"
		}

		query := url.Values{}
		query.Set(qkeys.ErrorKey.String(), message)

		ctx.Redirect(httppaths.IndexPath+"?"+query.Encode(), fasthttp.StatusFound)
	}

	reader, err := h.newMultipartReader(ctx)
	if err != nil {
		h.logger.Warn(
			"Failed to create multipart reader",
			"anonSessionID", ctxUser.AnonSessionID,
			"login", ctxUser.Login,
			"error", err,
		)
		writeError(err)
		return
	}

	var (
		sharedURL        string
		sharedText       string
		fileUploaded     bool
		uploadedFileID   uuid.UUID
		uploadedFileName string
	)

	// Process the shared file and text fields.
	for {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			h.logger.Warn(
				"Failed to read multipart part",
				"anonSessionID", ctxUser.AnonSessionID,
				"login", ctxUser.Login,
				"error", err,
			)
			writeError(errorx.NewMessage("The share request is malformed.", exceptions.INVALID_REQUEST, err))
			return
		}

		switch part.FormName() {
		case qkeys.FileKey.String():
			if part.FileName() == "" {
				continue
			}

			if fileUploaded {
				h.logger.Warn(
					"Multiple files received in share request",
					"anonSessionID", ctxUser.AnonSessionID,
					"login", ctxUser.Login,
				)
				writeError(apierrors.ErrMultipleFilesNotSupported)
				return
			}

			uploadedFileID, err = h.saveUploadedFile(ctx, ctxUser.UserID, part.FileName(), part)
			if err != nil {
				h.logger.Warn(
					"Failed to save uploaded file",
					"fileName", part.FileName(),
					"anonSessionID", ctxUser.AnonSessionID,
					"login", ctxUser.Login,
					"error", err,
				)
				writeError(err)
				return
			}

			uploadedFileName = part.FileName()
			fileUploaded = true

		case qkeys.UrlKey.String():
			value, err := io.ReadAll(part)
			if err != nil {
				h.logger.Warn(
					"Failed to read shared URL",
					"anonSessionID", ctxUser.AnonSessionID,
					"login", ctxUser.Login,
					"error", err,
				)
				writeError(err)
				return
			}
			sharedURL = string(value)

		case qkeys.TextKey.String():
			value, err := io.ReadAll(part)
			if err != nil {
				h.logger.Warn(
					"Failed to read shared text",
					"anonSessionID", ctxUser.AnonSessionID,
					"login", ctxUser.Login,
					"error", err,
				)
				writeError(err)
				return
			}
			sharedText = string(value)
		}
	}

	// Continue with the uploaded file.
	if fileUploaded {
		query := url.Values{}
		query.Set(qkeys.UploadedFileIdKey.String(), idcodec.EncodeUUIDBase64URL(uploadedFileID))
		query.Set(qkeys.UploadedFileNameKey.String(), uploadedFileName)

		redirectURL := httppaths.IndexPath + "?" + query.Encode()

		ctx.Redirect(redirectURL, fasthttp.StatusFound)
		return
	}

	// Process the shared URL.
	url := strings.TrimSpace(sharedURL)
	if url == "" {
		url = strings.TrimSpace(sharedText)
	}

	if url == "" {
		h.logger.Warn(
			"Shared URL is empty",
			"anonSessionID", ctxUser.AnonSessionID,
			"login", ctxUser.Login,
		)
		writeError(apierrors.ErrURLIsRequired)
		return
	}

	err = h.validators.Validate.Var(url, "url")
	if err != nil {
		h.logger.Warn(
			"Invalid shared URL",
			"url", url,
			"anonSessionID", ctxUser.AnonSessionID,
			"login", ctxUser.Login,
			"error", err,
		)
		writeError(apierrors.ErrInvalidURL.Wrap(err))
		return
	}

	resp, err := h.downloader.ScheduleDownload(
		ctx,
		ctxUser,
		url,
		&ddownload.DownloadOptions{
			FormatType:      dtypes.FormatTypeVideoAudio,
			VideoCodec:      dtypes.VideoCodecH264,
			VideoResolution: dtypes.VideoResolution1080p,
			VideoFormat:     dtypes.VideoFormatAuto,
		},
	)
	if err != nil {
		h.logger.Warn(
			"Failed to schedule shared URL download",
			"anonSessionID", ctxUser.AnonSessionID,
			"login", ctxUser.Login,
			"url", url,
		)
		writeError(err)
		return
	}

	if resp == nil {
		h.logger.Warn(
			"Empty response when scheduling shared URL download",
			"anonSessionID", ctxUser.AnonSessionID,
			"login", ctxUser.Login,
			"url", url,
		)
		writeError(apierrors.ErrEmptyResponse)
		return
	}

	ctx.Redirect(httppaths.IndexPath, fasthttp.StatusFound)
}
