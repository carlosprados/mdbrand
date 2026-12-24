// Package brand loads a brand bundle: a directory holding brand.yaml, a logo
// and nothing that a licence forbids redistributing. Bundles live OUTSIDE this
// repository on purpose — corporate logos and commercially licensed fonts
// (Gotham, Brandon, Circular…) must not be committed or shipped. Fonts are
// referenced by path; if the path is absent the document falls back to the body
// font instead of failing.
package brand

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/carlosprados/mdbrand/internal/exit"
	"github.com/carlosprados/mdbrand/internal/paths"
	"gopkg.in/yaml.v3"

	"github.com/carlosprados/mdbrand/internal/run"
)

// Brand is one bundle, as parsed from brand.yaml plus the defaults.
type Brand struct {
	Name        string `yaml:"name"`
	DisplayName string `yaml:"display_name"`
	Logo        string `yaml:"logo"`

	// A second mark for the cover, for a document issued under two identities:
	// a co-branded proposal, a funding body's emblem, an institutional
	// letterhead. Optional everywhere; absent, the cover is unchanged.
	LogoSecondary string `yaml:"logo_secondary"`

	Colors   Colors   `yaml:"colors"`
	Fonts    Fonts    `yaml:"fonts"`
	Page     Page     `yaml:"page"`
	Diagrams Diagrams `yaml:"diagrams"`
	Slides   Slides   `yaml:"slides"`
	Thesis   Thesis   `yaml:"thesis"`
	Figures  Figures  `yaml:"figures"`
	Footer   string   `yaml:"footer"`
	// PDFStandard is what every PDF of the bundle must conform to, unless a
	// document names its own: a-2b for an archive, ua-1 for accessibility.
	PDFStandard []string `yaml:"pdf_standard"`

	// Requires is the oldest mdbrand the bundle works with, e.g. "0.18".
	Requires string `yaml:"requires"`

	Dir string `yaml:"-"` // resolved bundle directory
}

// Colors are hex without '#', the form LaTeX's xcolor HTML model wants.
type Colors struct {
	Primary string `yaml:"primary"` // rules and accents
	Text    string `yaml:"text"`    // cover and header type
	Rule    string `yaml:"rule"`    // hairlines
	Link    string `yaml:"link"`    // links; the primary when unset
	// Accent is the colour of [words]{.accent}: type, where the primary is
	// usually drawn as rules. A light primary — an orange — makes rules that
	// read and words that do not, so a bundle may set the words apart.
	Accent string `yaml:"accent"`
	// Named are the colours a document may print words in by name,
	// [Verde]{.ok}: a table that sorts its rows into kinds wanted more than
	// one. The built-in ok, ko and muted are there unless the bundle sets
	// them otherwise.
	Named map[string]string `yaml:"named"`
}

// DefaultNamed are the named colours every bundle has: green, red and grey,
// each 5:1 or more on white, so they read as text in any brand.
var DefaultNamed = map[string]string{"ok": "2E7D32", "ko": "C62828", "muted": "6B6B6B"}

// ReservedClasses are the classes a named colour may not take, because
// pandoc or mdbrand already reads them: [x]{.keep} would be coloured and kept.
var ReservedClasses = []string{"accent", "underline", "smallcaps", "mark", "keep", "nocount",
	"abstract", "columns", "column", "notes", "whole", "unnumbered", "unlisted"}

