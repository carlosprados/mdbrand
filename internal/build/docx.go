package build

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/carlosprados/mdbrand/internal/brand"
	"github.com/carlosprados/mdbrand/internal/doc"
	"github.com/carlosprados/mdbrand/internal/docx"
	"github.com/carlosprados/mdbrand/internal/fig"
	"github.com/carlosprados/mdbrand/internal/imgsize"
	"github.com/carlosprados/mdbrand/internal/mdtext"
	"github.com/carlosprados/mdbrand/internal/run"
	"github.com/carlosprados/mdbrand/internal/tex"
)

// dpi is the resolution a figure is rasterised at for a .docx: print quality
// at the size it is placed, which the sizing already settled.
const dpi = 300

// renderDOCX writes a prepared document as a .docx: the brand as a reference
// document, the cover or letterhead as OOXML, figures as PNG at their placed
// size, and Repair's fixes over what pandoc writes.
func renderDOCX(p *prepared, out string, inputs *[]string) error {
	o, d, b, work, rep := p.o, p.d, p.b, p.work, p.rep
	look, err := docxLook(p)
	if err != nil {
		return err
	}

	if n, room := utf8.RuneCountInString(look.Confidential), look.ConfidentialRoom(); n > room && !p.pdfToo {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf(
			"mdbrand.confidential has %d characters; the .docx footer fits about %d beside the page number. "+
				"That is an estimate, since Word sets it in the reader's fonts: shorten the label, or build the PDF too, which measures it", n, room))
	}

	body := p.body
	if pic := pdfPictureRe.FindStringSubmatch(body); pic != nil {
		return fmt.Errorf(`%s: the picture %s is a PDF, and a .docx cannot hold one.
Export it as SVG, which mdbrand sizes like a figure, or as PNG`, o.Input, pic[1])
	}
	for i, f := range p.figs {
		res := p.results[i]
		png := fmt.Sprintf("fig%02d.png", f.Index)
		px := strconv.Itoa(int(res.WidthMM/25.4*dpi + 0.5))
		if err := run.Quiet(work, "rsvg-convert", "-w", px, "-o", png, res.SVG); err != nil {
			return err
		}
		body = strings.Replace(body, f.Placeholder,
			res.Picture(png, res.WidthMM), 1)
	}

	meta := docx.Meta{
		Title: d.Meta.Title, Subtitle: d.Meta.Subtitle, Author: d.Meta.AuthorString(), Date: d.Meta.Date,
		Reference: d.Meta.Options.Reference, Confidential: d.Meta.Options.Confidential, BrandFooter: b.Footer,
		To: d.Meta.Options.To, Place: d.Meta.Options.Place,
		Greeting: d.Meta.Options.Greeting, Signature: d.Meta.Options.Signature,
		TOC: d.Meta.HasTOC(), TOCDepth: d.Meta.TOCDepth, Lang: d.Meta.Lang,
	}
	if err := docxCover(p, &meta); err != nil {
		return err
	}
	thesis := p.style == tex.Thesis
	body = docxThesis(p, &meta, look, body)
	if err := plainFront(work, &meta, &look); err != nil {
		return err
	}
	if err := docxLogos(p, &meta, &look); err != nil {
		return err
	}
	display, plain := d.Meta.Printed()
	display = append(display, b.Footer, b.Thesis.University, b.Thesis.Centre)
	unchecked, err := officeGlyphs(officeFaces{look.Body, look.Display, look.Mono}, ".docx", body, display, plain, o.AllowHoles)
	if err != nil {
		return err
	}
	for _, face := range unchecked {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf(
			"%s is not installed here, so the .docx's characters were not checked against it", face))
	}

	before, after := docx.Front(p.style, meta, look)
	stem := workStem(o.Input)
	mdName := stem + ".docx.md"
	front, abstract, err := doc.LiftAbstract(d.FrontMatter)
	if err != nil {
		return fmt.Errorf("%s: %w", o.Input, err)
	}
	var md strings.Builder
	if front != "" {
		md.WriteString("---\n" + front + "\n---\n\n")
	}
	if abstract != "" {
		before += "\n\n::: {custom-style=\"Abstract Title\"}\n" + docx.LabelsFor(d.Meta.Lang).Abstract +
			"\n:::\n\n::: {custom-style=\"Abstract\"}\n" + abstract + "\n:::\n\n"
	}
	md.WriteString(before + body + "\n\n" + after)
	if err := os.WriteFile(filepath.Join(work, mdName), []byte(md.String()), 0o644); err != nil {
		return err
	}

	// pandoc's own reference document, rewritten in the brand.
	if err := run.Quiet(work, "pandoc", "-o", "pandoc-reference.docx", "--print-default-data-file", "reference.docx"); err != nil {
		return err
	}
	base, err := os.ReadFile(filepath.Join(work, "pandoc-reference.docx"))
	if err != nil {
		return err
	}
	ref, err := docx.Reference(base, look)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(work, "reference.docx"), ref, 0o644); err != nil {
		return err
	}

	filter, err := writeSpanFilter(work, b)
	if err != nil {
		return err
	}
	args := []string{
		mdName, "-o", stem + ".pandoc.docx", filter,
		"--reference-doc=reference.docx",
		resourcePath(work, o.Input),
		// The table of contents is the cover's to place, after the cover.
		"-M", "toc=false",
	}
	if args, err = numberingArgs(p, args, false); err != nil {
		return err
	}
	cites, err := citeArgs(d, o.Input, inputs)
	if err != nil {
		return err
	}
	args = append(args, cites...)
	o.logf("  pandoc %s", mdName)
	pandocOut, err := run.Cmd(work, "pandoc", args...)
	if err != nil {
		return err
	}
	if err := reflowProblems(d.Meta, pandocOut, p.xref); err != nil {
		return err
	}
	if err := filterProblems(pandocOut, b); err != nil {
		return err
	}
	if err := pandocWarnings(pandocOut, ".docx", rep); err != nil {
		return err
	}
	if !p.pdfToo {
		// Built beside the PDF, the PDF has already said it.
		if err := accentContrast(b, pandocOut, false, rep); err != nil {
			return err
		}
	}

	raw, err := os.ReadFile(filepath.Join(work, stem+".pandoc.docx"))
	if err != nil {
		return err
	}
	fixed, warns, err := docx.Repair(raw, docx.Fix{
		Look: look, Labels: docx.LabelsFor(d.Meta.Lang), TOC: meta.TOC || thesis, Numbered: p.xref, KeepRows: tex.TableKeep,
	})
	if err != nil {
		return err
	}
	rep.Warnings = append(rep.Warnings, warns...)
	built := filepath.Join(work, stem+".docx")
	if err := os.WriteFile(built, fixed, 0o644); err != nil {
		return err
	}
	rep.Outputs = append(rep.Outputs, Output{Format: "docx", Path: out, built: built})
	return nil
}

