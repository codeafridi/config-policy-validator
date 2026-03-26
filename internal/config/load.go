// Package config loads application configuration documents (typically JSON).
package config

import (
	"encoding/json"
	"fmt"
	"os"
)

// Document is a decoded configuration tree (JSON object at root).
// A type alias ensures documents match map[string]any in type switches (e.g. path walking).
type Document = map[string]any

// LoadJSON reads a JSON file and returns the root object as a Document.
func LoadJSON(path string) (Document, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	var root map[string]any
	if err := json.Unmarshal(b, &root); err != nil {
		return nil, fmt.Errorf("parse config JSON: %w", err)
	}
	return Document(root), nil
}
