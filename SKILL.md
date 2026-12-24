---
name: mdbrand
description: Generate branded documents from Markdown with one command — A4 PDF reports, internal notes and letters with the client's logo on the cover and header; 16:9 slide decks for technical talks with printable speaker notes; the same document as a branded .docx for Word or Google Docs, a deck as .pptx, or an .epub for an e-reader. D2 diagrams and Vega-Lite charts are rendered and sized legibly, tables and charts read YAML/JSON/CSV data files, citations resolve from a .bib, figures, tables and equations are numbered and cross-referenced, key figures print as KPI cards, {{words}} counts to an essay's limit, a UPM doctoral thesis (tesis doctoral) gets its fixed pages and summaries, Typst can typeset instead of XeLaTeX (no TeX Live; PDF/A and PDF/UA), a forbid list stops a document that names what it must not, and every trap that would print a defective PDF stops the build naming the fix. Ships worked examples to start from (mdbrand example). Use INSTEAD of hand-rolling pandoc/XeLaTeX invocations, LaTeX preambles, reference.docx files or diagram renders. Load when asked for a PDF, Word/.docx, Google Docs, PowerPoint or e-reader/.epub version, report, propuesta, oferta, informe, nota interna, memo, carta, ensayo, monografía, presentación, charla, slides or deck from Markdown; when a document needs a cover, letterhead or logo; when a diagram, chart or data table must go into a PDF; or when a pandoc PDF build misbehaves (missing characters, illegible or page-eating figures, blank logo).
---

# mdbrand — branded documents from Markdown

Never assemble a pandoc command line, a LaTeX preamble or a diagram render by
hand: that path rediscovers the same traps every time. mdbrand holds them, and
a build that would print a defective document fails naming the fix.

## The loop

1. **Start from the nearest worked example**, never from an empty file. Its
   front matter is right and commented, and it shows the syntax of everything
   it uses.

   ```sh
   mdbrand example                    # what there is, and what each is for
   mdbrand example carta ./out        # writes ./out/carta.md (+ any data/, refs.bib)
   mdbrand example charla --show      # read one without writing anything
   ```

2. **Adapt it.** Replace the content, keep the shape. Set `mdbrand.brand` to
   the identity asked for (`mdbrand brand list` shows the installed bundles);
   leave `brand: none` when no identity was asked for — it builds anywhere.
3. **Build once:** `mdbrand build out/carta.md`. Everything comes from the
   front matter; there are no flags to remember. `--watch` is for a person
   beside a PDF viewer and never returns — do not run it in the foreground.
4. **Act on the exit status**, not on the wording of the message:

   | Status | Who acts | What to do |
   |---|---|---|
   | 0 | — | Built. Read stderr anyway: warnings (`  ! …`) do not stop a build. |
   | 1 | The document or bundle | The message names the fix. Apply it to the `.md` (or the bundle) and build again. |
   | 2 | The command line | Fix the command: a flag, an argument, a file that is not there. |
   | 3 | The machine | A tool, font or bundle is missing. Run `mdbrand doctor` and give the user its install command; do not edit the document around the gap. |

   On any non-zero status the PDF opens on a red **MDBRAND BUILD FAILED**
   page — the message, and the source lines it names — before the last good
   build's pages, each framed in red under a "BUILD FAILED" strip, so a user
   with it open sees the failure on whatever page they are reading. Never hand that
   PDF over as the document: fix the source and build again until it exits 0.

5. **Look at the pages before calling it done.** A zero exit says the build
   ran, not that the document is right.

   ```sh
   pdftoppm -f 1 -l 2 -r 60 -png out/carta.pdf p   # then read p-1.png, p-2.png
   ```

6. **Report** the paths and the result line the build printed — it gives the
   pages and the word count with its criterion. Quote that count; never count
   words yourself.

## Which example

| Asked for | Example | Style and what it shows |
|---|---|---|
| A report, proposal or offer for a client | `informe` | `report`: cover with reference and confidential label, table of contents, diagram, chart, table, code |
| An internal note or memo; a Word or Google Docs version | `nota` | `note`, `formats: [pdf, docx]`: title block, header from page 1, a status column in named colours |
| A formal letter | `carta` | `letter`: letterhead, recipient lines, place and date, subject, greeting, signature |
| Numbers kept in a spreadsheet, YAML or JSON; key figures | `datos` | `{{data…}}` values, ```` ```table ```` blocks, ```` ```kpi ```` cards, a CSV linked whole, a chart reading the same data |
| An essay with a word limit; anything with citations | `ensayo` | `{{words}}` on the cover, `{.nocount}`, `bibliography:` and `[@key, p. 12]` |
| Slides for a talk; speaker notes | `charla` | `slides`, `formats: [pdf, notes]`: sections, figures for the frame, columns, pauses, notes |
| A UPM doctoral thesis | `tesis` | `thesis`: fixed pages, front parts, chapters and appendix in files, `[@fig:x]` cross-references, `--to pdf,docx` |