// docxLogos readies the logos the cover and the header draw. A thesis's
// .docx draws none — its escudos are the PDF's fixed pages' — so a bundle
// whose escudo is a PDF, which a .docx cannot hold, still builds one.
func docxLogos(p *prepared, meta *docx.Meta, look *docx.Look) error {
	if p.style == tex.Thesis {
		return nil
	}
	var err error
	if meta.Logo, err = docxLogoFile(p.b.LogoPath(), p.work, "docx-logo"); err != nil {
		return err
	}
	if meta.LogoSecondary, err = docxLogoFile(p.b.LogoSecondaryPath(), p.work, "docx-logo-secondary"); err != nil {
		return err
	}
	// The .docx draws a logo at the width it can read, and one it could not
	// read came out 0 mm wide — no logo on the cover, and no word about it.
	if meta.LogoWMM, err = docxLength("page.logo_width_cover", p.b.Page.LogoWidthCover); err != nil {
		return err
	}
	if meta.LogoSecondaryWMM, err = docxLength("page.logo_width_cover_secondary", p.b.Page.LogoWidthCoverSecondary); err != nil {
		return err
	}
	if meta.Logo != "" {
		if look.Logo, err = os.ReadFile(filepath.Join(p.work, meta.Logo)); err != nil {
			return err
		}
		look.LogoAspect, _ = imgsize.Aspect(filepath.Join(p.work, meta.Logo))
	}
	return nil
}

