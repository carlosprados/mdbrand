// Package tex turns a brand bundle plus a document's front matter into the
// three LaTeX fragments pandoc needs: a preamble, a front page and a closing
// block. The strings are escaped here, in Go, so the templates never have to
// guess whether a title contains an ampersand.
package tex

import (
	"embed"
	"fmt"
	"math"
	"strconv"
	"strings"
	"text/template"

	"github.com/carlosprados/mdbrand/internal/brand"
)

//go:embed templates/*.tmpl
var files embed.FS

// Styles are the document shapes mdbrand knows.
var Styles = []string{"report", "note", "letter", "slides", "thesis"}

// Slides is the style that is a deck rather than a page: beamer, not article.
const Slides = "slides"

// Thesis is the doctoral thesis as the UPM's template lays it out: the book
// class, three fixed pages, roman then arabic numbers.
const Thesis = "thesis"

// A deck is beamer's 16:9 frame, the shape every projector and screen now
// has. It is not the bundle's to change: the legibility band below is
// calibrated to it.
const (
	SlideWidthMM  = 160.0
	SlideHeightMM = 90.0
	// SlideMarginMM is the side margin, so the measure is 140mm.
	SlideMarginMM = 10.0
	// SlideFigureMaxHeightMM is what is left of the frame's height under a
	// title, above the footer and beside a caption. Measured: a 55mm figure
	// with both overflowed the frame by 4.5mm.
	SlideFigureMaxHeightMM = 48.0
	// NotesMarginMM is the margin of a speaker-notes page, which is a frame
	// of the deck's own size before pgfpages sets two to an A4 sheet.
	NotesMarginMM = 6.0
	// NotesHeightMM is the height a note may take: the frame's, less its
	// margins and the slide number above the note.
	NotesHeightMM = SlideHeightMM - 2*NotesMarginMM - 8
)

// FigureBox is the room a figure has in a style, and the brand as the figure
// sizing sees it there: on a slide the measure is the frame's, and the band
// and height are the slide's, never the page's.
func FigureBox(b *brand.Brand, style string) (*brand.Brand, Box, error) {
	if style != Slides {
		w, err := TextWidthMM(b)
		if err != nil {
			return nil, Box{}, err
		}
		m, _ := ParseLenMM(b.Page.Margin) // TextWidthMM has parsed it
		return b, Box{WidthMM: w, HeightMM: PaperHeightMM(b.Page.PaperSize) - 2*m}, nil
	}
	fb := *b
	fb.Diagrams.MinTextPt = b.Slides.Diagrams.MinTextPt
	fb.Diagrams.MaxTextPt = b.Slides.Diagrams.MaxTextPt
	fb.Diagrams.MaxHeightMM = SlideFigureMaxHeightMM
	return &fb, Box{WidthMM: SlideWidthMM - 2*SlideMarginMM}, nil
}

// Box is the room a figure has: the text measure, and on a page the text
// height, which geometry sets as the paper less a margin on each side. A
// slide's height is 0: the frame's own overflow check measures it.
type Box struct {
	WidthMM, HeightMM float64
}

// ValidStyle reports whether s is a known style.
func ValidStyle(s string) bool {
	for _, v := range Styles {
		if v == s {
			return true
		}
	}
	return false
}

// FallbackChar is one character set in the fallback face: the character, and
// its code point in hex for \char, because a definition that names the
// character itself would call itself once the character is active.
type FallbackChar struct {
	Char string
	Code string
}

// FallbackChars turns runes into the template's form.
func FallbackChars(rs []rune) []FallbackChar {
	out := make([]FallbackChar, 0, len(rs))
	for _, r := range rs {
		out = append(out, FallbackChar{Char: string(r), Code: fmt.Sprintf("%X", r)})
	}
	return out
}

// ThesisPages are the strings of a thesis's three fixed pages, the school's
// from the bundle and the rest from the document. EN sets them in English.
type ThesisPages struct {
	University, Centre, Programme, Degree, Year, Funding string
	Directors                                            []ThesisDirector
	EN                                                   bool
	TOCDepth                                             int
}

// ThesisDirector is one director as the pages print them.
type ThesisDirector struct {
	Name, Position, Institution string
	Co                          bool
}