var namedRe = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// NamedNames are the named colours in order, which is how the filter and
// the .pptx's marks number them.
func (c Colors) NamedNames() []string {
	names := make([]string, 0, len(c.Named))
	for n := range c.Named {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

type Fonts struct {
	Body    string  `yaml:"body"`    // fontconfig family name, e.g. Inter
	Display Display `yaml:"display"` // brand font for cover and header
	// Fallback is a fontconfig family for the characters the body face lacks —
	// ⛔ and ⭐ in Inter. Only the characters the document actually uses, the
	// body lacks AND the fallback has are redirected to it; anything else
	// missing still stops the build, so this cannot hide a missing glyph.
	Fallback string `yaml:"fallback"`
	// Synthesize lets XeTeX draw the styles the body face does not have —
	// italic as a slanted regular, bold as a thickened one — instead of the
	// build stopping on them. Dosis has no italic at all, so without this
	// every *emphasis* in a wolfops document printed upright and said nothing.
	// It is the bundle's call because it changes how the brand looks.
	Synthesize []string `yaml:"synthesize"`
	// Office names the faces a .docx asks for. A .docx carries no fonts: the
	// reader's Word or Google Docs sets it in what it has, and substitutes for
	// what it lacks without saying so. So these are chosen for the reader's
	// machine, not this one — a licensed display face has no place here.
	Office Office `yaml:"office"`
}

// Office is the .docx's type: body, headings and code.
type Office struct {
	Body    string `yaml:"body"`
	Display string `yaml:"display"`
	Mono    string `yaml:"mono"`
}

// Complete reports whether all three faces are named.
func (o Office) Complete() bool { return o.Body != "" && o.Display != "" && o.Mono != "" }

// OfficeFonts are the faces a .docx asks for. The built-in bundle names the
// ones every Word, LibreOffice and Google Docs has, because it must work on
// any machine; a named bundle must declare its own, or the build stops.
func (b *Brand) OfficeFonts() (Office, error) {
	if b.IsDefault() && !b.Fonts.Office.Complete() {
		o := b.Fonts.Office
		if o.Body == "" {
			o.Body = "Arial"
		}
		if o.Display == "" {
			o.Display = "Arial"
		}
		if o.Mono == "" {
			o.Mono = "Courier New"
		}
		return o, nil
	}
	if !b.Fonts.Office.Complete() {
		return Office{}, fmt.Errorf(`the %s bundle names no fonts.office, and a .docx or .pptx needs them.
Neither carries its fonts: Word, PowerPoint and Google set them in what the
reader has and substitute the rest in silence. Declare faces the readers have
— Google's apps offer only Google Fonts — in %s:

  fonts:
    office:
      body: Inter          # body text
      display: Montserrat  # headings, cover, header
      mono: Roboto Mono    # code`, b.Name, filepath.Join(b.Dir, "brand.yaml"))
	}
	return b.Fonts.Office, nil
}

// Display is referenced by path and never copied into the bundle, so a
// commercial licence is not breached by sharing the bundle.
type Display struct {
	Family  string   `yaml:"family"`
	Path    PathList `yaml:"path"`
	Regular string   `yaml:"regular"`
	Bold    string   `yaml:"bold"`
}

// PathList is where to look for the display font. A shared bundle cannot carry
// one absolute path: the machine that wrote it is not the machine that clones
// it. So it accepts either a single path or a list of candidates, the first
// existing one wins, and ~ and $VARS are expanded — which lets a bundle name
// $MDBRAND_FONT_DIR and leave the choice to each machine.
type PathList []string

func (p *PathList) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		var one string
		if err := n.Decode(&one); err != nil {
			return err
		}
		if one != "" {
			*p = PathList{one}
		}
		return nil
	case yaml.SequenceNode:
		var many []string
		if err := n.Decode(&many); err != nil {
			return err
		}
		*p = PathList(many)
		return nil
	}
	return fmt.Errorf("fonts.display.path: expected a path or a list of paths")
}

type Page struct {
	PaperSize       string  `yaml:"papersize"`
	Margin          string  `yaml:"margin"`
	LineStretch     float64 `yaml:"linestretch"`
	HeadHeight      string  `yaml:"headheight"`
	HeadSep         string  `yaml:"headsep"`
	LogoWidthCover  string  `yaml:"logo_width_cover"`
	LogoWidthHeader string  `yaml:"logo_width_header"`

	// KeepHeadingLines is how many lines of text a heading needs below it
	// on its page, or it starts the next one. Absent, it is
	// DefaultKeepHeadingLines; 0 turns it off.
	KeepHeadingLines *int `yaml:"keep_heading_lines"`

	// Whether headheight came from the bundle or from applyDefaults. The
	// difference decides policy: an absent value is derived from the logo's
	// real height, a declared one that cannot hold the logo fails the build
	// instead of being silently overridden. Unexported, so YAML cannot set it.
	headHeightDeclared bool

	// The second logo appears on the cover only. The running header stays with
	// one mark: at 16mm a second one is a smudge, not an identity.
	LogoWidthCoverSecondary string `yaml:"logo_width_cover_secondary"`
}

// DefaultKeepHeadingLines keeps a heading off the foot of a page unless
// three lines of its text fit below it: LaTeX alone keeps two lines of a
// paragraph, and a one-line first paragraph left a heading and that line at
// the foot with the rest overleaf.
const DefaultKeepHeadingLines = 3

