package build

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/carlosprados/mdbrand/internal/brand"
	"github.com/carlosprados/mdbrand/internal/doc"
	"github.com/carlosprados/mdbrand/internal/exit"
	"github.com/carlosprados/mdbrand/internal/fig"
	"github.com/carlosprados/mdbrand/internal/imgsize"
	"github.com/carlosprados/mdbrand/internal/run"
	"github.com/carlosprados/mdbrand/internal/tex"
)

// renderPDF typesets a prepared document: LaTeX fragments from the brand,
// pandoc to LaTeX, xelatex, and a reading of its log that refuses a PDF with
// holes in it.
func renderPDF(p *prepared, out string, inputs *[]string) error {
	o, d, b, work, rep := p.o, p.d, p.b, p.work, p.rep

	// The logo goes into the work directory in a form xelatex can embed.
	logoSecondFile, err := prepareLogoSecondary(b, work)
	if err != nil {
		return err
	}
	logoFile, err := prepareLogo(b, work)
	if err != nil {
		return err
	}
	coverFile, err := prepareCover(p.cover, work)
	if err != nil {
		return err
	}

	slides := p.style == tex.Slides
	body := p.pdfBody()
	// A thesis is assembled before anything reads the body, so its front
	// parts' characters are checked against the faces with the rest.
	thesisPg, body := p.assembleThesis(body)

	fallbackFont, fallbackChars, err := fallback(b, body, d.Meta)
	if err != nil {
		return err
	}

	// LaTeX fragments.
	data := &tex.Data{
		FallbackFont:  fallbackFont,
		FallbackChars: fallbackChars,
		Brand:         b, Style: p.style,
		TOC:                     d.Meta.HasTOC(),
		LogoFile:                logoFile,
		LogoSecondaryFile:       logoSecondFile,
		CoverImageFile:          coverFile,
		CoverCredit:             d.Meta.Options.Cover.Credit,
		CoverLogoWidth:          b.Page.LogoWidthCover,
		CoverLogoSecondaryWidth: b.Page.LogoWidthCoverSecondary,
		HeaderLogoWidth:         b.Page.LogoWidthHeader,
		HeaderTitle:             d.Meta.RunningTitle(),
		Title:                   d.Meta.Title,
		Subtitle:                d.Meta.Subtitle,
		Author:                  d.Meta.AuthorString(),
		Date:                    d.Meta.Date,
		Reference:               d.Meta.Options.Reference,
		Confidential:            d.Meta.Options.Confidential,
		Recipient:               d.Meta.Options.To,
		Place:                   d.Meta.Options.Place,
		Greeting:                d.Meta.Options.Greeting,
		Signature:               d.Meta.Options.Signature,
	}
	data.Thesis = thesisPg
	if w, other := wordsFor(d.Meta.Lang); other {
		data.FigureName, data.TableName = w.FigCap, w.TblCap
	}
	if s := d.Meta.Options.Signature; s != "" {
		data.SignatureLines = strings.Split(s, "\n")
	}
	if data.Inline, err = inlineMarkdown(work, "latex", data.HeaderTitle, data.Title, data.Subtitle, data.Author, data.Date, data.CoverCredit); err != nil {
		return err
	}
	if slides {
		if err := slideFiles(b, work, data); err != nil {
			return err
		}
	}
	if res, ok := b.ResolveDisplay(); ok {
		data.DisplayFont = true
		// fontspec's Path= is TeX source: a Windows path with backslashes breaks
		// it (\, and \] are control symbols), so hand it forward slashes, which
		// TeX accepts on every platform. The trailing separator is kept.
		data.DisplayRegular, data.DisplayRegularDir = res.RegularFile, filepath.ToSlash(res.RegularDir)
		data.DisplayBold, data.DisplayBoldDir = res.BoldFile, filepath.ToSlash(res.BoldDir)
		if res.BoldIsRegular {
			rep.Warnings = append(rep.Warnings, fmt.Sprintf(
				"display font: %s not found, so titles use %s",
				strings.Join(res.Missing, ", "), res.RegularFile))
		}
	} else if b.Fonts.Display.Family != "" {
		rep.Warnings = append(rep.Warnings, b.DisplayFontHint())
	}

	for _, frag := range []string{"preamble", "before", "after"} {
		name := frag
		if slides && frag == "preamble" {
			name = "slides"
		}
		s, err := tex.Render(name, data)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(work, frag+".tex"), []byte(s), 0o644); err != nil {
			return err
		}
	}

	// The document pandoc will read: original front matter, rewritten body.
	stem := workStem(o.Input)
	mdName := stem + ".md"
	front, err := p.pdfFrontMatter()
	if err != nil {
		return err
	}
	source, err := writePDFSource(filepath.Join(work, mdName), o.Input, front, body)
	if err != nil {
		return err
	}

	args, err := pandocArgs(p, stem, inputs)
	if err != nil {
		return err
	}
	o.logf("  pandoc %s", stem+".md")
	pandocOut, err := run.Cmd(work, "pandoc", args...)
	if err != nil {
		return err
	}
	if err := pdfPandocProblems(d.Meta, b, string(pandocOut), slides, p.xref, rep); err != nil {
		return err
	}

	texPath := filepath.Join(work, stem+".tex")
	texSrc, err := os.ReadFile(texPath)
	if err != nil {
		return err
	}
	if err := os.WriteFile(texPath, []byte(tex.KeepTableRows(string(texSrc))), 0o644); err != nil {
		return err
	}

	// xelatex, run here so the log is ours to read.
	passes := 2
	if d.Meta.HasTOC() {
		passes = 3
	}
	if err := runXeLaTeX(o, work, stem, passes); err != nil {
		return err
	}
	if err := moveStrandedHeadings(o, p, work, stem, string(pandocOut)); err != nil {
		return err
	}

	// Every check below reads this log; without it they would all pass.
	logRaw, err := os.ReadFile(filepath.Join(work, stem+".log"))
	if err != nil {
		return fmt.Errorf("xelatex left no log to check: %w", err)
	}
	sc := scanLog(string(logRaw))
	sc.HeadSepPt = headSepPt(b)
	sc.KeepNames = keepNames(pandocOut)
	if err := judgeLog(sc, o, rep); err != nil {
		return err
	}
	rep.warnIf(babelMissing(string(logRaw), d.Meta.Lang))
	if slides {
		if err := judgeDeck(sc, texPath, p, b); err != nil {
			return err
		}
	}
	heads, tocDepth := soughtHeadings(p, pandocOut)
	if err := checkTextLayer(work, stem+".pdf", source, heads, tocDepth, rep); err != nil {
		return err
	}
	if err := checkPageFoot(p, work, stem+".pdf", pandocOut); err != nil {
		return err
	}
	if err := checkResolution(work, stem+".pdf", p.pictures(), rep); err != nil {
		return err
	}
	rep.Outputs = append(rep.Outputs, Output{Format: "pdf", Path: out, Pages: sc.Pages, built: filepath.Join(work, stem+".pdf")})
	return nil
}

