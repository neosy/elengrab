package icons

import (
	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

var (
	UserMenuSearchIcon   = newIcon("UserMenuSearchIcon", "search-icon.svg")
	UserMenuDownloadIcon = newIcon("UserMenuDownloadIcon", "add-media-icon.svg")
	SearchBackArrowIcon  = newIcon("SearchBackArrowIcon", "back-arrow-icon.svg")

	UserAvatarAdminIcon  = newIcon("UserAvatarAdminIconName", "user-admin-2.svg")
	UserAvatarUserIcon   = newIcon("UserAvatarUserIconName", "user-default.svg")
	UserAvatarGuestIcon  = newIcon("UserAvatarGuestIconName", "user-guest.svg")
	UserAvatarAnonymIcon = newIcon("UserAvatarAnonymIconName", "user-anonymous-2.svg")

	FaviconIcon = newIcon("FaviconIconName", "favicon.svg")
	LogoIcon    = newIcon("LogoIconName", "logo-icon.svg")

	DonateIcon = newIcon("DonateIconName", "coffee-icon.svg")

	UploadMenuPlusIcon         = newIcon("UploadMenuPlusIconName", "plus-icon.svg")
	UploadMenuDownloadListIcon = newIcon("UploadMenuDownloadListIconName", "list-add-icon.svg")
	UploadMenuUploadFileIcon   = newIcon("UploadMenuUploadFileIconName", "upload-file-icon.svg")
	UploadMenuMyDownloadsIcon  = newIcon("UploadMenuMyDownloadsIconName", "list-icon.svg")

	IndexGrabSettingsButtonIcon = newIcon("IndexGrabSettingsButtonIconName", "settings-icon.svg")
	IndexGrabGetButtonIcon      = newIcon("IndexGrabGetButtonIconName", "download-cloud-icon.svg")

	DownloadIcon           = newIcon("DownloadIconName", "download-light-icon.svg")
	DownloadFailedIcon     = newIcon("DownloadFailedIconName", "download-warning-icon.svg")
	DownloadPendingIcon    = newIcon("DownloadPendingIconName", "download-wait-icon.svg")
	DownloadDeleteIcon     = newIcon("DownloadDeleteIconName", "download-delete-icon.svg")
	DownloadRefreshingIcon = newIcon("DownloadRefreshingIconName", "refresh-icon.svg")

	MediaAddToQueueIcon = newIcon("MediaAddToQueueIconName", "add-to-queue-icon.svg")

	MediaVideoPlayingIcon = newIcon("MediaVideoPlayingIconName", "video-icon.svg")

	MediaAudioPlayingIcon = newIcon("MediaAudioPlayingIconName", "compact-disc-icon.svg")
	MediaAudioPlayIcon    = newIcon("MediaAudioPlayIconName", "play-2-icon.svg")
	MediaAudioPauseIcon   = newIcon("MediaAudioPauseIconName", "pause-icon.svg")

	MediaPublicIcon        = newIcon("MediaPublicIconName", "visibility-public-people.svg")
	MediaAuthenticatedIcon = newIcon("MediaAuthenticatedIconName", "visibility-authenticated-user-icon.svg")
	MediaPrivateIcon       = newIcon("MediaPrivateIconName", "visibility-private-lock.svg")

	MediaAudioNoteIcon = newIcon("MediaAudioNoteIconName", "music-note-icon.svg")
	MediaShareLinkIcon = newIcon("DownloadShareLinkIconName", "link-icon.svg")
	MediaWatchedIcon   = newIcon("DownloadWatchedIconName", "check-icon.svg")

	MediaDefaultIcon                  = newIcon("MediaDefaultIconName", "media-default-icon.svg")
	DownloadRepeatIcon                = newIcon("DownloadRepeatIconName", "download-repeat-icon.svg")
	DownloadSourceLinkIcon            = newIcon("DownloadSourceLinkIconName", "external-link-icon.svg")
	DownloadMetaUserNameSeparatorIcon = newIcon("DownloadMetaUserNameSeparatorIconName", "play-icon.svg")

	DownloadAvatarPlaceholderIcon = newIcon("DownloadAvatarPlaceholderIconName", "media-default-icon.svg")

	CopyURLIcon = newIcon("CopyURLIconName", "copy-icon.svg")

	AccountMenuLogoutIcon = newIcon("AccountMenuLogoutIconName", "menu-logout-icon.svg")

	DownloaderRowMenuPlayIcon            = newIcon("DownloaderRowMenuPlayIconName", "menu-play-icon.svg")
	DownloaderRowMenuExternalLinkIcon    = newIcon("DownloaderRowMenuExternalLinkIconName", "menu-external-link-icon.svg")
	DownloaderRowMenuShareIcon           = newIcon("DownloaderRowMenuShareIconName", "share-2-icon.svg")
	DownloaderRowMenuCopyLinkIcon        = newIcon("DownloaderRowMenuCopyLinkIconName", "copy-link-icon.svg")
	DownloaderRowMenuShareViaIcon        = newIcon("DownloaderRowMenuShareViaIconName", "share-icon.svg")
	DownloaderRowMenuDeleteLinkIcon      = newIcon("DownloaderRowMenuDeleteLinkIconName", "remove-link-icon.svg")
	DownloaderRowMenuDeleteIcon          = newIcon("DownloaderRowMenuDeleteIconName", "download-delete-icon.svg")
	DownloaderRowMenuEditIcon            = newIcon("DownloaderRowMenuEditIconName", "edit-icon.svg")
	DownloaderRowMenuUpdateMetadataIcon  = newIcon("DownloaderRowMenuUpdateMetadataIconName", "update-icon.svg")
	DownloaderRowMenuUpdateErrorInfoIcon = newIcon("DownloaderRowMenuUpdateErrorInfoIconName", "download-warning-icon.svg")

	AdminUsersIcon    = newIcon("AdminUsersIconName", "users.svg")
	AdminUserEditIcon = newIcon("AdminUserEditIconName", "user-edit.svg")

	VideoPlayerMinimizeIcon = newIcon("VideoPlayerMinimizeIconName", "minimize-square-2-icon.svg")

	VideoPreviewSoundOnIcon  = newIcon("VideoPreviewSoundOnIconName", "sound-on.svg")
	VideoPreviewSoundOffIcon = newIcon("VideoPreviewSoundOffIconName", "sound-off.svg")
	VideoPreviewPlayIcon     = newIcon("VideoPreviewPlayIconName", "play-3-icon.svg")
	VideoPreviewPauseIcon    = newIcon("VideoPreviewPauseIconName", "pause-icon.svg")

	DownloadListDialogIcon    = newIcon("DownloadListDialogIconName", "download-list-icon.svg")
	DownloadListGetDialogIcon = newIcon("DownloadListGetDialogIconName", "download-cloud-icon.svg")
	ShareLinkDialogIcon       = newIcon("DownloadListGetDialogIconName", "link-2-icon.svg")

	DialogUploadFileIcon = newIcon("DialogUploadFileIconName", "upload-file-icon.svg")
)

var (
	userAvatarIconsByType = map[dtypes.UserType]Icon{
		dtypes.UserTypeAnonymous: UserAvatarAnonymIcon,
		dtypes.UserTypeGuest:     UserAvatarGuestIcon,
		dtypes.UserTypeUser:      UserAvatarUserIcon,
		dtypes.UserTypeAdmin:     UserAvatarAdminIcon,
	}

	downloaderIconsByMediaDownloadStatus = map[dtypes.MediaDownloadStatus]Icon{
		dtypes.MediaDownloadStatusNew:        DownloadPendingIcon,
		dtypes.MediaDownloadStatusPending:    DownloadPendingIcon,
		dtypes.MediaDownloadStatusDone:       DownloadIcon,
		dtypes.MediaDownloadStatusFailed:     DownloadFailedIcon,
		dtypes.MediaDownloadStatusRefreshing: DownloadIcon,
	}
)

func UserAvatarIconByType(userType dtypes.UserType) Icon {
	return userAvatarIconsByType[userType]
}

func DownloaderIconByStatus(status dtypes.MediaDownloadStatus) Icon {
	return downloaderIconsByMediaDownloadStatus[status]
}
