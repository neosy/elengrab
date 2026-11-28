package downloader

import (
	"context"
	"net/http"
	"strings"

	"github.com/neosy/elengrab/internal/app/usecases/dto"
	dauth "github.com/neosy/elengrab/internal/domain/auth"
	"github.com/neosy/elengrab/internal/pkg/errorx"
)

func (uc *downloader) ExtractPlaylistByURL(
	ctx context.Context,
	authCtx dauth.AuthContext,
	url string,
) (*dto.Playlist, error) {
	playListFetched, err := uc.downloaderSrv.FetchPlaylist(ctx, url)
	if err != nil {
		httpStatus := errorx.OuterHttpStatus(err)

		if httpStatus == 0 {
			if strings.Contains(err.Error(), "HTTP Error 403") {
				return nil, errorx.NewHTTPMessage("Access to this content is restricted", http.StatusUnprocessableEntity, err)
			}
			return nil, errorx.NewHTTPMessage("Failed to fetch playlist", http.StatusUnprocessableEntity, err)
		}

		if httpStatus >= http.StatusInternalServerError {
			return nil, errorx.NewHTTPMessage("Failed to fetch playlist", httpStatus, err)
		}

		return nil, err
	}

	playlist, err := uc.mappers.MapPlaylisServiceToDto(playListFetched)
	if err != nil {
		return nil, err
	}

	return playlist, nil
}