// docxThesis readies a thesis's .docx: the portada's data as its title
// block, and the body in the template's order with Word's contents where the
// PDF's are. Any other document's body comes back as it was.
func docxThesis(p *prepared, meta *docx.Meta, look docx.Look, body string) string {
	if p.style != tex.Thesis {
		return body
	}
	meta.Thesis = thesisTitlePage(p.d, p.b)
	meta.TOC, meta.TOCDepth = false, thesisPages(p.d, p).TOCDepth
	p.rep.Warnings = append(p.rep.Warnings, "the .docx numbers its pages as Word does, from the title block: "+
		"the three fixed pages and the roman numbers of the front parts are the PDF's, and the page numbers to quote are the PDF's")
	return p.reflowThesis(body, docx.TOC(*meta, look))
}

var pdfPictureRe = regexp.MustCompile(`(?i)!\[[^\]]*\]\(<?([^)\s>]+\.pdf)>?`)

// docxLook is the brand in the terms a .docx needs.
func docxLook(p *prepared) (docx.Look, error) {
	b := p.b
	office, err := b.OfficeFonts()
	if err != nil {
		return docx.Look{}, err
	}
	margin, err := tex.ParseLenMM(b.Page.Margin)
	if err != nil {
		return docx.Look{}, err
	}
	header, err := tex.ParseLenMM(b.Page.LogoWidthHeader)
	if err != nil {
		return docx.Look{}, err
	}
	return docx.Look{
		Body: office.Body, Display: office.Display, Mono: office.Mono,
		Primary: b.Colors.Primary, Text: b.Colors.Text, Rule: b.Colors.Rule, Link: b.Colors.Link, Accent: b.Colors.Accent,
		Named:    b.Colors.Named,
		PaperWMM: tex.PaperWidthMM(b.Page.PaperSize), PaperHMM: tex.PaperHeightMM(b.Page.PaperSize),
		MarginMM: margin, LineStretch: b.Page.LineStretch,
		LogoHeaderWMM: header, RunningTitle: p.d.Meta.RunningTitle(), Confidential: p.d.Meta.Options.Confidential,
		Layout: p.style, NumberFromCover: p.style == "report",
	}, nil
}

// docxLogoFile lands a logo in the work directory as PNG, the one format every
// .docx reader shows. A PDF logo cannot go in: Word does not draw PDF.
// docxCoverHeightMM is the most height the .docx gives its cover picture.
// Word sets the cover in the reader's fonts, so the room the title leaves
// cannot be measured as the PDF measures it: this leaves room for a title of
// two lines and a subtitle of two under the tallest logo bundles carry.
const docxCoverHeightMM = 110

// docxCover lands the cover picture beside the .docx's Markdown and sizes it
// as the PDF does, inside the measure and a height it can only estimate.
func docxCover(p *prepared, meta *docx.Meta) error {
	if p.cover == "" {
		return nil
	}
	f, err := os.Open(p.cover)
	if err != nil {
		return err
	}
	cfg, _, err := image.DecodeConfig(f)
	_ = f.Close() // read-only: nothing to lose
	if err != nil {
		return fmt.Errorf("mdbrand.cover.image: %w", err)
	}
	maxW, err := tex.TextWidthMM(p.b)
	if err != nil {
		return err
	}
	aspect := float64(cfg.Width) / float64(cfg.Height)
	w, h := maxW, maxW/aspect
	if h > docxCoverHeightMM {
		w, h = docxCoverHeightMM*aspect, docxCoverHeightMM
	}
	name := "docx-cover" + strings.ToLower(filepath.Ext(p.cover))
	if err := copyFile(p.cover, filepath.Join(p.work, name)); err != nil {
		return err
	}
	meta.Cover, meta.CoverWMM, meta.CoverHMM = name, w, h
	meta.CoverCredit = p.d.Meta.Options.Cover.Credit
	return nil
}

func docxLogoFile(src, work, stem string) (string, error) {
	if src == "" {
		return "", nil
	}
	name := stem + ".png"
	switch strings.ToLower(filepath.Ext(src)) {
	case ".png":
		return name, copyFile(src, filepath.Join(work, name))
	case ".jpg", ".jpeg":
		// slides.art, a photograph: kept as a JPEG, since as a PNG it weighed
		// several times as much. pptx.Look names its media by its bytes.
		return stem + ".jpg", copyFile(src, filepath.Join(work, stem+".jpg"))
	case ".svg":
		if err := fig.RefuseMasksIn(src, "logo "+filepath.Base(src)); err != nil {
			return "", err
		}
		// Wide enough for the cover at print resolution.
		return name, run.Quiet(work, "rsvg-convert", "-w", "1200", "--keep-aspect-ratio", "-o", name, src)
	default:
		return "", fmt.Errorf(`logo %s: a .docx cannot hold a PDF. Give the bundle an SVG or PNG logo`, filepath.Base(src))
	}
}

