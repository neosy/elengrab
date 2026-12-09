package validators

import (
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/downloader/types"
	dtypes "github.com/neosy/elengrab/internal/domain/types"
)

func (v *Validators) register() {
	v.Validate.RegisterValidation("max_bytes", validateMaxBytes)

	v.Validate.RegisterValidation("imageSource", dtypes.ValidateImageSource)
	v.Validate.RegisterValidation("visibility", dtypes.ValidateMediaVisibility)
	v.Validate.RegisterValidation("contentType", dtypes.ValidateQueryMediaContentType)
	v.Validate.RegisterValidation("viewMode", dtypes.ValidateQueryMediaViewMode)
	v.Validate.RegisterValidation("clearQueueScope", types.ValidateClearQueueScope)
}
