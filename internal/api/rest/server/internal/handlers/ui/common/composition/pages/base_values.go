package pages

import (
	"html/template"

	"github.com/neosy/elengrab/internal/api/rest/server/internal/handlers/ui/common/composition/icons"
	iconfig "github.com/neosy/elengrab/internal/config"
)

const (
	AppName = iconfig.AppName

	PageTitle       = AppName + " - Fast Media Downloader | YouTube, Instagram, TikTok and more"
	PageDescription = "Download video and audio from YouTube, Facebook, Instagram, VK, TikTok, and more with " + AppName + "."
	Header          = AppName

	PageAuthRegisterTitle = "Registration - " + AppName
	PageAuthLoginTitle    = "Login - " + AppName

	IndexGrabFormInputPlaceholder = "Enter video or audio URL"
	IndexGrabGetButtonTitle       = "Get"
)

type baseValues struct {
	Title       string
	Description string

	MetaOgItems   []MetaOgItem
	MetaNameItems []MetaNameItem

	Header     string
	AppVersion string

	AuthRegisterTitle string
	AuthLoginTitle    string

	LogoIcon template.HTML

	SVGSymbolsHTML template.HTML
}

func NewBaseValues() baseValues {
	return baseValues{
		Title:       PageTitle,
		Description: PageDescription,

		MetaOgItems:   []MetaOgItem{},
		MetaNameItems: []MetaNameItem{},

		Header:     Header,
		AppVersion: iconfig.AppVersion,

		LogoIcon: icons.LogoIcon.FileHTML(),

		SVGSymbolsHTML: icons.CommonSVGSymbols.RenderSVGSymbols(),
	}
}

type (
	MetaOgItem struct {
		OgProperty string
		Content    string
	}
	MetaNameItem struct {
		Name    string
		Content string
	}
	MetaOgItems   []MetaOgItem
	MetaNameItems []MetaNameItem
)

func (m *MetaOgItems) Add(ogProperty, content string) {
	if m == nil {
		return
	}

	*m = append(*m, MetaOgItem{
		OgProperty: ogProperty,
		Content:    content,
	})
}

func (m *MetaNameItems) Add(name, content string) {
	if m == nil {
		return
	}

	*m = append(*m, MetaNameItem{
		Name:    name,
		Content: content,
	})
}
