package extractinfo

import (
	"strings"

	"github.com/neosy/elengrab/internal/app/services/ytdlp/internal/downloader/dto"
)

func processYouTube(info *dto.ExtractInfo) {
	if info.ChannelURL == "" {
		info.ChannelURL = info.UploaderURL
	}

	info.ParsedChannel.Title = info.Uploader
	info.ParsedChannel.Username = strings.TrimPrefix(info.UploaderID, "@")
	info.ParsedChannel.UsernameURL = info.UploaderURL
}