They combine: a proposal quoting a price list is `informe` with the data and
table blocks of `datos`.

## Commands

```sh
mdbrand build doc.md              # build from the front matter; -q prints only the result
mdbrand example [name] [dir]      # worked examples, carried in the binary
mdbrand new doc.md --style note   # a bare scaffold, when no example is near
mdbrand data doc.md               # every {{data…}} name the document can use
mdbrand diagrams doc.md           # figure sizes and label point size, without a build
mdbrand audit doc.pdf             # check a PDF mdbrand did NOT build (a mandated LaTeX template)
mdbrand doctor                    # the toolchain, and the install command for what's missing
mdbrand brand list|show|validate|new|path   # validate takes a name, or a bundle's ./dir
```

When a university or a journal mandates its own LaTeX template, mdbrand does
not build the document: build it with the template, then run
`mdbrand audit doc.pdf --max-pages N --body-until References --paper a4`,
which reads the PDF and the `.log` beside it with mdbrand's checks and exits 1
on a defect; it prints the body's length ("body 9.6 up to References"), warns
on text under 6pt (with mutool) and a missing title or author, and
`--anonymous` stops a PDF that names its author. Draw figures at the width they are placed at (matplotlib
`figsize` in inches = that width, fonts 8–9 pt) instead of scaling them.

`mdbrand <cmd> --help` is the complete manual; read it rather than guess a flag.
Flags (`--brand`, `--style`, `--engine`, `--to`, `-o`, `--work`) override the front matter
for one build; a document should carry its own settings.

This file is embedded in the binary. If it looks out of step with the tool,
`mdbrand skill install --force` rewrites it from the installed binary, and
`mdbrand version` names that binary.

## Front matter

```yaml
---
title: "…"
subtitle: "…"                     # optional
author: "Departamento de Tecnología — Amplía Soluciones S.L."
date: "9 de octubre de 2026"
lang: es-ES                       # hyphenation, Tabla/Figura, 1.250,5 and charts in Spanish
toc: true                         # optional
numbersections: true              # optional; pandoc's own keys pass through
bibliography: refs.bib            # optional; one path or a list. Turns citations on
csl: apa.csl                      # optional, with a bibliography
mdbrand:
  brand: amplia                   # bundle name; none = built-in defaults
  style: report                   # report | note | letter | slides | thesis
  engine: latex                   # latex (default) | typst: who typesets the PDF and a deck's notes. See *Typst*
  pdf_standard: [a-2b, ua-1]      # optional, engine typst only: PDF/A for archives, PDF/UA for accessibility
  reference: "Oferta AS-2164-26"  # report cover, optional
  confidential: "Confidencial"    # report: cover + footers; note: title + footers; letter: under the date; slides: footer
  short_title: "Oferta Acme"      # the running header's title when the real one is too long
  cover: {image: portada.jpg, credit: "Delacroix, 1844"}  # report only: a picture on the cover, and the .epub's cover
  formats: [pdf, docx]            # pdf (default) | docx | notes | pptx | epub, in any combination
  wordcount: all                  # or {base: ib, include: [tables]}; default ib
  data: [precios/, extra.yaml, {tao: ../tao/data}]  # where {{data…}} reads; default data/ beside the document; a named root is data.tao.…
  forbid: [Globex, {pattern: '\bPROJ-\d+\b'}]     # what this document must not name. See *Hard rules*
  # letter only: to: [lines], place:, greeting:, signature: | (one line per line)
---
```

A key under `mdbrand:` that no option reads stops the build with "did you
mean". A title too long for the running header stops it asking for
`short_title`. Title, subtitle, author and date may carry inline Markdown
(`*Hamlet*`, `` `code` ``): the PDF sets it, the `.docx` prints its text.

`cover:` sets a JPEG or PNG on a report's cover, between the logo and the
title, at the height the title block leaves; `credit:` prints small under it.
Under 45 mm of room the build stops — shorten the title or subtitle. The
`.epub`'s cover is that page, so a reader's library shows the title too; the
`.docx` sets the picture in its own cover.

