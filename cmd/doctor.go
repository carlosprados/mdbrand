package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/carlosprados/mdbrand/internal/brand"
	"github.com/carlosprados/mdbrand/internal/build"
	"github.com/carlosprados/mdbrand/internal/exit"
	"github.com/carlosprados/mdbrand/internal/fig"
	"github.com/carlosprados/mdbrand/internal/run"
	"github.com/spf13/cobra"
)

type check struct {
	name, hint string
	required   bool
	ok         bool
	old        bool // installed, but a version that prints defects
	detail     string
}

func doctorCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check the toolchain and print exactly how to fix what is missing",
		Long: `Verify every external piece a build needs and print the install command for
what is absent. Required for any build: pandoc and rsvg-convert; for a PDF
with engine latex (the default), xelatex and a few LaTeX packages. Required
only if the document has diagrams: d2, vl2svg. Required only for engine
typst: typst, pandoc 3.7 or later, and poppler's pdffonts and pdftotext,
which read Typst's PDF back. Required only for a thesis, or a document that
labels a figure, table or equation ({#fig:x}) built as a .docx, an .epub or
XeLaTeX's PDF: pandoc-crossref, the release built for your pandoc.
Recommended under XeLaTeX: pdftotext, which reads each PDF back for a text
layer that copies as garbage, a heading that never printed and a page that
ends on a heading; without it a build warns that none of that was checked.
Optional: mutool (MuPDF), which mdbrand audit reads text sizes with, and
soffice (LibreOffice), which --to pptx uses to estimate the slides
whose text does not fit. Required only for --to epub: epubcheck, which
validates the package (Java).`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmd.OutOrStdout()
			fails := printChecks(out, append(toolChecks(), latexChecks()...))
			fails += bundleReport(out)
			if fails > 0 {
				return exit.AsEnvironment(fmt.Errorf("%d required item(s) missing", fails))
			}
			fmt.Fprintln(out, "\n  all good")
			return nil
		},
	}
}

// toolChecks are the programs a build runs.
func toolChecks() []check {
	var checks []check
	bin := func(name, hint string, required bool) {
		c := check{name: name, hint: hint, required: required, ok: run.Have(name)}
		if c.ok {
			c.detail = run.Path(name)
		}
		checks = append(checks, c)
	}
	bin("pandoc", "apt install pandoc  ·  https://pandoc.org/installing.html", true)
	bin("xelatex", "apt install texlive-xetex  ·  https://tug.org/texlive/", true)
	bin("rsvg-convert", "apt install librsvg2-bin  ·  https://gitlab.gnome.org/GNOME/librsvg", true)
	rsvgVersion(&checks[len(checks)-1])
	bin("d2", "curl -fsSL https://d2lang.com/install.sh | sh -s --  ·  https://d2lang.com/tour/install", false)
	bin("vl2svg", "npm i -g vega-cli@latest vega-lite  ·  https://vega.github.io/vega-lite/", false)
	// A chart in a language with a decimal comma goes through these two:
	// vl2svg cannot apply a locale (see internal/fig/locale.go).
	bin("vl2vg", "npm i -g vega-lite  ·  https://vega.github.io/vega-lite/", false)
	bin("vg2svg", "npm i -g vega-cli@latest (6.4.0 or later)  ·  https://vega.github.io/vega/usage/#cli", false)
	// style thesis numbers figures, tables and equations with it.
	bin("pandoc-crossref", "the release built for your pandoc  ·  https://github.com/lierdakil/pandoc-crossref/releases", false)
	// engine typst typesets the PDF with it instead of xelatex.
	bin("typst", build.TypstInstall, false)
	bin("pdftotext", "apt install poppler-utils (brew install poppler)  ·  https://poppler.freedesktop.org/", false)
	// mdbrand audit reads the size each run of text prints at with it.
	bin("mutool", "apt install mupdf-tools (brew install mupdf-tools)  ·  https://mupdf.com/", false)
	// --to pptx estimates which slides' text does not fit by rendering the
	// deck in LibreOffice; without it the build says it did not look.
	bin("soffice", "apt install libreoffice-impress-nogui  ·  https://www.libreoffice.org/download/download-libreoffice/", false)
	// --to epub validates every package it writes: pandoc writes invalid
	// ones at exit 0.
	bin("epubcheck", "apt install epubcheck (brew install epubcheck)  ·  https://www.w3.org/publishing/epubcheck/", false)
	return checks
}

// rsvgVersion appends the version to an installed rsvg-convert and fails one
// that draws every SVG <mask> as a black box: the 2.40 Windows installs carry.
func rsvgVersion(c *check) {
	if !c.ok {
		return
	}
	out, err := fig.RsvgVersion()
	major, minor, ok := fig.ParseRsvgVersion(out)
	if err != nil || !ok {
		return
	}
	c.detail += fmt.Sprintf(" (%d.%d)", major, minor)
	if !fig.RsvgDrawsMasks(major, minor) {
		c.ok, c.old = false, true
		c.hint = fmt.Sprintf("%d.%d prints d2's masks as black boxes; ", major, minor) + fig.RsvgFix
	}
}

