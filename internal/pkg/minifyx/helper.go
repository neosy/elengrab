package minifyx

// isSpace reports whether b is an ASCII whitespace byte
// (space, line feed, tab, carriage return or form feed).
func isSpace(b byte) bool {
	return b == ' ' || b == '\n' || b == '\t' || b == '\r' || b == '\f'
}
