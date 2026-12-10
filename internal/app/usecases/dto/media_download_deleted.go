package dto

import "uuid"

type MediaDownloadDeleted struct {
	DownloadID    uuid.UUID
	SkipAnimation bool
}
