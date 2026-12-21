package cmd

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/carlosprados/mdbrand/internal/build"
	"github.com/carlosprados/mdbrand/internal/exit"
	"github.com/carlosprados/mdbrand/internal/watch"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func buildCmd() *cobra.Command {
	var o build.Options
	var quiet, watching bool

	c := &cobra.Command{
		Use:   "build <document.md>",
		Short: "Build a branded A4 PDF, and a .docx if asked, from a Markdown document",
		Long: `Build a branded A4 PDF from Markdown — and, with --to docx, a Word file;
with --to pptx, a deck as PowerPoint; with --to epub, the document for an
e-reader.

Everything can come from the document's front matter, so the usual invocation
carries no flags at all:

  mdbrand build informe.md

Diagrams are rendered and placed automatically. Write them either as a fenced
block or as a link to a side file:

    ` + "```d2 caption=\"Arquitectura del motor\"" + `
    mesa: Mesa de Teleservicios
    mesa -> og.trainer: listas
    ` + "```" + `

    ![Latencia por percentil](diagrams/latencia.vl.json)

Each figure is placed at the widest size that keeps its labels inside the
legibility band (min_text_pt..max_text_pt in the brand bundle) without growing
taller than max_height_mm. If a diagram cannot satisfy that, the build stops and
says what to change — it does not ship an illegible figure. A width= of your
own (mm, cm, in, pt or 80%) is held to the page: past the margin, or so tall
that LaTeX would shrink the figure to fit, the build stops.

With style slides the document is a 16:9 beamer deck: # opens a section, ##
is a slide. Figures are sized for the frame instead (140 mm wide, 48 mm tall,
the bundle's slides.diagrams band, 8.5-14pt by default) — a figure in a :::
column for its column's share — and a slide whose content runs past the
bottom of its frame stops the build, named by its title. So does a line too
wide for its slide or column, and a footer whose running title or
confidentiality label would push the slide number off.

A chart's "data": {"url": "data/x.csv"} resolves against the document, or
against the spec's own file when it is linked. A missing file or a remote URL
stops the build: vl2svg alone would draw an empty chart and exit 0. A CSV is
read the way a table reads it — separator sniffed, a decimal comma a number
where lang writes one — and a plotted field left mixing numbers and text stops
the build, where Vega's own reader split on commas and drew one bar. So does a
field the chart plots that its data does not have, named with the nearest.

Label sizes are mdbrand's to set: it appends the font-size globs to a copy of
the .d2 before compiling it, so the source stays as you wrote it and a vars
block does not collide with a glob you had to paste.

Code blocks are fitted the same way figures are. A bare fence is set at the
largest size whose longest line stays inside the measure, stepping down as far
as \footnotesize; one that still does not fit is reported with the columns it
has and the columns that fit. A fence that declares a language is wrapped
instead — a bare fence never is, because it may well be an ASCII diagram and
wrapping one destroys its alignment in silence.

Any line that runs past the margin and off the sheet — a bare URL, a code line,
a table too wide — stops the build, naming the word the edge cuts: the rest of
the line would not be in the PDF at all. Measured on the finished PDF with
pdftotext -bbox.

A document whose text uses a glyph the font lacks also stops the build: those
characters print as nothing and only the XeLaTeX log would ever know. A bundle
may name fonts.fallback (Noto Sans Symbols2, say): the characters the body face
lacks and that face has are set in it, and anything neither covers still stops.
So does a style the face lacks — italic, bold or small caps set in the regular —
unless the bundle's fonts.synthesize: [italic] (or [bold]) lets XeTeX draw it.

The finished PDF is read back with pdftotext (poppler), and a private-use
character in its text layer that the source does not hold stops the build: the
page prints right, but copy-paste, search and plagiarism checkers read garbage.
Contextual alternates are off for that reason — Inter's turned "(SD1)" into
U+EE4E SD1 U+EE4F. Without pdftotext the build warns that it was not checked.

[words]{.accent} sets words in the bundle's colors.accent (its primary when it
declares none), in every output. [Verde]{.ok}, [Rojo]{.ko} and [Gris]{.muted}
are named colours every bundle has, redefined or added to under colors.named;
a class one slip from a colour's name (.kko, .OK) stops the build. color=, colour=, style=, bgcolor= or background= on a span, div,
heading, code or link stops the build: pandoc drops those attributes in
silence, so the words would print black.
Raw HTML stops it too, each tag named with its Markdown — <br>, <b>, <img>,
<table> vanish from both outputs; an HTML comment is fine.

::: {.keep} … ::: keeps a block on one page: when it does not fit in what is
left, it starts the next page whole. A kept block taller than a page stops the
build, naming its first heading; on a slide, or inside another, it is refused.
In a .docx its paragraphs keep with the next.

A picture linked as .svg is treated as a figure — checked for <foreignObject>,
sized for legible labels and converted by rsvg-convert; a picture it links
with <image href> is embedded from beside it, and one that is not there stops
the build, as does a Vega image mark's. PNG, JPEG and PDF pictures keep their
markup; every relative path resolves against the document, and one that is not
there stops the build by name. A PNG or JPEG is measured on the finished PDF:
stretched under 72 ppi it stops the build, under 150 it warns, both naming the
width at which it would print well.

Citations need no flag either — declaring a bibliography in the front matter is
what turns them on (or the entries themselves, under references:):

    bibliography: refs.bib      # a path, or a list of them
    csl: apa.csl                # optional

Those paths resolve against the document, not the working directory, and one
that is not there stops the build by name instead of shipping a PDF full of
[@key?]. A [@key] in a document with neither stops it too: pandoc would print
it as written.

[@fig:x] is a cross-reference to a label, not a citation: {#fig:x} on a
figure (on a fence: d2 #fig:x caption="…"), ": Caption {#tbl:x}" under a
table, "$$…$$ {#eq:x}" on an equation, {#sec:x} on a numbered heading. A
report, note or thesis numbers them in every output — pandoc-crossref does,
but for Typst's PDF — and only a labelled equation takes a number. A
reference to a label nothing carries stops the build, and so does {#eq:x} in
a deck or a letter, which number nothing. So does a link to an
anchor nothing carries — [x](#setup) beside
a heading "Set-up", whose anchor is #set-up — named with the nearest that
exists, and a raw \ref or \cite that would print "??". A table row taller than a
page stops it too: a row cannot break, and LaTeX would cut it at the foot.

mdbrand owns the preamble, so a document that sets header-includes,
include-before or include-after is refused rather than built without them:
pandoc's --include-in-header and its two siblings, which is how the design gets
in, replace the metadata fields of those names. Settings that should outlive one
document belong in the brand bundle.

XeLaTeX typesets the PDF unless the document asks for Typst:

    mdbrand:
      engine: typst               # or --engine typst; default latex

Every style is there, with the same checks, about twice as fast and without
TeX Live. Raw LaTeX stops a Typst build, since Typst cannot set it, but for
a \newpage on its own line, which breaks the page; a
cross-reference is [@fig:x] on a {#fig:x} label. The .docx, .pptx and .epub
are the same under either engine. engine: typst in the config file sets it
for every document on the machine, and the result line names the engine.

    mdbrand:
      pdf_standard: [a-2b, ua-1]  # engine typst: PDF/A to archive, PDF/UA for accessibility

Typst then writes a conforming PDF or stops naming what would not conform:
under PDF/UA a picture with no description, under any of them a PDF picture
(give it as SVG, PNG or JPEG). XeLaTeX with a standard stops: it cannot
promise one.

A running title wider than the header's room stops the build; give the
header a shorter one with mdbrand.short_title: "Oferta Acme".

{{data.maquinas[m5.large].ram}} prints a value from the data files beside the
document (data/maquinas.yaml), literally and as written; a key that is not
there stops the build. See mdbrand data --help.

Every build counts the document's words and prints the number; {{words}},
anywhere in the body, the front matter or a caption, puts it in the PDF,
grouped the way the document's lang writes thousands (4.512 in es, 4,512 in
en). It is a placeholder, not a template: inside code or mathematics it is left
as written, and a {{name}} that does not exist stops the build.

The default criterion is the International Baccalaureate's (Extended Essay, TOK
essay), which is also a journal's "main text": prose, lists, headings, block
quotes and footnotes with content count; the front matter and cover, code,
figures and their captions, tables, mathematics, citations, notes that only
cite and the bibliography do not. A heading marked {.nocount} leaves out its
whole section — appendices, acknowledgements, an abstract with its own limit —
and so does a ::: {.nocount} div.

    mdbrand:
      wordcount: all              # every word printed, bibliography included
      wordcount:                  # or a profile with parts added to it
        base: ib
        include: [captions, tables]

Parts: captions, tables, footnotes (every note, citations in it included), citations,
references, code, math (one word per formula). --wordcount picks a profile and
replaces the front matter's criterion, parts included. Word processors disagree
with each other by a percent or two over dashes, numbers and URLs, and so does
this: near a hard limit, leave a margin.

--to docx writes a branded .docx for Word, LibreOffice or Google Docs; --to
pdf,docx writes both from one preparation, each beside the other under --out's
name. The front matter can say it instead (mdbrand: {formats: [pdf, docx]}),
and pdf is the default. The .docx has the cover, header, figures at the size
the PDF gives them, numbered captions, tables that never break a word, and a
filled table of contents Word updates on opening. A .docx carries no fonts, so
a named bundle must declare fonts.office (body, display, mono), faces the
readers have; the build stops without them, and refuses a .docx asking for any
other face, or holding a picture linked as PDF. A \newpage breaks its page;
other raw LaTeX is left out of it with a warning, and a formula Word's equations cannot take stops it. For Google
Docs, upload it converted: gog drive upload informe.docx --convert-to doc

--to notes, for a deck (style slides), writes its speaker notes beside it as
<name>-notes.pdf (talk-notes.pdf for talk.md): every slide at half size with
its ::: notes beside it, two to an A4 sheet, pauses collapsed, and room to
write on a slide without notes. --to pdf,notes writes the deck and its notes. A
note too long for its page, or holding a word too wide for its column, stops
the build by the slide's title.

--to pptx, for a deck, writes it as a branded .pptx for someone who must edit
it: the same slides, title and section slides on the bundle's ground, the
footer, figures at their PDF size scaled to the slide (x1.5875), two columns,
incremental lists, notes in the notes pane. It needs fonts.office as a .docx
does. A pause (. . .) is dropped with a warning; a slide of three columns or
two figures stops the build. Text that does not fit is estimated by rendering
the deck in LibreOffice and warned about by slide; --to pdf,pptx measures it
on the PDF instead.

--to epub writes a report or a note for an e-reader (style slides and letter
refuse it): the reader's own face and size, the nav as the contents, notes
that pop up, figures placed again for a 6" screen's 80 x 100 mm and
rasterised at 300 ppi (a Vega-Lite chart drawn again with a narrower width,
so its labels keep their size), table cells that break a long word rather
than be clipped, [words]{.accent} in colors.accent, no reference or
confidential label, and no cover unless mdbrand.cover sets a picture: then the
PDF's cover page is the .epub's, so a reader's library shows the title. The
package is validated with epubcheck, which must be installed, and an error
stops the build. Estimates warn: a figure whose labels fall under
min_text_pt on that column, chart series two of which are one grey on e-ink,
code over 45 columns, a table wider than the column, MathML formulas (Adobe's
engine shows them as text). Not opened on a device here: open the result on
yours.

A document that names what it must not stops the build, naming the file,
line and rule: forbid: in the config file (every document), forbid_brand.<bundle>
(documents built with that bundle) and mdbrand.forbid in the front matter. A
word matches whole and ignoring case; {pattern: re} is a Go regular expression.
The body, the front matter and every file the document reads are checked; the
bundle's files and a .bib or .csl are not.

--watch keeps mdbrand running and rebuilds whenever a file the build read
changes: the document, its linked figures and pictures, the bibliography and
CSL, the bundle's brand.yaml and logos. The set is taken from each build, so a
figure linked a minute ago is watched from the next save. The output is
replaced by rename, so a viewer that reloads on change (zathura, evince) never
reads half a file. Ctrl-C stops it.

A failed build, watched or not, exits non-zero and prints its error, and the
PDF it would have written opens on that error: a red page with the message,
its fix and the source lines it names, then the last good build's pages (none
if there was none), each framed in red under a strip saying so, since a viewer
that reloads keeps you on the page you were reading. The next good build
replaces it whole. The .docx, .pptx
and .epub are left as they were.

    mdbrand build informe.md --watch`,
		Args: usageArgs(cobra.ExactArgs(1)),
		RunE: func(cmd *cobra.Command, args []string) error {
			if _, err := os.Stat(args[0]); err != nil {
				return exit.AsUsage(err)
			}
			o.Input = args[0]
			o.BrandsDir = brandsDir()
			o.DefaultBrand = viper.GetString("brand")
			o.DefaultStyle = viper.GetString("style")
			o.DefaultEngine = viper.GetString("engine")
			o.DefaultWordCount = viper.GetString("wordcount")
			o.DefaultFormats = viper.GetStringSlice("formats")
			o.Forbid = viper.Get("forbid")
			o.ForbidBrand = viper.Get("forbid_brand")
			if !quiet {
				o.Log = func(f string, a ...any) { fmt.Fprintf(cmd.ErrOrStderr(), f+"\n", a...) }
			}
			if !watching {
				defer removeOnInterrupt()()
				rep, err := build.Run(o)
				if err != nil {
					return err
				}
				printReport(cmd.OutOrStdout(), cmd.ErrOrStderr(), rep)
				return nil
			}

			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			errOut := cmd.ErrOrStderr()
			logf := func(f string, a ...any) { fmt.Fprintf(errOut, f+"\n", a...) }
			return watch.Run(ctx, func() []string {
				start := time.Now()
				rep, err := build.Run(o)
				stamp := start.Format("15:04:05")
				if err != nil {
					fmt.Fprintf(errOut, "%s  build failed:\n%v\n", stamp, err)
				} else {
					fmt.Fprintf(cmd.OutOrStdout(), "%s  %.1fs  ", stamp, time.Since(start).Seconds())
					printReport(cmd.OutOrStdout(), errOut, rep)
				}
				fmt.Fprintf(errOut, "  watching %d file(s) — Ctrl-C to stop\n", len(rep.Inputs))
				return rep.Inputs
			}, logf)
		},
	}
	c.Flags().StringVarP(&o.Output, "out", "o", "", "output file (default: alongside the input); with several formats, each takes its own extension")
	c.Flags().StringSliceVar(&o.Formats, "to", nil, "pdf | docx | notes | pptx | epub, or a list (pdf,epub); overrides the front matter's formats (default pdf)")
	c.Flags().StringVar(&o.BrandName, "brand", "", "brand bundle to use; overrides the front matter")
	c.Flags().StringVar(&o.Style, "style", "", "report | note | letter | slides | thesis; overrides the front matter")
	c.Flags().StringVar(&o.Engine, "engine", "", "latex | typst: who typesets the PDF and the speaker notes; overrides the front matter (default latex)")
	c.Flags().StringVar(&o.WordCount, "wordcount", "", "ib | all: the {{words}} criterion; replaces the front matter's entirely")
	c.Flags().StringVar(&o.WorkDir, "work", "", "keep intermediates here (LaTeX, figures, log) for debugging")
	c.Flags().BoolVar(&o.AllowHoles, "allow-missing-glyphs", false, "build even if the font lacks glyphs the text uses")
	c.Flags().BoolVarP(&quiet, "quiet", "q", false, "only print the result line")
	c.Flags().BoolVarP(&watching, "watch", "w", false, "stay running and rebuild when a file the build read changes")
	return c
}

