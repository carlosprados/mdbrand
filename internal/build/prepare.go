package build

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/carlosprados/mdbrand/internal/brand"
	"github.com/carlosprados/mdbrand/internal/data"
	"github.com/carlosprados/mdbrand/internal/doc"
	"github.com/carlosprados/mdbrand/internal/exit"
	"github.com/carlosprados/mdbrand/internal/fig"
	"github.com/carlosprados/mdbrand/internal/run"
	"github.com/carlosprados/mdbrand/internal/tex"
)

// prepared is a document made ready for any output format: its brand and style
// settled, its data printed, its words counted and its figures rendered and
// sized. What is left is what one format alone decides.
type prepared struct {
	o     Options
	d     *doc.File
	b     *brand.Brand
	style string
	// engine typesets the PDF and the notes: EngineLaTeX or EngineTypst.
	engine string
	// pdfStandard is what the PDF must conform to; nil for none.
	pdfStandard []string
	work        string
	keep        bool
	store       *data.Store
	rep         *Report
	// body still holds each figure's placeholder: the figure is sized here, but
	// how it is referenced belongs to the output format.
	body    string
	figs    []*doc.Fig
	results []*fig.Result
	// xref is set when pandoc-crossref numbers the document's labels: a
	// thesis, or a report or note that labels a figure, table, equation or
	// section (labelsCrossref).
	xref bool
	// pdfToo is set when the PDF is built as well, and measures what the
	// .docx can only estimate.
	pdfToo bool
	// cover is the cover picture's absolute path; "" when there is none.
	cover string
	// thesis holds a thesis's front parts, read once; nil for other styles.
	thesis *thesisParts
}

// close removes the work directory unless it was asked to be kept.
func (p *prepared) close() {
	if !p.keep && p.work != "" {
		RemoveTempDir(p.work)
	}
}

// refs is what the document's data files contributed to the build's inputs,
// charts reading by name included.
func (p *prepared) refs() []string {
	if p.store == nil {
		return nil
	}
	return p.store.Refs()
}

// prepare settles brand, style and work directory; fill does the rest. The
// two are apart so that each format can refuse a bundle it cannot use before
// a single figure is rendered. Like Run's Report, a prepared outlives an
// error from fill, so the caller can always close it and collect its refs.
func prepare(o Options, d *doc.File, inputs *[]string) (*prepared, error) {
	if keys := d.Meta.ReservedKeys(); len(keys) > 0 {
		return nil, fmt.Errorf(`the front matter sets %s, and the build would discard it in silence.
mdbrand injects its preamble, its cover and its closing matter through pandoc's
--include-in-header, --include-before-body and --include-after-body, and a
variable set on pandoc's command line replaces the metadata field of the same
name. Nothing written under those keys ever reaches the LaTeX; the document
would build, and simply not be what it asked to be.
Put the setting in the brand bundle, where every document of that identity gets
it, or open an issue for the knob you need:
  https://github.com/carlosprados/mdbrand/issues`, strings.Join(keys, ", "))
	}

	name := Pick(o.BrandName, d.Meta.Options.Brand, o.DefaultBrand)
	b, err := brand.Load(o.BrandsDir, name)
	if err != nil {
		return nil, err
	}
	if b.Dir != "" {
		*inputs = append(*inputs, filepath.Join(b.Dir, "brand.yaml"))
		for _, logo := range []string{b.LogoPath(), b.LogoSecondaryPath()} {
			if logo != "" {
				*inputs = append(*inputs, logo)
			}
		}
	}
	if probs, _ := b.Check(); len(probs) > 0 {
		return nil, fmt.Errorf("brand %q has problems that would break the build:\n  - %s\n  see: mdbrand brand validate %s",
			b.Name, strings.Join(probs, "\n  - "), b.Name)
	}

	style := Pick(o.Style, d.Meta.Options.Style, o.DefaultStyle, "report")
	if !tex.ValidStyle(style) {
		return nil, fmt.Errorf("unknown style %q: pick one of %s", style, strings.Join(tex.Styles, ", "))
	}
	if style == tex.Slides {
		if probs, _ := b.CheckSlides(); len(probs) > 0 {
			return nil, fmt.Errorf("brand %q has problems that would break this deck:\n  - %s\n  see: mdbrand brand validate %s",
				b.Name, strings.Join(probs, "\n  - "), b.Name)
		}
	}

	engine, err := pickEngine(o, d)
	if err != nil {
		return nil, err
	}
	std, err := pickPDFStandards(d, b, engine, style)
	if err != nil {
		return nil, err
	}

	if err := checkThesisShape(d, b, style); err != nil {
		return nil, err
	}
	cover, err := coverImage(o.Input, d.Meta.Options.Cover, style)
	if err != nil {
		return nil, err
	}
	if cover != "" {
		*inputs = append(*inputs, cover)
	}

	work, keep, err := workDir(o.WorkDir)
	if err != nil {
		return nil, err
	}
	return &prepared{
		o: o, d: d, b: b, style: style, engine: engine, pdfStandard: std, work: work, keep: keep, cover: cover,
		rep: &Report{Brand: b.Name, Style: style, Engine: engine, WorkDir: work, Kept: keep},
	}, nil
}

