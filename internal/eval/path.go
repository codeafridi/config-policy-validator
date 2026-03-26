package eval

import (
	"fmt"
	"strconv"
)

// Get traverses a nested structure (map[string]any, []any, scalars) using dot-separated
// path segments. Array elements are addressed with decimal integer segments (e.g. "items.0.id").
func Get(root any, path string) (any, bool, error) {
	if path == "" {
		return nil, false, fmt.Errorf("path is empty")
	}
	cur := root
	segments := splitPath(path)
	for i, seg := range segments {
		last := i == len(segments)-1
		switch node := cur.(type) {
		case map[string]any:
			v, ok := node[seg]
			if !ok {
				return nil, false, nil
			}
			if last {
				return v, true, nil
			}
			cur = v
		case []any:
			idx, err := strconv.Atoi(seg)
			if err != nil || idx < 0 || idx >= len(node) {
				return nil, false, nil
			}
			v := node[idx]
			if last {
				return v, true, nil
			}
			cur = v
		default:
			return nil, false, nil
		}
	}
	return nil, false, nil
}

func splitPath(path string) []string {
	var out []string
	start := 0
	for i := 0; i < len(path); i++ {
		if path[i] == '.' {
			if start == i {
				start = i + 1
				continue
			}
			out = append(out, path[start:i])
			start = i + 1
		}
	}
	if start < len(path) {
		out = append(out, path[start:])
	}
	return out
}