// pdfPandocProblems reads what pandoc and the filters said while writing the
// PDF's LaTeX, and stops on what would print wrong.
func pdfPandocProblems(m doc.Meta, b *brand.Brand, out string, slides, xref bool, rep *Report) error {
	if err := citationProblems(m, out, "PDF", xref); err != nil {
		return err
	}
	if err := crossrefMisses(out); err != nil {
		return err
	}
	if err := filterProblems(out, b); err != nil {
		return err
	}
	if err := pandocWarnings(out, "PDF", rep); err != nil {
		return err
	}
	backgroundWarnings(out, rep)
	return accentContrast(b, out, slides, rep)
}

// runXeLaTeX typesets stem.tex in work, passes times, and names a fatal
// error a document can cause in the document's terms.
//
// A heading left alone above a table is moved on the next pass, which can
// push another one to a foot below it; while a pass finds a new one, and
// at most twice, there is another pass.
func runXeLaTeX(o Options, work, stem string, passes int) error {
	marks := 0
	for i := 0; i < passes+2; i++ {
		if i >= passes {
			before := marks
			if marks = orphanMarks(work, stem); marks <= before {
				return nil
			}
		} else {
			marks = orphanMarks(work, stem)
		}
		o.logf("  xelatex pass %d/%d", i+1, max(passes, i+1))
		if _, err := run.Cmd(work, "xelatex", "-interaction=nonstopmode", "-halt-on-error", stem+".tex"); err != nil {
			if known := fatalLaTeX(filepath.Join(work, stem+".log")); known != nil {
				return known
			}
			return fmt.Errorf("xelatex failed: %w", err)
		}
	}
	return nil
}

// orphanMarks counts the headings the preamble has written to the .aux as
// left alone above a table.
func orphanMarks(work, stem string) int {
	aux, err := os.ReadFile(filepath.Join(work, stem+".aux"))
	if err != nil {
		return 0
	}
	return bytes.Count(aux, []byte(`\mdbrand@orphan{`))
}

// fatalLaTeX names, in the document's terms, an error that stops xelatex and
// that a document can cause; nil for anything else, which is reported raw.
func fatalLaTeX(logPath string) error {
	log, err := os.ReadFile(logPath)
	if err != nil {
		return nil
	}
	if bytes.Contains(log, []byte("! LaTeX Error: Too deeply nested.")) {
		return fmt.Errorf(`a list nests deeper than LaTeX can set — four levels of bullets or numbers,
six of both together — and xelatex stopped on it. Flatten it: a heading over
the outer levels, or a table for what is really a grid`)
	}
	return nil
}

// writePDFSource writes the Markdown pandoc reads: the front matter, less its
// abstract, which goes first in the body — pandoc's template would print it
// above the cover — and the rewritten body. It returns what it wrote.
func writePDFSource(path, input, frontMatter, body string) (string, error) {
	front, abstract, err := doc.LiftAbstract(frontMatter)
	if err != nil {
		return "", fmt.Errorf("%s: %w", input, err)
	}
	var md strings.Builder
	if front != "" {
		md.WriteString("---\n" + front + "\n---\n\n")
	}
	if abstract != "" {
		// spans.lua sets it as LaTeX's abstract, after the cover.
		md.WriteString("::: {.abstract}\n" + abstract + "\n:::\n\n")
	}
	md.WriteString(body)
	return md.String(), os.WriteFile(path, []byte(md.String()), 0o644)
}

// judgeDeck stops a deck with a slide that does not fit its frame, by height
// or by width.
func judgeDeck(sc scan, texPath string, p *prepared, b *brand.Brand) error {
	typeset, err := os.ReadFile(texPath)
	if err != nil {
		return err
	}
	if err := judgeFrames(sc.Frames, string(typeset), p.results, b.Slides.Diagrams.MinTextPt, measureCoverLogo(b)); err != nil {
		return err
	}
	return judgeSlideWidths(sc.SlideWide)
}

// measureCoverLogo reads the title slide's mark: its width from the bundle,
// its shape from the file. Either unreadable, it is left unmeasured and the
// advice falls back to the front matter.
func measureCoverLogo(b *brand.Brand) coverLogo {
	path := b.SlideLogoPath()
	if path == "" {
		return coverLogo{}
	}
	w, err := tex.ParseLenMM(b.Slides.LogoWidthCover)
	if err != nil {
		return coverLogo{}
	}
	a, err := imgsize.Aspect(path)
	if err != nil {
		return coverLogo{}
	}
	return coverLogo{Width: b.Slides.LogoWidthCover, WidthMM: w, Aspect: a}
}

// pdfBody is the body with each figure's placeholder replaced by its include.
func (p *prepared) pdfBody() string {
	body := p.body
	for i, f := range p.figs {
		md := p.results[i].Markdown()
		if p.style == tex.Slides {
			// Both sides: given a width alone, pandoc's beamer writer adds
			// height=\textheight,keepaspectratio, and a figure taller than the
			// frame would shrink — labels and all — without a word.
			md = p.results[i].MarkdownBox()
		}
		body = strings.Replace(body, f.Placeholder, md, 1)
	}
	return body
}

// slideFiles lands what only a deck draws in the work directory: the mark
// for the cover slides when the bundle has a variant, and its artwork.
func slideFiles(b *brand.Brand, work string, data *tex.Data) error {
	data.SlideMarginMM = tex.SlideMarginMM
	var err error
	if b.Slides.Logo != "" {
		if data.SlideLogoFile, err = prepareLogoFile(b, work, b.SlideLogoPath(), "logo-slide"); err != nil {
			return err
		}
	}
	data.SlideArtFile, err = prepareLogoFile(b, work, b.SlideArtPath(), "slide-art")
	return err
}

