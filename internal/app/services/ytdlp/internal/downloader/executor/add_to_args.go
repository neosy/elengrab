package executor

import (
	"github.com/neosy/elengrab/internal/app/services/ytdlp/internal/downloader/dto"
)

func addCookiesToArgs(args []string, opts ...dto.ExecutorOption) []string {
	options := dto.NewExecutorOptions(opts...)

	// Append the cookies file path to the arguments if it exists
	if options.CookieFilePath != "" {
		args = append(args, "--cookies", options.CookieFilePath)
	}

	return args
}
