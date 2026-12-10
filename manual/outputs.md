# Word, PowerPoint and e-readers

Part of the [mdbrand](../README.md) manual.

## Word and Google Docs

```sh
mdbrand build informe.md --to docx        # informe.docx
mdbrand build informe.md --to pdf,docx    # both, from one preparation
```

or in the front matter, `mdbrand: {formats: [pdf, docx]}`. With neither, the
build writes a PDF, as it always has.

The `.docx` is made for the reader's Word, LibreOffice or Google Docs, and only
uses what all three keep: the cover is plain paragraphs, table rules are set on
cells, every size is direct formatting. What carries over from the PDF:

- the brand: colours, running header with the logo, page numbers, A4 and its
  margins, a cover (`report`), a title block (`note`), a letterhead and
  signature (`letter`);
- figures, rasterised at 300 dpi **at the size the PDF places them**, so their
  labels stay inside the legibility band;
- data, `{{words}}`, citations, numbered captions (*Figura 1*, *Tabla 1*);
- tables no narrower than their longest word, never split across rows, never
  leaving fewer than three rows on one side of a page break;
- a table of contents already filled in, which Word updates with page numbers
  when it opens the file;
- `numbersections: true` and `abstract:` — the abstract after the cover or the
  title block, in both outputs, titled in the document's language;
- the accent and link colours in footnotes as in the body;
- bare code blocks stepped down until they fit, as in the PDF.

A `\newpage`, `\pagebreak` or `\clearpage` starts a new page in Word too,
and, as in the PDF, adds none where a page already starts. Any other raw
LaTeX has no place in a Word file: it is left out, with a warning naming
each command. A formula Word's
equations cannot take — a macro of your own, an environment beyond amsmath —
would print as its TeX source, so it stops the build. Code is checked against
`fonts.office.mono` as prose is against the body face.

What does not: XeLaTeX's hyphenation and justification, and the guarantee that
the reader sees the faces you chose. **A `.docx` carries no fonts.** So a named
bundle must say which faces the Word file asks for, chosen for the readers'
machines rather than this one:

```yaml
fonts:
  office:
    body: Inter          # Google Docs offers only Google Fonts
    display: Montserrat  # never a licensed display face: the reader lacks it
    mono: Roboto Mono
```

A bundle without them stops a `--to docx` build and says so; the built-in
bundle uses Arial and Courier New, which every reader has. The build also
refuses a `.docx` that asks for any face besides those three — pandoc's own
template names Aptos and Consolas — and a picture linked as PDF, which Word
cannot show.

To open it in **Google Docs**, upload it converted, for instance with
[gog](https://github.com/openclaw/gogcli):

```sh
gog drive upload informe.docx --convert-to doc
```

The Markdown stays the source. A `.docx` edited by someone else does not come
back: carry the changes into the `.md` by hand, or have an assistant do it from
`pandoc informe.docx -t markdown`.

## PowerPoint

```sh
mdbrand build charla.md --to pptx         # charla.pptx
mdbrand build charla.md --to pdf,pptx     # the PDF deck and the .pptx
```

For a reader who must edit the deck: a `style: slides` document as a branded
`.pptx`, the same slides, brand and figures as the PDF deck. The PDF stays the
reference — the `.pptx` is laid out by the reader's PowerPoint in the reader's
fonts, so what mdbrand measures on the PDF it can only estimate here. A page
style refuses `pptx`, as a deck refuses `docx`.

What carries over:

- title and section slides on the bundle's `slides.background`, with its
  `art` and logo; every other slide with the footer — logo, confidentiality
  label, short title and slide number;
- type in `fonts.office`, at the PDF deck's proportions, titles left and bold;
- figures **at the PDF's size scaled to the slide** (×1.5875: the frame is
  160 × 90 mm, the slide 254 × 142.9 mm), rasterised at 300 ppi;
- two columns, `::: incremental` lists as one click per point, `::: notes` in
  the notes pane, tables ruled as in the PDF, code in `fonts.office.mono`,
  `[words]{.accent}` in `colors.accent`; footnotes on a closing slide titled
  in the deck's language.

What does not, and says so: a pause (`. . .`) is dropped with a warning — the
slide shows at once. A slide of three columns or two figures stops the build,
since pandoc would drop a column or move a figure to an untitled slide. The
slide number is "N" alone: a total written in would go stale at the first
slide the reader adds. A slide whose text does not fit is estimated by
rendering the deck in LibreOffice and warned about, by title; without
LibreOffice the build says it did not look. Build `--to pdf,pptx` and the PDF
measures every slide instead. Not tried in PowerPoint itself or in Google
Slides: open the result before sending it.

## E-readers

```sh
mdbrand build informe.md --to epub        # informe.epub
mdbrand build informe.md --to pdf,epub    # both
```

The document for reading on an e-reader or in Google Play Books: a `report`
or `note` as an EPUB 3 the reader reflows in its own face and size. `slides`
and `letter` refuse it. Designed for a 6" e-ink screen — a column of about
80 mm, sixteen greys, 300 ppi — the narrowest a reader comes, so it reads on
anything wider.

What carries over: title, subtitle, author, date and abstract on pandoc's
title page; the headings as the reader's contents menu (the nav, and a
`toc.ncx` for EPUB 2 readers), numbered when the document is; footnotes that
pop up; citations, tables, code, data and `{{words}}`; `[words]{.accent}` in
`colors.accent` and links in `colors.link`; figures **placed again for an 80 ×
100 mm screen** with the bundle's legibility band, and rasterised at 300 ppi —
a Vega-Lite chart whose labels would shrink under the floor there is drawn
again with a narrower `width`, so they keep their size (not one with a `width=`
on its block, or of several views).
What does not: no font is embedded or named (the reader's is the right one,
and a licensed face in a file copied to a device is a distribution), no
cover unless `mdbrand.cover` gives one, no running header, footer,
`reference` or `confidential`, and a
`::: {.keep}` keeps nothing, since a reflowed page has no breaks of its own.
Raw LaTeX is left out with a warning, as in a `.docx`.

`pandoc` wrote invalid packages at exit 0 — an empty date for a Spanish
`date:` — so every `.epub` goes through epubcheck, and an error stops the
build. The rest is estimated against the assumed screen, so it warns: a figure
whose labels fall under `min_text_pt` on the column (the reader can still
zoom it), chart series two of which are the same grey on e-ink (L\* under 15
apart: Amplía's grey text and blue link), code over 45 columns, which wraps,
a table whose longest words do not fit the column (its cells break them,
hyphenated where the reader can, rather than let the reader clip a column), and formulas, written as
MathML, which Adobe's engine and older Kobos show as text. The identifier is
the source's path, so a rebuilt file is the same book to the reader and keeps
its place. Not opened on a device here: open the result on yours.