// pandocArgs is the command line that turns the rewritten Markdown into LaTeX:
// the brand's fragments, its page geometry and its body face.
func pandocArgs(p *prepared, stem string, inputs *[]string) ([]string, error) {
	o, d, b, rep := p.o, p.d, p.b, p.rep
	if p.style == tex.Slides {
		return slideArgs(p, stem, inputs)
	}

	// A thesis has no running header, so only the margin sets its page.
	geometry := "margin=" + b.Page.Margin
	if p.style != tex.Thesis {
		var err error
		if geometry, err = headerGeometry(o, b); err != nil {
			return nil, err
		}
	}
	filter, err := writeSpanFilter(p.work, p.b)
	if err != nil {
		return nil, err
	}
	args := []string{
		stem + ".md", "-s", "-o", stem + ".tex", filter,
		"--include-in-header=preamble.tex",
		"--include-before-body=before.tex",
		"--include-after-body=after.tex",
		resourcePath(p.work, o.Input),
		"-V", "papersize=" + b.Page.PaperSize,
		"-V", "geometry=" + geometry,
		"-V", "linestretch=" + strconv.FormatFloat(b.Page.LineStretch, 'f', -1, 64),
	}
	args = append(args, linkVars...)

	args, err = bodyFontArgs(b, rep, args, "Latin Modern")
	if err != nil {
		return nil, err
	}
	args = monoFontArgs(p.d.FrontMatter, args)
	args = pageFontSizeArgs(p.d.FrontMatter, p.style, args)
	if p.style == tex.Thesis {
		more, err := thesisArgs(p.work, d.Meta.Lang)
		if err != nil {
			return nil, err
		}
		args = append(args, more...)
	} else if p.xref {
		more, err := crossrefArgs(p.work, d.Meta.Lang)
		if err != nil {
			return nil, err
		}
		args = append(args, more...)
	}
	cites, err := citeArgs(d, o.Input, inputs)
	if err != nil {
		return nil, err
	}
	return append(args, cites...), nil
}

// linkVars colour the links. Without colorlinks pandoc's template sets
// hidelinks: a link worked and printed as body text, so no reader knew it was
// there. Variables and not a \hypersetup of our own, because the template's
// comes after the preamble and would undo it. The contents and citations stay
// in the text colour, footnote marks too (hyperfootnotes=false, in the
// preamble); links in the brand's link colour, as the .docx has them.
var linkVars = []string{
	"-V", "colorlinks",
	"-V", "urlcolor=brandLink", "-V", "linkcolor=brandLink", "-V", "filecolor=brandLink",
	"-V", "citecolor=brandText", "-V", "toccolor=brandText",
}

// slideArgs is pandocArgs for a deck: beamer at 16:9, a frame per level-two
// heading, and none of the page's geometry.
// headerGeometry is geometry's setting for a page with a running header.
func headerGeometry(o Options, b *brand.Brand) (string, error) {
	// The header's height depends on the shape of the logo that goes in it, so
	// it is measured rather than assumed. See tex.HeaderHeightMM.
	var logoAspect float64
	if logo := b.LogoPath(); logo != "" {
		a, err := imgsize.Aspect(logo)
		switch {
		case err != nil:
			// An unreadable size is not a defect in the artwork, so it must not
			// fail the build; but the header geometry is then a guess, and a
			// guess the reader should hear about.
			o.logf("  warning: cannot measure %s (%v) — header height left at %s, "+
				"which is wrong if the mark is not wide", filepath.Base(logo), err, b.Page.HeadHeight)
		case a > 0:
			logoAspect = a
		}
	}
	headHeight, err := tex.HeaderHeightSpec(b, logoAspect)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("margin=%s,headheight=%s,headsep=%s", b.Page.Margin, headHeight, b.Page.HeadSep), nil
}

func slideArgs(p *prepared, stem string, inputs *[]string) ([]string, error) {
	o, d, b, rep := p.o, p.d, p.b, p.rep
	filter, err := writeSpanFilter(p.work, p.b)
	if err != nil {
		return nil, err
	}
	args := []string{
		stem + ".md", "-s", "-t", "beamer", "-o", stem + ".tex", filter,
		// Fixed, not inferred: pandoc's own guess moves with the document's
		// shape, and a deck whose one long section held no subheading would
		// turn every paragraph into its own slide.
		"--slide-level=2",
		"--include-in-header=preamble.tex",
		"--include-before-body=before.tex",
		"--include-after-body=after.tex",
		resourcePath(p.work, o.Input),
		"-V", "aspectratio=169",
	}
	args = append(args, linkVars...)
	args, err = bodyFontArgs(b, rep, args, "Latin Modern")
	if err != nil {
		return nil, err
	}
	args = monoFontArgs(p.d.FrontMatter, args)
	cites, err := citeArgs(d, o.Input, inputs)
	if err != nil {
		return nil, err
	}
	return append(args, cites...), nil
}

// bodyFontArgs adds the body font, if the machine can actually supply it. An
// absent family dies inside fontspec with an error naming XeLaTeX's font
// machinery and not the bundle, so it is settled here instead.
// fallback names the face the engine sets the built-in bundle in without it.
func bodyFontArgs(b *brand.Brand, rep *Report, args []string, fallback string) ([]string, error) {
	switch {
	case b.BodyFontInstalled():
		// mainfontoptions, not a \setmainfont of our own: pandoc's template
		// loads the face twice, the second time through \babelfont, and that
		// one would load it again without the option.
		opts := b.BodyFontOptions(noContextualAlternates)
		if bold := boldFaceOptions(b.Fonts.Body); bold != "" {
			opts += "," + bold
		}
		args = append(args, "-V", "mainfont="+b.Fonts.Body, "-V", "mainfontoptions="+opts)
	case b.IsDefault():
		// No mainfont at all: pandoc's template loads lmodern, so the document
		// sets in Latin Modern, which every TeX Live has. The built-in bundle
		// is the one that has to work on a machine with nothing installed —
		// that is the whole reason it exists — and it carries no identity that
		// a substituted face would betray.
		rep.Warnings = append(rep.Warnings, fmt.Sprintf(
			"%s is not installed; the default bundle set this document in %s instead", b.Fonts.Body, fallback))
	default:
		return nil, exit.AsEnvironment(fmt.Errorf(`the %s bundle sets its body type in %q, and fontconfig cannot find it.
The document would not be the one the bundle describes, so this stops here
rather than letting XeLaTeX substitute a face nobody chose. Install the family,
or change fonts.body in the bundle to one this machine has.`, b.Name, b.Fonts.Body))
	}
	return args, nil
}

