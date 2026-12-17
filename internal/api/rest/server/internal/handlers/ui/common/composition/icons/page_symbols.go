package icons

import (
	"html/template"
	"slices"
)

var (
	commonIcons = []Icon{
		InfoIcon,
		WarningIcon,
		ErrorIcon,
		LinkSingleHorizontalIcon,
		LinkDoubleDiagonalIcon,
	}

	CommonSVGSymbols = newSymbols(commonIcons...)

	IndexPageSVGSymbols = newSymbols(
		slices.Concat(
			commonIcons,
			[]Icon{},
		)...,
	)

	ChannelPageSVGSymbols = newSymbols(
		slices.Concat(
			commonIcons,
			[]Icon{},
		)...,
	)

	UserDownloadsPageSVGSymbols = newSymbols(
		slices.Concat(
			commonIcons,
			[]Icon{},
		)...,
	)
)

type symbols struct {
	icons []Icon
}

func newSymbols(icons ...Icon) symbols {
	return symbols{
		icons: icons,
	}
}

func (s *symbols) RenderSVGSymbols() template.HTML {
	var data []byte

	data = append(data, `<svg xmlns="http://www.w3.org/2000/svg" class="svg-sprite" aria-hidden="true" style="display:none">`...)

	for _, icon := range s.icons {
		data = append(data, icon.svgSymbolRaw()...)
	}

	data = append(data, `</svg>`...)

	return template.HTML(data)
}
