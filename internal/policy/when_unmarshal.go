package policy

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// UnmarshalJSON accepts:
//   - a single Predicate: {"path":"env","equals":"production"}
//   - conjunction: {"all":[{"path":"a","equals":1},{"path":"b","exists":true}]}
//   - disjunction: {"any":[{"path":"x","equals":"a"},{"path":"x","equals":"b"}]}
func (w *When) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		return nil
	}

	var obj map[string]json.RawMessage
	if err := json.Unmarshal(data, &obj); err != nil {
		return fmt.Errorf("when: %w", err)
	}

	_, hasAll := obj["all"]
	_, hasAny := obj["any"]
	if hasAll || hasAny {
		if hasAll {
			var preds []Predicate
			if err := json.Unmarshal(obj["all"], &preds); err != nil {
				return fmt.Errorf("when.all: %w", err)
			}
			w.All = preds
		}
		if hasAny {
			var preds []Predicate
			if err := json.Unmarshal(obj["any"], &preds); err != nil {
				return fmt.Errorf("when.any: %w", err)
			}
			w.Any = preds
		}
		if hasAll && hasAny {
			return fmt.Errorf("when: specify only one of \"all\" or \"any\"")
		}
		if !hasOnly(obj, "all") && !hasOnly(obj, "any") {
			return fmt.Errorf("when: compound form must contain only \"all\" or only \"any\"")
		}
		if len(w.All) == 0 && len(w.Any) == 0 {
			return fmt.Errorf("when: \"all\" / \"any\" must contain at least one predicate")
		}
		return nil
	}

	var p Predicate
	if err := json.Unmarshal(data, &p); err != nil {
		return fmt.Errorf("when predicate: %w", err)
	}
	if p.Path == "" && !predicateNonEmpty(p) {
		return fmt.Errorf("when: empty predicate")
	}
	w.All = []Predicate{p}
	return nil
}

func hasOnly(obj map[string]json.RawMessage, keys ...string) bool {
outer:
	for k := range obj {
		for _, allowed := range keys {
			if k == allowed {
				continue outer
			}
		}
		return false
	}
	return true
}

func predicateNonEmpty(p Predicate) bool {
	return p.Exists != nil || p.Equals != nil || p.NotEquals != nil ||
		len(p.In) > 0 || len(p.NotIn) > 0 ||
		p.Gt != nil || p.Gte != nil || p.Lt != nil || p.Lte != nil ||
		p.Matches != nil || p.Type != nil
}
