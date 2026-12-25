package dtypes

// reverseEnumMap builds a name-to-value lookup from a value-to-name map
func reverseEnumMap[T comparable](m map[T]string) map[string]T {
	byName := make(map[string]T, len(m))
	for enum, name := range m {
		byName[name] = enum
	}
	return byName
}
