package build

import (
	"bytes"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/carlosprados/mdbrand/internal/brand"
	"github.com/carlosprados/mdbrand/internal/pptx"
	"github.com/carlosprados/mdbrand/internal/suggest"
)

// spanFilter colours [text]{.accent} in both outputs and reports any other
// colour asked of a span or div, which pandoc would drop in silence.
//
//go:embed spans.lua
var spanFilter []byte

const spanFilterName = "spans.lua"

// writeSpanFilter puts the filter in the work directory and returns the pandoc
// flag that runs it. The filter names brandPrimary; a bundle whose accent is
// a colour of its own gets brandAccent instead, and one without keeps the
// filter, and so the .tex, exactly as it was.
func writeSpanFilter(work string, b *brand.Brand) (string, error) {
	filter := spanFilter
	if b.Colors.Accent != b.Colors.Primary {
		filter = bytes.ReplaceAll(filter, []byte(`\\textcolor{brandPrimary}`), []byte(`\\textcolor{brandAccent}`))
	}
	filter = bytes.Replace(filter, []byte("local named = {}"), []byte(namedTable(b.Colors)), 1)
	if err := os.WriteFile(filepath.Join(work, spanFilterName), filter, 0o644); err != nil {
		return "", err
	}
	return "--lua-filter=" + spanFilterName, nil
}

// namedTable is the filter's table of named colours. Each opens its words in
// a .pptx with a private-use mark of its own, after the accent's two.
func namedTable(c brand.Colors) string {
	var b strings.Builder
	b.WriteString("local named = {\n")
	for i, n := range c.NamedNames() {
		fmt.Fprintf(&b, "  [%q] = { hex = %q, mark = utf8.char(%d) },\n", n, c.Named[n], pptx.NamedMark(i))
	}
	b.WriteString("}")
	return b.String()
}

var spanRe = regexp.MustCompile(`MDBRAND-SPAN ([^\t\n]+)\t([^\n]*)`)

// filterProblems is everything spans.lua reports that stops a build.
func filterProblems(pandocOut string, b *brand.Brand) error {
	if err := spanProblems(pandocOut); err != nil {
		return err
	}
	if err := htmlProblems(pandocOut); err != nil {
		return err
	}
	if err := classProblems(pandocOut, b); err != nil {
		return err
	}
	if err := keepProblems(pandocOut); err != nil {
		return err
	}
	return anchorProblems(pandocOut)
}

var classRe = regexp.MustCompile(`MDBRAND-CLASS (\S+)\t([^\n]*)`)

// classProblems stops a class one letter from a colour: [Rojo]{.kO} would
// print black, exit 0. A class far from every colour is left alone, since
// pandoc and other filters read classes of their own.
func classProblems(pandocOut string, b *brand.Brand) error {
	colours := append([]string{"accent"}, b.Colors.NamedNames()...)
	var lines []string
	seen := map[string]bool{}
	for _, m := range classRe.FindAllStringSubmatch(pandocOut, -1) {
		if seen[m[1]] {
			continue
		}
		seen[m[1]] = true
		if near := nearColour(m[1], colours); near != "" {
			lines = append(lines, fmt.Sprintf(".%s on %q — did you mean .%s?", m[1], ellipsize(strings.TrimSpace(m[2]), 50), near))
		}
	}
	if len(lines) == 0 {
		return nil
	}
	return fmt.Errorf(`%d class(es) close to a colour's name that no colour has, so the words would print black:
  %s
The colours are .%s; a bundle adds its own under colors.named`,
		len(lines), strings.Join(lines, "\n  "), strings.Join(colours, ", ."))
}

// nearColour is the colour a class probably meant. Two edits turn any
// two-letter class into ok or ko, so a short name takes one, and a case
// slip always counts.
func nearColour(class string, colours []string) string {
	lower := strings.ToLower(class)
	if lower != class && slices.Contains(colours, lower) {
		return lower
	}
	near := suggest.Closest(lower, colours)
	if near == "" {
		return ""
	}
	if suggest.Distance(lower, near) > 1 && utf8.RuneCountInString(near) < 5 {
		return ""
	}
	return near
}