// HeadingLines is the room a heading needs below it, in lines of text.
func (p Page) HeadingLines() int {
	if p.KeepHeadingLines == nil {
		return DefaultKeepHeadingLines
	}
	return *p.KeepHeadingLines
}

// HeadHeightDeclared reports whether brand.yaml set page.headheight itself.
func (p Page) HeadHeightDeclared() bool { return p.headHeightDeclared }

// Diagrams carries the print numbers. They are per brand because they depend on
// the text measure, which depends on the margin.
type Diagrams struct {
	D2Theme     int     `yaml:"d2_theme"`
	D2Scale     float64 `yaml:"d2_scale"`
	D2Pad       int     `yaml:"d2_pad"`
	MinTextPt   float64 `yaml:"min_text_pt"`
	MaxTextPt   float64 `yaml:"max_text_pt"`
	MaxHeightMM float64 `yaml:"max_height_mm"`
}

// Figures is how diagrams and charts take the brand. Their colours come from
// colors: on their own; this only fixes what cannot be derived.
type Figures struct {
	// Palette is one colour per series in a chart, in order. Absent, it is
	// the primary, the text, the link, the accent and the rule colours.
	Palette []string `yaml:"palette"`
}

// Default is the fallback bundle: no logo, no display font, sober defaults that
// still produce a correct A4 document. `mdbrand build --brand none` uses it.
func Default() *Brand {
	b := &Brand{Name: "none", DisplayName: ""}
	b.applyDefaults()
	return b
}

func (b *Brand) applyDefaults() {
	if b.Colors.Primary == "" {
		b.Colors.Primary = "1F6FEB"
	}
	if b.Colors.Text == "" {
		b.Colors.Text = "3A3A3A"
	}
	if b.Colors.Rule == "" {
		b.Colors.Rule = "C8CCCE"
	}
	// After the primary's own default, so a bundle that names neither gets
	// the built-in blue for both.
	if b.Colors.Link == "" {
		b.Colors.Link = b.Colors.Primary
	}
	if b.Colors.Accent == "" {
		b.Colors.Accent = b.Colors.Primary
	}
	named := map[string]string{}
	maps.Copy(named, DefaultNamed)
	maps.Copy(named, b.Colors.Named)
	b.Colors.Named = named
	if b.Fonts.Body == "" {
		b.Fonts.Body = "Inter"
	}
	if b.Page.PaperSize == "" {
		b.Page.PaperSize = "a4"
	}
	if b.Page.Margin == "" {
		b.Page.Margin = "25mm"
	}
	if b.Page.LineStretch == 0 {
		b.Page.LineStretch = 1.125
	}
	// Recorded before the default lands on top of it.
	b.Page.headHeightDeclared = b.Page.HeadHeight != ""
	if b.Page.HeadHeight == "" {
		// A floor, not an answer: the real value depends on the header logo's
		// height and is settled by tex.HeaderHeightMM.
		b.Page.HeadHeight = "22pt"
	}
	if b.Page.HeadSep == "" {
		b.Page.HeadSep = "13pt"
	}
	if b.Page.LogoWidthCover == "" {
		b.Page.LogoWidthCover = "46mm"
	}
	if b.Page.LogoWidthHeader == "" {
		b.Page.LogoWidthHeader = "16mm"
	}
	if b.Page.LogoWidthCoverSecondary == "" {
		b.Page.LogoWidthCoverSecondary = "24mm"
	}
	if b.Diagrams.D2Scale == 0 {
		b.Diagrams.D2Scale = 0.5
	}
	if b.Diagrams.D2Pad == 0 {
		b.Diagrams.D2Pad = 8
	}
	if b.Diagrams.MinTextPt == 0 {
		b.Diagrams.MinTextPt = 8
	}
	if b.Diagrams.MaxTextPt == 0 {
		b.Diagrams.MaxTextPt = 12
	}
	if b.Diagrams.MaxHeightMM == 0 {
		b.Diagrams.MaxHeightMM = 150
	}
	b.Slides.applyDefaults()
}

// ErrNoBrandsDir is what a named bundle meets when no brands directory is set,
// which happens when there is no home directory to put the default one in. An
// empty directory joined to a name is a path relative to wherever mdbrand runs,
// and a folder there that happened to share the brand's name was read as the
// bundle.
var ErrNoBrandsDir = errors.New("no brands directory is set, and there is no home directory to hold the default one: pass --brands-dir, or set MDBRAND_BRANDS_DIR or HOME")

