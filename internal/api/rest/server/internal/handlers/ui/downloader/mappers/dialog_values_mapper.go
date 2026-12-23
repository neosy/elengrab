package mappers

import (
	"strings"

	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/icons"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages"
	udto "github.com/neosy/elengrab/internal/app/usecases/dto"
	iconfig "github.com/neosy/elengrab/internal/config"
)

func (m *Mappers) MapAboutDialogValues(info udto.SystemInfoResponse) pages.AboutDialogValues {
	return pages.AboutDialogValues{
		LogoIcon:   icons.FaviconIcon.SpriteHTML(),
		DonateIcon: icons.DonateIcon.HTML(),

		VersionLinkEnabled: !strings.HasSuffix(info.AppVersion, "b"),

		ShowDeveloperInAbout:    iconfig.ShowDeveloperInAbout(),
		ShowDonationLinkInAbout: iconfig.ShowDonationLinkInAbout(),

		Version:       info.AppVersion,
		GoVersion:     info.GoVersion,
		YtDlpVersion:  info.YtDlpVersion,
		FFmpegVersion: info.FFmpegVersion,
		DenoVersion:   info.DenoVersion,
	}
}

func (m *Mappers) MapUploadFileDialogValues() pages.UploadFileDialogValues {
	return pages.UploadFileDialogValues{
		LogoIcon:       icons.DialogUploadFileIcon.HTML(),
		VisibilityList: pages.VisibilityList(),
		Visibility:     iconfig.InitialMediaVisibility().String(),
	}
}

func (m *Mappers) MapDownloadListDialogValues() pages.DownloadListDialogValues {
	return pages.DownloadListDialogValues{
		LogoIcon:          icons.DownloadListDialogIcon.HTML(),
		GetListButtonIcon: icons.DownloadListGetDialogIcon.HTML(),
	}
}

func (m *Mappers) MapShareLinkDialogValues() pages.ShareLinkDialogValues {
	return pages.ShareLinkDialogValues{
		LogoIcon: icons.ShareLinkDialogIcon.SpriteHTML(),
	}
}