// noContextualAlternates turns off a face's calt. Inter's swaps ( ) [ ] { }
// beside capitals and digits for case forms that its cmap gives private-use
// code points; xdvipdfmx builds the PDF's ToUnicode from that cmap, so
// "(SD1)" printed right and copied — and reached Turnitin — as U+EE4E SD1
// U+EE4F. RawFeature, because fontspec warns about a named feature a face
// lacks and stays quiet about a raw one.
const noContextualAlternates = "RawFeature=-calt"

// judgeLog turns what the xelatex log says into the build's verdict: holes and
// a header taller than its box stop it, code and lines past the measure warn.
func judgeLog(sc scan, o Options, rep *Report) error {
	if len(sc.Holes) > 0 && !o.AllowHoles {
		return fmt.Errorf(`the font has no glyph for %d character(s) the document uses, so they
would print as nothing at all and only this log would know:
  %s
Fix the text (a ballpoint tick beats a missing ☐ anyway), pick a body font that
covers it, or name a fonts.fallback in the bundle that does — it sets only the
characters the body lacks; override with --allow-missing-glyphs if you truly
want the holes`,
			len(sc.Holes), strings.Join(sc.Holes, "\n  "))
	}
	if len(sc.Shapes) > 0 {
		return fmt.Errorf(`the font has no face for a style the document uses, so XeLaTeX set those
words in the regular face — emphasis that prints as plain text, and only this
log knew:
  %s
For italic or bold in the bundle's fonts.body, declare fonts.synthesize:
[italic] (or [bold]) in the bundle, and XeTeX draws the style from the regular,
or choose a body face that has it. Small caps cannot be drawn: drop the
[words]{.smallcaps}, or choose a face with them (OpenType smcp)`,
			strings.Join(sc.Shapes, "\n  "))
	}
	// In LaTeX pandoc-crossref writes \ref{fig:x} and says nothing, so a
	// reference to a missing label reaches only this log.
	if xr := crossrefRefs(sc.Undefined); len(xr) > 0 {
		return crossrefMissError(xr)
	}
	if len(sc.Undefined) > 0 {
		return fmt.Errorf(`%d reference(s) in raw LaTeX to something nothing defines, printed as "??"
or "[?]" in the PDF, and only this log knew:
  %s
Define the label (\label{…} beside what it names) or fix the name. In Markdown,
link to a heading by its anchor instead — [the setup](#set-up) — and cite with
[@key] and a bibliography:, which mdbrand checks for both outputs`,
			len(sc.Undefined), strings.Join(sc.Undefined, "\n  "))
	}
	if len(sc.TallRows) > 0 {
		return fmt.Errorf(`a table row is taller than a page (page %s), and a row cannot break across
pages: the PDF cuts it at the foot, so the rest of the cell and every row after
it never print — and only this log knew. Split the cell's text over several
rows, or move the long text out of the table into the body and keep a short
summary in the cell`, strings.Join(sc.TallRows, ", "))
	}
	if len(sc.KeepTall) > 0 {
		return keepTallError(sc)
	}
	if len(sc.PagesOver) > 0 {
		return pagesOverError(sc.PagesOver)
	}
	if err := judgeHeader(sc, rep); err != nil {
		return err
	}
	if sc.ConfOverPt > 0 {
		return fmt.Errorf(`mdbrand.confidential is %.1fpt too wide for the footer: it repeats on
every page left of the centred page number, and at this length the two would
print over each other. Shorten the label — the cover has room for the full
wording, the footer only for a word or two`, sc.ConfOverPt)
	}
	if sc.FootOverPt > 0 {
		return fmt.Errorf(`the slides' footer is %.1fpt too wide: the running title and the
confidentiality label share one line with the logo and the slide number, and
at this length the number is pushed off the slide. Set mdbrand.short_title to
a shorter form, or shorten mdbrand.confidential — the title slide has room
for both in full`, sc.FootOverPt)
	}
	if sc.CoverRoomPt > 0 {
		return fmt.Errorf(`the cover leaves %.0fmm of height for mdbrand.cover.image, and a picture
needs 45mm to read as more than a thumbnail: the logo, the title block and the
foot take the rest of the page. Shorten the title or the subtitle, or move the
reference into the body`, sc.CoverRoomPt*25.4/72.27)
	}
	if sc.TitleOverPt > 0 {
		return fmt.Errorf(`the running header title is %.1fpt too wide to sit beside the logo on one
line: it would print under the mark, or wrap onto a second line of the header.
Set mdbrand.short_title to a shorter form for the header; the cover and the
title block keep the full title`, sc.TitleOverPt)
	}
	if len(sc.Wide) > 0 {
		var w strings.Builder
		fmt.Fprintf(&w, "%d code block(s) stay past the measure at the smallest legible size:", len(sc.Wide))
		for _, c := range sc.Wide {
			fmt.Fprintf(&w, "\n    %d columns, where %d fit", c.Cols, c.Fits)
		}
		w.WriteString("\n  The size was already stepped down as far as it goes. Shorten the lines\n  or split the block; an ASCII diagram is not wrapped, by design.")
		rep.Warnings = append(rep.Warnings, w.String())
	}
	if len(sc.Over) > 0 {
		var w strings.Builder
		fmt.Fprintf(&w, "%d line(s) overflow the measure by more than 5pt:", len(sc.Over))
		for _, ov := range sc.Over {
			// A verbatim line leaves nothing quotable in the log: TeX traces
			// the box and not its characters. Saying so beats printing `""`
			// and letting the reader hunt for a line that was never there.
			if ov.Text == "" {
				fmt.Fprintf(&w, "\n    %5.1fpt  (no quotable text — typically a code block, see above)", ov.Pt)
				continue
			}
			fmt.Fprintf(&w, "\n    %5.1fpt  %q", ov.Pt, ov.Text)
		}
		rep.Warnings = append(rep.Warnings, w.String())
	}
	return nil
}

