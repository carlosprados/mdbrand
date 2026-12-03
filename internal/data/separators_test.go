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

// A column that writes 1.333.535 or 1,90 says its dots are thousands marks,
// so 1.065 in it is 1065: the total is right and the cells print as written.
// A column that does not say stops a total, a rounding or a sort rather than
// read 1.065 as one point something. A YAML number is YAML's: 1.065 is a
// decimal there.
func TestColumnNotation(t *testing.T) {
	s, _ := tree(t, map[string]string{
		"data/ine.csv":  "id;votos;pct\nAlava;1.065;1,90\nBizkaia;1.333.535;12,40\n",
		"data/amb.csv":  "id;votos\nA;1.065\nB;2.100\n",
		"data/yml.yaml": "a: {v: 1.065}\nb: {v: 2.1}\n",
	})
	got, err := s.Tables("```table\nsource: data.ine\ntotal: [votos, pct]\n```\n", "es")
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"1.065", "1.333.535", "1.334.600", "14,30"} {
		if !strings.Contains(got, w) {
			t.Errorf("grouped column: missing %q in\n%s", w, got)
		}
	}
	for _, spec := range []string{"total: [votos]", "columns: {id: Id, votos: {decimals: 0}}", "sort: votos"} {
		_, err := s.Tables("```table\nsource: data.amb\n"+spec+"\n```\n", "es")
		if err == nil || !strings.Contains(err.Error(), `write it 1065 or 1,065`) {
			t.Errorf("%s over an ambiguous column: got %v", spec, err)
		}
	}
	if _, err := s.Tables("```table\nsource: data.amb\n```\n", "es"); err != nil {
		t.Errorf("printing an ambiguous column stopped: %v", err)
	}
	if _, err := s.Tables("```table\nsource: data.amb\ntotal: [votos]\n```\n", "en"); err != nil {
		t.Errorf("English reads the dot as decimal and must not stop: %v", err)
	}
	got, err = s.Tables("```table\nsource: data.yml\ntotal: [v]\n```\n", "es")
	if err != nil || !strings.Contains(got, "3,165") {
		t.Errorf("a YAML float is a decimal: %v\n%s", err, got)
	}
	recs, err := s.Records("data.ine", "es")
	if err != nil || recs[0]["votos"] != float64(1065) || recs[1]["votos"] != float64(1333535) {
		t.Errorf("chart rows: %v %v", recs, err)
	}
}
