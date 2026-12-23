package routes

import (
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader"
	httppaths "github.com/neosy/elengrab/internal/api/rest/server/internal/paths"
	"github.com/neosy/elengrab/internal/pkg/fasthttpx"
)

// registerShareLink register routes for share link
func (r *routes) registerShareLink(handlers *downloader.DownloaderHandlers) {
	// middlewareError renders an HTML error page only for failed GET requests
	// (other methods, including HEAD, keep the JSON error as is).
	middlewareError := r.middlewares.Error.WrapErrorHandler

	// Share link
	{
		// With middleware (auth or anonym)
		g := fasthttpx.NewRouterGroup(httppaths.ShareGroup, r.router)
		g.Use(r.middlewares.Auth.AuthOrAnonym)
		{
			g.HEAD(httppaths.ShareItemStreamPath, handlers.ShareLinkStreamHandler)
			g.GET(httppaths.ShareItemStreamPath, handlers.ShareLinkStreamHandler)

			g.POST(httppaths.ShareItemWatchTrackingPath, handlers.ShareLinkWatchTrackingHandler)
		}

		// With middleware (error, auth or anonym)
		// The error middleware renders an HTML error page only for failed GET requests;
		// errors of other methods (POST, PATCH, DELETE, HEAD) stay JSON.
		g = fasthttpx.NewRouterGroup(httppaths.ShareGroup, r.router)
		g.Use(middlewareError, r.middlewares.Auth.AuthOrAnonym)
		{
			g.HEAD(httppaths.ShareItemPath, handlers.ResolveShareLinkHandler)
			g.GET(httppaths.ShareItemPath, handlers.ResolveShareLinkHandler)

			g.HEAD(httppaths.ShareItemImagePath, handlers.ShareLinkImageHandler)
			g.GET(httppaths.ShareItemImagePath, handlers.ShareLinkImageHandler)

			g.HEAD(httppaths.LinksPath, handlers.ShareLinksHandler)
			g.GET(httppaths.LinksPath, handlers.ShareLinksHandler)
		}

		// With middleware (error, require auth)
		g = fasthttpx.NewRouterGroup(httppaths.ShareGroup, r.router)
		g.Use(r.middlewares.Auth.RequireAuth)
		{
			g.HEAD(httppaths.ShareItemDetailsPath, handlers.GetShareLinkDetailsHandler)
			g.GET(httppaths.ShareItemDetailsPath, handlers.GetShareLinkDetailsHandler)

			g.PATCH(httppaths.ShareItemPath, handlers.PatchShareLinkHandler)
			g.DELETE(httppaths.ShareItemPath, handlers.DeleteShareLinkHandler)
		}
	}
}
