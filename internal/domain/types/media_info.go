package dtypes

import (
	"fmt"
	"strconv"
	"time"

	"uuid"

	"github.com/neosy/elengrab/internal/pkg/humanize"
	uptr "github.com/neosy/elengrab/internal/pkg/utils/pointer"
)

type MediaInfo struct {
	Format     FileFormat `json:"format"`
	FormatType FormatType `json:"formatType"`

	DurationText string `json:"duration,omitempty"`
	DurationMs   int64  `json:"durationMs,omitempty"`

	Bitrate int `json:"bitrate,omitempty"`

	VideoInfo *VideoInfo `json:"videoInfo,omitempty"`
	AudioInfo *AudioInfo `json:"audioInfo,omitempty"`

	ThumbnailID      *uuid.UUID `json:"thumbnailId,omitempty"`
	FrameThumbnailID *uuid.UUID `json:"frameThumbnailId,omitempty"`
}

func NewMediaInfo(extNoDot string) *MediaInfo {
	format := FileExtToFileFormat(extNoDot)

	return &MediaInfo{
		Format:     format,
		FormatType: format.FormatType(),
	}
}

func (info *MediaInfo) SetDuration(duration time.Duration) {
	if info == nil {
		return
	}

	info.DurationText = strconv.FormatFloat(duration.Seconds(), 'f', 6, 64)
	info.DurationMs = int64(duration.Milliseconds())
}

type VideoInfo struct {
	Codec VideoCodec `json:"codec"`

	// Bitrate, kbps
	Bitrate int `json:"bitrate"`

	Resolution VideoResolution `json:"resolution"`
	Width      int             `json:"width"`
	Height     int             `json:"height"`
	Rotation   int             `json:"rotation"`
}

type AudioInfo struct {
	Codec AudioCodec `json:"codec"`

	// Bitrate, kbps
	Bitrate int `json:"bitrate"`
	// Hz
	SampleRate *int `json:"sampleRate,omitempty"`
}

func (m *MediaInfo) Clone() *MediaInfo {
	if m == nil {
		return nil
	}

	info := *m
	info.VideoInfo = uptr.Clone(m.VideoInfo)
	info.AudioInfo = uptr.Clone(m.AudioInfo)
	info.ThumbnailID = uptr.Clone(m.ThumbnailID)
	info.FrameThumbnailID = uptr.Clone(m.FrameThumbnailID)

	return &info
}

// PreferredThumbnailID returns the ThumbnailID if available, otherwise returns the FrameThumbnailID.
func (m *MediaInfo) PreferredThumbnailID() uuid.UUID {
	if m == nil {
		return uuid.Nil()
	}

	if m.ThumbnailID != nil {
		return *m.ThumbnailID
	}

	if m.FrameThumbnailID != nil {
		return *m.FrameThumbnailID
	}

	return uuid.Nil()
}

// HasVideo
func (m *MediaInfo) HasVideo() bool {
	return m.VideoInfo != nil
}

// FileFormat returns the media file format, determined by the video codec if present,
// otherwise by the audio codec. Returns FileFormatNone if there is neither.
func (m *MediaInfo) FileFormat() FileFormat {
	if m.VideoInfo != nil {
		return m.VideoInfo.Codec.Format().FileFormat()
	}

	if m.AudioInfo != nil {
		return m.AudioInfo.Codec.Format().FileFormat()
	}

	return FileFormatNone
}

func (m *MediaInfo) FormatDuration() string {
	return humanize.DurationClock(m.DurationMs / 1000)
}

// Duration returns the duration of the media as a time.Duration.
func (m *MediaInfo) Duration() time.Duration {
	return time.Duration(m.DurationMs) * time.Millisecond
}

// IsShort returns true if the media is a video and its duration is less than or equal to 3 minutes (180 seconds).
func (m *MediaInfo) IsShort() bool {
	if m == nil || m.VideoInfo == nil || !m.IsVideo() {
		return false
	}

	duration := m.Duration()
	aspectRatio := m.VideoInfo.AspectRatioWithRotation()

	return duration > 0 &&
		duration <= 180*time.Second &&
		aspectRatio > 0 &&
		aspectRatio <= 1.0
}

// IsAudioOnly returns true if the media is audio-only (no video).
func (m *MediaInfo) IsAudioOnly() bool {
	if m == nil {
		return false
	}
	return m.FormatType == FormatTypeAudioOnly
}

// IsVideo returns true if the media has video (not audio-only).
func (m *MediaInfo) IsVideo() bool {
	if m == nil {
		return false
	}
	return m.VideoInfo != nil
}

// ResolutionString returns the video dimensions formatted as "widthxheight" (e.g., "1920x1080").
func (v *VideoInfo) ResolutionString() string {
	return fmt.Sprintf("%dx%d", v.Width, v.Height)
}

// AspectRatio returns the aspect ratio of the video as a float64 (width / height).
func (v *VideoInfo) AspectRatio() float64 {
	if v == nil || v.Width == 0 || v.Height == 0 {
		return 0
	}
	return float64(v.Width) / float64(v.Height)
}

// AspectRatioWithRotation returns the video aspect ratio adjusted for rotation.
func (v *VideoInfo) AspectRatioWithRotation() float64 {
	if v == nil || v.Width == 0 || v.Height == 0 {
		return 0
	}

	if v.Rotation%180 != 0 {
		return float64(v.Height) / float64(v.Width)
	}

	return v.AspectRatio()
}

func (vi *VideoInfo) Clone() *VideoInfo {
	if vi == nil {
		return nil
	}
	return new(*vi)
}

func (ai *AudioInfo) Clone() *AudioInfo {
	if ai == nil {
		return nil
	}
	return new(*ai)
}

func (a *AudioInfo) Merge(src AudioInfo) bool {
	var updated bool

	if src.Codec != "" && a.Codec != src.Codec {
		a.Codec = src.Codec
		updated = true
	}

	if src.Bitrate != 0 && a.Bitrate != src.Bitrate {
		a.Bitrate = src.Bitrate
		updated = true
	}

	if src.SampleRate != nil {
		if a.SampleRate == nil || *a.SampleRate != *src.SampleRate {
			a.SampleRate = src.SampleRate
			updated = true
		}
	}

	return updated
}

func (v *VideoInfo) Merge(src VideoInfo) bool {
	var updated bool

	if src.Codec != "" && v.Codec != src.Codec {
		v.Codec = src.Codec
		updated = true
	}

	if src.Bitrate != 0 && v.Bitrate != src.Bitrate {
		v.Bitrate = src.Bitrate
		updated = true
	}

	if src.Resolution != "" && v.Resolution != src.Resolution {
		v.Resolution = src.Resolution
		updated = true
	}

	if src.Width != 0 && v.Width != src.Width {
		v.Width = src.Width
		updated = true
	}

	if src.Height != 0 && v.Height != src.Height {
		v.Height = src.Height
		updated = true
	}

	return updated
}

func (vi *VideoInfo) IsPortrait() bool {
	if vi == nil {
		return false
	}

	aspectRatio := vi.AspectRatioWithRotation()

	return aspectRatio > 0 &&
		aspectRatio < 1.0
}