- `report` — cover with logo, header with logo from page 2, optional ToC.
- `note` — no cover; title block plus header from page 1.
- `letter` — letterhead; `title` prints as the subject line.
- `slides` — a 16:9 beamer deck. See *Slides*.
- `thesis` — a UPM doctoral thesis: the template's three fixed pages, roman
  then arabic numbers, lists, lettered appendices, a Resumen and an Abstract
  checked against the UPM's 4000 characters of plain text. See `manual/thesis.md`
  in the repository. Chapters in files of their own (`mdbrand.thesis.chapters:
  capitulos`), one `#` each. Start from `mdbrand example tesis`; without a
  bundle, `mdbrand.thesis.university` and `centre` name the school. Cross-references via pandoc-crossref (required,
  built for the running pandoc — except for the PDF under `engine: typst`,
  which numbers them itself): `{#fig:x}` on a figure, `[@fig:x]` prints
  "figura 2.1"; `capítulo [-@sec:x]` for a bare number. `--to pdf,docx` adds
  the director's Word copy (title block, crossref's numbers, page numbers are
  Word's — quote the PDF's); `--to epub` the e-reader's, without the fixed pages.

## The page

A report, note or letter is set at 11pt unless the front matter says
`fontsize:` (10pt, 11pt, 12pt), with the built-in bundle's 25mm margin: about
85 characters a line, where 10pt and 22mm gave 98. Both engines set the same
type — headings in the body face's bold at article's sizes, bold words in its
Bold (not ExtraBold), the display face only on the cover, running head and
footer, scaled to the body's x-height, and code in DejaVu Sans Mono at 0.9 of
the text, down to 7pt for a wide block. A running title too wide for the head
beside the logo stops the build: set `mdbrand.short_title`.

Page breaks are set as an editor would: no page ends on a heading or a table's
caption, a breaking table keeps its caption, header and first three rows
together and its last three rows together,
and no paragraph leaves one line alone at a foot or head. Figures float to the
top or foot of their page or the next, as in LaTeX; one straight under a
heading stays under it, and a `\newpage` first sets every figure still waiting. The PDF is read back,
and a page ending on a heading or a caption stops the build as mdbrand's own
defect; `::: {.keep}` around the heading and its first paragraph is the way
through until it is fixed.

## Word count

Every build prints the count; `{{words}}` in the body, front matter or a
caption puts it in the document, grouped for `lang` (4.512 in es). Braces
that must print as written — a name a tool passes on — are `\{\{y\}\}`. The default
criterion is the IB's (Extended Essay, TOK): prose, lists, headings, block
quotes and content footnotes count; code, figures and captions, tables, math,
citations, citation-only notes and the bibliography do not. A heading marked
`{.nocount}` drops its section (appendix, abstract with its own limit), and so
does a `::: {.nocount}` div. `mdbrand build --help` lists the parts a
`wordcount: {base, include}` can add. Near a hard limit, leave a margin: word
processors disagree by a percent or two.

## Data

