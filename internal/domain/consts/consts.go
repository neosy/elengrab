package dconsts

const (
	MediaTitleMaxLength       = 100
	MediaDescriptionMaxLength = 5000

	// MediaURLMaxLength is the maximum length of a single media or list URL.
	MediaURLMaxLength = 2048

	// MediaDownloadListMaxLen is the maximum number of media that can be added to downloads in one request.
	// The extract endpoint is capped by the same value, so a user never selects more than the server accepts.
	MediaDownloadListMaxLen = 5000

	// DefaultDownloadChannelImage is the default for the "download channel image" option.
	DefaultDownloadChannelImage = true
)

const (
	// SSEBroadcastChannelBufferSize is the buffer size of an SSE broadcast channel per connection.
	SSEBroadcastChannelBufferSize = 512

	// SSEEventLogMaxLen is the maximum number of events stored in the SSE event log.
	SSEEventLogMaxLen = 1000
)

const (
	// SharePath is the path for the share endpoint.
	SharePath = "/share"
)
