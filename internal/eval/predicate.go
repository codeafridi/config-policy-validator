package eval

import (
	"fmt"

	"config-policy-validator/internal/policy"
)

func evalPredicate(root any, p policy.Predicate) error {
	if p.Path == "" {
		return fmt.Errorf("predicate path is required")
	}

	val, ok, err := Get(root, p.Path)
	if err != nil {
		return err
	}

	if p.Exists != nil {
		if *p.Exists {
			if !ok {
				return fmt.Errorf("path %q must exist", p.Path)
			}
		} else {
			if ok {
				return fmt.Errorf("path %q must not exist", p.Path)
			}
			// No value-based checks make sense if the path must be absent.
			return nil
		}
	}

	if p.Type != nil {
		if !ok {
			return fmt.Errorf("path %q is missing (need type %q)", p.Path, *p.Type)
		}
		got := valueTypeName(val)
		if got != *p.Type {
			return fmt.Errorf("path %q has type %q, want %q", p.Path, got, *p.Type)
		}
	}

	if !ok {
		if needsValue(p) {
			return fmt.Errorf("path %q is missing", p.Path)
		}
		return nil
	}

	if p.Equals != nil {
		if !jsonEqual(val, p.Equals) {
			return fmt.Errorf("path %q must equal %#v (got %#v)", p.Path, p.Equals, val)
		}
	}
	if p.NotEquals != nil {
		if jsonEqual(val, p.NotEquals) {
			return fmt.Errorf("path %q must not equal %#v", p.Path, p.NotEquals)
		}
	}
	if len(p.In) > 0 {
		var found bool
		for _, x := range p.In {
			if jsonEqual(val, x) {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("path %q must be one of %v (got %#v)", p.Path, p.In, val)
		}
	}
	if len(p.NotIn) > 0 {
		for _, x := range p.NotIn {
			if jsonEqual(val, x) {
				return fmt.Errorf("path %q must not be one of %v", p.Path, p.NotIn)
			}
		}
	}

	if p.Gt != nil || p.Gte != nil || p.Lt != nil || p.Lte != nil {
		f, ok := asFloat64(val)
		if !ok {
			return fmt.Errorf("path %q must be numeric for comparison (got %#v)", p.Path, val)
		}
		if p.Gt != nil && !(f > *p.Gt) {
			return fmt.Errorf("path %q must be > %v (got %v)", p.Path, *p.Gt, f)
		}
		if p.Gte != nil && !(f >= *p.Gte) {
			return fmt.Errorf("path %q must be >= %v (got %v)", p.Path, *p.Gte, f)
		}
		if p.Lt != nil && !(f < *p.Lt) {
			return fmt.Errorf("path %q must be < %v (got %v)", p.Path, *p.Lt, f)
		}
		if p.Lte != nil && !(f <= *p.Lte) {
			return fmt.Errorf("path %q must be <= %v (got %v)", p.Path, *p.Lte, f)
		}
	}

	if p.Matches != nil {
		s, ok := val.(string)
		if !ok {
			return fmt.Errorf("path %q must be a string for matches (got %#v)", p.Path, val)
		}
		if err := matchRegex(*p.Matches, s); err != nil {
			return fmt.Errorf("path %q: %w", p.Path, err)
		}
	}

	return nil
}

func needsValue(p policy.Predicate) bool {
	return p.Type != nil || p.Equals != nil || p.NotEquals != nil ||
		len(p.In) > 0 || len(p.NotIn) > 0 ||
		p.Gt != nil || p.Gte != nil || p.Lt != nil || p.Lte != nil ||
		p.Matches != nil
}