// officeFaces are the faces an office document asks the reader's machine for.
type officeFaces struct{ Body, Display, Mono string }

// officeGlyphs is the missing-glyph check of a .docx or .pptx. The PDF's is
// read from XeLaTeX's log; an office file is set on the reader's machine, so the best this one
// can do is ask fontconfig whether the faces, installed here, cover the text
// each sets: the prose and a letter's greeting in the body face, the front
// matter the cover, letterhead, header and footer print in the display face,
// code in the mono face.
// A face that is not installed cannot be checked; it is returned, so the
// reader hears that rather than nothing.
func officeGlyphs(l officeFaces, product, body string, display, plain []string, allow bool) ([]string, error) {
	// Code is set in the mono face, and a face checked only against prose let
	// a ✓ in a code block print as a box. Mathematics is Word's own.
	var prose, code strings.Builder
	last := 0
	for _, sp := range mdtext.Protected(body) {
		prose.WriteString(body[last:sp[0]])
		if body[sp[0]] != '$' {
			code.WriteString(body[sp[0]:sp[1]] + "\n")
		}
		last = sp[1]
	}
	prose.WriteString(body[last:])
	var unchecked, found []string
	for _, set := range []struct{ face, role, text string }{
		{l.Body, "body", strings.Join(append([]string{prose.String()}, plain...), "\n")},
		{l.Display, "display", strings.Join(display, "\n")},
		{l.Mono, "mono", code.String()},
	} {
		if strings.TrimSpace(set.text) == "" {
			continue
		}
		cov, ok := brand.FontCharset(set.face)
		if !ok {
			if !slices.Contains(unchecked, set.face) {
				unchecked = append(unchecked, set.face)
			}
			continue
		}
		if holes := missingGlyphs(cov, set.text); len(holes) > 0 {
			found = append(found, fmt.Sprintf("%s, the %s's %s face (fonts.office.%s), has no glyph for %d character(s) it sets:\n  %s",
				set.face, product, set.role, set.role, len(holes), strings.Join(holes, "\n  ")))
		}
	}
	if len(found) == 0 || allow {
		return unchecked, nil
	}
	return unchecked, fmt.Errorf(`%s
Word or PowerPoint would print them in whatever face it finds, or as boxes. Fix the text, or
name a face that covers them; override with --allow-missing-glyphs`, strings.Join(found, "\n"))
}

// missingGlyphs lists the characters of text the face lacks, each once,
// leaving out ASCII, variation selectors and the no-break space.
func missingGlyphs(cov brand.Charset, text string) []string {
	seen := map[rune]bool{}
	var holes []string
	for _, r := range text {
		if r < 0x80 || seen[r] || (r >= 0xFE00 && r <= 0xFE0F) || r == '\u00a0' {
			continue
		}
		seen[r] = true
		if !cov.Has(r) {
			holes = append(holes, fmt.Sprintf("%c (U+%04X)", r, r))
		}
	}
	return holes
}

// docxLength reads a bundle length the .docx needs in millimetres; an empty
// one is a key the bundle leaves out.
func docxLength(key, v string) (float64, error) {
	if strings.TrimSpace(v) == "" {
		return 0, nil
	}
	mm, err := tex.ParseLenMM(v)
	if err != nil {
		return 0, fmt.Errorf("%s: %w — the .docx needs mm, cm, in or pt, which the PDF reads as well", key, err)
	}
	return mm, nil
}

// plainFront sets front matter Markdown as its text: the cover and header are
// built as OOXML here, and printed the asterisks of *Hamlet* as written.
func plainFront(work string, meta *docx.Meta, look *docx.Look) error {
	asText, err := inlineMarkdown(work, "plain", meta.Title, meta.Subtitle, meta.Author, meta.Date, look.RunningTitle, meta.CoverCredit)
	if err != nil {
		return err
	}
	for _, f := range []*string{&meta.Title, &meta.Subtitle, &meta.Author, &meta.Date, &look.RunningTitle, &meta.CoverCredit} {
		if t, ok := asText[*f]; ok {
			*f = t
		}
	}
	return nil
}
