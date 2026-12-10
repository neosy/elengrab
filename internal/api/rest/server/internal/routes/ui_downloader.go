package routes

import (
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader"
	httppaths "github.com/neosy/elengrab/internal/api/rest/server/internal/paths"
	"github.com/neosy/elengrab/internal/pkg/fasthttpx"
)

// registerUIDownloader register UI douwnloader routes.
func (r *routes) registerUIDownloader(handlers *downloader.DownloaderHandlers, shortLinkPrefix string) {
	// middlewareError renders an HTML error page only for failed GET requests
	// (other methods, including HEAD, keep the JSON error as is).
	middlewareError := r.middlewares.Error.WrapErrorHandler

	// Downloader
	//group = r.Group(httppaths.GroupDownloader)
	{
		// With middleware (error, require auth)
		// The error middleware renders an HTML error page only for failed GET requests;
		// errors of other methods (POST, PATCH, DELETE, HEAD) stay JSON.
		g := fasthttpx.NewRouterGroup(httppaths.DownloaderGroup, r.router)
		g.Use(middlewareError, r.middlewares.Auth.RequireAuth)
		{
			g.HEAD(httppaths.AccountMenuPath, handlers.AccountMenuHandler)
			g.GET(httppaths.AccountMenuPath, handlers.AccountMenuHandler)
		}

		// With middleware (auth optional)
		g = fasthttpx.NewRouterGroup(httppaths.DownloaderGroup, r.router)
		g.Use(r.middlewares.Auth.AuthOptional)
		{
			g.HEAD(httppaths.MediaItemsPath, handlers.MediaItemsHandler)
			g.GET(httppaths.MediaItemsPath, handlers.MediaItemsHandler)
			g.POST(httppaths.MediaItemsPath, handlers.MediaItemsHandler)

			g.POST(httppaths.SearchPath, handlers.SearchHandler)

			g.HEAD(httppaths.MediaItemRowPath, handlers.MediaItemRowHandler)
			g.GET(httppaths.MediaItemRowPath, handlers.MediaItemRowHandler)

			g.HEAD(httppaths.MediaItemImagePath, handlers.MediaItemImageHandler)
			g.GET(httppaths.MediaItemImagePath, handlers.MediaItemImageHandler)

			g.HEAD(httppaths.MediaItemMenuPath, handlers.MediaItemRowMenuHandler)
			g.GET(httppaths.MediaItemMenuPath, handlers.MediaItemRowMenuHandler)

			g.HEAD(httppaths.MediaItemStreamPath, handlers.MediaItemStreamHandler)
			g.GET(httppaths.MediaItemStreamPath, handlers.MediaItemStreamHandler)

			g.HEAD(httppaths.DownloadFilePath, handlers.DownloadFileHandler)
			g.GET(httppaths.DownloadFilePath, handlers.DownloadFileHandler)

			g.HEAD(httppaths.MediaItemShortLinkPath, handlers.GetShareLinkHandler)
			g.GET(httppaths.MediaItemShortLinkPath, handlers.GetShareLinkHandler)
			g.POST(httppaths.MediaItemShortLinkPath, handlers.CreateShareLinkHandler)

			g.HEAD(httppaths.MediaItemWatchPositionPath, handlers.GetLastWatchPositionHandler)
			g.GET(httppaths.MediaItemWatchPositionPath, handlers.GetLastWatchPositionHandler)

			g.POST(httppaths.MediaItemReWatchTrackingPath, handlers.MediaItemWatchTrackingHandler)
		}

		// With middleware (error, auth or guest)
		// The error middleware renders an HTML error page only for failed GET requests;
		// errors of other methods (POST, PATCH, DELETE, HEAD) stay JSON.
		g = fasthttpx.NewRouterGroup(httppaths.DownloaderGroup, r.router)
		g.Use(middlewareError, r.middlewares.Auth.AuthOrGuest)
		{
			g.POST(httppaths.GrabPath, handlers.QueueMediaDownloadByURLHandler)
			g.POST(httppaths.GrabListPath, handlers.QueueMediaDownloadListHandler)
			g.POST(httppaths.ExtractPath, handlers.ExtractPlaylistByURLHandler)

			g.GET(httppaths.ShareTargetPath, handlers.ImportFromShareHandler)
			g.POST(httppaths.ShareTargetPath, handlers.ImportFromShareHandler)

			g.HEAD(httppaths.MediaItemEditPath, handlers.EditMediaPageByDownloadIDHandler)
			g.GET(httppaths.MediaItemEditPath, handlers.EditMediaPageByDownloadIDHandler)

			g.PATCH(httppaths.MediaItemPath, handlers.PatchMediaByDownloadIDHandler)
			g.DELETE(httppaths.MediaItemPath, handlers.MediaItemDeleteHandler)
			g.POST(httppaths.MediaItemDownloadRepeatPath, handlers.RetryImportMediaHandler)

			g.POST(httppaths.MediaItemRefreshPath, handlers.RefreshMetadataByDownloadIDHandler)

			g.POST(httppaths.UploadPath, handlers.UploadFileHandler)

			g.POST(httppaths.UploadFilePath, handlers.QueueUploadedFileHandler)
			g.DELETE(httppaths.UploadFilePath, handlers.DeleteUploadedFileHandler)

			g.POST(httppaths.ClearQueuePath, handlers.ClearQueueHandler)
			g.POST(httppaths.ClearIncompletePath, handlers.ClearIncompleteHandler)
		}

		// With middleware (error, require auth mode)
		// The error middleware renders an HTML error page only for failed GET requests;
		// errors of other methods (POST, PATCH, DELETE, HEAD) stay JSON.
		g = fasthttpx.NewRouterGroup(httppaths.DownloaderGroup, r.router)
		g.Use(middlewareError, r.middlewares.Auth.RequireAuthMode)
		{
			g.DELETE(httppaths.MediaItemShortLinkPath, handlers.DeleteShareLinkHandler)
		}

		// With middleware (auth or anonym)
		g = fasthttpx.NewRouterGroup(httppaths.DownloaderGroup, r.router)
		g.Use(r.middlewares.Auth.AuthOrAnonym)
		{
			g.GET(httppaths.SettingsMenuPath, handlers.SettingsMenuHandler)
			g.GET(httppaths.EventsPath, handlers.EventsStreamHandler)
		}

		// With middleware (error, auth or anonym)
		// The error middleware renders an HTML error page only for failed GET requests;
		// errors of other methods (POST, PATCH, DELETE, HEAD) stay JSON.
		g = fasthttpx.NewRouterGroup(httppaths.DownloaderGroup, r.router)
		g.Use(middlewareError, r.middlewares.Auth.AuthOrAnonym)
		{
			g.HEAD(httppaths.MediaItemPath, handlers.MediaItemPageByDownloadIDHandler)
			g.GET(httppaths.MediaItemPath, handlers.MediaItemPageByDownloadIDHandler)
		}
	}

	// Channels
	{
		// With middleware (error, auth or anonym)
		// The error middleware renders an HTML error page only for failed GET requests;
		// errors of other methods (POST, PATCH, DELETE, HEAD) stay JSON.
		g := fasthttpx.NewRouterGroup(httppaths.DownloaderGroup, r.router)
		g.Use(middlewareError, r.middlewares.Auth.AuthOrAnonym)
		{
			g.HEAD(httppaths.ChannelPath, handlers.ChannelPageHandler)
			g.GET(httppaths.ChannelPath, handlers.ChannelPageHandler)
		}
	}

	// User downloads
	{
		// With middleware (error, auth or anonym)
		g := fasthttpx.NewRouterGroup(httppaths.DownloaderGroup, r.router)
		g.Use(middlewareError, r.middlewares.Auth.AuthOrAnonym)
		{
			g.HEAD(httppaths.UserDownloadsPath, handlers.UserDownloadsPageHandler)
			g.GET(httppaths.UserDownloadsPath, handlers.UserDownloadsPageHandler)
		}
	}

	// Short link
	{
		// With middleware (auth or anonym)
		g := fasthttpx.NewRouterGroup(shortLinkPrefix, r.router)
		g.Use(r.middlewares.Auth.AuthOrAnonym)
		{
			g.HEAD(httppaths.ShortLinkStreamPath, handlers.ShortLinkStreamHandler)
			g.GET(httppaths.ShortLinkStreamPath, handlers.ShortLinkStreamHandler)

			g.POST(httppaths.ShortLinkWatchTrackingPath, handlers.ShortLinkWatchTrackingHandler)
		}

		// With middleware (error, auth or anonym)
		// The error middleware renders an HTML error page only for failed GET requests;
		// errors of other methods (POST, PATCH, DELETE, HEAD) stay JSON.
		g = fasthttpx.NewRouterGroup(shortLinkPrefix, r.router)
		g.Use(middlewareError, r.middlewares.Auth.AuthOrAnonym)
		{
			g.HEAD(httppaths.ShortLinkPath, handlers.ResolveShortLinkHandler)
			g.GET(httppaths.ShortLinkPath, handlers.ResolveShortLinkHandler)

			g.HEAD(httppaths.ShortLinkImagePath, handlers.ShortLinkImageHandler)
			g.GET(httppaths.ShortLinkImagePath, handlers.ShortLinkImageHandler)
		}
	}
}
