package eval

import (
	"testing"

	"config-policy-validator/internal/policy"
)

func doc(env string, debug bool, port float64) map[string]any {
	return map[string]any{
		"environment": env,
		"debug":       debug,
		"server": map[string]any{
			"port": port,
		},
	}
}

func TestEvaluate_conditionalProductionDebug(t *testing.T) {
	t.Parallel()
	f := &policy.File{
		Version: 1,
		Rules: []policy.Rule{
			{
				ID: "prod-no-debug",
				When: &policy.When{
					All: []policy.Predicate{
						{Path: "environment", Equals: "production"},
					},
				},
				Require: []policy.Predicate{
					{Path: "debug", Equals: false},
				},
			},
		},
	}

	t.Run("pass_when_not_prod", func(t *testing.T) {
		t.Parallel()
		res := Evaluate(doc("staging", true, 9000), f)
		if len(res) != 1 || res[0].Status != StatusSkip {
			t.Fatalf("%+v", res)
		}
	})

	t.Run("pass_when_prod_and_debug_off", func(t *testing.T) {
		t.Parallel()
		res := Evaluate(doc("production", false, 9000), f)
		if len(res) != 1 || res[0].Status != StatusPass {
			t.Fatalf("%+v", res)
		}
	})

	t.Run("fail_when_prod_and_debug_on", func(t *testing.T) {
		t.Parallel()
		res := Evaluate(doc("production", true, 9000), f)
		if len(res) != 1 || res[0].Status != StatusFail {
			t.Fatalf("%+v", res)
		}
	})
}

func TestEvaluate_portGreaterThan1024(t *testing.T) {
	t.Parallel()
	f := &policy.File{
		Version: 1,
		Rules: []policy.Rule{
			{
				ID: "high-port",
				When: &policy.When{
					Any: []policy.Predicate{
						{Path: "environment", NotEquals: "production"},
						{Path: "tls.enabled", Equals: false},
					},
				},
				Require: []policy.Predicate{
					{Path: "server.port", Gt: ptrFloat(1024)},
				},
			},
		},
	}
	res := Evaluate(doc("dev", true, 8080), f)
	if len(res) != 1 || res[0].Status != StatusPass {
		t.Fatalf("%+v", res)
	}
	res = Evaluate(doc("dev", true, 80), f)
	if len(res) != 1 || res[0].Status != StatusFail {
		t.Fatalf("%+v", res)
	}
	// production + TLS active: rule skipped even if port is low (other rules may constrain)
	res = Evaluate(map[string]any{
		"environment": "production",
		"tls":         map[string]any{"enabled": true},
		"server":      map[string]any{"port": float64(443)},
	}, f)
	if len(res) != 1 || res[0].Status != StatusSkip {
		t.Fatalf("%+v", res)
	}
}

func TestEvaluate_whenAny(t *testing.T) {
	t.Parallel()
	f := &policy.File{
		Version: 1,
		Rules: []policy.Rule{
			{
				ID: "region-lock",
				When: &policy.When{
					Any: []policy.Predicate{
						{Path: "environment", Equals: "production"},
						{Path: "environment", Equals: "staging"},
					},
				},
				Require: []policy.Predicate{
					{Path: "server.port", Gt: ptrFloat(1024)},
				},
			},
		},
	}
	res := Evaluate(doc("dev", true, 80), f) // skip
	if res[0].Status != StatusSkip {
		t.Fatal(res[0].Status)
	}
	res = Evaluate(doc("staging", true, 80), f) // active, fail port
	if res[0].Status != StatusFail {
		t.Fatal(res[0].Status)
	}
}

func TestEvaluate_inNotInMatchesType(t *testing.T) {
	t.Parallel()
	root := map[string]any{
		"color": "blue",
		"n":     float64(3),
		"obj":   map[string]any{"x": 1},
	}
	f := &policy.File{
		Version: 1,
		Rules: []policy.Rule{
			{
				ID: "color-enum",
				Require: []policy.Predicate{
					{Path: "color", In: []any{"blue", "green"}},
				},
			},
			{
				ID: "not-two",
				Require: []policy.Predicate{
					{Path: "n", NotIn: []any{float64(2), float64(4)}},
				},
			},
			{
				ID: "pattern",
				Require: []policy.Predicate{
					{Path: "color", Matches: ptrString(`^b`)},
				},
			},
			{
				ID: "is-object",
				Require: []policy.Predicate{
					{Path: "obj", Type: ptrString("object")},
				},
			},
		},
	}
	res := Evaluate(root, f)
	for _, r := range res {
		if r.Status != StatusPass {
			t.Fatalf("%s: %+v", r.RuleID, r)
		}
	}

	rootBad := map[string]any{
		"color": "red",
		"n":     float64(2),
		"obj":   map[string]any{"x": 1},
	}
	res = Evaluate(rootBad, f)
	if res[0].Status != StatusFail || res[1].Status != StatusFail {
		t.Fatalf("%+v", res)
	}
}

func TestEvaluate_existsFalse(t *testing.T) {
	t.Parallel()
	f := &policy.File{
		Version: 1,
		Rules: []policy.Rule{
			{
				ID: "no-secret-file-path",
				Require: []policy.Predicate{
					{Path: "dangerous.secretFile", Exists: ptrBool(false)},
				},
			},
		},
	}
	res := Evaluate(map[string]any{"dangerous": map[string]any{}}, f)
	if res[0].Status != StatusPass {
		t.Fatal(res)
	}
}

func TestEvaluate_numericEqualityJsonNumberSemantics(t *testing.T) {
	t.Parallel()
	root := map[string]any{"port": float64(8080)}
	f := &policy.File{
		Version: 1,
		Rules: []policy.Rule{
			{
				ID:      "eq-as-number",
				Require: []policy.Predicate{{Path: "port", Equals: float64(8080)}},
			},
		},
	}
	if Evaluate(root, f)[0].Status != StatusPass {
		t.Fatal()
	}
}

func TestSummarize(t *testing.T) {
	t.Parallel()
	s := Summarize([]RuleOutcome{
		{Status: StatusPass},
		{Status: StatusFail},
		{Status: StatusSkip},
	})
	if s.Passed != 1 || s.Failed != 1 || s.Skipped != 1 {
		t.Fatalf("%+v", s)
	}
}

func ptrFloat(f float64) *float64 { return &f }
func ptrString(s string) *string  { return &s }
func ptrBool(b bool) *bool        { return &b }
