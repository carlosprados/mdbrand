// Package build is the whole pipeline: read the document, render its diagrams,
// generate the LaTeX fragments from the brand bundle, run pandoc and then
// xelatex, and refuse to hand over a PDF with holes in it.
//
// Two decisions are deliberate and worth knowing:
//
//   - xelatex is run by mdbrand, not by pandoc's --pdf-engine. pandoc throws the
//     engine's log away, and that log is the only place where "this font has no
//     glyph for ☐" appears. A checkbox that silently became a blank space is
//     exactly the class of defect this tool exists to stop.
//   - engine choice is not a flag. pdflatex cannot take the Unicode these
//     documents are full of, so there is nothing to choose.
package build

import (
	"errors"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/carlosprados/mdbrand/internal/data"
	"github.com/carlosprados/mdbrand/internal/doc"
	"github.com/carlosprados/mdbrand/internal/exit"
	"github.com/carlosprados/mdbrand/internal/fig"
	"github.com/carlosprados/mdbrand/internal/run"
	"github.com/carlosprados/mdbrand/internal/tex"
	"github.com/carlosprados/mdbrand/internal/words"
)

// Options drive one build.
type Options struct {
	Input     string
	Output    string
	BrandsDir string
	BrandName string
	Style     string
	// Defaults from configuration, used only when neither a flag nor the
	// document's own front matter says otherwise.
	DefaultBrand string
	DefaultStyle string
	// Engine is --engine, the PDF's typesetter; DefaultEngine is configuration's.
	Engine        string
	DefaultEngine string
	// WordCount is the --wordcount profile. It replaces the document's whole
	// criterion, parts included; DefaultWordCount is configuration's.
	WordCount        string
	DefaultWordCount string
	// Formats is --to: pdf, docx or both. Empty means the front matter's
	// `formats:`, then configuration's, then pdf.
	Formats        []string
	DefaultFormats []string
	WorkDir        string // when set, the work directory is kept for inspection
	AllowHoles     bool   // proceed even if the font lacks glyphs the text uses
	// Forbid is configuration's list for every document; ForbidBrand its
	// lists by bundle name (a product not to be named in a client's document).
	Forbid      any
	ForbidBrand any
	Log         func(string, ...any)
}

// Report is what the build produced.
type Report struct {
	Outputs  []Output // one per format, in the order asked for
	Brand    string
	Style    string
	Engine   string
	Figures  []*fig.Result
	Warnings []string
	WorkDir  string
	Kept     bool
	Words    int    // by WordRule; counted on every build
	WordRule string // the criterion, as ib, ib+tables or all
	// Inputs is every file this build read that a person edits: the document,
	// its linked figures and pictures, bibliography and CSL, the bundle's
	// brand.yaml and logos. Watch mode rebuilds when one of them changes.
	Inputs []string
}

// Output is one file the build wrote.
type Output struct {
	Format string
	Path   string
	// Pages is known for a PDF only: a .docx is paginated by whatever opens it.
	Pages int
	// built is the file in the work directory, published to Path only once
	// every format has succeeded.
	built string
}

// Formats are the outputs a build can write.
var Formats = []string{"pdf", "docx", "notes", "pptx", "epub"}

// tools are the external programs each format needs, whatever the document
// holds. PDF's come first and in this order, which is the order the missing
// ones are named in.
var tools = map[string][]string{
	"pdf":  {"pandoc", "xelatex", "rsvg-convert"},
	"docx": {"pandoc", "rsvg-convert"},
	// The notes are the deck typeset again, so they need what the PDF does.
	"notes": {"pandoc", "xelatex", "rsvg-convert"},
	"pptx":  {"pandoc", "rsvg-convert"},
	"epub":  {"pandoc", "rsvg-convert", "epubcheck"},
}

func (o *Options) logf(f string, a ...any) {
	if o.Log != nil {
		o.Log(f, a...)
	}
}

