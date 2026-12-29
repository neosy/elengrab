package paths

import (
	"context"
	"path/filepath"
	"slices"

	"github.com/neosy/elengrab/internal/api/rest/server/assets"
	"github.com/neosy/elengrab/internal/pkg/assetx"
)

var (
	ErrorCssFileName cssFileName = "error-page.css"

	basePageCssPaths = cssFileNames{
		"font-inter.css",
		"base.css",
		"interactions.css",
		"utilities.css",
		"variables.css",

		"components.css",
		"components-header.css",
		"components-footer.css",
		"notifications.css",
		"dialog.css",
		"message-dialog.css",
		"confirm-dialog.css",

		"theme-switcher.css",

		"menu.css",
		"menu-variants.css",
	}

	pagesListCssPaths = append(
		slices.Clone(basePageCssPaths),

		cssFileNames{
			"base-page.css",

			"player.css",
			"video-preview.css",
			"share-link-dialog.css",

			"list-pages.css",
			"media-result.css",
		}...,
	)

	indexPageCssPaths = append(
		slices.Clone(pagesListCssPaths),

		cssFileNames{
			"index-page.css",
			"upload-media-dialog.css",
			"download-list-dialog.css",
		}...,
	)

	channelPageCssPaths = append(
		slices.Clone(pagesListCssPaths),

		cssFileNames{
			"channel-page.css",
		}...,
	)

	userDownloadsPageCssPaths = append(
		slices.Clone(pagesListCssPaths),

		cssFileNames{
			"user-downloads-page.css",
			"upload-media-dialog.css",
			"download-list-dialog.css",
		}...,
	)

	shareLinksPageCssPaths = append(
		slices.Clone(basePageCssPaths),

		cssFileNames{
			"base-page.css",
			"share-links-page.css",
			"share-link-dialog.css",
		}...,
	)

	adminPageCssPaths = cssFileNames{
		"font-inter.css",
		"base.css",
		"utilities.css",
		"variables.css",

		"components.css",
		"notifications.css",

		"theme-switcher.css",
		"admin-page.css",
	}

	authPageCssPaths = cssFileNames{
		"font-inter.css",
		"base.css",
		"interactions.css",
		"utilities.css",
		"variables.css",

		"theme-switcher.css",
		"auth-page.css",
	}

	pagesDetailCssPaths = cssFileNames{
		"font-inter.css",
		"base.css",
		"interactions.css",
		"utilities.css",
		"variables.css",
		"variables-page.css",

		"components.css",
		"components-header.css",
		"components-footer.css",
		"notifications.css",
		"dialog.css",

		"theme-switcher.css",

		"detail-pages.css",

		"menu.css",
		"menu-variants.css",
	}

	watchPageCssPaths = append(
		slices.Clone(pagesDetailCssPaths),

		cssFileNames{
			"watch-page.css",
		}...,
	)

	editMediaPageCssPaths = append(
		slices.Clone(pagesDetailCssPaths),

		cssFileNames{
			"edit-media-page.css",
		}...,
	)
)

type (
	cssFileName  string
	cssFileNames []string
)

func (names cssFileNames) newLoader(assets *assets.Assets, loader loaderAssetPaths) func() ([]string, error) {
	return func() ([]string, error) {
		return loader(names, assets)
	}
}

func (name cssFileName) Raw(ctx context.Context, assets *assets.Assets) ([]byte, error) {
	filePath := filepath.Join(assets.FolderPaths().Css(), string(name))

	file, err := assets.ReadAssetFile(ctx, filePath)
	if err != nil {
		return nil, err
	}

	return assetx.MinifyCSS(file.Raw), nil
}
