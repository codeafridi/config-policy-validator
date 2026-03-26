package eval

import (
	"fmt"
	"strings"

	"config-policy-validator/internal/policy"
)

// RuleOutcome is the result of evaluating one rule against a config document.
type RuleOutcome struct {
	RuleID      string
	Description string
	Status      Status
	Detail      string
}

// Status describes how a rule concluded.
type Status int

const (
	StatusPass Status = iota
	StatusFail
	StatusSkip
)

func (s Status) String() string {
	switch s {
	case StatusPass:
		return "PASS"
	case StatusFail:
		return "FAIL"
	case StatusSkip:
		return "SKIP"
	default:
		return "UNKNOWN"
	}
}

// Evaluate runs all rules in order. Fail-fast is optional; here we evaluate all for full reporting.
func Evaluate(root any, f *policy.File) []RuleOutcome {
	out := make([]RuleOutcome, 0, len(f.Rules))
	for _, r := range f.Rules {
		out = append(out, evalRule(root, r))
	}
	return out
}

func evalRule(root any, r policy.Rule) RuleOutcome {
	base := RuleOutcome{RuleID: r.ID, Description: r.Description}
	if r.When != nil {
		active, reason, err := whenActive(root, *r.When)
		if err != nil {
			base.Status = StatusFail
			base.Detail = "when: " + err.Error()
			return base
		}
		if !active {
			base.Status = StatusSkip
			if reason != "" {
				base.Detail = reason
			} else {
				base.Detail = "condition not met"
			}
			return base
		}
	}
	for i, p := range r.Require {
		if err := evalPredicate(root, p); err != nil {
			base.Status = StatusFail
			base.Detail = fmt.Sprintf("require[%d]: %v", i, err)
			return base
		}
	}
	base.Status = StatusPass
	return base
}

func whenActive(root any, w policy.When) (active bool, detail string, err error) {
	switch {
	case len(w.All) > 0 && len(w.Any) > 0:
		return false, "", fmt.Errorf("internal: when has both all and any")
	case len(w.All) > 0:
		for _, p := range w.All {
			if e := evalPredicate(root, p); e != nil {
				return false, fmt.Sprintf("all: %v", e), nil
			}
		}
		return true, "", nil
	case len(w.Any) > 0:
		var msgs []string
		for _, p := range w.Any {
			if e := evalPredicate(root, p); e == nil {
				return true, "", nil
			} else {
				msgs = append(msgs, e.Error())
			}
		}
		return false, "any: none matched (" + strings.Join(msgs, "; ") + ")", nil
	default:
		return true, "", nil
	}
}

// Summary counts outcomes (skip does not count as failure).
type Summary struct {
	Passed  int
	Failed  int
	Skipped int
}

func Summarize(results []RuleOutcome) Summary {
	var s Summary
	for _, r := range results {
		switch r.Status {
		case StatusPass:
			s.Passed++
		case StatusFail:
			s.Failed++
		case StatusSkip:
			s.Skipped++
		}
	}
	return s
}