// pickEngine settles who typesets the PDF and the notes, flag first.
func pickEngine(o Options, d *doc.File) (string, error) {
	engine := Pick(o.Engine, d.Meta.Options.Engine, o.DefaultEngine, EngineLaTeX)
	if !slices.Contains(Engines, engine) {
		return "", fmt.Errorf("unknown engine %q: pick one of %s", engine, strings.Join(Engines, ", "))
	}
	return engine, nil
}

// coverImage settles the cover picture: only a report has a cover to set it
// on, and xelatex, the .epub and the .docx all take a JPEG or a PNG.
func coverImage(input string, c doc.Cover, style string) (string, error) {
	if c.Image == "" {
		return "", nil
	}
	if style != "report" {
		return "", fmt.Errorf(`mdbrand.cover sets a picture on the cover, and style %s has none: only a
report opens with a cover page. Build it with style: report, or drop cover:`, style)
	}
	path := c.Image
	if !filepath.IsAbs(path) {
		path = filepath.Join(filepath.Dir(mustAbs(input)), path)
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpg", ".jpeg", ".png":
	default:
		return "", fmt.Errorf("mdbrand.cover.image %s: the cover takes a JPEG or a PNG", c.Image)
	}
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("mdbrand.cover.image %s: no such picture beside the document (%s)", c.Image, path)
	}
	_, _, err = image.DecodeConfig(f)
	_ = f.Close() // read-only: nothing to lose
	if err != nil {
		return "", fmt.Errorf("mdbrand.cover.image %s: not a picture that can be read: %w", c.Image, err)
	}
	return path, nil
}

// workDir is the directory every external tool runs in: a temporary one, or
// the one --work names, which is kept.
func workDir(asked string) (string, bool, error) {
	if asked == "" {
		work, err := TempDir("mdbrand-")
		return work, false, err
	}
	if err := os.MkdirAll(asked, 0o755); err != nil {
		return "", true, err
	}
	// Absolute from here on. Every external tool is run with its cwd set
	// somewhere inside this directory, so a relative --work would be resolved
	// a second time against itself: `--work ./out` handed d2 out/out/fig00.d2
	// and the build died on the flag that exists to diagnose builds.
	return mustAbs(asked), true, nil
}

// fill takes the body from Markdown as written to Markdown as it will be
// typeset: figures extracted, data printed, words counted, figures rendered.
func (p *prepared) fill(inputs *[]string) error {
	o, d := p.o, p.d
	figBrand, box, err := tex.FigureBox(p.b, p.style)
	if err != nil {
		return err
	}

	body, figs, err := d.ExtractFigs(p.work)
	*inputs = append(*inputs, d.Refs...)
	if err != nil {
		return err
	}
	if p.style == "slides" {
		if body, figs, err = expandScenes(body, figs, d.Path, d.BodyLine); err != nil {
			return err
		}
	}
	if p.store, err = data.Open(o.Input, d.Meta.Options.Data); err != nil {
		return err
	}
	p.store.Lang = d.Meta.Lang
	if body, err = fillData(o, d, p.store, body, figs); err != nil {
		return err
	}
	body = data.SizePipeTables(body)
	if body, err = wordCount(o, d, body, figs, p.work, p.rep); err != nil {
		return err
	}
	if len(figs) > 0 {
		if missing := run.Missing(figTools(figs)...); len(missing) > 0 {
			return exit.AsEnvironment(fmt.Errorf("this document has diagrams but these are missing: %s\n  run: mdbrand doctor",
				strings.Join(missing, ", ")))
		}
	}
	var shares map[string]float64
	if p.style == "slides" {
		shares = columnShares(body)
	}
	for _, f := range figs {
		if f.Kind == "vega" {
			*inputs = append(*inputs, fig.DataRefs(f)...)
		}
		o.logf("  fig %s", filepath.Base(f.SrcPath))
		figBox := box
		if share, ok := shares[f.Placeholder]; ok {
			figBox.WidthMM = box.WidthMM * share
		}
		res, ferr := fig.Render(f, figBrand, p.work, figBox, Datasets(p.store, d.Meta.Lang))
		if ferr != nil {
			return ferr
		}
		p.rep.Figures = append(p.rep.Figures, res)
		if res.Note != "" {
			p.rep.Warnings = append(p.rep.Warnings, fmt.Sprintf("%s: %s", filepath.Base(f.SrcPath), res.Note))
		}
		p.results = append(p.results, res)
	}
	p.body, p.figs = body, figs
	// Last, once every file is known, a chart's data read through a name too.
	return p.guard(append(slices.Clone(*inputs), p.refs()...))
}

// resourcePath is pandoc's --resource-path value. pandoc splits it on the
// platform's list separator, and on Windows that is ';': a hard-coded ':' also
// cut every drive letter off its path, so C:\doc became "C" and "\doc".
func resourcePath(work, input string) string {
	return "--resource-path=" + work + string(os.PathListSeparator) + filepath.Dir(mustAbs(input))
}
