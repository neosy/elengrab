package routes

import (
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader"
	httppaths "github.com/neosy/elengrab/internal/api/rest/server/internal/paths"
	"github.com/neosy/elengrab/internal/pkg/fasthttpx"
)

// registerShortLink register routes for short link
func (r *routes) registerShortLink(handlers *downloader.DownloaderHandlers, shortLinkPrefix string) {
	// middlewareError renders an HTML error page only for failed GET requests
	// (other methods, including HEAD, keep the JSON error as is).
	middlewareError := r.middlewares.Error.WrapErrorHandler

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
			g.HEAD(httppaths.ShortItemPath, handlers.ResolveShortLinkHandler)
			g.GET(httppaths.ShortItemPath, handlers.ResolveShortLinkHandler)

			g.HEAD(httppaths.ShortLinkImagePath, handlers.ShortLinkImageHandler)
			g.GET(httppaths.ShortLinkImagePath, handlers.ShortLinkImageHandler)
		}

		// With middleware (error, require auth)
		g = fasthttpx.NewRouterGroup(shortLinkPrefix, r.router)
		g.Use(r.middlewares.Auth.RequireAuth)
		{
			g.DELETE(httppaths.ShortItemPath, handlers.DeleteShortLinkHandler)
		}
	}
}
