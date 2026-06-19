package translator

import "strings"

// Unflatten reconstructs a nested map from flat dot-notation keys.
// It ignores the special key "target_language" which is internal metadata.
func Unflatten(data map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})

	for key, value := range data {
		// Skip internal workflow metadata keys
		if key == "target_language" {
			continue
		}

		keys := strings.Split(key, ".")
		current := result

		for i, k := range keys {
			if i == len(keys)-1 {
				current[k] = value
			} else {
				if _, ok := current[k]; !ok {
					current[k] = make(map[string]interface{})
				}
				// Type assertion: if it's not a map, overwrite with a map
				if next, ok := current[k].(map[string]interface{}); ok {
					current = next
				} else {
					newMap := make(map[string]interface{})
					current[k] = newMap
					current = newMap
				}
			}
		}
	}
	return result
}