// Load reads <dir>/<name>/brand.yaml. Name "none" yields the built-in default.
func Load(brandsDir, name string) (*Brand, error) {
	if name == "" || name == "none" {
		return Default(), nil
	}
	if brandsDir == "" {
		return nil, exit.AsEnvironment(fmt.Errorf("brand %q: %w", name, ErrNoBrandsDir))
	}
	// Absolute from here on. Every path in a bundle resolves against its
	// directory, and the tools that read them run with the work directory as
	// their cwd: `--brands-dir testdata/brands` handed rsvg-convert a logo
	// path relative to a directory it was not in, and the build died there.
	dir, err := filepath.Abs(filepath.Join(brandsDir, name))
	if err != nil {
		return nil, err
	}
	f := filepath.Join(dir, "brand.yaml")
	raw, err := os.ReadFile(f)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, exit.AsEnvironment(fmt.Errorf("brand %q not found: no %s\n  brands dir: %s\n  available: %s\n  create it with: mdbrand brand new %s",
				name, f, brandsDir, strings.Join(List(brandsDir), ", "), name))
		}
		return nil, err
	}
	var root yaml.Node
	if err := yaml.Unmarshal(raw, &root); err != nil {
		return nil, fmt.Errorf("%s: %w", f, err)
	}
	if err := checkRequires(&root, name); err != nil {
		return nil, err
	}
	if err := checkKeys(&root, name); err != nil {
		return nil, fmt.Errorf("%w\n  in %s", err, f)
	}
	var b Brand
	if err := root.Decode(&b); err != nil {
		return nil, fmt.Errorf("%s: %w", f, err)
	}
	b.Dir = dir
	if b.Name == "" {
		b.Name = name
	}
	if err := b.checkSynthesize(); err != nil {
		return nil, fmt.Errorf("%w\n  in %s", err, f)
	}
	b.applyDefaults()
	return &b, nil
}

// fakeOptions maps each style fonts.synthesize may name to the fontspec option
// that draws it. fontspec applies them only where the face lacks the style.
var fakeOptions = map[string]string{"italic": "AutoFakeSlant", "bold": "AutoFakeBold"}

// checkSynthesize refuses a style it cannot draw: a misspelt one would do
// nothing, and the build would then stop on the very style it was meant for.
func (b *Brand) checkSynthesize() error {
	for _, s := range b.Fonts.Synthesize {
		if _, ok := fakeOptions[s]; !ok {
			return fmt.Errorf(`fonts.synthesize: %q is not a style XeTeX can draw; the choices are italic
and bold (small caps cannot be synthesized)`, s)
		}
	}
	return nil
}

// BodyFontOptions are the fontspec options for the body face, after the ones
// every face gets.
func (b *Brand) BodyFontOptions(base string) string {
	opts := []string{base}
	for _, s := range b.Fonts.Synthesize {
		opts = append(opts, fakeOptions[s])
	}
	return strings.Join(opts, ",")
}

// List returns the bundle names found in brandsDir.
func List(brandsDir string) []string {
	ents, err := os.ReadDir(brandsDir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range ents {
		if !e.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(brandsDir, e.Name(), "brand.yaml")); err == nil {
			out = append(out, e.Name())
		}
	}
	return out
}

// LogoSecondaryPath is the absolute path of the cover's second logo, or "" when
// the bundle declares none.
func (b *Brand) LogoSecondaryPath() string {
	return b.resolveLogo(b.LogoSecondary)
}

func (b *Brand) resolveLogo(name string) string {
	if name == "" || b.Dir == "" {
		return ""
	}
	if filepath.IsAbs(name) {
		return name
	}
	return filepath.Join(b.Dir, name)
}

// LogoPath is the absolute path of the logo, or "" when the bundle has none.
func (b *Brand) LogoPath() string {
	if b.Logo == "" || b.Dir == "" {
		return ""
	}
	if filepath.IsAbs(b.Logo) {
		return b.Logo
	}
	return filepath.Join(b.Dir, b.Logo)
}

