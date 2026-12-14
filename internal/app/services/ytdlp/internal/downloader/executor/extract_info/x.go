package extractinfo

import (
	"github.com/neosy/elengrab/internal/app/services/ytdlp/internal/downloader/dto"
)

func processX(info *dto.ExtractInfo) {
	if info.ChannelURL == "" {
		info.ChannelURL = info.UploaderURL
	}

	info.ParsedChannel.Title = info.Uploader
	info.ParsedChannel.Username = info.UploaderID
	info.ParsedChannel.UsernameURL = info.UploaderURL
}
