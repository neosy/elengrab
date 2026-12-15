package qkeys

import dtypes "github.com/neosy/elengrab/internal/domain/types"

// keys holds the internal concrete implementation of the query keys.
var keys = NewQueryKeys()

// Keys is a globally accessible, interface-protected instance for key operations.
var Keys QueryKeysRegistry = keys

var (
	UrlKey              = keys.add("url", "u")
	TextKey             = keys.add("text", "t")
	SourceKey           = keys.add("source", "src")
	FileKey             = keys.add("file", "file")
	UploadedFileIdKey   = keys.add("uploadedFileId", "ufi")
	UploadedFileNameKey = keys.add("uploadedFileName", "ufn")
	ErrorKey            = keys.add("error", "err")

	UserIDKey    = keys.addWithName("userId", "ui", dtypes.QueryFilterNameUserID)
	UserLoginKey = keys.add("login", "ul")
	UserNameKey  = keys.add("userName", "un")

	DownloadIDKey = keys.add("itemId", "id")

	FileIDKey = keys.add("fileId", "fid")

	ChannelIDKey       = keys.addWithName("channelId", "cid", dtypes.QueryFilterNameChannelID)
	ChannelPlatformKey = keys.add("platform", "cpl")

	SearchKey      = keys.addWithName("query", "qr", dtypes.QueryFilterNameSearchQuery)
	SearchQueryKey = keys.addWithName("searchQuery", "sq", dtypes.QueryFilterNameSearchQuery)

	PagePathKey = keys.add("pagePath", "ppath")

	ShareCodeKey = keys.add("shareCode", "shc")
	ShortCodeKey = keys.add("shortCode", "sc")
	RedirectKey  = keys.add("redirect", "r")

	ContentTypeKey = keys.add("contentType", "ct")
	ViewModeKey    = keys.add("viewMode", "vm")

	SearchParametersKey = keys.add("searchParameters", "sp")

	LastIDKey       = keys.add("lastId", "lid")
	LastCreateAtKey = keys.add("lastCreateAt", "date")
	LastViewsKey    = keys.add("lastViews", "views")
	LastCursorKey   = keys.add("lastCursor", "lc")

	SSELastEventID = keys.add("lastEventId", "sselei")
	SSEReconnect   = keys.add("reconnect", "sser")
)