// DisplayFonts is where each face of the display font was found. The two faces
// are resolved independently because they need not sit in the same directory,
// and assuming they do produces a build that dies inside XeLaTeX with
// "the font cannot be found" after validate had already said ok.
type DisplayFonts struct {
	RegularDir    string // "" when the regular face was not found
	RegularFile   string
	BoldDir       string
	BoldFile      string
	BoldIsRegular bool     // the bold face was absent, so the regular stands in
	Missing       []string // declared files that could not be found anywhere
}

// ResolveDisplay locates every face of the display font. ok reports whether
// there is a usable display font at all; when it is false the templates fall
// back to the body font, which is a documented outcome and not an error.
func (b *Brand) ResolveDisplay() (DisplayFonts, bool) {
	d := b.Fonts.Display
	var out DisplayFonts
	if d.Regular == "" {
		return out, false
	}
	out.RegularFile = d.Regular
	dir, ok := b.FaceDir(d.Regular)
	if !ok {
		out.Missing = append(out.Missing, d.Regular)
		return out, false
	}
	out.RegularDir = dir

	bold := d.Bold
	if bold == "" {
		bold = d.Regular // no bold declared: the regular carries both weights
	}
	if bdir, ok := b.FaceDir(bold); ok {
		out.BoldDir, out.BoldFile = bdir, bold
	} else {
		// Found the regular but not the bold. Standing the regular in keeps the
		// document buildable and the type still the brand's, which beats both
		// dying in XeLaTeX and silently dropping to the body font.
		out.Missing = append(out.Missing, bold)
		out.BoldDir, out.BoldFile, out.BoldIsRegular = dir, d.Regular, true
	}
	return out, true
}

// FaceDir resolves one font file: every declared candidate in turn, then
// fontconfig. Asking fontconfig where the file actually is makes a shared
// bundle work unedited when the font is installed the normal way.
func (b *Brand) FaceDir(file string) (string, bool) {
	if file == "" {
		return "", false
	}
	for _, cand := range b.Fonts.Display.Path {
		dir := b.resolveFontDir(cand)
		if dir == "" {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, file)); err == nil {
			return withSep(dir), true
		}
	}
	if dir := fontconfigDir(file); dir != "" {
		return dir, true
	}
	return "", false
}

// DisplayFontDir reports where the regular face lives, for callers that only
// need to know whether a display font is available.
func (b *Brand) DisplayFontDir() (string, bool) {
	r, ok := b.ResolveDisplay()
	return r.RegularDir, ok
}

// resolveFontDir expands a candidate and, when it is relative, resolves it
// inside the bundle — the same rule `logo:` follows. That is what lets a bundle
// ship the font next to brand.yaml and work on a fresh clone with no install,
// no environment variable and no edit.
func (b *Brand) resolveFontDir(cand string) string {
	dir := paths.Expand(cand)
	if dir == "" {
		return ""
	}
	if !filepath.IsAbs(dir) && b.Dir != "" {
		return filepath.Join(b.Dir, dir)
	}
	return dir
}

func withSep(p string) string {
	if !strings.HasSuffix(p, string(os.PathSeparator)) {
		p += string(os.PathSeparator)
	}
	return p
}

// fontconfigDir asks the system where a font file actually lives.
func fontconfigDir(file string) string {
	if !run.Have("fc-list") {
		return ""
	}
	out, err := run.Cmd("", "fc-list", "--format", "%{file}\n")
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line != "" && strings.EqualFold(filepath.Base(line), file) {
			return withSep(filepath.Dir(line))
		}
	}
	return ""
}

// BodyFontInstalled reports whether fontconfig can actually supply the body
// family. It answers false only when it is sure: with no fontconfig on the
// machine there is nothing to ask, and refusing to build on a machine we cannot
// interrogate would be worse than letting XeLaTeX have its say.
//
// fc-match always answers with something — that is its job — so the answer has
// to be compared with the question. Without this, an absent body font dies
// inside fontspec with "the font cannot be found", which is the same defect
// invariant 7 fixed for the display faces.
func (b *Brand) BodyFontInstalled() bool {
	if b.Fonts.Body == "" || !run.Have("fc-match") {
		return true
	}
	out, err := run.Cmd("", "fc-match", "--format", "%{family}", b.Fonts.Body)
	if err != nil {
		return true
	}
	return familyMatches(out, b.Fonts.Body)
}

