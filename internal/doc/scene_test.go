package doc

import (
	"slices"
	"testing"

	"gopkg.in/yaml.v3"
)

// Each click folds the ones before it, as mdlive's page does: what a later
// step shows is gone before it, a state holds, a board holds; dim, focus
// and say are the step's alone.
func TestSceneViews(t *testing.T) {
	var s scene
	src := `d2: "a -> b"
steps:
  - say: one
    dim: b
  - show: [c]
    state: {a: down}
  - board: after
    focus: [a]
    packet: {path: [a, b]}
  - board: root
    hide: c
`
	if err := yaml.Unmarshal([]byte(src), &s); err != nil {
		t.Fatal(err)
	}
	v, err := s.views()
	if err != nil {
		t.Fatal(err)
	}
	if len(v) != 5 {
		t.Fatalf("got %d views, want 5", len(v))
	}
	if !slices.Equal(v[0].Gone, []string{"c"}) || !slices.Equal(v[1].Gone, []string{"c"}) || len(v[2].Gone) != 0 {
		t.Errorf("gone: %v %v %v", v[0].Gone, v[1].Gone, v[2].Gone)
	}
	if v[1].Say != "one" || v[2].Say != "" || !slices.Equal(v[1].Dim, []string{"b"}) || v[2].Dim != nil {
		t.Errorf("step-only keys leaked: %+v %+v", v[1], v[2])
	}
	if v[3].States["a"] != "down" || v[3].Board != "after" || v[4].Board != "" {
		t.Errorf("held keys: %+v %+v", v[3], v[4])
	}
	if !slices.Equal(v[3].Focus, []string{"a", "a", "b"}) || v[4].Focus != nil {
		t.Errorf("focus: %v %v", v[3].Focus, v[4].Focus)
	}
	if !slices.Equal(v[4].Gone, []string{"c"}) || v[4].Step != 4 {
		t.Errorf("hide: %+v", v[4])
	}
}

// ok on a shape in a state takes it back to plain, and paints a plain one;
// at: holds from its step on, highlight: is its step's alone.
func TestSceneMarks(t *testing.T) {
	var s scene
	src := `d2: "a -> b"
steps:
  - state: {a: degraded}
    highlight: a -> b
    at: a
  - state: {a: ok, b: ok}
  - at: b
`
	if err := yaml.Unmarshal([]byte(src), &s); err != nil {
		t.Fatal(err)
	}
	v, err := s.views()
	if err != nil {
		t.Fatal(err)
	}
	if v[1].States["a"] != "degraded" || v[2].States["a"] != "" || v[2].States["b"] != "ok" {
		t.Errorf("states: %v %v", v[1].States, v[2].States)
	}
	if v[1].At != "a" || v[2].At != "a" || v[3].At != "b" {
		t.Errorf("at: %q %q %q", v[1].At, v[2].At, v[3].At)
	}
	if !slices.Equal(v[1].Lit, []string{"a -> b"}) || v[2].Lit != nil || !slices.Contains(v[1].Own, "a -> b") || !slices.Contains(v[3].Own, "b") {
		t.Errorf("highlight: %+v %+v", v[1], v[2])
	}
}