Values the document quotes (specs, prices, a client's name) live in `data/`
beside it — YAML, JSON, CSV, TSV — and print with `{{data.file.key}}` in the
prose, captions or front matter (quote that scalar):

- `{{data.maquinas[m5.large].ram}}` — brackets for keys with dots
- `{{data.equipo.0.nombre}}` — an index
- `{{data.ec2[t3.micro].vcpu}}` — a record by its `id` field

Values print literally, Markdown characters included; tag a YAML value `!md`
to have it read as Markdown. A bare number takes the document's decimal mark
(`24.0` → `24,0` in Spanish, no thousands mark: `2025` stays); quote a
version (`"1.10"`) to keep its point; `1.065` (a thousands dot, as INE writes) is left as written. A CSV column with `1.333.535` or `1,90` in it reads its dots as thousands; a `1.065` in a column that does not say stops a total, `decimals:` or a sort — write `1065` or `1,065`. A wrong key stops the build listing the real ones.
Name anchor-only entries with a leading `_` (`_base: &base {…}`). Run
`mdbrand data doc.md` before writing placeholders instead of opening the files.
Another project's data goes in as a named root, `data: [data, {tao: ../tao/data}]`:
its files are `data.tao.principios…` in placeholders, `source: tao.principios`
in tables and `"data": {"name": "tao.principios"}` in charts.
No loops or conditions: prepare that content upstream.

Never type a table whose rows are in a data file:

````markdown
```table
source: maquinas              # data path; a mapping's key becomes the id column
where: {familia: m5}          # equality only; or rows: [id, id] to pick and order
columns: {id: Tipo, ram: {label: RAM, unit: GiB}, precio: {label: "€/h", decimals: 3}}
sort: -ram                    # one field; - descends
total: [ram, precio]          # optional: an exact Total row
transpose: true               # optional: records become columns
caption: Instancias m5
```
````

A ```` ```kpi ```` block is a row of key figures as boxes. It has mdlive's
syntax, so the same source builds the page and the PDF:

````markdown
```kpi caption="Situación a 30 de noviembre"
- label: Nodos conectados       # required
  value: data.flota[GW-05].nodos  # required: a number, a text or a data path
  unit: nodos                   # bound to the value with a no-break space
  decimals: 0                   # optional; else the digits as written
  delta: 12.5                   # a number: sign, arrow, and ok/ko colour
  delta_unit: "%"
  better: up                    # up (default), down, or none (always grey)
  note: frente a octubre
```
````

Numbers print as a table prints them (`1.250.000`, `13,60`, a real minus
sign). The page sets at most four boxes to a row, edged in the brand's
primary; a .docx, .pptx or .epub gets the same rows as a table. An unknown key,
a missing label or value, a change that is not a number, and a data path that
leads nowhere stop the build.

Or `![Caption](data/file.csv)` alone on a line for a whole file. A CSV's
separator, BOM and decimal commas are handled; Latin-1 and ragged rows are
refused. A missing field fails the build: write `field: ~` for an empty cell.
A chart reads the same records with `"data": {"name": "maquinas"}` — prefer it
to a url when a table shows the same numbers.

Every table, data or hand-written, is kept together (no page break leaves fewer
than three rows on a side) and labelled *Tabla* in Spanish. Do not add
`\needspace` or raw LaTeX for either. A row cannot break across pages, so one
taller than the page fails the build: keep long prose out of cells.
A heading straight above a table goes over to the next page with it, so no
paragraph is needed between them. Write the separator as `|---|---|`: in a
wide table mdbrand sizes each column from its cells — never under its
longest word, a cell of up to 12 characters kept on one line, a citation
counted as the number it prints; dashes of different lengths are kept as the author's widths.

## Citations

`bibliography:` is the whole switch: `@key` and `[@key, p. 42]` resolve, and
the list lands where the document puts `::: {#refs}` (under a `# Referencias
{.nocount}` heading), or at the end. `csl:` picks the style. Paths resolve
against the document. A missing `.bib` or a key with no entry stops the build:
pandoc alone exits 0 and prints `(key?)` in the middle of a sentence. Entries
may instead sit in the front matter under `references:`. A `[@key]` with
neither stops the build too.

`[@fig:x]` is a cross-reference, not a citation. In a report, note or thesis,
label a figure `![Caption](x.d2){#fig:x}` (a fenced one: ```` ```d2 #fig:x caption="…" ````; no caption, no number, and the build stops),
a table `: Caption {#tbl:x}` under it, an equation `$$…$$ {#eq:x}`, a numbered
heading `{#sec:x}` (with `numbersections: true`; else the build stops); `[@fig:x]` then prints "figure 1" in the PDF, the .docx
and the .epub, on either engine, in the document's `lang` (en, es, de, fr,
it, pt, ca, nl; "Abbildung 1" in German). `[@fig:a; @fig:b]` prints "figures 1, 2";
`[-@fig:a]` the bare number. Only a labelled equation is numbered: a
hand-written `\qquad (3)` stays as written. pandoc-crossref does the
numbering (`mdbrand doctor`); Typst's PDF needs none. A reference to a label
nothing carries stops the build. A deck or a letter does not number: write
"Figure 3", and leave equations unlabelled — a `{#eq:x}` there stops the build.

## Diagrams and charts

D2 for architecture, sequence, state and flow; Vega-Lite for data. Inline fence
or side file, both rendered, sized and placed:

````markdown
```d2 caption="Arquitectura"
direction: right
api -> cola -> worker
```

![Latencia p95](diagrams/latencia.vl.json)
````

Fences: `d2`, `vegalite`/`vega`/`vl`. Attributes: `caption="…"`, `width=120mm`,
`scale=0.4`. `width=` takes mm, cm, in, pt or a share of the measure (`80%`);
a width that puts the figure past the margin or makes it taller than the page
fails the build with the width that fits — leave it out unless you need it.
To show a fence or a picture link as an example, put it inside code (a
````` ````markdown ````` fence, `~~~`, or a code span): there it prints as written.

mdlive's click-by-click blocks build here too, so one source makes the talk's
page and its PDF; the PDF is each at rest:

- ```` ```scene caption="…" {#fig:x} ```` — its YAML's `d2: |` or
  `diagram: x.d2` is drawn as a `d2` fence would be, the root board only;
  `steps:` and `speed:` are mdlive's and are not printed. One with neither stops the build.
  In a deck (`style: slides`, PDF and .pptx) the slide is printed once per
  click: what `show:` has not yet shown is gone, a `state:` is drawn as
  mdlive draws it (down: red dashes, faded, a ✕; degraded: accent dashes;
  off: faded; ok: green, or plain again over another state), `highlight:`
  strokes in the accent, `at:` rings its shape from that step on, `focus:`
  and `dim:` fade the rest, `board:` draws that layer, and the step's
  `say:` is the caption. `zoom:` is not printed: the whole diagram is. A step naming a shape its board lacks
  stops the build; one slide holds one scene.
- ```` ```terminal title="…" prompt="PS>" ```` — the session prints as a
  listing; the attributes are mdlive's.
- ```` ```vegalite steps=N ```` (or `{steps=N}` after a link) — the spec's
  param `step` is set to N, so the chart prints at its last step. `steps=N`
  without that param, or the param without `steps=N`, stops the build.

- **Sizing is the tool's.** Each figure is placed at the widest size that fits
  the measure, keeps its labels inside the brand's `min_text_pt..max_text_pt`
  and stays under `max_height_mm`. When that is impossible the build fails with
  fixes in order of preference. Never "fix" it by scaling the whole figure
  down; `mdbrand diagrams doc.md` shows the numbers without a build.
- **Do not write font sizes into a .d2.** mdbrand sets them on a copy of the
  source; declaring any `font-size` turns that off.
- **Only the root `direction:` shapes a d2 layout** — inside a container d2
  ignores it. `vars: { d2-config: { layout-engine: elk } }` packs some graphs
  tighter than dagre; look at the result before keeping it.
- **Colours come from the brand** where the source is silent: bars and shapes
  in the primary and its tints, lines darkened to 3:1 if needed, axes in the
  text colour. Do not paste colours or a d2 theme to brand a figure — what the
  source sets wins, so a hard-coded colour is what stops it following the
  bundle. `figures: {palette: [...]}` in brand.yaml fixes series colours.
- **Faces:** chart text is set in the body face when fontconfig has it; d2
  labels print in fontconfig's default sans (d2 only reads TrueType files).
- **Chart data** may be a file: `"data": {"url": "data/ventas.csv"}` resolves
  against the document (fence) or the spec (side file). A missing file or an
  `https://` URL stops the build — `vl2svg` would draw empty axes and exit 0.
  A CSV is read by mdbrand's own parser, as tables read it: `;` or `,`, and a
  decimal comma is a number where `lang` writes one.
  In a decimal-comma `lang` numbers print as that language writes them
  (`30.000`, `30 000` in French), and month names too in es, ca, de, fr, it,
  nl, da and pt; a dated chart in a language without them (gl, eu) stops.
- **Pictures:** an `.svg` made elsewhere is treated as a figure (sized, checked
  for legibility); PNG, JPEG and PDF keep their markup. A missing picture stops
  the build by name (inline, by reference, or `<path with spaces>`); a PNG or
  JPEG stretched under 72 ppi stops it too (under
  150 warns), naming the width that prints well — use a larger original.
- **No `|md|` blocks in d2**: they become `<foreignObject>`, which the PDF
  route drops in silence, so the build refuses them.
- **Quote a d2 label that holds `#`**: `b: "HSM con PKCS#11" {`. d2 reads an
  unquoted `#` as a comment and drops the rest of the line, brace included;
  the build stops on one glued to a word or before a digit. A d2 error in a
  fence names the block by its caption and the line inside the block.
- **A chart field the data lacks fails the build** — a typo drew an empty
  chart, or one bar labelled undefined; the message names the nearest column.
- **A picture inside a figure** — `<image href>` in a linked SVG, a Vega
  `image` mark's `url` — resolves against the SVG's or the document's
  directory and is embedded; a missing or remote one stops the build.

## Code blocks

A block is set at the largest size whose longest line fits the measure,
stepping down to `\footnotesize`. A fence **with a language** wraps what still
does not fit, marked with an arrow; a **bare fence** is never wrapped, because
it may hold an ASCII diagram. So put the language on real code and leave it off
pictures. A block still too wide is warned about with the columns it has and
the columns that fit; one so wide it runs off the paper fails the build.

## Coloured words

`[words]{.accent}` sets them in the bundle's `colors.accent` (its primary
unless it names one). For words that sort things into kinds — a table's
status column — there are named colours, built into every bundle:

```markdown
| Partida   | Bloque             |
|:----------|:-------------------|
| Licencias | **[Verde]{.ok}**   |
| Viajes    | **[Rojo]{.ko}**    |
| Formación | **[Gris]{.muted}** |
```

`.ok` green, `.ko` red, `.muted` grey; a bundle redefines them or adds its
own under `colors.named` (`pending: "8A6D00"`). They print in the PDF, the
deck, the `.docx`, the `.pptx` and the `.epub`, in text, in cells and in bold.
A class one slip from a colour's name (`.kko`, `.OK`) stops the build with
"did you mean"; other classes are left alone. Those are the only colours:
`color=`, `colour=`, `style=`, `bgcolor=` (on a span, div, heading, code or
link) and a `::: {.accent}` or `::: {.ok}` block stop the build,
because pandoc drops them in silence. Use them for a phrase, not a paragraph.
Under 4.5:1 against white a deck stops and a page warns, naming a darker shade
to put in the bundle.

## Blocks that must not break

`::: {.keep}` … `:::` keeps everything inside on one page: when it does not
fit in what is left, it starts the next page whole, leaving a gap at the
foot. Use it for cards, recipes, exercises — a heading and what belongs under
it. Headings (`### E07 · Name {-}`), `{{data…}}`, `.accent` and footnotes work
inside; use `::::` on the outer fence when the block holds another div.

```markdown
:::: {.keep}
### E07 · Cuarta pared {-}

Five short paragraphs that must be read together.
::::
```

A block taller than a page stops the build, naming it by its first heading:
split it. Inside another `.keep`, or on a slide, it is refused. In a `.docx`
every paragraph of the block keeps with the next, which Word and Google Docs
honour; a .docx cannot be measured, so a long block there simply breaks.

A heading starts the next page unless three lines of its text fit below it
(bundle `page.keep_heading_lines`, `0` off), so none is left at the foot.

## Slides

`style: slides` makes a 16:9 deck (160 × 90 mm) from the same Markdown, bundle
and figures. Start from `mdbrand example charla`.

- `#` opens a section with a cover slide; `##` is one slide. Use `##` for every
  slide: text under a `#` alone becomes a slide titled by the section.
- `:::: columns` / `::: column` for two columns.
- `. . .` on a line of its own pauses; `::: incremental` around a list reveals
  it point by point. A slide with pauses is one slide: one number, judged by
  its fullest step.
- A deck shared with mdlive may carry reveal's syntax: `.fragment` prints as
  plain text and `code-line-numbers` is ignored, while `{background-color=…}` or
  `{background-image=…}` on a `##` warns by slide title, since the PDF does not
  paint it.
- `::: notes` holds what to say; it never prints on a slide. With `notes` in
  `formats` (`formats: [pdf, notes]`, or `--to pdf,notes`) the build also writes
  `<name>-notes.pdf` (`talk.md` → `talk-notes.pdf`): every slide at half size
  beside its note, two to an A4 sheet, pauses shown whole. A note has room for
  17 lines; a longer one stops the build by the slide's title.
- The footer numbers slides out of the total (`8 / 24`), covers included.
- Figures get 140 × 48 mm at most and a band of 8.5–14 pt: draw them wide and
  low (`direction: right`), with few edge labels.
- **A slide that does not fit stops the build**, by title and millimetres.
  Split it with another `##` or cut it. With one figure on the slide the error
  names the exact `width=NNmm` to put on its block, or says no width keeps its
  labels legible. A line too wide for the slide or its `::: column` stops it
  too, by slide number and title, and so does a footer whose title or
  `confidential:` label pushes the number off (set `short_title:`).
- A figure inside `::: column` is sized for that column (its `width="40%"`,
  or pandoc's 0.48 of the slide): a chart there needs larger labels.
- A note with a word too wide for its column stops `--to notes`.
- A deck refuses `docx`; a page refuses `notes`.
- The bundle may add `slides: {background, foreground, logo, art, logo_width,
  logo_width_cover, diagrams: {min_text_pt, max_text_pt}}`; colours are held
  to WCAG contrast and a failing pair stops the deck. A square logo wants
  `logo_width_cover` near 15mm; a title slide it overfills names the width
  that fits.

## Word and Google Docs

`formats: [pdf, docx]` (or `--to pdf,docx`) writes a branded `.docx` beside the
PDF from the same document: cover, header, numbered captions, figures at their
PDF size, tables that never break a word, a filled table of contents. The PDF
stays the reference; offer the `.docx` when someone needs to edit or comment.

- A named bundle needs `fonts.office: {body, display, mono}` — faces the
  readers have (Google Docs: Google Fonts only). Without it the build stops and
  prints the block to add. Never put a licensed face there.
- A picture linked as PDF stops a `.docx` build: export it as SVG or PNG.
- `\newpage` breaks the page in the `.docx` as in the PDF. Other raw LaTeX
  is left out of the `.docx` with a warning; a formula Word cannot
  take (custom macro, non-amsmath environment) stops it. `abstract:` and
  `numbersections:` carry over.
- Google Docs: `gog drive upload x.docx --convert-to doc`.
- It is one-way: carry edits made in Word or Docs back into the `.md`
  (`pandoc x.docx -t markdown` helps to see them).

## PowerPoint

`--to pptx` (or `formats: [pdf, pptx]`) writes a deck as a branded `.pptx`
for someone who must edit it. Only `style: slides`; the PDF stays the
reference — offer the `.pptx` when asked for an editable deck.

- Needs `fonts.office`, as the `.docx` does.
- Figures keep their PDF size, scaled to the slide; pictures as PDF stop it.
- Pauses (`. . .`) are dropped with a warning; three columns or two figures on
  one slide stop the build — split the slide.
- Text that does not fit is estimated with LibreOffice (`soffice`) and warned
  about by slide title; `--to pdf,pptx` measures it on the PDF instead.

## E-readers

`--to epub` (or `formats: [pdf, epub]`) writes a `report` or `note` for an
e-reader or Google Play Books: reflowed in the reader's face, nav as the
contents, pop-up footnotes, figures re-placed for a 6" screen (80 × 100 mm)
at 300 ppi; a Vega-Lite chart is redrawn narrower so its labels keep their
size. Offer it when the owner wants to read a document, not print it.

- Needs `epubcheck` installed; the package is validated and an error stops it.
- `slides` and `letter` refuse it; no cover, no fonts, no footer, no
  `reference`/`confidential`; raw LaTeX is left out with a warning.
- Warnings, not errors (the screen is assumed): figure labels under the floor
  on the column, chart series one grey on e-ink (order `figures.palette` by
  lightness), code over 45 columns, tables wider than the column, MathML.

## Typst

`engine: typst` (or `--engine typst`) typesets the PDF and a deck's speaker
notes with [Typst](https://typst.app) instead of XeLaTeX: every style, the same
bundle, figures, data and checks — a defect still stops the build by name — in
about half the time, with no TeX Live on the machine. XeLaTeX is the default;
choose Typst per document, or for every document on a machine with
`engine: typst` in `mdbrand config` (flag > front matter > config). The
result line says which engine set the PDF (`engine typst`): read it before
assuming XeLaTeX. What changes for the author:

- Raw LaTeX (`\textcolor{…}`, `\vspace`) stops the build, since Typst
  cannot set it. A `\newpage` on a line of its own breaks the page, as in
  XeLaTeX. Write it in Markdown; a cross-reference is `[@fig:x]`,
  `[@tbl:x]`, `[@eq:x]`, `[@sec:x]` on a `{#fig:x}` label, as on XeLaTeX.
- `pdf_standard: [a-2b, ua-1]` (in the document or the bundle) makes Typst
  write a conforming PDF/A or PDF/UA and refuse one that would not conform.
  Under PDF/UA every picture needs a description — `![A map of the
  region](map.png)`; a figure's caption serves, a formula reads out as its TeX.
  A PDF picture cannot go in: give it as SVG, PNG or JPEG. XeLaTeX cannot
  promise either standard, so `engine: latex` with one stops the build.
- `fontsize: 12pt` is honoured. A pandoc variable only XeLaTeX's template
  reads — `monofont`, `sansfont`, `indent`, `documentclass`, `classoption`… —
  stops the build: remove it or build with `--engine latex`.
- Only the bundle's faces are used. Code is set in DejaVu Sans Mono, and a
  built-in bundle, where Inter is absent, falls back to Libertinus Serif.
- The page is close to XeLaTeX's but not the same: breaks fall elsewhere, so
  quote page numbers from the PDF that was built.
- Only a labelled equation, `$$…$$ {#eq:x}`, is numbered, as in XeLaTeX; a
  hand-written `\qquad (3)` prints once, as written.

## Brand bundles

`brands_dir` (see `mdbrand config`) holds one directory per identity:
`brand.yaml` plus a logo. `mdbrand brand new <name>` creates one;
`mdbrand brand validate <name>` (or `./dir`, a bundle anywhere) catches what would print wrong — an SVG that
merely wraps a bitmap, artwork outside the `viewBox`, a `data:` URI that
converts to a blank page, a display font whose path moved, colours that are not
6-digit hex, slide colours under WCAG contrast.

- `requires: "0.26"` names the mdbrand a bundle needs; an older binary stops
  and names the release to upgrade to. A key no setting reads stops every build
  with that bundle, by its dotted path and the nearest real key: fix the key,
  never delete `requires:` to get past it.
- Tune `colors` (primary, accent, link, text, rule), `fonts.body`,
  `fonts.display`, `fonts.fallback`, `fonts.synthesize`, `fonts.office`, `page.margin`,
  `page.linestretch`, `page.logo_width_*` and the `diagrams` numbers.
- `logo_secondary:` adds a second mark on the cover only (co-branding).
- **Do not set `page.headheight`.** mdbrand sizes the header from the logo's
  real height; a declared one too small fails the build with both fixes.
- **Never put a licensed font or a client logo in a repository that can be
  read anonymously.** A private or internal bundle may carry its font
  (`fonts.display.path: [fonts/otf]`, relative to the bundle); a public one
  leaves it out and lets fontconfig find an installed copy.

## Hard rules

- **A missing glyph fails the build**, naming the character and the font — a
  font without `☐` prints nothing at all. Fix the text, change `fonts.body`, or
  declare a `fonts.fallback` that covers it. `--allow-missing-glyphs` only when
  the holes are truly wanted.
- **A link to an anchor nothing carries fails the build**, naming the nearest
  that exists: a heading's anchor is its text in lower case with hyphens
  (`# Set-up` is `#set-up`), or give it one: `# Set-up {#setup}`. A raw
  `\ref{…}` or `\cite{…}` to nothing fails too — it would print `??`.
- **Raw HTML fails the build** — `<br>`, `<b>`, `<img>`, `<table>`: neither
  output prints it. Write the Markdown the message names (a trailing `\` for a
  break, `**bold**`, `![caption](x.png)`, a pipe table). Comments pass.
- **A style the body face lacks fails the build** — italic, bold or small caps
  that would print in the regular face. For italic or bold the bundle declares
  `fonts.synthesize: [italic]` (or `[bold]`), or changes `fonts.body`; small
  caps cannot be drawn, so drop `[words]{.smallcaps}` or change the face.
- **The text layer must read as the text.** A PDF that prints "(SD1)" and
  copies as private-use characters fails the build: plagiarism checkers and
  screen readers read that layer.
- **`header-includes`, `include-before` and `include-after` are refused**, not
  applied: mdbrand owns the preamble, and pandoc would drop them in silence.
  Anything a document needs there belongs in the bundle. The rest of the front
  matter reaches pandoc untouched.
- **A document that names what it must not fails the build**, naming the file,
  line and rule. Nothing is listed by default; each source lists its own. A
  word matches whole and ignoring case, `{pattern: …}` is a Go regular
  expression. Three lists add up:

  ```yaml
  # ~/.config/mdbrand/config.yaml
  forbid: [Globex]                 # every document
  forbid_brand:
    acme: [Initech, ProductoX]     # documents built with the acme bundle
  # front matter
  mdbrand:
    forbid: [{pattern: '\bPROJ-\d+\b'}]
  ```

  It reads the body, the front matter's values and every file the document
  reads (data, figures); not the bundle's files, nor a `.bib`/`.csl`, which
  print only what is cited. mdlive stops on the same `mdbrand.forbid`. Fix: take
  the word out — a client's data reproduced for a demo is renamed.
- **XeLaTeX or Typst, and mdbrand runs them**: never call pandoc's PDF engine,
  `typst compile` or d2's own PDF export by hand.

## When a build looks wrong

`--work ./out` keeps everything: the generated `.tex` and preamble, the
rewritten Markdown, every figure as SVG and PDF, and the full XeLaTeX log —
under Typst, the `.typ` and the Markdown pandoc wrote it from. Read the log
before theorising. `pdffonts x.pdf` says which faces were embedded;
`pdfinfo x.pdf` gives page size and count.

An overfull line is reported on stderr with how far it ran and the text it
could not fit — enough to find it in the Markdown. Do not discard stderr and
then call the document finished. A line that runs past the margin and off the
sheet is cut there, and fails the build naming the word: write a URL as
`<https://…>` or a path as `` `code` ``, which break.

## Dependencies

`mdbrand doctor` checks all of these and prints, for anything missing, the
install command and the project's page.

- Always: [pandoc](https://pandoc.org) and
  [rsvg-convert](https://gitlab.gnome.org/GNOME/librsvg), 2.41 or later: 2.40,
  the usual Windows build, prints d2's masks as black boxes and the build stops
  (exit 3). On Windows take MSYS2's: `pacman -S mingw-w64-x86_64-librsvg`.
- A PDF with `engine: latex` (the default): XeLaTeX from
  [TeX Live](https://tug.org/texlive/), beamer and pgf for decks.
- Documents with figures: [d2](https://d2lang.com) for diagrams;
  [vega-cli](https://github.com/vega/vega/tree/main/packages/vega-cli) and
  vega-lite for charts — 6.4.0 or later in a decimal-comma language.
- `engine: typst` only: [typst](https://github.com/typst/typst/releases)
  in place of XeLaTeX (`cargo install --locked typst-cli`, `brew install typst`),
  pandoc 3.7 or later, and `pdffonts` and `pdftotext` from
  [poppler](https://poppler.freedesktop.org/) (`apt install poppler-utils`),
  which read Typst's PDF back; any of them missing stops the build (exit 3).
- A thesis, or a document that labels `{#fig:x}`, built as a .docx, an .epub
  or XeLaTeX's PDF: [pandoc-crossref](https://github.com/lierdakil/pandoc-crossref/releases),
  the release built for your pandoc — missing or mismatched stops (exit 3).
- Recommended under XeLaTeX: `pdftotext` (poppler), which reads each PDF back
  for its text layer, its headings and the page feet; without it the build
  warns that none of that was checked.
- `--to pptx`: LibreOffice (`soffice`) for the overflow estimate, else a
  warning. `mdbrand audit`: `mutool` (mupdf-tools).
- Fonts: the bundle's body face, found through fontconfig. A named bundle whose
  face is absent stops the build (exit 3); `brand: none` falls back to Latin
  Modern and builds on a bare machine.
