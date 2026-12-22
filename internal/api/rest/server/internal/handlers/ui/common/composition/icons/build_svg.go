package icons

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
)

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

// buildSVGSprite builds a sprite SVG with the given icon IDs.
func buildSVGSprite(id string) []byte {
	class := strings.TrimPrefix(id, "icon-")
	raw := make([]byte, 0, len(id)*2+91)

	raw = append(raw, `<svg class="icon icon--`...)
	raw = append(raw, class...)
	raw = append(raw, `" width="1em" height="1em" aria-hidden="true"><use href="#`...)
	raw = append(raw, id...)
	raw = append(raw, `"></use></svg>`...)

	return raw
}
