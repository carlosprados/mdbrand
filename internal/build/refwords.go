package build

import "strings"

// refWords are what a cross-reference prints before its number in the text
// (Fig…Sec, singular and plural) and what a caption prints before its own
// (FigCap, TblCap). Every language but English got Spanish: a German report
// read "See figura 1, tabla 1", its captions "Figure 1:" in XeLaTeX — babel
// loads the language "nil" in silence where its files are absent — and
// "Abbildung 1:" in Typst, exit 0. mdlive prints the same words.
type refWords struct {
	Fig, Figs, Tbl, Tbls, Eq, Eqs, Sec, Secs string
	FigCap, TblCap                           string
}

var refWordsByLang = map[string]refWords{
	"es": {"figura", "figuras", "tabla", "tablas", "ecuación", "ecuaciones", "sección", "secciones", "Figura", "Tabla"},
	"en": {"figure", "figures", "table", "tables", "equation", "equations", "section", "sections", "Figure", "Table"},
	// German writes every noun with a capital, in a sentence too.
	"de":    {"Abbildung", "Abbildungen", "Tabelle", "Tabellen", "Gleichung", "Gleichungen", "Abschnitt", "Abschnitte", "Abbildung", "Tabelle"},
	"fr":    {"figure", "figures", "tableau", "tableaux", "équation", "équations", "section", "sections", "Figure", "Tableau"},
	"it":    {"figura", "figure", "tabella", "tabelle", "equazione", "equazioni", "sezione", "sezioni", "Figura", "Tabella"},
	"pt":    {"figura", "figuras", "tabela", "tabelas", "equação", "equações", "secção", "secções", "Figura", "Tabela"},
	"pt-br": {"figura", "figuras", "tabela", "tabelas", "equação", "equações", "seção", "seções", "Figura", "Tabela"},
	"ca":    {"figura", "figures", "taula", "taules", "equació", "equacions", "secció", "seccions", "Figura", "Taula"},
	"nl":    {"figuur", "figuren", "tabel", "tabellen", "vergelijking", "vergelijkingen", "sectie", "secties", "Figuur", "Tabel"},
}

// wordsFor is lang's words, and whether the language is one beyond Spanish
// and English, the two the page names its captions in already (babel's
// Spanish, with "Tabla" appended, and article's English; Typst's own). A
// language with none of its own keeps Spanish, as before.
func wordsFor(lang string) (w refWords, other bool) {
	l := strings.ToLower(strings.ReplaceAll(lang, "_", "-"))
	if w, ok := refWordsByLang[l]; ok {
		return w, l != "es" && l != "en"
	}
	base, _, _ := strings.Cut(l, "-")
	if w, ok := refWordsByLang[base]; ok {
		return w, base != "es" && base != "en"
	}
	return refWordsByLang["es"], false
}
