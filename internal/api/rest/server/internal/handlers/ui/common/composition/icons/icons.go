package icons

import (
	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

var (
	FaviconIcon              = newBaseIcon("FaviconIcon", "favicon.svg")
	ElengrabLogoIcon         = newBaseIcon("ElengrabLogoIcon", "logo-icon.svg")
	InfoIcon                 = newBaseIcon("InfoIcon", "info-icon.svg")
	WarningIcon              = newBaseIcon("WarningIcon", "warning-triangle-icon.svg")
	WarningHexagonIcon       = newBaseIcon("WarningHexagonIcon", "warning-hexagon-icon.svg")
	ErrorIcon                = newBaseIcon("ErrorIcon", "error-icon.svg")
	HomeIcon                 = newBaseIcon("HomeIcon", "home-icon.svg")
	LinkSingleHorizontalIcon = newBaseIcon("LinkSingleHorizontalIcon", "link-single-horizontal-icon.svg")
	LinkDoubleDiagonalIcon   = newBaseIcon("LinkDoubleDiagonalIcon", "link-double-diagonal-icon.svg")
	NavigationMenuIcon       = newBaseIcon("NavigationMenuIcon", "navigation-menu-icon.svg")
	DownloadIcon             = newBaseIcon("DownloadIcon", "download-light-icon.svg")
	DeleteTrashIcon          = newBaseIcon("DeleteTrashIcon", "delete-trash-icon.svg")
	WaitClockIcon            = newBaseIcon("WaitClockIcon", "wait-clock-icon.svg")
	RefreshDoubleArrowIcon   = newBaseIcon("RefreshDoubleArrowIcon", "refresh-double-arrow-icon.svg")
	RepeatInfoIcon           = newBaseIcon("RepeatInfoIcon", "repeat-info-icon.svg")
	ExternalLinkIcon         = newBaseIcon("ExternalLinkIcon", "external-link-icon.svg")
	MusicNoteIcon            = newBaseIcon("MusicNoteIcon", "music-note-icon.svg")
	CheckIcon                = newBaseIcon("CheckIcon", "check-icon.svg")
	UsersSimpleIcon          = newBaseIcon("UsersSimpleIcon", "users-simple-icon.svg")
	UserSimpleIcon           = newBaseIcon("UserSimpleIcon", "user-simple-icon.svg")
	LockIcon                 = newBaseIcon("LockIcon", "lock-icon.svg")
	ListIcon                 = newBaseIcon("ListIcon", "list-icon.svg")
	ListMarkerIcon           = newBaseIcon("ListMarkerIcon", "list-marker-icon.svg")
	ListAddIcon              = newBaseIcon("ListAddIcon", "list-add-icon.svg")
	VideoCameraSimpleIcon    = newBaseIcon("VideoCameraSimpleIcon", "video-camera-simple-icon.svg")
	VinylRecordIcon          = newBaseIcon("VinylRecordIcon", "vinyl-record-icon.svg")
	PlayIcon                 = newBaseIcon("PlayIcon", "play-icon.svg")
	PlayRoundedIcon          = newBaseIcon("PlayRoundedIcon", "play-rounded-icon.svg")
	PlayRoundedFilledIcon    = newBaseIcon("PlayRoundedFilledIcon", "play-rounded-filled-icon.svg")
	PauseIcon                = newBaseIcon("PauseIcon", "pause-icon.svg")
	SoundOnIcon              = newBaseIcon("SoundOnIcon", "sound-on-icon.svg")
	SoundOffIcon             = newBaseIcon("SoundOffIcon", "sound-off-icon.svg")
	ArrowIntoSquareIcon      = newBaseIcon("ArrowIntoSquareIcon", "arrow-into-square-icon.svg")
	CopyIcon                 = newBaseIcon("CopyIcon", "copy-icon.svg")
	EditIcon                 = newBaseIcon("EditIcon", "edit-icon.svg")
)

var (
	UserMenuSearchIcon   = newIcon("UserMenuSearchIcon", "search-icon.svg")
	UserMenuDownloadIcon = newIcon("UserMenuDownloadIcon", "add-media-icon.svg")
	SearchBackArrowIcon  = newIcon("SearchBackArrowIcon", "back-arrow-icon.svg")

	UserAvatarAdminIcon  = newIcon("UserAvatarAdminIcon", "user-admin-2.svg")
	UserAvatarUserIcon   = newIcon("UserAvatarUserIcon", "user-default.svg")
	UserAvatarGuestIcon  = newIcon("UserAvatarGuestIcon", "user-guest.svg")
	UserAvatarAnonymIcon = newIcon("UserAvatarAnonymIcon", "user-anonymous-2.svg")

	DonateIcon = newIcon("DonateIcon", "coffee-icon.svg")

	UploadMenuPlusIcon         = newIcon("UploadMenuPlusIcon", "plus-icon.svg")
	UploadMenuDownloadListIcon = ListAddIcon
	UploadMenuUploadFileIcon   = newIcon("UploadMenuUploadFileIcon", "upload-file-icon.svg")
	UploadMenuMyDownloadsIcon  = ListIcon

	IndexGrabSettingsButtonIcon = newIcon("IndexGrabSettingsButtonIcon", "settings-icon.svg")
	IndexGrabGetButtonIcon      = newIcon("IndexGrabGetButtonIcon", "download-cloud-icon.svg")

	DownloadFailedIcon     = WarningHexagonIcon
	DownloadPendingIcon    = WaitClockIcon
	DownloadRefreshingIcon = RefreshDoubleArrowIcon

	MediaAddToQueueIcon = ListMarkerIcon

	MediaVideoPlayingIcon = VideoCameraSimpleIcon

	MediaAudioPlayingIcon = VinylRecordIcon
	MediaAudioPlayIcon    = PlayRoundedFilledIcon
	MediaAudioPauseIcon   = PauseIcon

	MediaPublicIcon        = UsersSimpleIcon
	MediaAuthenticatedIcon = UserSimpleIcon
	MediaPrivateIcon       = LockIcon

	MediaAudioNoteIcon = MusicNoteIcon
	MediaShareLinkIcon = LinkDoubleDiagonalIcon
	MediaWatchedIcon   = CheckIcon

	MediaDefaultIcon                  = newIcon("MediaDefaultIcon", "media-default-icon.svg")
	DownloadRepeatIcon                = RepeatInfoIcon
	DownloadSourceLinkIcon            = ExternalLinkIcon
	DownloadMetaUserNameSeparatorIcon = PlayIcon

	DownloadAvatarPlaceholderIcon = newIcon("DownloadAvatarPlaceholderIcon", "media-default-icon.svg")

	CopyURLIcon = CopyIcon

	AccountMenuLogoutIcon = newIcon("AccountMenuLogoutIcon", "menu-logout-icon.svg")

	DownloaderRowMenuPlayIcon            = newIcon("DownloaderRowMenuPlayIcon", "menu-play-icon.svg")
	DownloaderRowMenuExternalLinkIcon    = ExternalLinkIcon
	DownloaderRowMenuShareIcon           = newIcon("DownloaderRowMenuShareIcon", "share-2-icon.svg")
	DownloaderRowMenuCopyLinkIcon        = newIcon("DownloaderRowMenuCopyLinkIcon", "copy-link-icon.svg")
	DownloaderRowMenuShareViaIcon        = newIcon("DownloaderRowMenuShareViaIcon", "share-icon.svg")
	DownloaderRowMenuDeleteLinkIcon      = newIcon("DownloaderRowMenuDeleteLinkIcon", "remove-link-icon.svg")
	DownloaderRowMenuDeleteIcon          = DeleteTrashIcon
	DownloaderRowMenuEditIcon            = EditIcon
	DownloaderRowMenuUpdateMetadataIcon  = newIcon("DownloaderRowMenuUpdateMetadataIcon", "update-icon.svg")
	DownloaderRowMenuUpdateErrorInfoIcon = WarningHexagonIcon

	AdminUsersIcon    = newIcon("AdminUsersIcon", "users.svg")
	AdminUserEditIcon = newIcon("AdminUserEditIcon", "user-edit.svg")

	VideoPlayerMinimizeIcon = ArrowIntoSquareIcon

	VideoPreviewSoundOnIcon  = SoundOnIcon
	VideoPreviewSoundOffIcon = SoundOffIcon
	VideoPreviewPlayIcon     = PlayRoundedIcon
	VideoPreviewPauseIcon    = PauseIcon

	DownloadListDialogIcon    = newIcon("DownloadListDialogIcon", "download-list-icon.svg")
	DownloadListGetDialogIcon = newIcon("DownloadListGetDialogIcon", "download-cloud-icon.svg")
	ShareLinkDialogIcon       = LinkSingleHorizontalIcon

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