// pagesOverError stops a PDF with a page whose content runs off the paper:
// it prints cut at the foot, and the text below it is in the file, where a
// search finds it, but on no page anyone can read.
func pagesOverError(over []pageOver) error {
	var lines []string
	for _, o := range over {
		lines = append(lines, fmt.Sprintf("page %s: %.0f mm past the foot of the paper", o.Page, o.Pt*mmPerPt))
	}
	return fmt.Errorf(`%d page(s) where LaTeX set more than the page holds, so the rest prints off
the paper — cut at the foot, and only the log knew:
  %s
This is mdbrand's to fix, not the document's: please report it, with the
document, at https://github.com/carlosprados/mdbrand/issues. Meanwhile moving
the figure or the table near that page elsewhere usually avoids it`,
		len(lines), strings.Join(lines, "\n  "))
}

// keepTallError stops a kept block taller than a page: it has to break, and
// where is a choice the author should make rather than TeX.
func keepTallError(sc scan) error {
	var lines []string
	for _, k := range sc.KeepTall {
		name := sc.KeepNames[k.N]
		if name == "" {
			name = "block " + k.N
		}
		lines = append(lines, fmt.Sprintf("%q: %.0f mm, where a page holds %.0f mm",
			ellipsize(name, 50), k.HeightPt*mmPerPt, k.PagePt*mmPerPt))
	}
	return fmt.Errorf(`%d ::: {.keep} block(s) taller than a page, which cannot be kept off a
page break:
  %s
Split each into blocks that fit, keeping together what must be read together,
or drop {.keep} from it and let it break where it falls`,
		len(lines), strings.Join(lines, "\n  "))
}

// judgeHeader weighs a header taller than its box. fancyhdr 4 grows the box
// downwards into headsep, the gap above the text: past it, the logo prints
// across the first lines of every page; short of it, the header only sits
// closer to the text than the bundle drew it.
func judgeHeader(sc scan, rep *Report) error {
	if sc.HeadShortPt <= 0 {
		return nil
	}
	if sc.HeadShortPt > sc.HeadSepPt {
		return fmt.Errorf(`the running header is %.1fpt taller than its box, past the %.0fpt gap above
the text, so its logo prints across the first lines of every page — and only
the XeLaTeX log knew. Raise page.headheight by at least %.0fpt in the brand
bundle, or lower page.logo_width_header so the mark is shorter. mdbrand sizes
the box from the logo itself when it can read its size: SVG and PNG always,
a PDF only when its page size is not compressed out of reach`,
			sc.HeadShortPt, sc.HeadSepPt, math.Ceil(sc.HeadShortPt))
	}
	rep.Warnings = append(rep.Warnings, fmt.Sprintf(
		"the running header is %.1fpt taller than its box, and sits that much closer to the text: raise page.headheight by %.0fpt in the brand bundle",
		sc.HeadShortPt, math.Ceil(sc.HeadShortPt)))
	return nil
}

// headSepPt is the gap between the header and the text, in points.
func headSepPt(b *brand.Brand) float64 {
	mm, err := tex.ParseLenMM(b.Page.HeadSep)
	if err != nil {
		return 0
	}
	return mm / mmPerPt
}

// fallback decides which characters go to fonts.fallback: those the document
// uses, the body face lacks and the fallback face has. It compares fontconfig's
// coverage of the two faces with the text before xelatex runs, so nothing is
// redirected on a guess — and a character neither face has is left for the
// missing-glyph check to stop, which is the point of that check.
func fallback(b *brand.Brand, body string, m doc.Meta) (string, []tex.FallbackChar, error) {
	if b.Fonts.Fallback == "" {
		return "", nil, nil
	}
	fb, ok := brand.FontCharset(b.Fonts.Fallback)
	if !ok {
		return "", nil, exit.AsEnvironment(fmt.Errorf(`the %s bundle names %q as fonts.fallback, and fontconfig cannot find it.
Install it, or remove fonts.fallback and let the missing-glyph check name the
characters the body face lacks`, b.Name, b.Fonts.Fallback))
	}
	bodyCov, ok := brand.FontCharset(b.Fonts.Body)
	if !ok {
		// The body face is absent: the build either stops over that or sets in
		// Latin Modern, whose coverage is not the one we would be comparing.
		return "", nil, nil
	}
	display, plain := m.Printed()
	text := strings.Join(append(append([]string{body, b.Footer}, display...), plain...), "\n")
	rs := brand.FallbackRunes(text, bodyCov, fb)
	if len(rs) == 0 {
		return "", nil, nil
	}
	return b.Fonts.Fallback, tex.FallbackChars(rs), nil
}

// pictures are the raster pictures the document places: those its body
// links, and the cover's.
func (p *prepared) pictures() []string {
	if p.cover == "" {
		return p.d.Refs
	}
	return append(slices.Clip(p.d.Refs), p.cover)
}

// prepareCover lands the cover picture in the work directory, where xelatex
// looks for it; "" when there is none.
func prepareCover(src, work string) (string, error) {
	if src == "" {
		return "", nil
	}
	name := "cover-image" + strings.ToLower(filepath.Ext(src))
	return name, copyFile(src, filepath.Join(work, name))
}

func prepareLogo(b *brand.Brand, work string) (string, error) {
	return prepareLogoFile(b, work, b.LogoPath(), "logo")
}

func prepareLogoSecondary(b *brand.Brand, work string) (string, error) {
	return prepareLogoFile(b, work, b.LogoSecondaryPath(), "logo-secondary")
}

