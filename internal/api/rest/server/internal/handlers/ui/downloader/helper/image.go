package helper

import (
	httppaths "github.com/neosy/elengrab/internal/api/rest/server/internal/paths"
	ucdto "github.com/neosy/elengrab/internal/app/usecases/dto"
	udto "github.com/neosy/elengrab/internal/app/usecases/dto"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

func BuildMediaDownloadImageURL(downloadInfo *udto.MediaDownloadInfo) string {
	if downloadInfo == nil {
		return ""
	}

	return httppaths.BuildMediaItemImagePath(
		downloadInfo.DownloadID,
		downloadInfo.ImageMetaHash(),
		[]dtypes.ImageSource{
			dtypes.ImageSourceThumbnail,
			dtypes.ImageSourceChannel,
			dtypes.ImageSourceSite,
		},
	)
}

func BuildMediaAvatarImageURL(downloadInfo *ucdto.MediaDownloadInfo) string {
	if downloadInfo == nil {
		return ""
	}

	return httppaths.BuildMediaItemImagePath(
		downloadInfo.DownloadID,
		downloadInfo.ImageMetaHash(),
		[]dtypes.ImageSource{
			dtypes.ImageSourceChannel,
			dtypes.ImageSourceSite,
		},
	)
}

func BuildMediaSiteImageURL(downloadInfo *ucdto.MediaDownloadInfo) string {
	if downloadInfo == nil {
		return ""
	}

	return httppaths.BuildMediaItemImagePath(
		downloadInfo.DownloadID,
		downloadInfo.ImageMetaHash(),
		[]dtypes.ImageSource{
			dtypes.ImageSourceSite,
		},
	)
}