// Pick returns the first non-empty value, which encodes the precedence every
// setting follows: an explicit flag beats the document's front matter, and the
// front matter beats a machine-wide default.
//
// Getting this backwards is not a cosmetic bug. A configured default used to be
// applied before the front matter was read, so a document that asked for
// `brand: none` was built with whatever brand the reader had configured — and a
// colleague building the unbranded example got a font error about a typeface
// the document never mentions.
func Pick(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// Run executes the pipeline. The Report is never nil, even alongside an error:
// its Inputs hold what the build had read before it stopped, which is what watch
// mode must keep watching so the fix can trigger the next build.
func Run(o Options) (*Report, error) {
	var inputs []string
	rep, err := pipeline(o, &inputs)
	if rep == nil {
		rep = &Report{}
	}
	rep.Inputs = inputs
	// A command line that is wrong built nothing of the document's: there is
	// no failure in it to show.
	if err != nil && exit.Code(err) != exit.Usage {
		if out := failPage(o, err, time.Now()); out != "" {
			err = fmt.Errorf("%w\n  %s now opens on this error, before the last good build's pages", err, out)
		}
	}
	return rep, err
}

// pipeline prepares the document once, then writes each format asked for.
func pipeline(o Options, inputs *[]string) (*Report, error) {
	*inputs = append(*inputs, mustAbs(o.Input))
	d, err := doc.Read(o.Input)
	if err != nil {
		return nil, err
	}
	formats, err := pickFormats(o.Formats, d.Meta.Options.Formats, o.DefaultFormats)
	if err != nil {
		return nil, err
	}
	engine, err := pickEngine(o, d)
	if err != nil {
		return nil, err
	}
	if missing := run.Missing(toolsFor(formats, engine)...); len(missing) > 0 {
		return nil, exit.AsEnvironment(fmt.Errorf("missing tools: %s\n  run: mdbrand doctor", strings.Join(missing, ", ")))
	}
	if engine == EngineTypst && slices.ContainsFunc(formats, typesets) {
		if err := checkTypstPandoc(); err != nil {
			return nil, err
		}
	}
	p, err := prepare(o, d, inputs)
	if err != nil {
		return nil, err

	}
	defer p.close()
	// Deferred, so that it also holds what a chart read through a name.
	defer func() { *inputs = append(*inputs, p.refs()...) }()
	if slices.Contains(formats, "docx") {
		if p.style == tex.Slides {
			return nil, fmt.Errorf(`style slides is a deck, and a .docx is a page: there is nothing in Word
or Google Docs for a frame to become. Build the deck as a PDF (--to pdf), or
the document as a .docx in another style (--style report)`)
		}
		if _, err := p.b.OfficeFonts(); err != nil {
			return nil, err
		}
	}
	if slices.Contains(formats, "pptx") {
		if p.style != tex.Slides {
			return nil, fmt.Errorf(`a .pptx is a deck, and this is style %s, a page: there is no slide
for it to become. Build it as a deck with --style slides, or as a .docx`, p.style)
		}
		if _, err := p.b.OfficeFonts(); err != nil {
			return nil, err
		}
	}
	if slices.Contains(formats, "epub") && (p.style == tex.Slides || p.style == "letter") {
		return nil, fmt.Errorf(`an .epub is a document an e-reader reflows, and this is style %s: a %s
have no counterpart there. Build it as a PDF, or the document in style report
or note`, p.style, map[string]string{tex.Slides: "deck's frames", "letter": "letter's letterhead and signature"}[p.style])
	}
	if slices.Contains(formats, "notes") && p.style != tex.Slides {
		return nil, fmt.Errorf(`speaker notes belong to a deck (style slides), and this is style %s:
build it with --to pdf, or as a deck with --style slides`, p.style)
	}
	if formats, err = coverFirst(p, formats); err != nil {
		return nil, err
	}
	if err := p.readThesis(inputs, takesCrossref(formats, p.engine)); err != nil {
		return nil, err
	}
	if err := p.fillLabelled(inputs, formats); err != nil {
		return nil, err
	}
	p.pdfToo = slices.Contains(formats, "pdf")
	// The notes are made from the deck's .tex, so the deck is typeset first
	// even when only the notes were asked for; then it is not published.
	if slices.Contains(formats, "notes") && !p.pdfToo {
		if err := renderFormat(p, "pdf", "", inputs); err != nil {
			return nil, err
		}
		p.rep.Outputs = p.rep.Outputs[:len(p.rep.Outputs)-1]
	}
	// The notes go last, after the deck they are made from; the others keep
	// the order they were asked in.
	if i := slices.Index(formats, "notes"); i >= 0 {
		formats = append(slices.Delete(formats, i, i+1), "notes")
	}
	for _, f := range formats {
		out, err := outputPath(o, f, len(formats))
		if err != nil {
			return nil, err
		}
		err = renderFormat(p, f, out, inputs)
		if err != nil {
			return nil, err
		}
	}
	// Nothing is published until every format has built: a .docx that failed
	// after its PDF left a new PDF beside the last build's .docx, a pair that
	// no longer matched, and the error said nothing of it.
	for _, out := range p.rep.Outputs {
		if err := copyFile(out.built, out.Path); err != nil {
			return nil, err
		}
	}
	return p.rep, nil
}

// renderFormat writes one format. The engine decides who typesets the PDF
// and the speaker notes; the other formats have no typesetter to choose.
func renderFormat(p *prepared, f, out string, inputs *[]string) error {
	switch f {
	case "pdf":
		if p.engine == EngineTypst {
			return renderTypst(p, out, inputs)
		}
		return renderPDF(p, out, inputs)
	case "docx":
		return renderDOCX(p, out, inputs)
	case "notes":
		if p.engine == EngineTypst {
			return renderTypstNotes(p, out)
		}
		return renderNotes(p, out)
	case "pptx":
		return renderPPTX(p, out, inputs)
	case "epub":
		return renderEPUB(p, out, inputs)
	}
	return nil
}

// coverFirst readies the formats for a cover picture. The .epub's cover is
// the PDF's cover page, typeset and rasterised, so it needs what that takes,
// and the PDF goes first, when it is built at all, to lend its page.
func coverFirst(p *prepared, formats []string) ([]string, error) {
	if p.cover == "" || !slices.Contains(formats, "epub") {
		return formats, nil
	}
	if missing := run.Missing(append(toolsFor([]string{"pdf"}, p.engine), "pdftoppm")...); len(missing) > 0 {
		return nil, exit.AsEnvironment(fmt.Errorf("the .epub's cover is drawn from the PDF's, and these are missing: %s\n  pdftoppm is in poppler-utils (brew install poppler); run: mdbrand doctor",
			strings.Join(missing, ", ")))
	}
	if i := slices.Index(formats, "pdf"); i > 0 {
		formats = append([]string{"pdf"}, slices.Delete(formats, i, i+1)...)
	}
	return formats, nil
}

// pickFormats settles which outputs to write, by the same precedence as every
// other setting, and refuses a name it does not know rather than writing
// nothing for it.
func pickFormats(flag, frontMatter, config []string) ([]string, error) {
	asked := flag
	for _, next := range [][]string{frontMatter, config, {"pdf"}} {
		if len(asked) > 0 {
			break
		}
		asked = next
	}
	var out []string
	seen := map[string]bool{}
	for _, f := range asked {
		f = strings.ToLower(strings.TrimSpace(f))
		if !slices.Contains(Formats, f) {
			return nil, fmt.Errorf("unknown format %q: pick from %s", f, strings.Join(Formats, ", "))
		}
		if !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	return out, nil
}

// takesCrossref reports whether an output takes its numbers from
// pandoc-crossref: Typst numbers and refers by itself, so only XeLaTeX's
// PDF, the .docx and the .epub do.
func takesCrossref(formats []string, engine string) bool {
	return slices.ContainsFunc(formats, func(f string) bool {
		return f == "docx" || f == "epub" || (typesets(f) && engine == EngineLaTeX)
	})
}

// typesets reports whether a format is typeset by the engine.
func typesets(format string) bool { return format == "pdf" || format == "notes" }

func toolsFor(formats []string, engine string) []string {
	var out []string
	for _, f := range formats {
		for _, t := range tools[f] {
			// Typst typesets what xelatex would: TeX Live need not be there.
			// Its PDF is read back for the faces and the measure, which
			// failed with exit 3 halfway through a build without poppler.
			need := []string{t}
			if t == "xelatex" && engine == EngineTypst {
				need = []string{"typst", "pdffonts", "pdftotext"}
			}
			for _, n := range need {
				if !slices.Contains(out, n) {
					out = append(out, n)
				}
			}
		}
	}
	return out
}

// outputPath is where one format goes: beside the input by default; at --out
// when one format is written; at --out with each format's extension when
// several are.
func outputPath(o Options, format string, formats int) (string, error) {
	ext := "." + format
	if format == "notes" {
		ext = "-notes.pdf"
	}
	if o.Output == "" {
		stem := strings.TrimSuffix(filepath.Base(o.Input), filepath.Ext(o.Input))
		return filepath.Join(filepath.Dir(o.Input), stem+ext), nil
	}
	if formats > 1 {
		return strings.TrimSuffix(o.Output, filepath.Ext(o.Output)) + ext, nil
	}
	// Only another format's extension is refused: `-o informe.docx` for a PDF
	// would hand Word a PDF. Any other name is the caller's business.
	oext := filepath.Ext(o.Output)
	own := strings.TrimPrefix(filepath.Ext(ext), ".")
	if got := strings.ToLower(strings.TrimPrefix(oext, ".")); got != own && slices.Contains(Formats, got) {
		return "", fmt.Errorf("--out %s is named for %s, and the format is %s: name it %s, or pass --to %s",
			o.Output, got, format, strings.TrimSuffix(o.Output, oext)+ext, got)
	}
	return o.Output, nil
}

func figTools(figs []*doc.Fig) []string {
	need := map[string]bool{}
	for _, f := range figs {
		switch f.Kind {
		case "d2":
			need["d2"] = true
		case "vega":
			need["vl2svg"] = true
		}
		// "svg" is already rendered: rsvg-convert, which every build needs.
	}
	out := make([]string, 0, len(need))
	for k := range need {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// copyFile lands dst whole or not at all: it writes a temporary beside it and
// renames it into place. A PDF viewer that reloads on change (zathura, evince)
// read a truncated file when os.WriteFile was caught halfway through, and in
// watch mode that happens on every build.
//
// The temporary is opened 0666, so the reader's umask decides who may read a
// new output — a forced 0644 made a confidential PDF world-readable under a
// umask of 077 — and an output already there keeps its own mode.
func copyFile(src, dst string) error {
	raw, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	dir := filepath.Dir(dst)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := openTemp(dir, "."+filepath.Base(dst))
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(raw)
	if st, statErr := os.Stat(dst); err == nil && statErr == nil {
		err = tmp.Chmod(st.Mode().Perm())
	}
	if err = errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), dst)
}

// openTemp is os.CreateTemp with the mode a new file gets, 0666 less the
// umask, where CreateTemp's 0600 would have to be widened by hand.
func openTemp(dir, prefix string) (*os.File, error) {
	for range 100 {
		name := filepath.Join(dir, fmt.Sprintf("%s.%d", prefix, rand.Uint32()))
		f, err := os.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o666)
		if !errors.Is(err, fs.ErrExist) {
			return f, err
		}
	}
	return nil, fmt.Errorf("no free temporary name for %s in %s", prefix, dir)
}

func mustAbs(p string) string {
	a, err := filepath.Abs(p)
	if err != nil {
		return p
	}
	return a
}

// citeprocMissingRe matches pandoc's own wording for a citation key that has no
// entry: "[WARNING] Citeproc: citation fml not found".
var citeprocMissingRe = regexp.MustCompile(`Citeproc: citation ([^\s]+) not found`)

// missingCitations extracts the unresolved keys from pandoc's output, in order
// and without repeats. pandoc reports them as warnings and still exits 0, which
// is how a PDF reaches a reader with "(fml?)" printed in the middle of a
// sentence.
func missingCitations(out string) []string { return uniqueMatches(citeprocMissingRe, out) }

// citeRe is what spans.lua reports for each bracketed citation: [@key] and
// [-@key]. A bare @key is left out — it is how people write a handle, and
// with nothing to cite from it prints as written, which is right.
var citeRe = regexp.MustCompile(`MDBRAND-CITE (\S+)`)

// crossrefPrefixes are pandoc-crossref's: [@fig:x] is a cross-reference to its
// author, a citation to pandoc.
var crossrefPrefixes = []string{"fig:", "tbl:", "sec:", "eq:", "lst:"}

// isCrossref reports whether a citation key is a pandoc-crossref label.
func isCrossref(key string) bool {
	for _, p := range crossrefPrefixes {
		if strings.HasPrefix(key, p) {
			return true
		}
	}
	return false
}

// citationProblems stops a build whose citations would print wrong. With a
// bibliography, a key it lacks prints as "(key?)"; without one, every
// [@key] prints as written. pandoc exits 0 either way.
func citationProblems(m doc.Meta, pandocOut, product string, xref bool) error {
	if keys := missingCitations(pandocOut); len(keys) > 0 {
		return fmt.Errorf(`the bibliography has no entry for %d citation key(s):
  %s
citeproc prints those as "(key?)" in the finished %s and exits 0, so nothing
else would have told you. Fix the key or add the entry.`,
			len(keys), strings.Join(keys, ", "), product)
	}
	if m.CitesFrom() {
		return nil
	}
	keys := uniqueMatches(citeRe, pandocOut)
	// Where pandoc-crossref runs, its references are not citations.
	if xref {
		keys = slices.DeleteFunc(keys, isCrossref)
	}
	if len(keys) == 0 {
		return nil
	}
	var xrefs []string
	for _, k := range keys {
		for _, p := range crossrefPrefixes {
			if strings.HasPrefix(k, p) {
				xrefs = append(xrefs, "@"+k)
				break
			}
		}
	}
	msg := fmt.Sprintf(`%d citation(s) but nothing to cite them from:
  @%s
Without a bibliography pandoc prints each one as written, "[@%s]", in the
finished %s, and exits 0. Declare bibliography: refs.bib (a path relative to
the document), or the entries under references: in the front matter.`,
		len(keys), strings.Join(keys, ", @"), keys[0], product)
	if len(xrefs) > 0 {
		msg += fmt.Sprintf(`
%s read as pandoc-crossref references: a deck or a letter does not number
figures, tables, equations or sections, so write the reference out ("Figure 3").`, strings.Join(xrefs, ", "))
	}
	return errors.New(msg)
}

// uniqueMatches is the first group of every match, in order, without repeats.
func uniqueMatches(re *regexp.Regexp, out string) []string {
	var keys []string
	seen := map[string]bool{}
	for _, m := range re.FindAllStringSubmatch(out, -1) {
		if !seen[m[1]] {
			seen[m[1]] = true
			keys = append(keys, m[1])
		}
	}
	return keys
}

// citeArgs turns the front matter's bibliography into pandoc flags. pandoc runs
// in the work directory, so a `bibliography:` left in the front matter would be
// resolved against the wrong place and silently yield "[@key?]" in the PDF.
// Passing the files absolutely on the command line overrides the metadata and
// removes the whole class of error.
func citeArgs(d *doc.File, input string, inputs *[]string) ([]string, error) {
	if !d.Meta.CitesFrom() {
		return nil, nil
	}
	docDir := filepath.Dir(mustAbs(input))
	args := []string{"--citeproc"}
	for _, ref := range d.Meta.Bibliography {
		p := ref
		if !filepath.IsAbs(p) {
			p = filepath.Join(docDir, p)
		}
		*inputs = append(*inputs, p)
		if _, err := os.Stat(p); err != nil {
			return nil, fmt.Errorf(`bibliography %s: %w
  Paths are resolved relative to the document, not to the working directory.`, ref, err)
		}
		args = append(args, "--bibliography="+p)
	}
	if csl := d.Meta.CSL; csl != "" {
		if !filepath.IsAbs(csl) {
			csl = filepath.Join(docDir, csl)
		}
		*inputs = append(*inputs, csl)
		if _, err := os.Stat(csl); err != nil {
			return nil, fmt.Errorf("csl %s: %w", d.Meta.CSL, err)
		}
		args = append(args, "--csl="+csl)
	}
	return args, nil
}

// fillData prints the document's {{data…}} values into the body, the figure
// captions and the front matter. It runs before the word count, which counts
// what the reader will see, and after figure extraction, so that a caption is
// filled where it now lives.
func fillData(o Options, d *doc.File, store *data.Store, body string, figs []*doc.Fig) (string, error) {
	var err error
	// Tables first: a caption may hold a {{data…}} value, which the pass
	// below then fills like any other.
	if body, err = store.Tables(body, d.Meta.Lang); err != nil {
		return "", fmt.Errorf("%s: %w", o.Input, err)
	}
	if body, err = store.Fill(body); err != nil {
		return "", fmt.Errorf("%s: %w", o.Input, err)
	}
	for _, f := range figs {
		if f.Caption, err = store.Fill(f.Caption); err != nil {
			return "", fmt.Errorf("%s: caption: %w", o.Input, err)
		}
	}
	fm, err := store.FillFrontMatter(d.FrontMatter)
	if err != nil {
		return "", fmt.Errorf("%s: front matter: %w", o.Input, err)
	}
	return body, d.SetFrontMatter(fm)
}

// Datasets lets a chart read the document's data — by name, or a local CSV by
// url — with numbers parsed by the document's language, as its tables parse
// them.
func Datasets(store *data.Store, lang string) *fig.Datasets {
	return &fig.Datasets{
		Named: func(name string) ([]map[string]any, error) { return store.Records(name, lang) },
		File:  func(path string) ([]map[string]any, error) { return data.FileRecords(path, lang) },
	}
}

// wordRules is the criterion: --wordcount, then the front matter's, then the
// configured default. A flag replaces the document's criterion whole, the
// parts it adds included.
func wordRules(o Options, d *doc.File) (words.Rules, error) {
	include := d.Meta.Options.WordCount.Include
	if o.WordCount != "" {
		include = nil
	}
	return words.NewRules(Pick(o.WordCount, d.Meta.Options.WordCount.Base, o.DefaultWordCount), include)
}

// wordCount counts the body by the document's criterion and fills {{words}} in
// the body, the front matter and the figure captions. It runs after figure
// extraction, since pandoc would read a ```d2 fence as inline code and count
// the diagram's source as prose.
func wordCount(o Options, d *doc.File, body string, figs []*doc.Fig, work string, rep *Report) (string, error) {
	rules, err := wordRules(o, d)
	if err != nil {
		return "", err
	}
	src := filepath.Join(work, ".mdbrand-words.md")
	// \{\{ is two literal braces: pandoc drops the backslashes and saw a
	// placeholder that mdbrand, reading the source, rightly did not fill, and
	// the build stopped on a scenario name carrying {{y}}. The copy pandoc
	// counts from reads \{\( there instead: one word all the same.
	counted := strings.ReplaceAll(body, `\{\{`, `\{\(`)
	if err := os.WriteFile(src, []byte(counted), 0o644); err != nil {
		return "", err
	}
	args := []string{"-f", "markdown", "-t", "json", filepath.Base(src)}
	if rules.NeedsCiteproc() {
		var discard []string
		cites, err := citeArgs(d, o.Input, &discard)
		if err != nil {
			return "", err
		}
		args = append(args, cites...)
	}
	ast, err := run.Stdout(work, "pandoc", args...)
	if err != nil {
		return "", err
	}
	n, seen, err := words.Count(ast, rules)
	if err != nil {
		return "", err
	}
	if rules.Has("captions") {
		for _, f := range figs {
			n += words.CountText(f.Caption)
		}
	}
	rep.Words, rep.WordRule = n, rules.String()

	vals := map[string]string{"words": words.Format(n, d.Meta.Lang)}
	body, filled, err := words.Fill(body, vals, true)
	if err != nil {
		return "", fmt.Errorf("%s: %w", o.Input, err)
	}
	if filled != seen {
		// The two readings of the document disagree about where prose ends and
		// code or mathematics begins. Guessing would print {{words}} in the PDF
		// or a number inside a code sample, so the build stops instead.
		return "", fmt.Errorf(`%s: pandoc sees %d placeholder(s) in prose and mdbrand filled %d.
Some construct around a placeholder is read differently by the two; put the
placeholder in a plain sentence, and please report the case:
  https://github.com/carlosprados/mdbrand/issues`, o.Input, seen, filled)
	}
	fm, _, err := words.Fill(d.FrontMatter, vals, false)
	if err != nil {
		return "", fmt.Errorf("%s: front matter: %w", o.Input, err)
	}
	if err := d.SetFrontMatter(fm); err != nil {
		return "", err
	}
	for _, f := range figs {
		if f.Caption, _, err = words.Fill(f.Caption, vals, false); err != nil {
			return "", fmt.Errorf("%s: caption: %w", o.Input, err)
		}
	}
	return body, nil
}

var (
	// What TeX takes as a job name and a file name without quoting: % starts
	// a comment, ~ is a tie, a space ends the name.
	safeStemRe = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)
	// The work directory's own files: a document called logo.md wrote its
	// logo.pdf over the logo, and preamble.md its .tex over the preamble.
	workAssetRe = regexp.MustCompile(`^(?i:preamble|before|after|spans|slide-art|logo.*|docx-logo.*|fig\d+|\.mdbrand.*)$`)
)