// prepareLogoFile lands one logo in the work directory under `stem`, converting
// SVG to PDF on the way. Each logo needs its own stem: writing both to logo.pdf
// left the cover showing the same mark twice.
func prepareLogoFile(b *brand.Brand, work, src, stem string) (string, error) {
	if src == "" {
		return "", nil
	}
	switch strings.ToLower(filepath.Ext(src)) {
	case ".pdf":
		return stem + ".pdf", copyFile(src, filepath.Join(work, stem+".pdf"))
	case ".png":
		return stem + ".png", copyFile(src, filepath.Join(work, stem+".png"))
	case ".jpg", ".jpeg":
		// slides.art alone: brand validation refuses a JPEG mark.
		return stem + ".jpg", copyFile(src, filepath.Join(work, stem+".jpg"))
	case ".svg":
		// rsvg-convert runs with the work directory as its cwd, so it is given
		// the bare name: handing it the joined path made `--work ./out` write to
		// out/out/ and fail, because the path was resolved twice.
		if err := fig.RefuseMasksIn(src, "logo "+filepath.Base(src)); err != nil {
			return "", err
		}
		out := filepath.Join(work, stem+".pdf")
		if err := run.Quiet(work, "rsvg-convert", "-f", "pdf", "-o", stem+".pdf", src); err != nil {
			return "", err
		}
		st, err := os.Stat(out)
		if err != nil {
			return "", err
		}
		// A wrapper SVG whose content sits outside the viewBox, or one using the
		// invalid data:img/ MIME type, converts to an empty page without a word
		// of complaint. Size is the cheap tell.
		if st.Size() < 400 {
			return "", fmt.Errorf(`%s converted to an empty PDF (%d bytes).
  The usual causes: the artwork sits outside the SVG viewBox, or the embedded
  raster uses the invalid MIME type data:img/... instead of data:image/...
  Diagnose with: mdbrand brand validate %s`, filepath.Base(src), st.Size(), b.Name)
		}
		return stem + ".pdf", nil
	default:
		return "", fmt.Errorf("logo %s: unsupported format", filepath.Base(src))
	}
}

var (
	missingRe = regexp.MustCompile(`Missing character: There is no (.+?) \(U\+([0-9A-Fa-f]+)\) in font ([^!]+)!`)
	overRe    = regexp.MustCompile(`Overfull \\hbox \(([0-9.]+)pt too wide\)`)
	// The font XeLaTeX was in when it printed the offending line, e.g.
	// `\TU/Inter(2)/b/n/10 `. The trailing space belongs to the run — it is what
	// terminates the font name — so it goes with it; the space *before* the run
	// is real text and stays. Segments may not contain a space, which keeps the
	// pattern off a path like cli_config/rule_generator.py sitting in the text.
	fontRunRe = regexp.MustCompile(`\\[A-Za-z0-9]+(?:/[^/\s]+){3}/[0-9.]+ ?`)
	// The belt to tex.HeaderHeightMM's braces. If anything still puts more in
	// the running header than its box can hold — a logo whose size could not be
	// measured, a headheight declared taller than this code can foresee — the
	// mark prints across the first line of every page, and fancyhdr says so
	// only here.
	// fancyhdr 4 says "too small (22.0pt): … Make it at least 186.1pt", with
	// the continuation on the next line; before 4, "(14.5pt too short)". The
	// check matched only the old form and never fired on a current TeX Live.
	headRe  = regexp.MustCompile(`\\headheight is too small \(([0-9.]+)pt(?: too short\)|\):\s*\(fancyhdr\)\s+Make it at least ([0-9.]+)pt)`)
	pagesRe = regexp.MustCompile(`Output written on .*? \((\d+) pages?`)
	// What the preamble's code-block fitter reports when even \footnotesize
	// leaves the block past the measure. LaTeX is the only place that can count
	// the columns, because only it knows the mono face the brand ended up with.
	codeRe = regexp.MustCompile(`MDBRAND-CODE-TOOWIDE cols=(\d+) fits=(\d+)`)
	// What the preamble reports when the footer's confidentiality label would
	// reach the centred page number: fancyhdr overprints the two without a word.
	confRe = regexp.MustCompile(`MDBRAND-CONFIDENTIAL-TOOWIDE over=([0-9.]+)pt`)
	// And when the running title would run under the header's logo.
	titleRe = regexp.MustCompile(`MDBRAND-TITLE-TOOWIDE over=([0-9.]+)pt`)
	// And when the cover's title block leaves its picture too little height.
	coverRe = regexp.MustCompile(`MDBRAND-COVER-TOOSMALL room=([-0-9.]+)pt`)
	// And, on a deck, when the footer's text would push the slide number off.
	footRe = regexp.MustCompile(`MDBRAND-FOOT-TOOWIDE over=([0-9.]+)pt`)
	// A slide whose content runs past the bottom of its frame. beamer prints
	// the rest over the footer, or off the page, and says so only here. The
	// line is the frame's \end{frame} in the .tex, fragile frames included.
	frameRe = regexp.MustCompile(`Overfull \\vbox \(([0-9.]+)pt too high\) detected at line (\d+)`)
	// A style the face does not have, set in the one it does: Dosis has no
	// italic, so *emphasis* printed upright, and NFSS says so only here.
	shapeRe = regexp.MustCompile("LaTeX Font Warning: Font shape `([^']+)' undefined\\s*\\(Font\\)\\s+using `([^']+)' instead")
	// A \ref or \cite written in raw LaTeX to a label or key nothing defines:
	// it prints "??" or "[?]", and the last pass's log is the only witness.
	// Links in Markdown are checked before this, by spans.lua.
	undefRe = regexp.MustCompile("(Reference|Citation|Hyper reference) `([^']+)' on page \\S+\\s+undefined")
	// The preamble's report of a table row cut at the foot of a page.
	tallRowRe  = regexp.MustCompile(`MDBRAND-ROW-TOOTALL (\S+)`)
	pageOverRe = regexp.MustCompile(`Overfull \\vbox \(([0-9.]+)pt too high\) has occurred while \\output is active`)
	shippedRe  = regexp.MustCompile(`\[(\d+)`)
	keepTallRe = regexp.MustCompile(`MDBRAND-KEEP-TOOTALL (\d+) ([\d.]+)pt ([\d.]+)pt`)
	// fontspec's family names carry an instance counter: Dosis(0).
	instanceRe = regexp.MustCompile(`\(\d+\)$`)
)

