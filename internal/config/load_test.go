package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadJSON_validObject(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	p := filepath.Join(dir, "cfg.json")
	if err := os.WriteFile(p, []byte(`{"a":1,"b":{"c":"x"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	doc, err := LoadJSON(p)
	if err != nil {
		t.Fatal(err)
	}
	if doc["a"] != float64(1) {
		t.Fatalf("a: got %#v", doc["a"])
	}
}

func TestLoadJSON_rejectArrayRoot(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	p := filepath.Join(dir, "cfg.json")
	if err := os.WriteFile(p, []byte(`[1,2]`), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := LoadJSON(p)
	if err == nil {
		t.Fatal("expected error for array root")
	}
}

func TestLoadJSON_missingFile(t *testing.T) {
	t.Parallel()
	_, err := LoadJSON(filepath.Join(t.TempDir(), "nope.json"))
	if err == nil {
		t.Fatal("expected error")
	}
}