// IsDefault reports the built-in bundle, the one `--brand none` uses. It has no
// identity to betray, so it may degrade where a real bundle must stop.
func (b *Brand) IsDefault() bool { return b.Name == "none" }

// DisplayFontHint says how to make an absent display font resolvable. It is the
// message a colleague who just cloned a bundle needs.
func (b *Brand) DisplayFontHint() string {
	d := b.Fonts.Display
	tried := "none declared"
	if len(d.Path) > 0 {
		expanded := make([]string, 0, len(d.Path))
		for _, c := range d.Path {
			// An unset variable is left as written; saying so beats printing
			// it bare, because "set that variable" is one of the fixes.
			if e := b.resolveFontDir(c); e == "" || strings.Contains(e, "${") {
				expanded = append(expanded, c+" (not set)")
			} else {
				expanded = append(expanded, e)
			}
		}
		tried = strings.Join(expanded, ", ")
	}
	return fmt.Sprintf(`%s not found — cover and header fall back to %s.
    Looked in: %s
    Any one of these fixes it, no edit to the bundle required:
      - install the font normally (~/.local/share/fonts, then fc-cache -f) and
        mdbrand will find it through fontconfig;
      - export MDBRAND_FONT_DIR=/where/you/keep/it, if the bundle names it;
      - or add your own path to fonts.display.path.
    %s is licensed software: get it from wherever your organisation keeps it.
    It is never distributed inside a bundle`, d.Regular, b.Fonts.Body, tried, d.Family)
}

var hexRe = regexp.MustCompile(`^[0-9A-Fa-f]{6}$`)

// checkArtwork is what every mark a bundle names goes through: the traps below
// (a bitmap in an SVG coat, the data:img/ MIME type, <foreignObject>) cost
// exactly as much on the second mark, or a slide's, as on the first. photo
// admits a JPEG: slides.art is often a photograph, which as a PNG weighed
// 1.8 MB where a JPEG holds it in a fraction; a mark is line art, which JPEG
// blurs at every edge, so a logo stays refused.
func checkArtwork(label, logo string, photo bool, problems, warnings *[]string) {
	add := func(dst *[]string, f string, a ...any) { *dst = append(*dst, fmt.Sprintf(f, a...)) }
	st, err := os.Stat(logo)
	if err != nil {
		add(problems, "%s: %s: %v", label, logo, err)
		return
	}
	switch strings.ToLower(filepath.Ext(logo)) {
	case ".pdf", ".png":
		// Directly embeddable by xelatex.
	case ".jpg", ".jpeg":
		if !photo {
			add(problems, "%s: %s is a JPEG, which blurs a mark's edges; use .svg, .pdf or .png "+
				"(only slides.art, a picture, may be a JPEG)", label, filepath.Base(logo))
		}
	case ".svg":
		raw, err := os.ReadFile(logo)
		if err != nil {
			add(problems, "%s: %v", label, err)
			return
		}
		s := string(raw)
		if strings.Contains(s, "<image") {
			add(warnings, "%s: %s embeds a raster <image> — it is a bitmap in an SVG coat, "+
				"so it will look soft on a cover. Get the vector original.", label, filepath.Base(logo))
		}
		if strings.Contains(s, "data:img/") {
			add(problems, "%s: %s uses the invalid MIME type data:img/... (it must be data:image/...); "+
				"rsvg-convert renders nothing and fails silently", label, filepath.Base(logo))
		}
		if strings.Contains(s, "<foreignObject") {
			add(problems, "%s: %s contains <foreignObject>; rsvg-convert drops it without a word", label, filepath.Base(logo))
		}
	default:
		add(problems, "%s: %s: unsupported extension (use .svg, .pdf or .png)", label, filepath.Base(logo))
	}
	if st.Size() < 300 {
		add(warnings, "%s: %s is only %d bytes — suspiciously small for artwork", label, filepath.Base(logo), st.Size())
	}
}

// Thesis is the school's identity as a doctoral thesis's three pages print it:
// the UPM's template asks for the university and the centre by their official
// names, which are the school's, not the document's.
type Thesis struct {
	University string `yaml:"university"`
	Centre     string `yaml:"centre"`
	// Programmes, when given, are the only ones a thesis may name: the one
	// place the official list can live.
	Programmes []string `yaml:"programmes"`
}

