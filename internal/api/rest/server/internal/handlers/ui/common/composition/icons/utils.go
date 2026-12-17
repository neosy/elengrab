package icons

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/neosy/elengrab/internal/pkg/cryptox"
	"github.com/neosy/elengrab/internal/pkg/minifyx"
)

const iconIDRandomLength = 6

var (
	camelCasePattern = regexp.MustCompile(`([a-z0-9])([A-Z])`)
	acronymPattern   = regexp.MustCompile(`([A-Z])([A-Z][a-z])`)
)

func readIcon(id, fileName string, iconsDir string) iconEntry {
	const svgEmpty = `<svg width="1em" height="1em"></svg>`
	var symbolEmpty = fmt.Sprintf(`<symbol id="%s"></symbol>`, id)

	ctx := context.Background()

	icon, _, _ := iconRep.Find(ctx, fileName)
	if icon != nil {
		return *icon
	}

	filePath := filepath.Join(iconsDir, fileName)

	data, err := os.ReadFile(filePath)
	if err != nil {
		return iconEntry{
			raw:    []byte(svgEmpty),
			symbol: []byte(symbolEmpty),
		}
	}

	data = minifyx.SVG(data)
	symbol, err := buildSVGSymbol(id, data)

	eIcon := iconEntry{
		raw:    data,
		symbol: symbol,
	}

	iconRep.Save(ctx, fileName, &eIcon)

	return eIcon
}

func FileRaw(id, fileName, iconsDir string) []byte {
	return readIcon(id, fileName, iconsDir).raw
}

func FileHTML(id, fileName, iconsDir string) template.HTML {
	return template.HTML(FileRaw(id, fileName, iconsDir))
}

// BuildSVGSymbol converts an SVG document into an SVG symbol.
func buildSVGSymbol(id string, svg []byte) ([]byte, error) {
	decoder := xml.NewDecoder(bytes.NewReader(svg))

	var buffer bytes.Buffer
	encoder := xml.NewEncoder(&buffer)

	rootFound := false

	for {
		token, err := decoder.Token()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}

			return nil, fmt.Errorf("failed to parse SVG: %w", err)
		}

		switch element := token.(type) {
		case xml.StartElement:
			if !rootFound {
				if element.Name.Local != "svg" {
					return nil, fmt.Errorf("invalid SVG root element")
				}

				rootFound = true

				var viewBox string

				for _, attr := range element.Attr {
					if attr.Name.Local == "viewBox" {
						viewBox = attr.Value
						break
					}
				}

				if viewBox == "" {
					return nil, fmt.Errorf("SVG viewBox is missing")
				}

				element = xml.StartElement{
					Name: xml.Name{Local: "symbol"},
					Attr: []xml.Attr{
						{Name: xml.Name{Local: "id"}, Value: id},
						{Name: xml.Name{Local: "viewBox"}, Value: viewBox},
					},
				}

				token = element
			}

		case xml.EndElement:
			if element.Name.Local == "svg" && rootFound {
				token = xml.EndElement{
					Name: xml.Name{Local: "symbol"},
				}
			}
		}

		err = encoder.EncodeToken(token)
		if err != nil {
			return nil, fmt.Errorf("failed to encode SVG symbol: %w", err)
		}
	}

	if !rootFound {
		return nil, fmt.Errorf("SVG root element is missing")
	}

	err := encoder.Flush()
	if err != nil {
		return nil, fmt.Errorf("failed to flush SVG symbol: %w", err)
	}

	return buffer.Bytes(), nil
}

func splitCamelCase(value string) []string {
	value = acronymPattern.ReplaceAllString(value, `${1} ${2}`)
	value = camelCasePattern.ReplaceAllString(value, `${1} ${2}`)

	if value == "" {
		return nil
	}

	return strings.Split(value, " ")
}

func keyToId(key string) string {
	key = strings.TrimSuffix(key, "Icon")
	key = strings.TrimSuffix(key, "icon")
	words := splitCamelCase(key)

	id := make([]byte, 0, len(key))
	id = append(id, "icon"...)

	for _, word := range words {
		id = append(id, '-')
		id = append(id, strings.ToLower(word)...)
	}

	if len(words) == 0 {
		id = append(id, '-')
		id = append(id, strings.ToLower(cryptox.GenerateRandomBase62(iconIDRandomLength))...)
	}

	return string(id)
}