// lostStyles says which styles a substitution threw away, from NFSS's
// encoding/family/series/shape: m/it set as m/n lost the italic. A swap that
// keeps the style — bx for b, sl for it — is a different cut of the same
// thing, not a defect.
func lostStyles(want, got string) (family string, lost []string) {
	w, g := strings.Split(want, "/"), strings.Split(got, "/")
	if len(w) != 4 || len(g) != 4 {
		return "", nil
	}
	family = instanceRe.ReplaceAllString(w[1], "")
	slanted := func(shape string) bool { return strings.Contains(shape, "it") || strings.Contains(shape, "sl") }
	if strings.Contains(w[2], "b") && !strings.Contains(g[2], "b") {
		lost = append(lost, "bold")
	}
	if slanted(w[3]) && !slanted(g[3]) {
		lost = append(lost, "italic")
	}
	if strings.Contains(w[3], "sc") && !strings.Contains(g[3], "sc") {
		lost = append(lost, "small caps")
	}
	return family, lost
}

// frameOver is one slide that does not fit: by how much, and where its frame
// ends in the .tex, which is how its title is found.
type frameOver struct {
	Pt   float64
	Line int
}

// overfull is one line the measure could not hold: how far past it went, and
// enough of its text to find it in the Markdown. The count on its own is a
// smell detector and sends the reader to grep the log; the quote is a
// diagnosis, in the same spirit as naming the character and font of a hole.
type overfull struct {
	Pt   float64
	Text string
}

// wideCode is a code block the fitter could not bring inside the measure: what
// it has, and what would have fitted. Both counts are needed — "shorten it" is
// advice, "shorten it by nine columns" is an instruction.
type wideCode struct {
	Cols int
	Fits int
}

// pageOver is a page TeX filled past its height while shipping it out: what
// does not fit prints off the paper, and nothing else says so.
type pageOver struct {
	Page string
	Pt   float64
}

// keepTall is a ::: {.keep} block taller than the page's text, which cannot
// be kept off a page break.
type keepTall struct {
	N                string
	HeightPt, PagePt float64
}

// scan is what a xelatex log is worth reading for.
type scan struct {
	Holes       []string
	Shapes      []string // "Dosis: italic", one per family and style lost
	Undefined   []string // `\ref{tab:x}`, one per label or key never defined
	TallRows    []string // pages where a table row ran past the foot
	KeepTall    []keepTall
	PagesOver   []pageOver        // pages whose content ran past the paper
	KeepNames   map[string]string // a kept block's name by number, from pandoc's stderr
	Over        []overfull
	Wide        []wideCode
	Pages       int
	HeadShortPt float64
	HeadSepPt   float64 // set from the bundle, not the log: the room the header may take
	ConfOverPt  float64
	TitleOverPt float64
	CoverRoomPt float64 // set only when the cover picture got too little room
	Frames      []frameOver
	SlideWide   []slideOver // a deck's lines too wide, by slide
	FootOverPt  float64
}

// warnIf records w unless it is empty.
func (r *Report) warnIf(w string) {
	if w != "" {
		r.Warnings = append(r.Warnings, w)
	}
}

// babelMissing is the warning for a lang TeX has no babel files for. babel
// then loads "nil" and says so only in the log: a German report built at
// exit 0 with no hyphenation patterns, and its captions in English until
// mdbrand set them. The text is right, so a document that built still does.
func babelMissing(log, lang string) string {
	if lang == "" || !babelLacks(log) {
		return ""
	}
	base, _, _ := strings.Cut(strings.ToLower(strings.ReplaceAll(lang, "_", "-")), "-")
	pkg := map[string]string{"de": "german", "fr": "french", "it": "italian", "pt": "portuguese",
		"nl": "european", "ca": "spanish", "es": "spanish", "en": "english"}[base]
	install := "the TeX Live language collection for it"
	if pkg != "" {
		install = "texlive-lang-" + pkg + " (tlmgr: collection-lang" + pkg + ")"
	}
	return fmt.Sprintf("XeLaTeX has no hyphenation patterns for lang %q, so nothing was hyphenated: install %s, or build with --engine typst", lang, install)
}

// babelLangFileRe is a language babel read: a language's .ldf from its own
// package (nil.ldf sits in babel's) or a locale's .ini.
var babelLangFileRe = regexp.MustCompile(`/babel-[a-z]+/[a-z]+\.ldf|/locale/[a-z-]+/babel-[a-zA-Z-]+\.ini`)

// babelLacks reports a language babel could not hyphenate: patterns it says
// were not preloaded, or "nil" and no language after it. pandoc 3.1 loads
// nil first and imports the language with \babelprovide, so nil alone is
// no sign: a CI log said it for English and Spanish both. Ubuntu's babel
// 24.1 reads the import from locale/es/babel-spanish.tex, no .ini in its
// path, so babel's own "Importing data for" counts as a language read.
func babelLacks(log string) bool {
	if strings.Contains(log, "No hyphenation patterns were preloaded for") {
		return true
	}
	// TeX breaks the log's lines at 79 characters, paths included.
	return strings.Contains(log, "I'll load 'nil'") && !strings.Contains(log, "Package babel Info: Importing data for") &&
		!babelLangFileRe.MatchString(strings.ReplaceAll(log, "\n", ""))
}