// abbrRe is an abbreviation as a word: capitals with or without dots (ETSIT,
// E.T.S.I., UPM), or a short word ending in a dot (Fac., Esc.).
var abbrRe = regexp.MustCompile(`^(?:(?:\p{Lu}\.){2,}|\p{Lu}{2,}|\p{L}{1,4}\.)$`)

// Abbreviations lists the words of s that are abbreviations. Words are
// compared whole, so Ingenieros does not trip on ETSI.
func Abbreviations(s string) []string {
	var out []string
	for _, w := range strings.Fields(s) {
		w = strings.Trim(w, ",;:()")
		if abbrRe.MatchString(w) {
			out = append(out, w)
		}
	}
	return out
}

// Check validates a bundle and returns human-readable problems and warnings.
// It knows the two traps that cost real time: an SVG that is only a wrapper
// around a small bitmap, and text kept as <foreignObject>, which rsvg-convert
// silently drops.
func (b *Brand) Check() (problems, warnings []string) {
	add := func(dst *[]string, f string, a ...any) { *dst = append(*dst, fmt.Sprintf(f, a...)) }

	for _, f := range []struct{ key, v string }{{"thesis.university", b.Thesis.University}, {"thesis.centre", b.Thesis.Centre}} {
		if abbr := Abbreviations(f.v); len(abbr) > 0 {
			add(&problems, "%s: %q holds %s — a thesis prints the official name, in Spanish and unabbreviated", f.key, f.v, strings.Join(abbr, ", "))
		}
	}

	if b.Name == "" {
		add(&problems, "name: empty")
	}
	for label, v := range map[string]string{
		"colors.primary": b.Colors.Primary, "colors.text": b.Colors.Text, "colors.rule": b.Colors.Rule,
		"colors.link": b.Colors.Link, "colors.accent": b.Colors.Accent,
	} {
		if !hexRe.MatchString(v) {
			add(&problems, "%s: %q is not a 6-digit hex without '#'", label, v)
		}
	}
	for _, n := range b.Colors.NamedNames() {
		switch {
		case !namedRe.MatchString(n):
			add(&problems, "colors.named.%s: a name is lower-case letters, digits and hyphens, starting with a letter, as a class is written: [words]{.%s}", n, strings.ToLower(n))
		case slices.Contains(ReservedClasses, n):
			add(&problems, "colors.named.%s: .%s is a class pandoc or mdbrand already reads; name the colour otherwise", n, n)
		}
		if v := b.Colors.Named[n]; !hexRe.MatchString(v) {
			add(&problems, "colors.named.%s: %q is not a 6-digit hex without '#'", n, v)
		}
	}
	for i, v := range b.Figures.Palette {
		if !hexRe.MatchString(v) {
			add(&problems, "figures.palette[%d]: %q is not a 6-digit hex without '#'", i, v)
		}
	}

	if n := b.Page.HeadingLines(); n < 0 || n > 10 {
		add(&problems, "page.keep_heading_lines: %d is not a number of lines from 0 (off) to 10", n)
	}

	checkLogo := func(label, logo string) { checkArtwork(label, logo, false, &problems, &warnings) }

	if logo := b.LogoPath(); logo == "" {
		add(&warnings, "logo: none declared — cover and header will carry type only")
	} else {
		checkLogo("logo", logo)
	}
	if second := b.LogoSecondaryPath(); second != "" {
		checkLogo("logo_secondary", second)
	}

	if d := b.Fonts.Display; d.Family != "" || len(d.Path) > 0 {
		res, ok := b.ResolveDisplay()
		switch {
		case !ok:
			add(&warnings, "fonts.display: %s", b.DisplayFontHint())
		case res.BoldIsRegular:
			// The build used to sail past this and die inside XeLaTeX instead.
			add(&warnings, "fonts.display: %s found, but %s is missing — titles will "+
				"use %s instead. Put both faces in the same place, or declare only the "+
				"one you have as `regular`", res.RegularFile, strings.Join(res.Missing, ", "), res.RegularFile)
		}
	}
	if b.Fonts.Body == "" {
		add(&problems, "fonts.body: empty")
	}
	if f := b.Fonts.Fallback; f != "" && run.Have("fc-match") {
		if _, ok := FontCharset(f); !ok {
			add(&problems, "fonts.fallback: fontconfig cannot find %q — install it, or remove "+
				"the line and let the missing-glyph check name the characters", f)
		}
	}
	if !b.Fonts.Office.Complete() {
		add(&warnings, "fonts.office: body, display and mono are not all named — --to docx will refuse this bundle")
	}
	if b.Diagrams.MinTextPt < 6 {
		add(&warnings, "diagrams.min_text_pt: %.1f is below the readable floor on paper (~7pt)", b.Diagrams.MinTextPt)
	}
	return problems, warnings
}