var (
	keepRe       = regexp.MustCompile(`MDBRAND-KEEP (\d+)\t([^\n]*)`)
	keepDeckRe   = regexp.MustCompile(`MDBRAND-KEEP-DECK\t([^\n]*)`)
	keepNestedRe = regexp.MustCompile(`MDBRAND-KEEP-NESTED\t([^\n]*)`)
)

// keepProblems refuses a ::: {.keep} where it cannot mean anything: on a
// slide, which never breaks, and inside another, which already holds it.
func keepProblems(pandocOut string) error {
	if m := keepDeckRe.FindStringSubmatch(pandocOut); m != nil {
		return fmt.Errorf(`::: {.keep} on a slide, which never breaks across pages:
  %q
There is nothing to keep together. Drop the div; a slide that does not fit
stops the build by its title`, ellipsize(m[1], 50))
	}
	if m := keepNestedRe.FindStringSubmatch(pandocOut); m != nil {
		return fmt.Errorf(`::: {.keep} inside another, which already keeps everything in it
together:
  %q
Drop the inner one`, ellipsize(m[1], 50))
	}
	return nil
}

// keepNames is each kept block's name by its number: the log reports a block
// taller than a page by number alone, since its heading is not TeX's to print.
func keepNames(pandocOut string) map[string]string {
	names := map[string]string{}
	for _, m := range keepRe.FindAllStringSubmatch(pandocOut, -1) {
		names[m[1]] = m[2]
	}
	return names
}

var htmlRe = regexp.MustCompile(`MDBRAND-HTML (\w+)\t([^\n]*)`)

// htmlForms is the Markdown that prints what each HTML tag asked for.
var htmlForms = map[string]string{
	"br":     `a backslash at the end of the line`,
	"b":      `**bold**`,
	"strong": `**bold**`,
	"i":      `*italic*`,
	"em":     `*italic*`,
	"u":      `[words]{.underline}`,
	"s":      `~~struck~~`,
	"del":    `~~struck~~`,
	"sup":    `^superscript^`,
	"sub":    `~subscript~`,
	"code":   "`code`",
	"kbd":    "`Ctrl-C`",
	"img":    `![caption](picture.png)`,
	"a":      `[words](https://…), or []{#anchor} to be linked to`,
	"table":  "a pipe table, or a ```table block over a data file",
	"hr":     `a line of three dashes, ---`,
	"p":      `a blank line`,
}

var tableParts = map[string]bool{"thead": true, "tbody": true, "tfoot": true, "tr": true, "th": true, "td": true, "caption": true, "colgroup": true, "col": true}

// htmlProblems stops raw HTML, which neither writer prints: an <img> or a
// <table> vanishes, a <br> joins its lines, a <b> prints plain.
func htmlProblems(pandocOut string) error {
	ms := htmlRe.FindAllStringSubmatch(pandocOut, -1)
	if len(ms) == 0 {
		return nil
	}
	first := map[string]string{}
	var tags []string
	for _, m := range ms {
		if tableParts[m[1]] && strings.Contains(pandocOut, "MDBRAND-HTML table\t") {
			continue // the table's own line covers its rows and cells
		}
		if _, ok := first[m[1]]; !ok {
			first[m[1]] = m[2]
			tags = append(tags, m[1])
		}
	}
	var lines []string
	for _, t := range tags {
		line := fmt.Sprintf("%s — write %s", ellipsize(first[t], 40), htmlForms[t])
		if htmlForms[t] == "" {
			line = fmt.Sprintf("%s — write it in Markdown", ellipsize(first[t], 40))
		}
		lines = append(lines, line)
	}
	return fmt.Errorf(`raw HTML that neither the PDF nor the .docx prints:
  %s
pandoc drops HTML when it writes LaTeX or Word, without a word: a picture or
a table is gone, a line break joins its lines, bold prints plain. An HTML
comment is fine`, strings.Join(lines, "\n  "))
}

