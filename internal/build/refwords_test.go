package build

import (
	"strings"
	"testing"
)

// A region or a script after the language still finds its words, and
// Brazil's differ from Portugal's; Spanish and English are not "other", so
// their .tex and .typ keep every byte.
func TestWordsFor(t *testing.T) {
	cases := []struct {
		lang, sec, figCap string
		other             bool
	}{
		{"es", "sección", "Figura", false},
		{"es-ES", "sección", "Figura", false},
		{"en-GB", "section", "Figure", false},
		{"de-AT", "Abschnitt", "Abbildung", true},
		{"pt", "secção", "Figura", true},
		{"pt_PT", "secção", "Figura", true},
		{"pt-BR", "seção", "Figura", true},
		{"nl", "sectie", "Figuur", true},
		{"ru", "sección", "Figura", false}, // no words of its own: as before
	}
	for _, c := range cases {
		w, other := wordsFor(c.lang)
		if w.Sec != c.sec || w.FigCap != c.figCap || other != c.other {
			t.Errorf("%s: got %q %q %v, want %q %q %v", c.lang, w.Sec, w.FigCap, other, c.sec, c.figCap, c.other)
		}
	}
}

// crossrefMeta for English is what it was before the table, byte for byte.
func TestCrossrefMetaEnglish(t *testing.T) {
	want := `figureTitle: Figure
tableTitle: Table
figPrefix: [figure, figures]
tblPrefix: [table, tables]
eqnPrefix: [equation, equations]
secPrefix: [section, sections]
chapters: false
linkReferences: true
`
	if got := crossrefMeta("en", false); got != want {
		t.Errorf("got\n%s", got)
	}
	if got := crossrefMeta("fr", true); !strings.Contains(got, "tblPrefix: [tableau, tableaux]") {
		t.Errorf("fr: got\n%s", got)
	}
}
