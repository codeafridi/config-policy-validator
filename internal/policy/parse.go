package policy

import (
	"encoding/json"
	"fmt"
	"os"
)

// LoadJSON reads and parses a policy file.
func LoadJSON(path string) (*File, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read policy: %w", err)
	}
	var f File
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("parse policy JSON: %w", err)
	}
	if f.Version != 0 && f.Version != 1 {
		return nil, fmt.Errorf("unsupported policy version %d (supported: 1)", f.Version)
	}
	for i := range f.Rules {
		r := &f.Rules[i]
		if r.ID == "" {
			return nil, fmt.Errorf("rule[%d]: id is required", i)
		}
		if len(r.Require) == 0 {
			return nil, fmt.Errorf("rule %q: at least one require predicate is required", r.ID)
		}
	}
	return &f, nil
}
