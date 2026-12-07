package executor

import (
	"bufio"
	"bytes"
	"io"
	"strconv"
	"strings"

	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

type downloadProgress struct {
	downloaded       int64
	total            int64
	speedBytesPerSec int64
	etaSeconds       *int
}

func (p *downloadProgress) downloadProgress() dtypes.DownloadProgress {
	return dtypes.DownloadProgress{
		DownloadedBytes:  p.downloaded,
		TotalBytes:       p.total,
		SpeedBytesPerSec: p.speedBytesPerSec,
		ETASeconds:       p.etaSeconds,
	}
}

func (e *Executor) watchProgress(
	fileSize *int64,
	std io.Reader,
	outBuf *bytes.Buffer,
	onProgressUpdate func(dtypes.DownloadProgress),
) {
	var (
		downloadedMap = make(map[int64]int64)
		scanner       = bufio.NewScanner(std)
	)

	for scanner.Scan() {
		line := scanner.Text()

		if strings.HasPrefix(line, "[VideoConvertor]") || strings.HasPrefix(line, "[Merger]") {
			var downloaded int64
			for _, v := range downloadedMap {
				downloaded += v
			}

			// Call progress update callback
			onProgressUpdate(
				dtypes.DownloadProgress{
					DownloadedBytes: downloaded,
					TotalBytes:      downloaded,
				})
		}

		// Parse progress line
		parts := strings.Split(line, "|")
		if len(parts) != 4 {
			// Output line to buffer
			outBuf.WriteString(line)
			outBuf.WriteByte('\n')
			continue
		}

		// Parse progress parts
		progress := parseDownloadProgress(parts)

		// Update downloaded map
		downloadedMap[progress.total] = progress.downloaded

		// Initialize downloaded and total
		progress.downloaded = 0
		progress.total = 0
		if fileSize != nil {
			progress.total = *fileSize
		}

		// Aggregate total and downloaded bytes
		for k, v := range downloadedMap {
			progress.downloaded += v
			if fileSize == nil {
				progress.total += k
			}
		}

		// Call progress update callback
		onProgressUpdate(progress.downloadProgress())
	}

	if err := scanner.Err(); err != nil {
	}
}

func parseDownloadProgress(parts []string) downloadProgress {
	var progress downloadProgress

	progress.downloaded, _ = strconv.ParseInt(parts[0], 10, 64)
	progress.total, _ = strconv.ParseInt(parts[1], 10, 64)

	eta, err := strconv.Atoi(parts[2])
	if err == nil {
		progress.etaSeconds = &eta
	}

	speedFloat, _ := strconv.ParseFloat(parts[3], 64)
	progress.speedBytesPerSec = int64(speedFloat)

	return progress
}
