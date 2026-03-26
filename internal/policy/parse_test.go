package policy

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadJSON_ruleValidation(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	p := filepath.Join(dir, "pol.json")
	raw := `{"version":1,"rules":[{"id":"r1","require":[{"path":"x","equals":1}]}]}`
	if err := os.WriteFile(p, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := LoadJSON(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Rules) != 1 || f.Rules[0].ID != "r1" {
		t.Fatalf("got %#v", f.Rules)
	}
}

func TestLoadJSON_missingId(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	p := filepath.Join(dir, "pol.json")
	raw := `{"version":1,"rules":[{"require":[{"path":"x","equals":1}]}]}`
	if err := os.WriteFile(p, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := LoadJSON(p)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadJSON_emptyRequire(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	p := filepath.Join(dir, "pol.json")
	raw := `{"version":1,"rules":[{"id":"r1","require":[]}]}`
	if err := os.WriteFile(p, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := LoadJSON(p)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadJSON_badVersion(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	p := filepath.Join(dir, "pol.json")
	raw := `{"version":99,"rules":[{"id":"r1","require":[{"path":"x","equals":1}]}]}`
	if err := os.WriteFile(p, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := LoadJSON(p)
	if err == nil {
		t.Fatal("expected error")
	}
}
