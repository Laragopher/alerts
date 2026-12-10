package alerts

import "strings"

// dotGet reads the value at a dot path, such as "a.b", and reports whether it
// exists. A path through a value that is not a map does not exist.
func dotGet(data map[string]any, path string) (any, bool) {
	var current any = data
	for _, part := range strings.Split(path, ".") {
		object, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		if current, ok = object[part]; !ok {
			return nil, false
		}
	}

	return current, true
}

// dotSet writes value at a dot path. It creates the maps along the path, and
// replaces a value on the path that is not a map.
func dotSet(data map[string]any, path string, value any) {
	parts := strings.Split(path, ".")
	for _, part := range parts[:len(parts)-1] {
		next, ok := data[part].(map[string]any)
		if !ok {
			next = map[string]any{}
			data[part] = next
		}
		data = next
	}
	data[parts[len(parts)-1]] = value
}

// cloneValue copies maps and slices recursively, so a copy shares nothing
// with the original. Any other value is returned as is.
func cloneValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		clone := make(map[string]any, len(typed))
		for key, item := range typed {
			clone[key] = cloneValue(item)
		}

		return clone
	case []any:
		clone := make([]any, len(typed))
		for i, item := range typed {
			clone[i] = cloneValue(item)
		}

		return clone
	}

	return value
}
