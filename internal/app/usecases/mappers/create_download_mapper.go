package mappers

import (
	"github.com/neosy/elengrab/internal/app/usecases/dto"
	ddownload "github.com/neosy/elengrab/internal/domain/download"
)

func (m *Mappers) MapCreateDownloadRequestToMediaDownloadDomain(req *dto.CreateDownloadRequest) (*ddownload.MediaDownload, error) {
	return &ddownload.MediaDownload{
		DownloadID:    req.DownloadID,
		UserID:        &req.UserID,
		SourceType:    req.SourceType,
		MediaURL:      &req.MediaURL,
		MediaTitle:    req.MediaTitle,
		FileNameNoExt: req.FileNameNoExt,
		Visibility:    req.Visibility,
	}, nil
}