var (
	anchorRe = regexp.MustCompile(`MDBRAND-ANCHOR (\S+)`)
	idsRe    = regexp.MustCompile(`MDBRAND-IDS ([^\n]*)`)
)

// anchorProblems stops a link to an anchor nothing carries: it prints as a
// link, and leads nowhere in the PDF and the .docx alike.
func anchorProblems(pandocOut string) error {
	missing := uniqueMatches(anchorRe, pandocOut)
	if len(missing) == 0 {
		return nil
	}
	var known []string
	if m := idsRe.FindStringSubmatch(pandocOut); m != nil {
		known = strings.Fields(m[1])
	}
	var lines []string
	for _, a := range missing {
		line := "#" + a
		if near := suggest.Closest(a, known); near != "" {
			line += " — did you mean #" + near + "?"
		}
		lines = append(lines, line)
	}
	return fmt.Errorf(`%d link(s) to an anchor nothing in the document carries:
  %s
The words print as a link that leads nowhere. A heading's anchor is its text
in lower case with spaces as hyphens and punctuation dropped ("Set-up" is
#set-up); or give the target one of its own: # Set-up {#setup}`,
		len(missing), strings.Join(lines, "\n  "))
}

// spanProblems turns the filter's report into the build's refusal.
func spanProblems(pandocOut string) error {
	ms := spanRe.FindAllStringSubmatch(pandocOut, -1)
	if len(ms) == 0 {
		return nil
	}
	var lines []string
	for _, m := range ms {
		lines = append(lines, fmt.Sprintf("%s on %q", m[1], ellipsize(strings.TrimSpace(m[2]), 50)))
	}
	return fmt.Errorf(`%d colour(s) asked for in a way that neither the PDF nor the .docx can print:
  %s
pandoc drops colour attributes without a word, so the text would come out
black, and the accent colours words, not blocks. Colour words with the brand's
accent or a named colour, which every output prints:
  [words]{.accent}   [words]{.ok}   [words]{.ko}   [words]{.muted}`, len(ms), strings.Join(lines, "\n  "))
}

var namedUseRe = regexp.MustCompile(`MDBRAND-NAMED (\S+)`)

// namedContrast holds each named colour the document prints words in to the
// accent's rule: under 4.5:1 a deck stops and a page warns.
func namedContrast(b *brand.Brand, pandocOut string, deck bool, rep *Report) error {
	for _, n := range uniqueMatches(namedUseRe, pandocOut) {
		hex := b.Colors.Named[n]
		c := brand.Contrast(hex, "FFFFFF")
		if c >= minAccentContrast {
			continue
		}
		dark := brand.Darken(hex, minAccentContrast)
		msg := fmt.Sprintf(`[words]{.%s} print in %s, %.1f:1 against the white page, under the
%.1f:1 that text needs to be read. Set colors.named.%s in the bundle to %s,
the same hue as dark as it needs to be, which reaches %.1f:1`,
			n, hex, c, minAccentContrast, n, dark, brand.Contrast(dark, "FFFFFF"))
		if deck {
			return fmt.Errorf("%s", msg)
		}
		rep.Warnings = append(rep.Warnings, msg)
	}
	return nil
}

// minAccentContrast is WCAG's AA ratio for text, which accented words are.
const minAccentContrast = 4.5

