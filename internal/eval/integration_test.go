package eval

import (
	"encoding/json"
	"strings"
	"testing"

	"config-policy-validator/internal/policy"
)

func TestIntegration_policyJSON_roundTrip(t *testing.T) {
	t.Parallel()
	rawPolicy := `{
  "version": 1,
  "rules": [
    {
      "id": "prod-no-debug",
      "description": "Production cannot enable debug",
      "when": { "path": "environment", "equals": "production" },
      "require": [{ "path": "debug", "equals": false }]
    },
    {
      "id": "port-range",
      "description": "Port must exceed 1024 unless production TLS (handled separately)",
      "when": {
        "any": [
          { "path": "environment", "notEquals": "production" },
          { "path": "tls.enabled", "equals": false }
        ]
      },
      "require": [{ "path": "server.port", "gt": 1024 }]
    },
    {
      "id": "strict-when-all",
      "when": {
        "all": [
          { "path": "environment", "equals": "production" },
          { "path": "tls.enabled", "equals": true }
        ]
      },
      "require": [{ "path": "server.port", "equals": 443 }]
    }
  ]
}`
	var f policy.File
	if err := json.NewDecoder(strings.NewReader(rawPolicy)).Decode(&f); err != nil {
		t.Fatal(err)
	}

	cfg := map[string]any{
		"environment": "production",
		"debug":       false,
		"tls":         map[string]any{"enabled": true},
		"server":      map[string]any{"port": float64(443)},
	}
	res := Evaluate(cfg, &f)
	if len(res) != 3 {
		t.Fatalf("%+v", res)
	}
	want := []Status{StatusPass, StatusSkip, StatusPass}
	for i, r := range res {
		if r.Status != want[i] {
			t.Fatalf("%s: got %v want %v (full=%+v)", r.RuleID, r.Status, want[i], r)
		}
	}

	cfg["server"] = map[string]any{"port": float64(8080)}
	cfg["tls"] = map[string]any{"enabled": true}
	res = Evaluate(cfg, &f)
	if res[2].Status != StatusFail {
		t.Fatalf("expected strict rule failure: %+v", res[2])
	}
}