// Data is what the templates see.
type Data struct {
	Brand *brand.Brand
	Style string

	LogoFile          string // basename inside the work dir; "" when there is none
	LogoSecondaryFile string // cover only; "" when the bundle declares none

	// CoverImageFile is the cover picture's basename inside the work dir,
	// and CoverCredit the line under it; "" when the cover has none.
	CoverImageFile string
	CoverCredit    string

	// Thesis is what style thesis prints on its three pages; nil otherwise.
	Thesis *ThesisPages

	CoverLogoWidth          string
	CoverLogoSecondaryWidth string
	HeaderLogoWidth         string

	TOC bool // toc: true; widens the table of contents' number boxes

	// FigureName and TableName are the captions' words in a language
	// beyond Spanish and English; "" for those two, whose .tex stays as it was.
	FigureName, TableName string

	DisplayFont       bool
	DisplayRegularDir string
	DisplayRegular    string
	DisplayBoldDir    string
	DisplayBold       string

	// Slides only.
	SlideLogoFile string // the mark on the title and section slides
	SlideArtFile  string // bled to their right edge; "" when there is none
	SlideMarginMM float64

	// Speaker notes only.
	NotesMarginMM float64
	NotesHeightMM float64
	NotesTotal    int // the deck's slides, covers included, as its footer counts them

	FallbackFont  string         // fonts.fallback; "" when there is nothing to redirect
	FallbackChars []FallbackChar // the characters redirected to it

	// Inline holds front matter strings written in Markdown, as LaTeX pandoc
	// made of them; Esc prints those and escapes every other string.
	Inline map[string]string

	HeaderTitle  string
	Title        string
	Subtitle     string
	Author       string
	Date         string
	Reference    string
	Confidential string

	Recipient      []string
	Place          string
	Greeting       string
	Signature      string
	SignatureLines []string
}

var funcs = template.FuncMap{"texEscape": Escape}

// Esc prints a front matter string: as the LaTeX its Markdown makes when it
// has any — title: "*Hamlet* and power" printed its asterisks on the cover and
// in the header — and escaped as plain text otherwise, byte for byte as before.
func (d *Data) Esc(s string) string {
	if t, ok := d.Inline[s]; ok {
		return t
	}
	return Escape(s)
}

