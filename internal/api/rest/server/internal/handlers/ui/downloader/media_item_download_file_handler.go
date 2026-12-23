package downloader

import (
	"os"
	"path/filepath"

	apierrors "github.com/neosy/elengrab/internal/api/errors"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/policy"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/helper"
	"github.com/neosy/elengrab/internal/pkg/fasthttpx"
	"github.com/neosy/elengrab/internal/pkg/httpx"
	"github.com/neosy/elengrab/internal/pkg/idcodec"
	"github.com/valyala/fasthttp"
)

func (h *DownloaderHandlers) DownloadFileHandler(ctx *fasthttp.RequestCtx) {
	ctxUser := policy.ResolveUserOrAnonym(ctx)

	downloadID, err := helper.ExtractDownloadIDFromQuery(ctx)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	// Build the full path to the download
	downloadInfo, err := h.downloader.GetDownloadInfo(ctx, ctxUser, downloadID)
	if err != nil {
		fasthttpx.WriteErrorx(ctx, err)
		return
	}

	var filePath string
	if downloadInfo.FileName != "" {
		filePath = h.downloadsStorage.Path(downloadInfo.FileName)
	}

	// Check if the file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		fasthttpx.WriteErrorx(ctx, apierrors.ErrFileNotFound.Wrap(err))
		return
	}

	// Detect content type by extension
	contentType := httpx.ContentTypeByExt(downloadInfo.FileExtNoDot, httpx.ContentTypeOptionWithIsAudio(downloadInfo.IsAudioOnly()))

	// Set the download name as the download ID if no name is provided
	downloadName := downloadInfo.SafeReadableName
	if downloadName == "" || filepath.Ext(downloadName) == downloadName {
		downloadName = idcodec.EncodeUUIDBase64URL(downloadInfo.DownloadID) + filepath.Ext(downloadName)
	}

	// Send file via streaming
	fasthttpx.SendFileDirect(ctx, filePath, downloadName, contentType)
}
