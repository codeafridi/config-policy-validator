package policy

import (
	"encoding/json"
	"testing"
)

func TestWhen_unmarshal_shorthand(t *testing.T) {
	t.Parallel()
	var w When
	if err := json.Unmarshal([]byte(`{"path":"env","equals":"production"}`), &w); err != nil {
		t.Fatal(err)
	}
	if len(w.All) != 1 || w.All[0].Path != "env" || w.All[0].Equals != "production" {
		t.Fatalf("%+v", w)
	}
}

func TestWhen_unmarshal_all(t *testing.T) {
	t.Parallel()
	var w When
	raw := `{"all":[{"path":"a","equals":1},{"path":"b","exists":true}]}`
	if err := json.Unmarshal([]byte(raw), &w); err != nil {
		t.Fatal(err)
	}
	if len(w.All) != 2 || len(w.Any) != 0 {
		t.Fatalf("%+v", w)
	}
}

func TestWhen_unmarshal_any(t *testing.T) {
	t.Parallel()
	var w When
	raw := `{"any":[{"path":"region","equals":"us"},{"path":"region","equals":"eu"}]}`
	if err := json.Unmarshal([]byte(raw), &w); err != nil {
		t.Fatal(err)
	}
	if len(w.Any) != 2 || len(w.All) != 0 {
		t.Fatalf("%+v", w)
	}
}

func TestWhen_unmarshal_rejectBothAllAndAnyKeys(t *testing.T) {
	t.Parallel()
	var w When
	raw := `{"all":[{"path":"a","equals":1}],"any":[{"path":"b","equals":2}]}`
	if err := json.Unmarshal([]byte(raw), &w); err == nil {
		t.Fatalf("unexpected success: %+v", w)
	}
}

func TestWhen_unmarshal_rejectExtraKeysWithAll(t *testing.T) {
	t.Parallel()
	var w When
	raw := `{"all":[{"path":"a","equals":1}],"path":"oops"}`
	if err := json.Unmarshal([]byte(raw), &w); err == nil {
		t.Fatalf("unexpected success: %+v", w)
	}
}

func TestWhen_unmarshal_emptyAll(t *testing.T) {
	t.Parallel()
	var w When
	if err := json.Unmarshal([]byte(`{"all":[]}`), &w); err == nil {
		t.Fatal("expected error")
	}
}