// workStem is the name the document's own files take in the work directory:
// its own when TeX can take it and nothing of the build's has it, so that
// --work shows informe.tex for informe.md; a fixed one otherwise.
func workStem(input string) string {
	stem := strings.TrimSuffix(filepath.Base(input), filepath.Ext(input))
	if !safeStemRe.MatchString(stem) || workAssetRe.MatchString(stem) {
		return "mdbrand-document"
	}
	return stem
}

// markdownSyntax is what makes a front matter string Markdown rather than
// plain text: emphasis, code, a link, a superscript or subscript, an escape.
var markdownSyntax = regexp.MustCompile("[*`\\[^~\\\\]|(^|\\W)_|_(\\W|$)")

// inlineMarkdown renders, through pandoc, each string that holds Markdown into
// format (latex, or plain for a .docx's cover), keyed by the string as written.
// A string without Markdown is left out, so its output does not move. Quotes
// are kept as written: -smart would turn an apostrophe into a curly one.
func inlineMarkdown(work, format string, ss ...string) (map[string]string, error) {
	out := map[string]string{}
	for _, s := range ss {
		if s == "" || !markdownSyntax.MatchString(s) {
			continue
		}
		if _, done := out[s]; done {
			continue
		}
		src := filepath.Join(work, ".mdbrand-inline.md")
		if err := os.WriteFile(src, []byte(s), 0o644); err != nil {
			return nil, err
		}
		r, err := run.Stdout(work, "pandoc", "-f", "markdown-smart-auto_identifiers", "-t", format, "--wrap=none", filepath.Base(src))
		if err != nil {
			return nil, err
		}
		out[s] = strings.TrimSpace(string(r))
	}
	return out, nil
}
