# The page, Typst, PDF/A and PDF/UA

Part of the [mdbrand](../README.md) manual.

## The page

Both engines set a page the same way, by what an editor would ask of it:

- **Line length.** A report, note or letter is 11pt unless `fontsize:` says
  otherwise, and the built-in bundle's margin is 25mm: about 85 characters a
  line. At 10pt and 22mm a line of Inter held 98, past where the eye finds the
  next one without searching. A bundle's own `page.margin` still wins.
- **One family for the text.** Headings are the body face's bold, at article's
  `\Large` and `\large`; bold words are its Bold, not its ExtraBold. The display
  face keeps the places that carry the identity — cover, running head,
  footer — scaled to the body's x-height, as fontspec does under pandoc.
- **Code** is DejaVu Sans Mono at 0.9 of the text, stepping down to 7pt before
  a block is let run past the measure.
- **Spacing** follows article: baselines at its `\baselineskip` times the
  bundle's `linestretch`, paragraphs half a line apart, the same space around
  headings, the running head `headsep` above the text and the footer 30pt below.
- **Page breaks.** No page ends on a heading or on a table's caption: a run of
  headings goes over with the first lines of its text, and a table that breaks
  keeps its caption, header and first three rows on the page it starts, and
  its last three rows on the page it ends. No
  paragraph leaves a single line at a page's foot or head, and XeLaTeX does not
  end a page on a hyphen. The finished PDF is read back like a proof, and a
  page that ends on a heading or a caption stops the build — after XeLaTeX has
  set it again with that heading moved over, and a heading followed straight by
  a figure keeps it beneath it. A `\newpage` sets every figure still waiting
  before the new page starts. A figure floats to
  the top or foot of its page or the next, so a figure that does not fit
  leaves no blank at a page's foot, and a page of figures alone is made only
  when they nearly fill it.
- **Tables** set their cells left unless a column says otherwise, and a word
  wider than its column is hyphenated once, on both engines — never in a
  header, and a word that would take three pieces stops the build.
- **Table heads** are bold.

## Typst

XeLaTeX typesets every PDF unless a document says otherwise. `engine: typst`
under `mdbrand:` — or `--engine typst`, or `engine: typst` in the
configuration — hands the PDF and a deck's speaker notes to
[Typst](https://typst.app) instead. Every style is there: report, note,
letter, slides and thesis, with the same bundle, the same sized figures and
data, and the same rule that a defect stops the build by name. Typst writes
no log that would name one, so the template measures what XeLaTeX's log used
to witness — a slide that does not fit, a block that cannot be kept — and
stops; the PDF is then read back for faces nobody
chose, a text layer that copies wrong, headings that never printed, lines
past the measure and pictures under their resolution.

What it buys: a build in about half the time, and a 56 MB program where TeX
Live is 2 GB. What changes for the author:

- Raw LaTeX in the Markdown (`\textcolor{…}`, `\vspace`) stops the build:
  Typst cannot set it. A `\newpage` on a line of its own is the exception:
  Typst breaks the page, and not where one already starts. A cross-reference is `[@fig:x]`, `[@tbl:x]` or
  `[@sec:x]` on a `{#fig:x}` label, in any style.
- `fontsize:` is honoured, headings sized as article's are. A
  pandoc variable only XeLaTeX's template reads — `monofont`, `sansfont`,
  `mathfont`, `indent`, `documentclass`, `classoption`, `secnumdepth` — stops
  the build by name instead of being dropped.
- Only the bundle's faces are used, never the machine's; the built-in
  bundle's body falls back to Libertinus Serif.
- Type and spacing are XeLaTeX's (see "The page"); page breaks can still fall
  elsewhere.
- Only a labelled formula, `$$…$$ {#eq:x}`, is numbered, as in XeLaTeX.
- A thesis's PDF needs no pandoc-crossref: Typst numbers figures, tables,
  equations and chapters itself. Its `.docx` and `.epub` still take their
  numbers from pandoc-crossref.

The `.docx`, `.pptx` and `.epub` have no typesetter to choose and are written
the same way under either engine.

## PDF/A and PDF/UA

A tender, an archive or a thesis repository may ask for PDF/A, and a public
body for an accessible PDF/UA. Typst writes both and refuses a document that
would not conform, so either is one line, in the document or in a bundle that
must always meet it:

```yaml
mdbrand:
  engine: typst
  pdf_standard: [a-2b, ua-1]   # a-1a a-1b a-2a a-2b a-2u a-3a a-3b a-3u a-4 a-4e a-4f, ua-1, 1.4 … 2.0
```

- Figures are placed as SVGs with their text in outlines, because Typst
  cannot embed a PDF under either standard; a PDF logo is redrawn the same
  way. A picture the author gave as a PDF stops the build: give it as SVG,
  PNG or JPEG.
- PDF/UA, and PDF/A's accessible levels, read every picture out by its alt
  text: a figure's caption, the description in `![…](…)`, the bundle's name
  for its logo, a formula's TeX. A picture with no description stops the
  build by file.
- XeLaTeX cannot promise either, so a standard under `engine: latex` stops
  the build instead of printing a PDF that only claims it.

Typst checks conformance as it writes; an external validator such as
[veraPDF](https://verapdf.org) is the second opinion a filing office may run.