// engineNote names the engine in the result line when it is not the default,
// so the line a LaTeX build prints is the one it always printed.
func engineNote(rep *build.Report) string {
	if rep.Engine == "" || rep.Engine == build.EngineLaTeX {
		return ""
	}
	return ", engine " + rep.Engine
}

func printReport(out, errOut io.Writer, rep *build.Report) {
	for _, o := range rep.Outputs {
		if o.Format == "pdf" {
			fmt.Fprintf(out, "%s  (%s, %d words by %s, brand %s, style %s%s)\n",
				o.Path, plural(o.Pages, "page"), rep.Words, rep.WordRule, rep.Brand, rep.Style, engineNote(rep))
			continue
		}
		if o.Format == "notes" {
			fmt.Fprintf(out, "%s  (%s of speaker notes, brand %s%s)\n", o.Path, plural(o.Pages, "A4 page"), rep.Brand, engineNote(rep))
			continue
		}
		// A .docx has no page count of its own: whatever opens it paginates it.
		fmt.Fprintf(out, "%s  (%d words by %s, brand %s, style %s)\n",
			o.Path, rep.Words, rep.WordRule, rep.Brand, rep.Style)
	}
	for _, f := range rep.Figures {
		fmt.Fprintf(out, "  fig %-22s %.0f×%.0f mm   text %.1fpt\n",
			filepath.Base(f.Fig.SrcPath), f.WidthMM, f.HeightMM, f.TextPt)
	}
	for _, w := range rep.Warnings {
		fmt.Fprintf(errOut, "  ! %s\n", w)
	}
	if rep.Kept {
		fmt.Fprintf(errOut, "  work dir kept: %s\n", rep.WorkDir)
	}
}

// removeOnInterrupt removes the build's work directories on Ctrl-C or
// SIGTERM and exits as the shell would, 130: the default ends the process
// without a defer, and the directories stayed behind. The tools it runs share
// the terminal's process group and get the signal themselves. It returns the
// function that stops listening.
func removeOnInterrupt() func() {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
	done := make(chan struct{})
	go func() {
		select {
		case <-ch:
			build.RemoveTempDirs()
			os.Exit(130)
		case <-done:
		}
	}()
	return func() {
		signal.Stop(ch)
		close(done)
	}
}

// plural is "1 page", "3 pages".
func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}
