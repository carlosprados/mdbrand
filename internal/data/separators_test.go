package data

import (
	"strings"
	"testing"
)

// A number the data writes bare prints with the document's decimal mark, and
// nothing else changes: no thousands mark on a year or a postcode, a quoted
// version stays as written, and English is untouched. Mirrors mdlive's
// TestDecimalMark.
func TestDecimalMark(t *testing.T) {
	files := map[string]string{
		"data/eq.yaml":   "a: {consumo: 24.0, year: 2025, cp: 28001, version: \"1.10\", nodos: 3125}\nb: {consumo: 11.75, year: 2024, cp: 28002, version: \"2.0\", nodos: 1}\n",
		"data/flota.csv": "id,carga\nGW-05,12.5\n",
	}
	s, _ := tree(t, files)
	s.Lang = "es"
	got, err := s.Fill("consume {{data.eq.a.consumo}} W en {{data.eq.a.year}}, versión {{data.eq.a.version}}, CP {{data.eq.a.cp}}")
	if err != nil {
		t.Fatal(err)
	}
	if want := "consume 24,0 W en 2025, versión 1.10, CP 28001"; got != want {
		t.Errorf("prose: got %q, want %q", got, want)
	}
	tab, err := s.Tables("```table\nsource: data.eq\ncolumns: [version, consumo, nodos]\ntotal: [consumo]\n```\n", "es")
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"24,0", "11,75", "3125", "1.10", "35,75"} {
		if !strings.Contains(tab, w) {
			t.Errorf("table: missing %q in\n%s", w, tab)
		}
	}
	// A dot that may be a thousands mark is left alone: INE writes 1065 as 1.065.
	for in, want := range map[string]string{"1.065": "1.065", "-12.500": "-12.500", "0.192": "0,192", "24.0": "24,0", "1065.5": "1065,5", "1.0650": "1,0650"} {
		if got := DecimalMark(in, "es"); got != want {
			t.Errorf("DecimalMark(%q) = %q, want %q", in, got, want)
		}
	}
	for _, c := range []struct{ lang, want string }{{"es", "12,5"}, {"en", "12.5"}} {
		s.Lang = c.lang
		got, err := s.Fill("{{data.flota[GW-05].carga}}")
		if err != nil || got != c.want {
			t.Errorf("csv in %s: got %q %v, want %q", c.lang, got, err, c.want)
		}
	}
}
