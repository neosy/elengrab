package dtypes

import (
	"errors"
	"slices"
	"strings"

	"github.com/go-playground/validator/v10"
)

// MediaDownload status
type MediaDownloadStatus uint8

const (
	MediaDownloadStatusNone MediaDownloadStatus = iota
	MediaDownloadStatusNew
	MediaDownloadStatusPending
	MediaDownloadStatusWorking
	MediaDownloadStatusDone
	MediaDownloadStatusFailed
	MediaDownloadStatusRefreshing

	MediaDownloadStatusDefault = MediaDownloadStatusNone
)

var (
	// mediaDownloadStatusNameByStatus implementation of a set for MediaDownloadStatus
	mediaDownloadStatusNameByStatus = map[MediaDownloadStatus]string{
		MediaDownloadStatusNone:       "none",
		MediaDownloadStatusNew:        "new",
		MediaDownloadStatusPending:    "pending",
		MediaDownloadStatusWorking:    "working",
		MediaDownloadStatusDone:       "done",
		MediaDownloadStatusFailed:     "failed",
		MediaDownloadStatusRefreshing: "refreshing",
	}

	parseMediaDownloadStatusMap = map[string]MediaDownloadStatus{
		"none":       MediaDownloadStatusNone,
		"new":        MediaDownloadStatusNew,
		"pending":    MediaDownloadStatusPending,
		"working":    MediaDownloadStatusWorking,
		"done":       MediaDownloadStatusDone,
		"failed":     MediaDownloadStatusFailed,
		"refreshing": MediaDownloadStatusRefreshing,
	}

	completedStatusesByStatus = map[MediaDownloadStatus]struct{}{
		MediaDownloadStatusDone:       {},
		MediaDownloadStatusRefreshing: {},
	}

	completedStatuses = []MediaDownloadStatus{
		MediaDownloadStatusDone,
		MediaDownloadStatusRefreshing,
	}

	incompleteStatusesByStatus = map[MediaDownloadStatus]struct{}{
		MediaDownloadStatusNew:     {},
		MediaDownloadStatusPending: {},
		MediaDownloadStatusWorking: {},
		MediaDownloadStatusFailed:  {},
	}

	incompletedStatuses = []MediaDownloadStatus{
		MediaDownloadStatusNew,
		MediaDownloadStatusPending,
		MediaDownloadStatusWorking,
		MediaDownloadStatusFailed,
	}

	processingStatusesByStatus = map[MediaDownloadStatus]struct{}{
		MediaDownloadStatusNew:     {},
		MediaDownloadStatusPending: {},
		MediaDownloadStatusWorking: {},
	}

	editableStatuses = []MediaDownloadStatus{
		MediaDownloadStatusWorking,
		MediaDownloadStatusDone,
		MediaDownloadStatusRefreshing,
	}

	deletableStatuses = []MediaDownloadStatus{
		MediaDownloadStatusNew,
		MediaDownloadStatusPending,
		MediaDownloadStatusWorking,
		MediaDownloadStatusDone,
		MediaDownloadStatusFailed,
	}
)

// String returns the value as a string.
func (v MediaDownloadStatus) String() string {
	return mediaDownloadStatusNameByStatus[v]
}

// IsReady returns true when the download status indicates that the media is ready for use.
func (v MediaDownloadStatus) IsReady() bool {
	_, exists := completedStatusesByStatus[v]
	return exists
}

// IsProcessing returns true when the download status indicates that the media is being processed.
func (v MediaDownloadStatus) IsProcessing() bool {
	_, exists := processingStatusesByStatus[v]
	return exists
}

// IsIncomplete returns true when the download status indicates that the media is not yet ready for use.
func (v MediaDownloadStatus) IsIncomplete() bool {
	_, exists := incompleteStatusesByStatus[v]
	return exists
}

// Exists returns true if the MediaDownloadStatus is valid.
func (v MediaDownloadStatus) Exists() bool {
	_, exists := mediaDownloadStatusNameByStatus[v]
	return exists
}

// Contains reports whether the MediaDownloadStatus value is present in the provided list of statuses.
func (v MediaDownloadStatus) Contains(statuses []MediaDownloadStatus) bool {
	return slices.Contains(statuses, v)
}

// MediaDownloadCompletedStatuses returns a copy of the completed download statuses.
func MediaDownloadCompletedStatuses() []MediaDownloadStatus {
	statuses := make([]MediaDownloadStatus, len(completedStatuses))
	copy(statuses, completedStatuses)
	return statuses
}

// MediaDownloadIncompleteStatuses returns a copy of the incomplete download statuses.
func MediaDownloadIncompleteStatuses() []MediaDownloadStatus {
	statuses := make([]MediaDownloadStatus, len(incompletedStatuses))
	copy(statuses, incompletedStatuses)
	return statuses
}

// MediaDownloadEditableStatuses returns a copy of the editable download statuses.
func MediaDownloadEditableStatuses() []MediaDownloadStatus {
	statuses := make([]MediaDownloadStatus, len(editableStatuses))
	copy(statuses, editableStatuses)
	return statuses
}

// MediaDownloadDeletableStatuses returns a copy of the deletable download statuses.
func MediaDownloadDeletableStatuses() []MediaDownloadStatus {
	statuses := make([]MediaDownloadStatus, len(deletableStatuses))
	copy(statuses, deletableStatuses)
	return statuses
}

// ParseMediaDownloadStatus converting string to MediaDownloadStatus
func ParseMediaDownloadStatus(s string) (MediaDownloadStatus, error) {
	status, exists := parseMediaDownloadStatusMap[strings.ToLower(s)]
	if !exists {
		return MediaDownloadStatusDefault, errors.New("invalid value for MediaDownloadStatus")
	}
	return status, nil
}

// MustParseMediaDownloadStatus converting string to MediaDownloadStatus, ignoring any errors.
func MustParseMediaDownloadStatus(s string) MediaDownloadStatus {
	status, _ := ParseMediaDownloadStatus(s)
	return status
}

// ValidateMediaDownloadStatus checks if the field value is a valid MediaDownloadStatus enum.
func ValidateMediaDownloadStatus(fl validator.FieldLevel) bool {
	_, exist := parseMediaDownloadStatusMap[fl.Field().String()]
	return exist
}