// Scaffold writes a starter bundle at <brandsDir>/<name>.
func Scaffold(brandsDir, name string) (string, error) {
	if brandsDir == "" {
		return "", ErrNoBrandsDir
	}
	dir := filepath.Join(brandsDir, name)
	if _, err := os.Stat(filepath.Join(dir, "brand.yaml")); err == nil {
		return dir, fmt.Errorf("%s already has a brand.yaml", dir)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return dir, err
	}
	tpl := fmt.Sprintf(`# %[1]s brand bundle — read by mdbrand.
# Assets stay here. A licensed font may live here only if the bundle's own
# distribution respects its licence (a private or internal repository);
# otherwise reference it by path and leave the file out.
name: %[1]s
display_name: %[1]s
# requires: "0.26"   # optional: the oldest mdbrand this bundle works with; an
#                    # older one stops instead of skipping settings it lacks

# Vector is what you want. An SVG that merely wraps a PNG will look soft on a
# cover; "mdbrand brand validate %[1]s" says so.
logo: logo.svg
# logo_secondary: cliente.svg   # optional second mark, right of the COVER only

colors:
  primary: "1F6FEB"   # rules and accents, 6-digit hex, no '#'
  text: "3A3A3A"      # cover and header type
  rule: "C8CCCE"      # hairlines
  # link: "1565C0"    # optional; links, the primary when unset
  # accent: "AE6413"  # optional; [words]{.accent}, the primary when unset.
  #                   # Words need 4.5:1 on white, which a light primary misses
  # named:            # optional; [words]{.ok}, beside the built-in
  #   ok: "2E7D32"    # ok (green), ko (red) and muted (grey)

fonts:
  body: Inter         # fontconfig family; must cover the glyphs you type
  # fallback: Noto Sans Symbols2   # optional: sets only the characters body lacks
  # display:          # optional brand font for cover and header, by path only
  #   family: Gotham
  #   regular: Gotham-Light.otf
  #   bold: Gotham-Medium.otf
  #   path:             # candidates, first existing wins; ~ and $VARS expand.
  #     - $MDBRAND_FONT_DIR
  #     - ~/.local/share/fonts/gotham
  #   # If the font is installed the normal way, drop path entirely: mdbrand
  #   # asks fontconfig where it is. A relative path resolves in the bundle,
  #   # for a font the bundle may carry under its licence.
  office:             # the faces a .docx asks for (--to docx): ones the readers
    body: Inter       # have, since a .docx carries no fonts; Google Docs offers
    display: Inter    # only Google Fonts. Never a licensed display face here.
    mono: Roboto Mono

page:
  papersize: a4
  margin: 25mm
  linestretch: 1.125
  logo_width_cover: 46mm    # tune per logo: a tall mark needs less width
  # logo_width_cover_secondary: 24mm
  logo_width_header: 16mm
  # keep_heading_lines: 3   # a heading starts the next page unless this many
  #                         # lines fit below it; 0 turns it off
  # headheight / headsep: leave them out. mdbrand measures the logo and gives
  # the running header the height it really needs — logo_width_header is a
  # WIDTH, and a square mark is as tall as it is wide. Set headheight only to
  # make the header taller than the mark requires.

# figures:           # optional: diagrams and charts take colors: by themselves
#   palette: ["1F6FEB", "3A3A3A"]   # one colour per chart series, in order

diagrams:
  d2_theme: 0         # light: paper has no prefers-color-scheme
  d2_scale: 0.5       # d2's render scale; mdbrand sets the label sizes on a
                      # copy of each .d2, so write no font-size in the source
  d2_pad: 8           # d2's padding around a diagram, in its pixels
  min_text_pt: 8      # fail below this once scaled onto the page
  max_text_pt: 12     # and do not let a figure shout over the body text
  max_height_mm: 150  # a figure taller than this eats the page

footer: ""            # optional line under the cover rule
`, name)
	return dir, os.WriteFile(filepath.Join(dir, "brand.yaml"), []byte(tpl), 0o644)
}
