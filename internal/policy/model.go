// Package policy defines the policy file schema (rules, predicates, assertions).
package policy

// File is the top-level policy document.
type File struct {
	Version int    `json:"version"`
	Rules   []Rule `json:"rules"`
}

// Rule is one logical policy: optional activation condition (when), then requirements.
type Rule struct {
	ID          string      `json:"id"`
	Description string      `json:"description,omitempty"`
	When        *When       `json:"when,omitempty"`
	Require     []Predicate `json:"require"`
}

// When controls whether a rule's requirements are evaluated.
// JSON may be a single Predicate object or { "all": [...] } / { "any": [...] }.
type When struct {
	All []Predicate
	Any []Predicate
}

// Predicate checks one path in the config. At most one "kind" of check should be set;
// evaluation applies all non-nil fields (AND), matching the rule engine's behavior.
type Predicate struct {
	Path string `json:"path"`

	Exists    *bool    `json:"exists,omitempty"`
	Equals    any      `json:"equals,omitempty"`
	NotEquals any      `json:"notEquals,omitempty"`
	In        []any    `json:"in,omitempty"`
	NotIn     []any    `json:"notIn,omitempty"`
	Gt        *float64 `json:"gt,omitempty"`
	Gte       *float64 `json:"gte,omitempty"`
	Lt        *float64 `json:"lt,omitempty"`
	Lte       *float64 `json:"lte,omitempty"`
	Matches   *string  `json:"matches,omitempty"` // regex against string value
	Type      *string  `json:"type,omitempty"`    // "string","number","bool","object","array","null"
}
