package minifyx

// SVG removes formatting whitespace from SVG markup so it fits on a single line.
// Whitespace between tags and at the edges is dropped, and any other run of
// whitespace (e.g. line breaks inside attributes such as "d") is collapsed into
// a single space. The content itself is not changed.
//
// Whitespace inside text nodes is not preserved: markup such as
// "<tspan>a</tspan> <tspan>b</tspan>" will lose the space between the elements.
//
// The returned slice is newly allocated; src is not modified.
func SVG(src []byte) []byte {
	dst := make([]byte, 0, len(src))

	for i := 0; i < len(src); {
		if !isSpace(src[i]) {
			dst = append(dst, src[i])
			i++
			continue
		}

		// Find the end of the whitespace run
		j := i
		for j < len(src) && isSpace(src[j]) {
			j++
		}

		atEdge := len(dst) == 0 || j == len(src)
		betweenTags := len(dst) > 0 && dst[len(dst)-1] == '>' && j < len(src) && src[j] == '<'

		// Drop the run at the edges and between tags, otherwise collapse it into one space
		if !atEdge && !betweenTags {
			dst = append(dst, ' ')
		}
		i = j
	}

	return dst
}
