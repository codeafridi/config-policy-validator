package eval

import (
	"testing"
)

func TestGet_nestedMap(t *testing.T) {
	t.Parallel()
	root := map[string]any{
		"server": map[string]any{
			"port": float64(8080),
		},
	}
	v, ok, err := Get(root, "server.port")
	if err != nil || !ok || v != float64(8080) {
		t.Fatalf("got %v ok=%v err=%v", v, ok, err)
	}
}

func TestGet_arrayIndex(t *testing.T) {
	t.Parallel()
	root := map[string]any{
		"items": []any{
			map[string]any{"name": "a"},
			map[string]any{"name": "b"},
		},
	}
	v, ok, err := Get(root, "items.1.name")
	if err != nil || !ok || v != "b" {
		t.Fatalf("got %v ok=%v err=%v", v, ok, err)
	}
}

func TestGet_missingPath(t *testing.T) {
	t.Parallel()
	root := map[string]any{"a": 1}
	_, ok, err := Get(root, "b.c")
	if err != nil || ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
}

func TestGet_invalidArrayIndex(t *testing.T) {
	t.Parallel()
	root := map[string]any{"items": []any{1, 2}}
	_, ok, err := Get(root, "items.99")
	if err != nil || ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
}

func TestGet_emptyPath(t *testing.T) {
	t.Parallel()
	_, _, err := Get(map[string]any{}, "")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestGet_doubleDotCollapsed(t *testing.T) {
	t.Parallel()
	root := map[string]any{"a": map[string]any{"b": float64(3)}}
	v, ok, err := Get(root, "a..b")
	if err != nil || !ok || v != float64(3) {
		t.Fatalf("got %v ok=%v err=%v", v, ok, err)
	}
}
