package data

import (
	"math/big"
	"strings"
	"testing"
)

// A box prints the figure a table prints: the language's marks, the digits it
// was written with, a minus sign rather than a hyphen, and + only on a change.
func TestKPINumber(t *testing.T) {
	for _, c := range []struct {
		text     string
		decimals int
		signed   bool
		lang     string
		want     string
	}{
		{"13.60", -1, false, "es", "13,60"},
		{"1250000", -1, false, "es", "1.250.000"},
		{"1250000", -1, false, "en", "1,250,000"},
		{"0.0125", 2, false, "es", "0,01"},
		{"0.125", 2, false, "es", "0,13"}, // half away from zero, exactly
		{"-0.8", -1, true, "es", "−0,8"},
		{"12.5", -1, true, "es", "+12,5"},
		{"0", -1, true, "es", "0"},
		{"-0.001", 1, true, "es", "0,0"}, // rounds to nothing: no sign
		{"1e3", -1, false, "es", "1.000"},
	} {
		r, ok := new(big.Rat).SetString(c.text)
		if !ok {
			t.Fatalf("bad case %s", c.text)
		}
		if got := kpiNumber(r, places(c.text, r, c.decimals), c.signed, c.lang); got != c.want {
			t.Errorf("%s (decimals %d, %s) = %q, want %q", c.text, c.decimals, c.lang, got, c.want)
		}
	}
}

func TestKPIBlock(t *testing.T) {
	s, _ := tree(t, map[string]string{"data/flota.csv": "id;nodos;consumo\nGW-05;3125;13,65\n"})
	got, err := s.Tables("```kpi caption=\"A 30 de noviembre\"\n"+
		"- label: Nodos\n  value: data.flota[GW-05].nodos\n  delta: 12.5\n  delta_unit: \"%\"\n"+
		"- label: Consumo\n  value: data.flota[GW-05].consumo\n  unit: W\n  delta: -0.8\n  better: down\n"+
		"- label: Estado\n  value: \"*Operativo*\"\n  delta: 0\n"+
		"```\n", "es")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"3.125\n",                      // a data path, grouped as a table groups it
		"13,65 W\n",                    // a Spanish CSV's decimal comma, the unit bound
		"[▲ +12,5 %]{.ok}",             // a rise is good by default
		"[▼ −0,8]{.ok}",                // better: down
		"[= 0]{.muted}",                // no change is neither
		"\\*Operativo\\*",              // a text prints as its characters
		"{.mdbrand-kpi-caption}\nA 30", // the caption
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
}

// Every message is mdlive's, so an author fixing one source reads the same
// fix from both tools.
func TestKPIRefuses(t *testing.T) {
	s, _ := tree(t, map[string]string{"data/flota.csv": "id;nodos\nGW-05;3125\n"})
	for body, want := range map[string]string{
		"- label: A\n  value: 1\n  colour: red\n": "unknown key colour: the keys are label, value, unit",
		"- value: 1\n": "no label",
		"- label: A\n": `"A" has no value`,
		"- label: A\n  value: 1\n  delta: subiendo\n":    `delta "subiendo" is not a number`,
		"- label: A\n  value: 1\n  better: higher\n":     `better "higher" — it is up`,
		"- label: A\n  value: 1\n  decimals: 1.5\n":      "decimals 1.5 is not a whole number from 0 to 10",
		"- label: A\n  value: data.flota[GW-06].nodos\n": "GW-06",
		"label: A\n": "no cards",
		"":           "no cards",
	} {
		_, err := s.Tables("```kpi\n"+body+"```\n", "es")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got %v, want %q", body, err, want)
		}
	}
	if _, err := s.Tables("```kpi title=\"x\"\n- label: A\n  value: 1\n```\n", "es"); err == nil || !strings.Contains(err.Error(), `takes caption="…"`) {
		t.Errorf("unknown attribute: got %v", err)
	}
	// A kpi fence inside another code block is an example of one.
	in := "````md\n```kpi\nnot: [yaml\n```\n````\n"
	if got, err := s.Tables(in, "es"); err != nil || got != in {
		t.Errorf("a fenced example was read: %v\n%s", err, got)
	}
}
