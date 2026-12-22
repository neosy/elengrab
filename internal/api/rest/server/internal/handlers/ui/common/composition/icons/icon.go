package icons

import (
	"html/template"

	httppaths "github.com/neosy/elengrab/internal/api/rest/server/internal/paths"
)

var (
	iconsDir           string
	iconFileNamesByKey = make(map[string]string)
)

type Icon struct {
	iconId   string
	key      string
	fileName string
}

func newIcon(key, fileName string) Icon {
	iconFileNamesByKey[key] = fileName

	return Icon{
		iconId:   keyToId(key),
		key:      key,
		fileName: fileName,
	}
}

func newBaseIcon(key, fileName string) Icon {
	icon := newIcon(key, fileName)

	baseIcons = append(baseIcons, icon)

	return icon
}

func (icon Icon) IsZero() bool {
	return icon.key == "" && icon.fileName == ""
}

func (icon Icon) Key() string {
	return icon.key
}

func (icon Icon) FileName() string {
	return icon.fileName
}

func (icon Icon) Raw() []byte {
	return readIcon(icon.iconId, icon.fileName, iconsDir).raw
}

func (icon Icon) HTML() template.HTML {
	return template.HTML(icon.Raw())
}

func (icon Icon) URLPath() string {
	return httppaths.BuildIconPath(icon.fileName)
}

func (icon Icon) IconID() string {
	return icon.iconId
}

func FileNamesByKey() map[string]string {
	return iconFileNamesByKey
}

func (icon Icon) svgSymbolRaw() []byte {
	return readIcon(icon.iconId, icon.fileName, iconsDir).symbolRaw
}

func (icon Icon) SymbolHTML() template.HTML {
	return template.HTML(icon.svgSymbolRaw())
}

func (icon Icon) SpriteRaw() []byte {
	return readIcon(icon.iconId, icon.fileName, iconsDir).spriteRaw
}

func (icon Icon) SpriteHTML() template.HTML {
	return template.HTML(icon.SpriteRaw())
}
