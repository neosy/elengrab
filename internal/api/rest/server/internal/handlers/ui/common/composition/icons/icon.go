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

func (icon Icon) IsZero() bool {
	return icon.key == "" && icon.fileName == ""
}

func (icon Icon) Key() string {
	return icon.key
}

func (icon Icon) FileName() string {
	return icon.fileName
}

func (icon Icon) FileRaw() []byte {
	return FileRaw(icon.iconId, icon.fileName, iconsDir)
}

func (icon Icon) FileHTML() template.HTML {
	return FileHTML(icon.iconId, icon.fileName, iconsDir)
}

func (icon *Icon) URLPath() string {
	return httppaths.BuildIconPath(icon.fileName)
}

func FileNamesByKey() map[string]string {
	return iconFileNamesByKey
}

func (icon *Icon) svgSymbolRaw() []byte {
	return readIcon(icon.iconId, icon.fileName, iconsDir).symbol
}
