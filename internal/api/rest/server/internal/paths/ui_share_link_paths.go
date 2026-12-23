package httppaths

import (
	"strings"

	dconsts "github.com/neosy/elengrab/internal/domain/consts"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

const (
	// Groups
	ShareGroup = dconsts.SharePath

	ShareItemPath = "/{shareCode}"
	LinksPath     = "/links"

	ShareItemStreamPath        = ShareItemPath + "/stream"
	ShareItemWatchTrackingPath = ShareItemPath + "/watch-tracking"
	ShareItemImagePath         = ShareItemPath + "/image"
	ShareItemDetailsPath       = ShareItemPath + "/details"

	// Paths share links, e.g. /share/{shareCode}
	ShareLinkPath              = ShareGroup + ShareItemPath
	ShareLinksPath             = ShareGroup + LinksPath
	ShareLinkStreamPath        = ShareGroup + ShareItemStreamPath
	ShareLinkWatchTrackingPath = ShareGroup + ShareItemWatchTrackingPath
	ShareLinkImagePath         = ShareGroup + ShareItemImagePath
	ShareLinkDetailsPath       = ShareGroup + ShareItemDetailsPath
)

func buildShareLinkPath(shareItemPath, shareCode string) string {
	return ShareGroup + strings.Replace(shareItemPath, "{shareCode}", shareCode, 1)
}

func BuildShareLinkPath(shareCode string) string {
	return buildShareLinkPath(ShareItemPath, shareCode)
}

func BuildShareLinkStreamPath(shareCode string) string {
	return buildShareLinkPath(ShareItemStreamPath, shareCode)
}

func BuildShareLinkImagePath(shareCode string, verHash string, sources []dtypes.ImageSource) string {
	return buildShareLinkPath(ShareItemImagePath, shareCode) + buildImageSufix(verHash, sources)
}

func BuildShareLinkDetailsPath(shareCode string) string {
	return buildShareLinkPath(ShareItemDetailsPath, shareCode)
}