// accentContrast measures the accent against the white page when the
// document prints words in it. A deck stops, since a projector washes a pale
// colour out to nothing; a page warns, because a pale accent has always
// printed and a document that built yesterday must still build.
func accentContrast(b *brand.Brand, pandocOut string, deck bool, rep *Report) error {
	if err := namedContrast(b, pandocOut, deck, rep); err != nil {
		return err
	}
	if !strings.Contains(pandocOut, "MDBRAND-ACCENT") {
		return nil
	}
	c := brand.Contrast(b.Colors.Accent, "FFFFFF")
	if c >= minAccentContrast {
		return nil
	}
	msg := fmt.Sprintf(`[words]{.accent} print in %s, %.1f:1 against the white page, under the
%.1f:1 that text needs to be read. Set colors.accent in the bundle to a darker
shade for words, and keep the primary for rules: %s, the same hue as dark as
it needs to be, reaches %.1f:1`,
		b.Colors.Accent, c, minAccentContrast,
		brand.Darken(b.Colors.Accent, minAccentContrast),
		brand.Contrast(brand.Darken(b.Colors.Accent, minAccentContrast), "FFFFFF"))
	if deck {
		return fmt.Errorf("%s", msg)
	}
	rep.Warnings = append(rep.Warnings, msg)
	return nil
}

var (
	texMathRe = regexp.MustCompile(`\[WARNING\] Could not convert TeX math (.*?), rendering as TeX`)
	rawTeXRe  = regexp.MustCompile(`MDBRAND-RAWTEX (\S+)`)
	warningRe = regexp.MustCompile(`(?m)^\[WARNING\] (.+)$`)
)

// pandocWarnings reads what pandoc said on its way. A formula the .docx's
// equation writer cannot read was printed as its TeX source, so the reader
// saw \mathbb{R} \foo{x}: that stops the build. Raw LaTeX a .docx cannot
// hold is dropped, which a \newpage meant for the PDF only does on purpose:
// that warns, by command. Every other warning was swallowed, on both writers,
// and now reaches the reader; citations have their own check.
func pandocWarnings(pandocOut, format string, rep *Report) error {
	if ms := uniqueMatches(texMathRe, pandocOut); len(ms) > 0 {
		for i, m := range ms {
			ms[i] = "$" + ellipsize(m, 60) + "$"
		}
		return fmt.Errorf(`%d formula(s) the %s cannot write as an equation, so it would print their
TeX source as text:
  %s
Its equations take the LaTeX that pandoc reads: a macro of the document's
own, or an environment beyond amsmath's, is not in it. Write the formula with
standard commands`, len(ms), format, strings.Join(ms, "\n  "))
	}
	cmds := uniqueMatches(rawTeXRe, pandocOut)
	if format == ".epub" {
		// A reflowed page has no breaks to force: these lose nothing there.
		cmds = slices.DeleteFunc(cmds, func(c string) bool {
			return c == `\newpage` || c == `\clearpage` || c == `\pagebreak` || c == `\cleardoublepage`
		})
	}
	if len(cmds) > 0 {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf(
			"raw LaTeX the %s cannot hold was left out of it: %s. Fine for a \\newpage meant for the PDF; anything that carries text or colour is missing from the %s",
			format, strings.Join(cmds, ", "), format))
	}
	for _, m := range uniqueMatches(warningRe, pandocOut) {
		if strings.HasPrefix(m, "Citeproc:") || strings.HasPrefix(m, "Could not convert TeX math") {
			continue
		}
		rep.Warnings = append(rep.Warnings, "pandoc: "+m)
	}
	return nil
}

var backgroundRe = regexp.MustCompile(`MDBRAND-BACKGROUND (\S+)\t([^\n]*)`)

// backgroundWarnings names each heading that asks for a background: mdlive
// paints {background-color=…} and {background-image=…} on a slide, and the
// PDF printed it on the plain ground, exit 0. It warns rather than stops,
// since one source serves both and the slide still reads.
func backgroundWarnings(pandocOut string, rep *Report) {
	var titles []string
	keys := map[string][]string{}
	for _, m := range backgroundRe.FindAllStringSubmatch(pandocOut, -1) {
		t := strings.TrimSpace(m[2])
		if keys[t] == nil {
			titles = append(titles, t)
		}
		if !slices.Contains(keys[t], m[1]) {
			keys[t] = append(keys[t], m[1])
		}
	}
	for _, t := range titles {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf(
			"%q asks for %s, which the PDF does not paint: it prints on the brand's ground (mdlive paints it)",
			t, strings.Join(keys[t], ", ")))
	}
}
