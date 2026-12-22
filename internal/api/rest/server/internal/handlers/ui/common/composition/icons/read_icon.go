package icons

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/neosy/elengrab/internal/pkg/minifyx"
)

func readIcon(id, fileName string, iconsDir string) iconEntry {
	const svgEmpty = `<svg width="1em" height="1em"></svg>`
	symbolEmpty := fmt.Sprintf(`<symbol id="%s"></symbol>`, id)
	spriteEmpty := fmt.Sprintf(`<svg class="icon" width="1em" height="1em" aria-hidden="true"><use href="#%s"></use></svg>`, id)

	ctx := context.Background()

	icon, _, _ := iconRep.Find(ctx, fileName)
	if icon != nil {
		return *icon
	}

	filePath := filepath.Join(iconsDir, fileName)

	data, err := os.ReadFile(filePath)
	if err != nil {
		return iconEntry{
			raw:       []byte(svgEmpty),
			symbolRaw: []byte(symbolEmpty),
			spriteRaw: []byte(spriteEmpty),
		}
	}

	data = minifyx.SVG(data)
	symbol, err := buildSVGSymbol(id, data)
	sprite := buildSVGSprite(id)

	eIcon := iconEntry{
		raw:       data,
		symbolRaw: symbol,
		spriteRaw: sprite,
	}

	iconRep.Save(ctx, fileName, &eIcon)

	return eIcon
}
