package downloader

import (
	"bytes"

	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/menu"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/pages"
	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/paths"
	tkeys "github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/template_keys"
)

func (h *DownloaderHandlers) renderUploadMenu(userLogin string, hasCreateAccess bool) (*bytes.Buffer, error) {
	uploadMenu := menu.UploadMenuActions(userLogin, hasCreateAccess)

	if len(uploadMenu) == 0 {
		return nil, nil
	}

	dataByKey := make(map[string]any)
	dataByKey[tkeys.MenuActionsKey] = uploadMenu

	pageData := pages.PageFragmentData{
		BasePaths: paths.NewHttpPaths(),
		Extra:     dataByKey,
	}

	// Execute template
	buffer := &bytes.Buffer{}
	if err := h.templates.Base.ExecuteTemplate(buffer, tkeys.MenuContentKey, pageData); err != nil {
		return nil, err
	}

	return buffer, nil
}
