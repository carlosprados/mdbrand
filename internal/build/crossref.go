package build

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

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
	if err := unnumberedLabels(p.style, p.d.Body, p.d.Path, p.d.BodyLine); err != nil {
		return err
	}
	p.xref = p.style == tex.Thesis || labelsCrossref(p.style, p.body, p.figs)
	if p.xref {
		if err := uncaptionedFigures(p.figs, p.d.Body, p.d.Path, p.d.BodyLine); err != nil {
			return err
		}
		if err := unnumberedSections(p.style, p.d.Meta.NumberSections, p.d.Body, p.d.Path, p.d.BodyLine); err != nil {
			return err
		}
	}
	if p.xref && p.style != tex.Thesis && takesCrossref(formats, p.engine) {
		return crossrefReady()
	}
	return nil
}

// eqLabelRe is an equation's label, which pandoc reads as text after the
// formula unless pandoc-crossref takes it.
var eqLabelRe = regexp.MustCompile(`\{#eq:[^}\s]*\}`)

// unnumberedLabels stops a deck or a letter that labels an equation. They
// number nothing, and the label printed beside the formula — "{#eq:energy}"
// on a slide, in a letter and in the .pptx, exit 0 — or, under Typst,
// vanished. A label on a figure, table or heading is an attribute pandoc
// keeps out of sight, so it passes.
func unnumberedLabels(style, body, path string, first int) error {
	if style != tex.Slides && style != "letter" {
		return nil
	}
	spans := mdtext.Protected(body)
	for _, m := range eqLabelRe.FindAllStringIndex(body, -1) {
		if mdtext.Inside(spans, m[0]) {
			continue
		}
		line := first + strings.Count(body[:m[0]], "\n")
		return fmt.Errorf(`%s line %d: %s labels an equation, and a %s numbers none: it
would print beside the formula as written. Take the label out and write the
formula's reference out ("the energy equation"), or build it as a report or note`,
			path, line, body[m[0]:m[1]], map[string]string{tex.Slides: "deck", "letter": "letter"}[style])
	}
	return nil
}

// uncaptionedFigures stops a labelled figure that has no caption.
// pandoc-crossref numbers only a captioned figure, so the label went
// nowhere and the build stopped on "1 cross-reference(s) to nothing" —
// naming the reference, when the figure was what lacked something.
func uncaptionedFigures(figs []*doc.Fig, body, path string, first int) error {
	for _, f := range figs {
		if !isCrossref(f.ID) || strings.TrimSpace(f.Caption) != "" {
			continue
		}
		where := path
		if i := strings.Index(body, "#"+f.ID); i >= 0 {
			where = fmt.Sprintf("%s line %d", path, first+strings.Count(body[:i], "\n"))
		}
		fix := `caption="…" on its fence`
		if !f.Fenced {
			fix = "a caption between its brackets, ![Caption](…)"
		}
		return uncaptioned(where, f.ID, fix)
	}
	// A picture mdbrand does not render (PNG, JPEG, PDF) goes to pandoc as
	// written and is not among figs.
	spans := mdtext.Protected(body)
	for _, m := range bareFigRe.FindAllStringSubmatchIndex(body, -1) {
		if mdtext.Inside(spans, m[0]) {
			continue
		}
		where := fmt.Sprintf("%s line %d", path, first+strings.Count(body[:m[0]], "\n"))
		return uncaptioned(where, body[m[2]:m[3]], "a caption between its brackets, ![Caption](…)")
	}
	return nil
}

var (
	// secRefRe is a reference to a section, its last character not the
	// sentence's full stop.
	secRefRe = regexp.MustCompile(`@sec:([\w:.-]*\w)`)
	// unnumberedHeadRe is a heading labelled and kept out of the numbering.
	unnumberedHeadRe = regexp.MustCompile(`(?m)^#{1,6} .*\{[^}\n]*#(sec:[\w:.-]*\w)[^}\n]*(?:\.unnumbered|\s-)[^}\n]*\}\s*$|^#{1,6} .*\{[^}\n]*(?:\.unnumbered|-\s)[^}\n]*#(sec:[\w:.-]*\w)[^}\n]*\}\s*$`)
)

// unnumberedSections stops a reference to a section that has no number. A
// report or a note numbers its sections only with numbersections: true, and
// a heading marked {-} never: XeLaTeX printed "see section" and no number,
// exit 0, and Typst stopped on its own "cannot reference heading without
// numbering". A thesis numbers its chapters and sections itself.
func unnumberedSections(style string, numbered bool, body, path string, first int) error {
	if style == tex.Thesis {
		return nil
	}
	spans := mdtext.Protected(body)
	off := map[string]bool{}
	for _, m := range unnumberedHeadRe.FindAllStringSubmatch(body, -1) {
		off[m[1]+m[2]] = true
	}
	for _, m := range secRefRe.FindAllStringSubmatchIndex(body, -1) {
		id := "sec:" + body[m[2]:m[3]]
		if mdtext.Inside(spans, m[0]) || (numbered && !off[id]) {
			continue
		}
		line := first + strings.Count(body[:m[0]], "\n")
		why, fix := "this document's sections are not numbered", "Number them with numbersections: true in the front matter"
		if numbered {
			why, fix = "that heading is kept out of the numbering", "Take {-} or .unnumbered off the heading"
		}
		return fmt.Errorf(`%s line %d: @%s refers to a section, and %s:
it would print as a bare word with no number. %s, or name the section in words`,
			path, line, id, why, fix)
	}
	return nil
}

// bareFigRe is a picture with empty brackets that carries a figure label.
var bareFigRe = regexp.MustCompile(`!\[\s*\]\([^)\n]*\)\{[^}\n]*#(fig:[^\s}]+)`)

func uncaptioned(where, id, fix string) error {
	return fmt.Errorf(`%s: figure #%s has no caption, and only a captioned
figure is numbered, so a reference to it leads nowhere. Give it %s`, where, id, fix)
}
