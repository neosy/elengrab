package mappers

import (
	"github.com/neosy/elengrab/internal/app/usecases/dto"
	dlink "github.com/neosy/elengrab/internal/domain/link"
)

// MapLinkClickRequestToDomain converting dto LinkClickRequest to domain LinkClick
func (m *Mappers) MapLinkClickRequestToDomain(req *dto.LinkClickRequest) *dlink.LinkClick {
	return &dlink.LinkClick{
		ClickedBy: req.ClickedBy,
		IPAddress: req.IPAddress,
		ShortURL:  req.LinkURL,
		UserAgent: req.UserAgent,
		Referrer:  req.Referrer,
	}
}
