package pages

import (
	"html/template"
	"time"

	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/paths"
)

// Row fragment

type RowFragmentData struct {
	BasePaths     paths.HttpPaths
	BaseValues    baseValues
	BaseIcons     baseIcons
	Values        *RowFragmentValues
	IconFileNames map[string]string
	Extra         map[string]any
}

type RowFragmentValues struct {
	VideoPreview

	DownloadID        string
	DownloadCreatedAt time.Time

	DownloadStatus string
	WorkingStatus  string

	Visibility      string
	VisibilityLabel string
	IsReady         bool
	HasShareLink    bool

	ShowDownloadLink bool
	ShowRepeatButton bool

	SourceType string
	IsUploaded bool

	LazyLoadImages bool

	DownloadRowPath    string
	DownloadRepeatPath string

	Channel        Channel
	ChannelTitle   string
	ChannelLinkURL string

	Thumbnail ThumbnailValues

	ImageURL       string
	ImageAvatarURL string
	ImageSiteURL   string

	UserDownloadsURL string

	MediaTitle string
	MediaURL   string

	Duration          int
	DurationFormatted string
	ContentViewCount  string
	ContentTimeAgo    string

	WatchIndicatorEnabled bool
	WatchPercent          float64
	Watched               bool

	UserName    string
	UserInitial string
	UserHue     int

	FilePath string
	FileSize string

	Format        string
	DataFormat    string
	FormatTitle   string
	FormatTooltip string

	IsAudioOnly  bool
	IsPortrait   bool
	IsShort      bool
	LoopPlayback bool

	DownloadURL string
	StreamURL   string
	WatchURL    string
	DeleteURL   string

	ItemID          string
	RowID           string
	ProgressID      string
	ProgressSpeedID string

	DownloaderResultItemSourceLinkIcon   template.HTML
	DownloaderResultItemStatusIcon       template.HTML
	DownloaderResultItemDeleteIcon       template.HTML
	DownloaderResultItemStatusFailedIcon template.HTML

	RefreshingIcon template.HTML

	MetaUserNameSeparatorIcon template.HTML
	VisibilityIcon            template.HTML

	AudioNoteIcon template.HTML
	ShareLinkIcon template.HTML
	WatchedIcon   template.HTML

	AddToQueueIcon template.HTML

	IsItemHTMXOptionRepeat bool
	ResultRowFade          string
	ResultRowStatusTitle   string
	ResultMediaUrlFade     string
	ResultSizeFade         string
	ResultFormatFade       string
	IsDownloadEvent        bool
	IsItemSpiner           bool
}

type ThumbnailValues struct {
	ThumbnailID  string
	HasThumbnail bool

	IsPortrait bool
	URL        string

	ExternalURL string
}
