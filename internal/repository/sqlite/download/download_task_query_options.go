package download

import (
	"uuid"

	dauth "github.com/neosy/elengrab/internal/domain/auth"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
	"github.com/neosy/elengrab/internal/pkg/dbutils"
	"github.com/neosy/elengrab/internal/ports/persistence"
	edownload "github.com/neosy/elengrab/internal/repository/sqlite/download/entity"
	"github.com/neosy/elengrab/internal/repository/sqlite/types"
)

type downloadTaskQueryOptions struct {
	types.QueryOptions

	statuses []dtypes.MediaTaskStatus
}

func (r *DownloadTaskRepository) WithStatus(statuses ...dtypes.MediaTaskStatus) persistence.DownloadTaskRepository {
	if len(statuses) == 0 {
		return r
	}

	r.queryOptions.statuses = statuses

	return r
}

func (r *DownloadTaskRepository) WithUser(userID uuid.UUID) persistence.DownloadTaskRepository {
	var eTask edownload.DownloadTask

	if userID != dauth.AnonymousUserID() {
		r.queryOptions.Filters.Append(dbutils.NewFieldFilterEq(eTask.FieldName(&eTask.UserID), userID))
	}

	return r
}
