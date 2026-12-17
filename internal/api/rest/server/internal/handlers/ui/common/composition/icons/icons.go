package icons

import (
	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

var (
	InfoIcon                 = newIcon("InfoIcon", "info-icon.svg")
	WarningIcon              = newIcon("WarningIcon", "warning-icon.svg")
	ErrorIcon                = newIcon("ErrorIcon", "error-icon.svg")
	LinkSingleHorizontalIcon = newIcon("LinkSingleHorizontalIcon", "link-2-icon.svg")
	LinkDoubleDiagonalIcon   = newIcon("LinkDoubleDiagonalIcon", "link-icon.svg")

	UserMenuSearchIcon   = newIcon("UserMenuSearchIcon", "search-icon.svg")
	UserMenuDownloadIcon = newIcon("UserMenuDownloadIcon", "add-media-icon.svg")
	SearchBackArrowIcon  = newIcon("SearchBackArrowIcon", "back-arrow-icon.svg")

	UserAvatarAdminIcon  = newIcon("UserAvatarAdminIcon", "user-admin-2.svg")
	UserAvatarUserIcon   = newIcon("UserAvatarUserIcon", "user-default.svg")
	UserAvatarGuestIcon  = newIcon("UserAvatarGuestIcon", "user-guest.svg")
	UserAvatarAnonymIcon = newIcon("UserAvatarAnonymIcon", "user-anonymous-2.svg")

	FaviconIcon = newIcon("FaviconIcon", "favicon.svg")
	LogoIcon    = newIcon("LogoIcon", "logo-icon.svg")

	DonateIcon = newIcon("DonateIcon", "coffee-icon.svg")

	UploadMenuPlusIcon         = newIcon("UploadMenuPlusIcon", "plus-icon.svg")
	UploadMenuDownloadListIcon = newIcon("UploadMenuDownloadListIcon", "list-add-icon.svg")
	UploadMenuUploadFileIcon   = newIcon("UploadMenuUploadFileIcon", "upload-file-icon.svg")
	UploadMenuMyDownloadsIcon  = newIcon("UploadMenuMyDownloadsIcon", "list-icon.svg")

	IndexGrabSettingsButtonIcon = newIcon("IndexGrabSettingsButtonIcon", "settings-icon.svg")
	IndexGrabGetButtonIcon      = newIcon("IndexGrabGetButtonIcon", "download-cloud-icon.svg")

	DownloadIcon           = newIcon("DownloadIcon", "download-light-icon.svg")
	DownloadFailedIcon     = newIcon("DownloadFailedIcon", "download-warning-icon.svg")
	DownloadPendingIcon    = newIcon("DownloadPendingIcon", "download-wait-icon.svg")
	DownloadDeleteIcon     = newIcon("DownloadDeleteIcon", "download-delete-icon.svg")
	DownloadRefreshingIcon = newIcon("DownloadRefreshingIcon", "refresh-icon.svg")

	MediaAddToQueueIcon = newIcon("MediaAddToQueueIcon", "add-to-queue-icon.svg")

	MediaVideoPlayingIcon = newIcon("MediaVideoPlayingIcon", "video-icon.svg")

	MediaAudioPlayingIcon = newIcon("MediaAudioPlayingIcon", "compact-disc-icon.svg")
	MediaAudioPlayIcon    = newIcon("MediaAudioPlayIcon", "play-2-icon.svg")
	MediaAudioPauseIcon   = newIcon("MediaAudioPauseIcon", "pause-icon.svg")

	MediaPublicIcon        = newIcon("MediaPublicIcon", "visibility-public-people.svg")
	MediaAuthenticatedIcon = newIcon("MediaAuthenticatedIcon", "visibility-authenticated-user-icon.svg")
	MediaPrivateIcon       = newIcon("MediaPrivateIcon", "visibility-private-lock.svg")

	MediaAudioNoteIcon = newIcon("MediaAudioNoteIcon", "music-note-icon.svg")
	MediaShareLinkIcon = newIcon("DownloadShareLinkIcon", "link-icon.svg")
	MediaWatchedIcon   = newIcon("DownloadWatchedIcon", "check-icon.svg")

	MediaDefaultIcon                  = newIcon("MediaDefaultIcon", "media-default-icon.svg")
	DownloadRepeatIcon                = newIcon("DownloadRepeatIcon", "download-repeat-icon.svg")
	DownloadSourceLinkIcon            = newIcon("DownloadSourceLinkIcon", "external-link-icon.svg")
	DownloadMetaUserNameSeparatorIcon = newIcon("DownloadMetaUserNameSeparatorIcon", "play-icon.svg")

	DownloadAvatarPlaceholderIcon = newIcon("DownloadAvatarPlaceholderIcon", "media-default-icon.svg")

	CopyURLIcon = newIcon("CopyURLIcon", "copy-icon.svg")

	AccountMenuLogoutIcon = newIcon("AccountMenuLogoutIcon", "menu-logout-icon.svg")

	DownloaderRowMenuPlayIcon            = newIcon("DownloaderRowMenuPlayIcon", "menu-play-icon.svg")
	DownloaderRowMenuExternalLinkIcon    = newIcon("DownloaderRowMenuExternalLinkIcon", "menu-external-link-icon.svg")
	DownloaderRowMenuShareIcon           = newIcon("DownloaderRowMenuShareIcon", "share-2-icon.svg")
	DownloaderRowMenuCopyLinkIcon        = newIcon("DownloaderRowMenuCopyLinkIcon", "copy-link-icon.svg")
	DownloaderRowMenuShareViaIcon        = newIcon("DownloaderRowMenuShareViaIcon", "share-icon.svg")
	DownloaderRowMenuDeleteLinkIcon      = newIcon("DownloaderRowMenuDeleteLinkIcon", "remove-link-icon.svg")
	DownloaderRowMenuDeleteIcon          = newIcon("DownloaderRowMenuDeleteIcon", "download-delete-icon.svg")
	DownloaderRowMenuEditIcon            = newIcon("DownloaderRowMenuEditIcon", "edit-icon.svg")
	DownloaderRowMenuUpdateMetadataIcon  = newIcon("DownloaderRowMenuUpdateMetadataIcon", "update-icon.svg")
	DownloaderRowMenuUpdateErrorInfoIcon = newIcon("DownloaderRowMenuUpdateErrorInfoIcon", "download-warning-icon.svg")

	AdminUsersIcon    = newIcon("AdminUsersIcon", "users.svg")
	AdminUserEditIcon = newIcon("AdminUserEditIcon", "user-edit.svg")

	VideoPlayerMinimizeIcon = newIcon("VideoPlayerMinimizeIcon", "minimize-square-2-icon.svg")

	VideoPreviewSoundOnIcon  = newIcon("VideoPreviewSoundOnIcon", "sound-on.svg")
	VideoPreviewSoundOffIcon = newIcon("VideoPreviewSoundOffIcon", "sound-off.svg")
	VideoPreviewPlayIcon     = newIcon("VideoPreviewPlayIcon", "play-3-icon.svg")
	VideoPreviewPauseIcon    = newIcon("VideoPreviewPauseIcon", "pause-icon.svg")

	DownloadListDialogIcon    = newIcon("DownloadListDialogIcon", "download-list-icon.svg")
	DownloadListGetDialogIcon = newIcon("DownloadListGetDialogIcon", "download-cloud-icon.svg")
	ShareLinkDialogIcon       = newIcon("ShareLinkDialogIcon", "link-2-icon.svg")

	DialogUploadFileIcon = newIcon("DialogUploadFileIcon", "upload-file-icon.svg")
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