// scanLog pulls the things that matter out of a xelatex log.
func scanLog(log string) scan {
	var (
		holes       []string
		over        []overfull
		wide        []wideCode
		pages       int
		headShortPt float64
	)
	seen := map[string]bool{}
	for _, m := range missingRe.FindAllStringSubmatch(log, -1) {
		// A variation selector (U+FE00-FE0F) is not a hole: it has no glyph by
		// design. U+FE0F is the invisible "draw as emoji" that follows ⚠ in ⚠️,
		// and printing nothing for it is exactly right — stopping the build over
		// it would make every emoji-styled warning sign a false alarm.
		if cp, err := strconv.ParseUint(m[2], 16, 32); err == nil && cp >= 0xFE00 && cp <= 0xFE0F {
			continue
		}
		// The log names the font with its whole OpenType feature string
		// appended; the family is the only part a reader needs.
		font := strings.TrimSpace(m[3])
		if i := strings.IndexByte(font, '/'); i > 0 {
			font = font[:i]
		}
		key := fmt.Sprintf("%s (U+%s) missing from %s", m[1], strings.ToUpper(m[2]), font)
		if !seen[key] {
			seen[key] = true
			holes = append(holes, key)
		}
	}
	sort.Strings(holes)
	var shapes []string
	for _, m := range shapeRe.FindAllStringSubmatch(log, -1) {
		family, lost := lostStyles(m[1], m[2])
		for _, style := range lost {
			key := family + ": " + style
			if !seen[key] {
				seen[key] = true
				shapes = append(shapes, key)
			}
		}
	}
	sort.Strings(shapes)
	var undefined []string
	for _, m := range undefRe.FindAllStringSubmatch(log, -1) {
		cmd := map[string]string{"Reference": `\ref`, "Citation": `\cite`, "Hyper reference": `\hyperref`}[m[1]]
		key := cmd + "{" + m[2] + "}"
		if !seen[key] {
			seen[key] = true
			undefined = append(undefined, key)
		}
	}
	var tallRows []string
	for _, m := range tallRowRe.FindAllStringSubmatch(log, -1) {
		if !seen["row "+m[1]] {
			seen["row "+m[1]] = true
			tallRows = append(tallRows, m[1])
		}
	}
	lines := strings.Split(log, "\n")
	for i, ln := range lines {
		m := overRe.FindStringSubmatch(ln)
		if m == nil {
			continue
		}
		// Under 5pt the measure is a matter of taste, not a defect.
		if v, err := strconv.ParseFloat(m[1], 64); err == nil && v > 5 {
			over = append(over, overfull{Pt: v, Text: offendingText(lines[i+1:])})
		}
	}
	for _, m := range codeRe.FindAllStringSubmatch(log, -1) {
		cols, _ := strconv.Atoi(m[1])
		fits, _ := strconv.Atoi(m[2])
		wide = append(wide, wideCode{Cols: cols, Fits: fits})
	}
	if m := pagesRe.FindStringSubmatch(log); m != nil {
		pages, _ = strconv.Atoi(m[1])
	}
	// The largest shortfall: the log repeats the warning once per page.
	for _, m := range headRe.FindAllStringSubmatch(log, -1) {
		v, _ := strconv.ParseFloat(m[1], 64)
		if m[2] != "" {
			least, _ := strconv.ParseFloat(m[2], 64)
			v = least - v
		}
		headShortPt = max(headShortPt, v)
	}
	var confOverPt float64
	if m := confRe.FindStringSubmatch(log); m != nil {
		confOverPt, _ = strconv.ParseFloat(m[1], 64)
	}
	var titleOverPt float64
	if m := titleRe.FindStringSubmatch(log); m != nil {
		titleOverPt, _ = strconv.ParseFloat(m[1], 64)
	}
	var coverRoomPt float64
	if m := coverRe.FindStringSubmatch(log); m != nil {
		coverRoomPt, _ = strconv.ParseFloat(m[1], 64)
		coverRoomPt = max(coverRoomPt, 0.01) // a room of 0pt or less is still a report
	}
	var footOverPt float64
	if m := footRe.FindStringSubmatch(log); m != nil {
		footOverPt, _ = strconv.ParseFloat(m[1], 64)
	}
	var frames []frameOver
	for _, m := range frameRe.FindAllStringSubmatch(log, -1) {
		pt, _ := strconv.ParseFloat(m[1], 64)
		line, _ := strconv.Atoi(m[2])
		frames = append(frames, frameOver{Pt: pt, Line: line})
	}
	return scan{Holes: holes, Shapes: shapes, Undefined: undefined, TallRows: tallRows, Over: over, Wide: wide, Pages: pages, HeadShortPt: headShortPt,
		ConfOverPt: confOverPt, TitleOverPt: titleOverPt, CoverRoomPt: coverRoomPt, Frames: frames, SlideWide: slideOverflows(lines), FootOverPt: footOverPt,
		KeepTall: keepTallBlocks(log), PagesOver: pagesOver(log)}
}

// pagesOver reads each page TeX overfilled in its output routine. The
// warning comes before the page's [N] in the log, so the page is the next
// one shipped. A slide is judged by its frame instead (frameRe).
func pagesOver(log string) []pageOver {
	var out []pageOver
	for _, loc := range pageOverRe.FindAllStringSubmatchIndex(log, -1) {
		pt, _ := strconv.ParseFloat(log[loc[2]:loc[3]], 64)
		if pt <= frameSlackPt {
			continue
		}
		page := "?"
		if m := shippedRe.FindStringSubmatch(log[loc[1]:]); m != nil {
			page = m[1]
		}
		out = append(out, pageOver{Page: page, Pt: pt})
	}
	return out
}

// keepTallBlocks reads the kept blocks spans.lua's macro found taller than
// the text height.
func keepTallBlocks(log string) []keepTall {
	var out []keepTall
	for _, m := range keepTallRe.FindAllStringSubmatch(log, -1) {
		h, _ := strconv.ParseFloat(m[2], 64)
		page, _ := strconv.ParseFloat(m[3], 64)
		out = append(out, keepTall{N: m[1], HeightPt: h, PagePt: page})
	}
	return out
}

// offendingText reassembles the line XeLaTeX prints just below an Overfull
// warning and reduces it to something quotable.
//
// The log is hard-wrapped at 79 columns with nothing inserted at the break, and
// it wraps mid-word and even mid-font-name, so the continuation lines are
// joined with no separator before anything else is done to them. Splitting the
// other way round would leave half a font name in the quote.
func offendingText(rest []string) string {
	var raw strings.Builder
	for _, ln := range rest {
		// The content block ends at the paragraph's closing box marker or at
		// the blank line after it.
		if t := strings.TrimSpace(ln); t == "" || t == "[]" {
			break
		}
		raw.WriteString(ln)
		if raw.Len() > 400 { // far more than will ever be shown
			break
		}
	}
	s := fontRunRe.ReplaceAllString(raw.String(), "")
	// Box markers, not text. A literal "[]" in the document loses its brackets
	// in the quote, which is a fair price for not quoting TeX's plumbing.
	s = strings.ReplaceAll(s, "[]", "")
	s = strings.Join(strings.Fields(s), " ")
	return ellipsize(s, 60)
}

// ellipsize cuts to at most n runes, preferring a word boundary in the second
// half so the quote ends on something readable.
func ellipsize(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	cut := string(r[:n])
	if i := strings.LastIndexByte(cut, ' '); i > len(cut)/2 {
		cut = cut[:i]
	}
	return strings.TrimRight(cut, " ") + "…"
}
