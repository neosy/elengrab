package httppaths

import "strings"

// Root
const (
	IndexPath = "/"

	RootFaviconICOPath    = "/favicon.ico"
	RootRobotsTxtPath     = "/robots.txt"
	RootServiceWorkerPath = "/service-worker.js"

	RootUserLoginPath = "/@{login}"
)

func buildRootUserLoginPath(path string, login string) string {
	if login == "" {
		return ""
	}

	return strings.Replace(path, "{login}", login, 1)
}

func BuildRootUserDownloadsPath(login string) string {
	return buildRootUserLoginPath(RootUserLoginPath, login)
}

func IsUserPagePath(uri string) bool {
	return strings.HasPrefix(uri, "/@") && len(uri) > 2 && !strings.Contains(uri[2:], "/")
}
