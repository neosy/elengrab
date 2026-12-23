package ptrx

// Equal reports whether two pointers are equal, comparing their values.
// Two nil pointers are considered equal.
func Equal[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}

	return *a == *b
}
