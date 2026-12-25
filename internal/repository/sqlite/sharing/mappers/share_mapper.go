package mappers

import (
	"database/sql"

	ddownload "github.com/neosy/elengrab/internal/domain/download"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
	esharing "github.com/neosy/elengrab/internal/repository/sqlite/sharing/entity"
)

func (m *Mappers) MapShareDomainToEntity(share *ddownload.Share) (*esharing.Share, error) {
	return &esharing.Share{
		ShareID:         share.ShareID,
		LinkID:          share.LinkID,
		ResourceType:    share.ResourceType.String(),
		ResourceID:      share.ResourceID,
		IsShort:         share.IsShort,
		IsDeterministic: share.IsDeterministic,
		OwnerID:         share.OwnerID,
	}, nil
}

func (m *Mappers) MapShareEntityToDomain(eShare *esharing.Share) (*ddownload.Share, error) {
	resourceType, err := dtypes.ParseShareResourceType(eShare.ResourceType)
	if err != nil {
		return nil, err
	}

	return &ddownload.Share{
		ShareID:         eShare.ShareID,
		LinkID:          eShare.LinkID,
		ResourceType:    resourceType,
		ResourceID:      eShare.ResourceID,
		IsShort:         eShare.IsShort,
		IsDeterministic: eShare.IsDeterministic,
		OwnerID:         eShare.OwnerID,
		CreatedAt:       eShare.CreatedAt,
		UpdatedAt:       eShare.UpdatedAt,
	}, nil
}

func (m *Mappers) MapRowsToShares(rows *sql.Rows) ([]*ddownload.Share, error) {
	var (
		eShare esharing.Share
		shares []*ddownload.Share
	)

	for rows.Next() {
		err := rows.Scan(eShare.FieldPointers()...)
		if err != nil {
			return nil, err
		}

		share, err := m.MapShareEntityToDomain(&eShare)
		if err != nil {
			return nil, err
		}

		shares = append(shares, share)
	}

	return shares, nil
}
