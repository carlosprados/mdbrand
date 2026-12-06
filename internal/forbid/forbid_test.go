package forbid

import (
	"strings"
	"testing"
)

// A guard that misses is silent by nature: the document just goes out.
func TestRules(t *testing.T) {
	rules, err := Compile([]any{"Acme", "Ñandú", map[string]any{"pattern": `\bPROJ-\d+\b`}}, "config")
	if err != nil {
		t.Fatal(err)
	}
	for text, want := range map[string]string{
		"Informe para ACME, S.A.":  "Acme",
		"acme":                     "Acme",
		"Acmes y Acmé":             "", // another word
		"el ñandú corre":           "Ñandú",
		"ñandúes":                  "", // \b would match here: ASCII edges
		"ver PROJ-123 y PROJ-x":    `\bPROJ-\d+\b`,
		"(Acme)":                   "Acme",
		"subproyecto PROJ-12345 x": `\bPROJ-\d+\b`,
	} {
		hits := Text(rules, text, "t")
		switch {
		case want == "" && len(hits) > 0:
			t.Errorf("%q: unexpected %v", text, hits)
		case want != "" && (len(hits) != 1 || hits[0].Rule.Label != want):
			t.Errorf("%q: want %s, got %v", text, want, hits)
		}
	}

	hits := Lines(rules, "uno\ndos con Acme\ntres", "x.md", 5)
	if len(hits) != 1 || hits[0].Where != "x.md line 6" || !strings.Contains(hits[0].Context, "dos con Acme") {
		t.Errorf("lines: %v", hits)
	}
	hits = Meta(rules, map[string]any{"title": "Para Acme", "author": []any{"Ana"}}, "x.md")
	if len(hits) != 1 || !strings.Contains(hits[0].Where, "front matter title") {
		t.Errorf("meta: %v", hits)
	}

	for v, want := range map[string]any{
		"not a list":  "Acme",
		"empty entry": []any{" "},
		"bad pattern": []any{map[string]any{"pattern": "("}},
		"unknown key": []any{map[string]any{"pattern": "a", "flags": "i"}},
		"not text":    []any{3},
	} {
		if _, err := Compile(want, "config"); err == nil {
			t.Errorf("%s: compiled", v)
		}
	}
}
