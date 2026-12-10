package build

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"

	"github.com/carlosprados/mdbrand/internal/doc"
	"github.com/carlosprados/mdbrand/internal/mdtext"
	"github.com/carlosprados/mdbrand/internal/tex"
)

// crossrefLabelRe finds a pandoc-crossref label, {#eq:x}, or a reference to
// one, @fig:x, in prose.
var crossrefLabelRe = regexp.MustCompile(`\{#(?:fig|tbl|eq|sec):|@(?:fig|tbl|eq|sec):`)

// labelsCrossref reports whether a report or a note labels or refers to a
// figure, table, equation or section. Only a thesis used to run
// pandoc-crossref: elsewhere XeLaTeX printed "{#eq:x}" beside the formula,
// and under Typst the PDF numbered while the .docx and the .epub printed
// "See @fig:a.", exit 0 both. A document with no label does not run it, so
// its outputs do not move by a byte.
func labelsCrossref(style, body string, figs []*doc.Fig) bool {
	if style != "report" && style != "note" {
		return false
	}
	if slices.ContainsFunc(figs, func(f *doc.Fig) bool { return isCrossref(f.ID) }) {
		return true
	}
	spans := mdtext.Protected(body)
	for _, m := range crossrefLabelRe.FindAllStringIndex(body, -1) {
		if !mdtext.Inside(spans, m[0]) {
			return true
		}
	}
	return false
}

// crossrefArgs are XeLaTeX's settings for a report or a note that labels:
// LaTeX numbers the figures, tables and equations, pandoc-crossref writes
// the labels and the words before each reference. Before citeproc, so
// [@fig:x] is not read as a citation.
func crossrefArgs(work, lang string) ([]string, error) {
	if err := os.WriteFile(filepath.Join(work, "crossref.yaml"), []byte(crossrefMeta(lang, false)), 0o644); err != nil {
		return nil, err
	}
	return []string{"--filter", "pandoc-crossref", "--metadata-file=crossref.yaml"}, nil
}

// fillLabelled fills the body, then sets xref and stops a document that
// labels when an output needs pandoc-crossref and it is missing or built for
// another pandoc. A thesis is checked as its parts are read.
func (p *prepared) fillLabelled(inputs *[]string, formats []string) error {
	if err := p.fill(inputs); err != nil {
		return err
	}
	p.xref = p.style == tex.Thesis || labelsCrossref(p.style, p.body, p.figs)
	if p.xref && p.style != tex.Thesis && takesCrossref(formats, p.engine) {
		return crossrefReady()
	}
	return nil
}
