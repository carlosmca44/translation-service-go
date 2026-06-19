// Package translator implements the core translation pipeline:
// flatten, AI translation, parse, unflatten, and response formatting.
package translator

// flatten takes a nested JSON-like map and produces a flat map with dot-notation keys.
// Only string values are collected; objects are traversed recursively.
// Arrays, numbers, booleans, and null values are preserved as-is (not flattened further).
func flatten(obj map[string]interface{}, path []string) map[string]interface{} {
	result := make(map[string]interface{})
	for key, value := range obj {
		newPath := append(path, key)
		switch v := value.(type) {
		case string:
			result[joinPath(newPath)] = v
		case map[string]interface{}:
			// Merge recursively
			nested := flatten(v, newPath)
			for k, val := range nested {
				result[k] = val
			}
		default:
			// Non-string, non-object values are preserved as-is
			result[joinPath(newPath)] = v
		}
	}
	return result
}

// Flatten is the public entry point for flattening a nested map.
func Flatten(obj map[string]interface{}) map[string]interface{} {
	return flatten(obj, nil)
}

// joinPath joins path segments with a dot separator.
func joinPath(path []string) string {
	if len(path) == 0 {
		return ""
	}
	result := path[0]
	for _, p := range path[1:] {
		result += "." + p
	}
	return result
}