// latexChecks are the LaTeX files a build loads. A missing .sty is a build
// failure whose message names the file and not the package that carries it.
func latexChecks() []check {
	var checks []check
	// lmodern is not in the preamble: pandoc's own default template loads
	// it, so a build dies with `File lmodern.sty not found` before mdbrand's
	// LaTeX is ever reached. A minimal TeX Live, and any apt install with
	// --no-install-recommends, lacks it. Found on a CI runner, which is the
	// whole point of having one.
	for _, p := range []struct{ sty, pkg string }{
		{"fancyhdr", "texlive-latex-extra"},
		{"geometry", "texlive-latex-base"},
		{"fontspec", "texlive-xetex"},
		{"etoolbox", "texlive-latex-recommended"},
		{"microtype", "texlive-latex-recommended"},
		{"caption", "texlive-latex-recommended"},
		{"fvextra", "texlive-latex-extra"},
		{"lmodern", "lmodern"},
		{"xcolor", "texlive-latex-recommended"},
		// Only loaded when fonts.fallback redirects a character, but a
		// bundle that declares one dies without it.
		{"newunicodechar", "texlive-latex-extra"},
	} {
		c := check{name: "latex: " + p.sty, hint: "apt install " + p.pkg + "  ·  https://ctan.org/pkg/" + p.sty, required: true}
		c.ok = kpsewhich(p.sty + ".sty")
		checks = append(checks, c)
	}
	// beamer is a class, not a package, and only style slides loads it.
	return append(checks, check{name: "latex: beamer.cls (style slides)",
		hint: "apt install texlive-latex-recommended  ·  https://ctan.org/pkg/beamer", ok: kpsewhich("beamer.cls")})
}

func kpsewhich(file string) bool {
	o, err := run.Cmd("", "kpsewhich", file)
	return err == nil && strings.TrimSpace(o) != ""
}

// printChecks lists the checks and returns how many required ones failed.
func printChecks(out io.Writer, checks []check) int {
	fails := 0
	for _, c := range checks {
		mark, label := "ok  ", ""
		if !c.ok {
			switch {
			case c.old:
				mark, fails = "TOO OLD", fails+1
			case c.required:
				mark, fails = "MISSING", fails+1
			default:
				mark = "absent"
			}
			label = "   -> " + c.hint
		}
		fmt.Fprintf(out, "  %-7s %-22s %s%s\n", mark, c.name, c.detail, label)
	}
	return fails
}

// bundleReport lists the installed bundles and their body fonts, and returns
// how many required fonts are missing.
func bundleReport(out io.Writer) int {
	dir := brandsDir()
	names := brand.List(dir)
	fmt.Fprintf(out, "\n  brands dir: %s\n", dir)
	switch {
	case dir == "":
		fmt.Fprintf(out, "    not set: %v\n", brand.ErrNoBrandsDir)
		names = nil
	case !exists(dir):
		fmt.Fprintf(out, "    does not exist yet -> mdbrand brand new <name>\n")
	case len(names) == 0:
		fmt.Fprintf(out, "    no bundles yet -> mdbrand brand new <name>\n")
	}
	for _, n := range names {
		fmt.Fprintf(out, "    %-12s %s\n", n, bundleStatus(dir, n))
	}
	if !run.Have("fc-list") {
		return 0
	}
	// Fonts declared by the installed bundles.
	fmt.Fprintln(out)
	fails := 0
	for _, n := range names {
		b, err := brand.Load(dir, n)
		if err != nil {
			continue
		}
		o, _ := run.Cmd("", "fc-list", b.Fonts.Body)
		if strings.TrimSpace(o) == "" {
			fmt.Fprintf(out, "  MISSING body font %q for brand %s -> install it, or change fonts.body\n", b.Fonts.Body, n)
			fails++
		} else {
			fmt.Fprintf(out, "  ok      body font %-14s (brand %s)\n", b.Fonts.Body, n)
		}
	}
	return fails
}

// bundleStatus is one bundle's line in the report: ok, its problems, or its
// warnings.
func bundleStatus(dir, name string) string {
	b, err := brand.Load(dir, name)
	if err != nil {
		return fmt.Sprintf("ERROR %v", err)
	}
	probs, warns := b.Check()
	sp, sw := b.CheckSlides()
	probs, warns = append(probs, sp...), append(warns, sw...)
	switch {
	case len(probs) > 0:
		return fmt.Sprintf("%d problem(s)", len(probs))
	case len(warns) > 0:
		return fmt.Sprintf("%d warning(s)", len(warns))
	}
	return "ok"
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