// Escape makes a plain string safe inside LaTeX.
func Escape(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\textbackslash{}`)
		case '{', '}', '$', '&', '#', '%', '_':
			b.WriteByte('\\')
			b.WriteRune(r)
		case '~':
			b.WriteString(`\textasciitilde{}`)
		case '^':
			b.WriteString(`\textasciicircum{}`)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Render renders one embedded template by name ("preamble", "before", "after",
// "slides"), with the fragments in partials.tex.tmpl available to it.
func Render(name string, d *Data) (string, error) {
	t, err := template.New(name+".tex.tmpl").Funcs(funcs).ParseFS(files,
		"templates/"+name+".tex.tmpl", "templates/partials.tex.tmpl")
	if err != nil {
		return "", err
	}
	var out strings.Builder
	if err := t.Execute(&out, d); err != nil {
		return "", fmt.Errorf("template %s: %w", name, err)
	}
	return out.String(), nil
}

// ParseLenMM converts a LaTeX-ish length ("22mm", "2.2cm", "0.85in", "62pt")
// to millimetres.
func ParseLenMM(s string) (float64, error) {
	s = strings.TrimSpace(strings.ToLower(s))
	for unit, factor := range map[string]float64{
		"mm": 1, "cm": 10, "in": 25.4, "pt": 25.4 / 72.27, "bp": 25.4 / 72,
	} {
		if strings.HasSuffix(s, unit) {
			v, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(s, unit)), 64)
			if err != nil {
				return 0, fmt.Errorf("length %q: %w", s, err)
			}
			return v * factor, nil
		}
	}
	return 0, fmt.Errorf("length %q: no unit (use mm, cm, in or pt)", s)
}

// PaperWidthMM returns the paper width for the sizes pandoc accepts.
func PaperWidthMM(paper string) float64 {
	switch strings.ToLower(paper) {
	case "a4", "a4paper":
		return 210
	case "a5", "a5paper":
		return 148
	case "letter", "letterpaper":
		return 215.9
	case "legal", "legalpaper":
		return 215.9
	default:
		return 210
	}
}

// PaperHeightMM returns the paper height, for the same sizes.
func PaperHeightMM(paper string) float64 {
	switch strings.ToLower(paper) {
	case "a5", "a5paper":
		return 210
	case "letter", "letterpaper":
		return 279.4
	case "legal", "legalpaper":
		return 355.6
	default:
		return 297
	}
}

// TextWidthMM is the measure a figure has to fit into.
func TextWidthMM(b *brand.Brand) (float64, error) {
	m, err := ParseLenMM(b.Page.Margin)
	if err != nil {
		return 0, err
	}
	w := PaperWidthMM(b.Page.PaperSize) - 2*m
	if w <= 0 {
		return 0, fmt.Errorf("margin %s leaves no text width on %s", b.Page.Margin, b.Page.PaperSize)
	}
	return w, nil
}

// mmPerPt converts TeX points, the unit headheight and headsep are written in.
const mmPerPt = 25.4 / 72.272

// headSlackMM is the air left above and below the mark inside the header box.
// Without it fancyhdr reports "\headheight is too small (0.0pt too short)" on
// rounding alone, and that warning only exists in a log nobody reads.
const headSlackMM = 2 * mmPerPt

// headStrutMM is what fancyhdr adds below the mark: each part of the header
// ends in a \strut, 0.3 of the 10pt class's 12pt baselineskip, stretched by
// linestretch. Measured: a 7mm-tall logo at 1.125 asked for 23.92pt, and the
// box built to the logo plus slack alone came out 1.9pt short on every page.
func headStrutMM(b *brand.Brand) float64 {
	stretch := b.Page.LineStretch
	if stretch <= 0 {
		stretch = 1
	}
	return 0.3 * 12 * stretch * mmPerPt
}

// HeaderHeightMM settles the running header's box height, in millimetres.
//
// logoAspect is the header logo's height divided by its width, or 0 when the
// document carries no logo. This is the one piece of geometry that cannot be
// written down in advance: `logo_width_header` is a WIDTH, and what the header
// must reserve is a height. For the wide 4:1 marks most bundles carry the
// difference is invisible; for a square crest the mark is four times taller
// than the default box, overflows it, eats headsep whole and prints across the
// first line of body text on every page.
//
// So the rule is: an undeclared headheight is derived from the logo, and a
// declared one that cannot hold it fails the build naming both fixes.
func HeaderHeightMM(b *brand.Brand, logoAspect float64) (float64, error) {
	declared, err := ParseLenMM(b.Page.HeadHeight)
	if err != nil {
		return 0, fmt.Errorf("page.headheight: %w", err)
	}
	sep, err := ParseLenMM(b.Page.HeadSep)
	if err != nil {
		return 0, fmt.Errorf("page.headsep: %w", err)
	}
	margin, err := ParseLenMM(b.Page.Margin)
	if err != nil {
		return 0, fmt.Errorf("page.margin: %w", err)
	}

	var logoH float64
	if logoAspect > 0 {
		logoW, err := ParseLenMM(b.Page.LogoWidthHeader)
		if err != nil {
			return 0, fmt.Errorf("page.logo_width_header: %w", err)
		}
		logoH = logoW * logoAspect
	}

	need := logoH
	if logoH > 0 {
		need += headStrutMM(b) + headSlackMM
	}
	height := declared
	switch {
	case need <= declared:
		// Fits as declared, whoever chose the number.
	case b.Page.HeadHeightDeclared() && logoH+headSlackMM <= declared:
		// The author's number holds the mark itself and stays, as it always
		// has: a bundle that built must still build. What the strut costs
		// is the log check's to report.
	case b.Page.HeadHeightDeclared():
		return 0, fmt.Errorf(
			"page.headheight %s cannot hold the header logo, which is %.1fmm tall at "+
				"logo_width_header %s: raise headheight to %.0fpt, or lower logo_width_header to %.0fmm",
			b.Page.HeadHeight, logoH, b.Page.LogoWidthHeader,
			math.Ceil(need/mmPerPt), math.Floor((declared-headSlackMM)/logoAspect))
	default:
		height = need
	}

	// The header lives in the top margin, above the text block. If it is taller
	// than the margin it runs off the top of the paper instead of onto the text,
	// which is the same defect wearing a different hat. The slack is air above
	// the mark, and the paper's edge may cut air.
	if height-headSlackMM+sep >= margin {
		return 0, fmt.Errorf(
			"the running header needs %.1fmm (headheight) + %s (headsep) and the top margin is only %s: "+
				"lower logo_width_header, or raise page.margin",
			height, b.Page.HeadSep, b.Page.Margin)
	}
	return height, nil
}

// HeaderHeightSpec returns the headheight to hand to geometry as a LaTeX
// length: the bundle's own string whenever that is the value in force, and a
// derived length only when mdbrand had to work it out.
//
// Passing "11.25mm" where the bundle said "32pt" is the same height to four
// decimal places and still moves the header rule by a pixel, which is enough to
// make a re-run of an unchanged document differ from the PDF already sent. A
// tool upgrade must not do that.
func HeaderHeightSpec(b *brand.Brand, logoAspect float64) (string, error) {
	mm, err := HeaderHeightMM(b, logoAspect)
	if err != nil {
		return "", err
	}
	if declared, derr := ParseLenMM(b.Page.HeadHeight); derr == nil && math.Abs(mm-declared) < 1e-9 {
		return b.Page.HeadHeight, nil
	}
	return strconv.FormatFloat(mm, 'f', 2, 64) + "mm", nil
}
