# CLAUDE.md — working on mdbrand

Instructions for an agent working **on this codebase**. What the tool does and
how to *use* it is in [README.md](README.md) and [SKILL.md](SKILL.md); do not
restate that here.

## What this is, and what it refuses to be

A Go CLI that turns Markdown into a branded A4 PDF: pandoc for Markdown→LaTeX,
XeLaTeX for LaTeX→PDF, a brand bundle for the identity, D2 and Vega-Lite figures
rendered and sized so their text is legible on paper.

It exists because every A4 document used to mean re-deriving the same decisions
and rediscovering the same traps. So the traps are behaviour, not documentation:
**a build that would produce a defective PDF must fail, naming the fix.** Adding
a knob that lets a defect through is the wrong direction.

Non-goals: a general pandoc wrapper, a web page or an HTML export, slide
layouts of the author's own, a template language for users. It renders
documents that look like the ones in `examples/`, and decks that look like
`testdata/slides.md`. The `.pptx` (`--to pptx`) is the deck for a reader who
must edit it: the same slides, brand and figures, and nothing the PDF deck did
not already say — never a second design. The `.epub` (`--to epub`) is the same
document for the owner's own e-reader — reflowed, the reader's type, the PDF's
figures and structure — and never a site, a theme or a publishing format with
a cover to design.

`style: thesis` is a doctoral thesis as the UPM's template lays it out —
three fixed pages, two measured summaries, chapters, lists and appendices —
and never a second university's rules, a chapter include mechanism of the
author's own, or a knob on those pages.

The PDF is the product. `--to docx` writes the same document for readers who
need Word or Google Docs, `--to pptx` a deck for one who must edit it, and
`--to epub` the document for an e-reader; all three are strictly additive: nothing on the PDF's path
may change for it. A change near `internal/build` proves that by building every
fixture before and after and diffing the generated `.tex`, Markdown and the
PDFs' text — byte for byte. `style: slides` is held to the same rule: a deck
for technical talks, on the PDF's own path, where the page's output does not
move by a byte. The preamble pieces both share live in `partials.tex.tmpl`.

## Layout

```
main.go                  //go:embed SKILL.md (a directive cannot reach outside
                         //  its own package, and SKILL.md belongs at the root)
cmd/                     cobra commands; the help text IS the manual
internal/brand/          brand.yaml: parsing, defaults, validation, font resolution
internal/doc/            front matter, and extracting figures from the body
internal/data/           data/ files and the {{data…}} placeholders
internal/mdtext/         where Markdown prose ends and code or math begins
internal/fig/            diagram source -> SVG -> PDF, and the print sizing maths
internal/tex/            templates/*.tmpl + escaping + page arithmetic;
                         slides.tex.tmpl is the deck's preamble, beside the page's
internal/docx/           reference.docx from the brand, cover and letterhead
                         as OOXML, repairs over pandoc's .docx; a pure leaf
internal/epub/           the .epub's metadata, stylesheet, grey and width
                         estimates, epubcheck's report; a pure leaf
internal/pptx/           reference.pptx from the brand, repairs over pandoc's
                         .pptx, the overflow estimate; a pure leaf
internal/build/          the pipeline: prepare.go is what every output format
                         shares (brand, data, words, sized figures); pdf.go is
                         the PDF's own, and owns the xelatex run and its log;
                         docx.go is the .docx's, pptx.go and epub.go theirs;
                         typst*.go and typst.lua are engine typst's PDF
internal/run/            external commands, with their output on failure
internal/exit/           exit statuses: 1 defect, 2 usage, 3 environment
internal/contract/       the golden check behind testdata/contract/
scripts/torture.sh       builds the fixtures and reads the PDFs and logs
testdata/                torture.md, which must come out clean, and
                         traps/, which must each fail naming the fix
```

Imports run one way, and `.golangci.yml` enforces it with depguard rather than
trusting this paragraph — which, unenforced, had drifted from the code:

- `cmd` is the composition root and may import any package.
- `internal/build` is the only orchestrator. No other internal package imports
  it, and none imports `cmd`, so a second output format can sit beside the
  first without either knowing about the other.
- `os/exec` is imported only by `internal/run`, which is what puts a failed
  tool's own output into the error.

Existing exceptions and complexity debt are listed by name under `exclusions`
in `.golangci.yml`. Remove an entry when its function is next touched; add one
only with the reason written beside it.

## Invariants. Each of these was a real defect; each has a test

Do not relax one without understanding what it cost.

1. **XeLaTeX, never pdflatex.** pdflatex cannot take the Unicode these
   documents carry. XeLaTeX is the default engine; Typst is the only other one
   (invariant 28), and no third is added for a knob's sake.
2. **mdbrand runs xelatex itself**, rather than pandoc's `--pdf-engine`, because
   pandoc discards the engine's log and that log is the only place a missing
   glyph is reported. A font without `☐` prints *nothing*.
   → a missing glyph fails the build, naming character and font.
3. **Figures are sized, never merely scaled.** A figure is placed at the widest
   width that keeps its labels inside `min_text_pt..max_text_pt` and its height
   under `max_height_mm`. If that is impossible the build fails with the fix
   (raise the source font size, lower the scale by the same factor). Scaling a
   diagram down takes its text with it — that is the failure, not the remedy.
   → `internal/fig/fig_test.go` pins the px→pt→mm chain.
4. **Source → SVG → `rsvg-convert` → PDF, for both D2 and Vega-Lite.** d2's own
   PDF export downloads a Playwright driver from URLs that 404. `vl2pdf` writes
   points equal to the spec's pixels, so mixing routes puts two charts with the
   same spec width 33% apart on the page.
5. **`<foreignObject>` is refused before rendering.** `rsvg-convert` drops it
   silently, so a d2 `|md|` block would vanish from the PDF with no warning.
   It reads the SVG's copy in the work directory, where a relative
   `<image href>` led nowhere: a photo in a linked SVG, or a Vega image mark,
   left an empty frame. Every picture an SVG links is resolved against the
   source's directory and inlined as a data URI; a missing or remote one stops.
   d2 reads an unquoted `#` as a comment: "PKCS#11" printed "PKCS", exit 0,
   and with a `{` after it d2 blamed the closing brace, lines below. A `#`
   glued to a word or before a digit, outside quotes and block strings,
   stops the build; one after a space and before a word is a comment. d2's
   own errors name a fenced block's copy in the work directory, so they are
   rewritten to the block's caption and its own line.
   → `internal/fig/images_test.go`, `internal/fig/d2hash_test.go`,
   `testdata/svg-image.md`, `traps/svg-image-missing.md`, `traps/d2-hash.md`,
   `traps/d2-syntax.md`.
6. **Settings resolve flag > front matter > configuration**, through
   `build.Pick`. Inverting this made a document declaring `brand: none` build
   with the reader's configured brand.
   → `internal/build/build_test.go`.
7. **Every face of a display font is verified and resolved independently.**
   Checking only the regular and assuming the bold sits beside it produced a
   build that died inside fontspec *after* `brand validate` had said ok.
   → `internal/brand/brand_test.go`.
8. **No machine's absolute path in anything shared.** `fonts.display.path` is a
   candidate list; relative entries resolve inside the bundle, `~` and `$VARS`
   expand, and fontconfig is the last resort. This bug shipped twice.
   Expansion lives in `internal/paths` alone. Its mirror image is a path that
   silently turns relative: with no home, `configDir`, `skillDir` and the
   default brands directory came out relative, and `config init`, `skill
   install` and `brand new` wrote into the working directory while
   `brand.Load` read a local `acme/` as the bundle. Each now refuses by name.
   And a relative `--brands-dir` reached `rsvg-convert`, which runs in the
   work directory, as a logo path that led nowhere: `brand.Load` makes the
   bundle's directory absolute.
   → `internal/paths/paths_test.go`, `cmd/home_test.go`,
   `internal/brand/brand_test.go`.
9. **Never write through a symlink.** `skill install` uses `os.Lstat`: in a
   checkout the installed skill is a symlink to this repository's `SKILL.md`.
10. **Licensed fonts and client logos never enter a repository that can be read
    anonymously.** A bundle *may* carry its font when the bundle's own
    distribution respects the licence (private or internal). That is a licensing
    judgement, and the tool must not make it quietly on someone's behalf.

    The same rule covers working notes. **Handoffs from other sessions are never
    tracked** — `/docs/` is ignored. They quote the documents that found the
    defect, which are client documents under someone's brand, and this
    repository is public. What a handoff is worth keeping for belongs here as an
    invariant, in the tool's own words; the note itself stays on the machine.

11. **The built-in bundle must build on a machine with nothing on it.** It
    named Inter as its body face and died inside fontspec where Inter was
    absent — on a CI runner, which is how it was found at all. A named bundle
    whose body face is missing must stop, because a substituted face makes a
    document that is not the one the bundle describes; `--brand none` has no
    identity to betray and falls back to Latin Modern with a warning.
    → `internal/brand/brand_test.go`, and `testdata/traps/absent-body-font.md`.

12. **A chart's data urls are settled before vl2svg sees them.** vl2svg
    treats a file it cannot open as a warning: empty axes, exit 0. It also
    resolves urls against its own base — the work directory, for a fenced
    block — and prefixes that base even to an absolute path. So every
    `data.url` is resolved against `Fig.BaseDir`, checked, and handed over as
    `file://`; a remote URL is refused. `Loading failed` in its output fails
    the build as well. A field name that misses the data draws the same
    nothing — one bar labelled undefined, or none — so a plotted field must
    be one of the data's columns where they are all known and no transform
    derives more, and Vega's `Infinite extent for field` fails everywhere —
    for a field the spec names, or names under an aggregate's prefix:
    Vega-Lite's own "data", from a literal domain unioned across layers,
    stopped a Gantt that drew whole.
    → `internal/fig/vega_test.go`, `internal/fig/fields_test.go`,
    `testdata/traps/missing-data.md`, `traps/chart-field-typo.md`,
    `testdata/vega-layer-domain.md`.

13. **A data value prints as its characters, and a path that leads nowhere
    stops the build.** Values are held as YAML nodes so `0.10` is not
    reformatted, escaped so `$` or `*` from a spreadsheet does not become
    Markdown, and put into the front matter's YAML tree rather than its text.
    A CSV's separator is detected, its BOM stripped, Latin-1 and ragged rows
    refused. No loops or conditions: that is the template language this tool
    is not. Tables likewise: equality filter, one sort key, `decimals`
    rounded through `big.Rat` and never a float, a decimal comma read as a
    number only where `lang` writes one (else an English 1,234 is 1.234),
    collated sorting, and a column never narrower than its longest word — a
    table sized to the letter overflowed by 3pt, under the warning threshold.
    Totals are exact and refuse a blank cell. A chart's `"data": {"name": …}`
    reads the records through the same parser, and so does a local CSV its
    `"data": {"url": …}` names — inlined as values, since Vega's reader
    splits on commas alone and drew one bar of a `;` export. A field it plots that
    mixes numbers and text fails: Vega-Lite drew Ávila alone, exit 0, when
    an English document read a Spanish CSV.
    A bare number (unquoted YAML/JSON, any CSV cell) takes `lang`'s decimal
    mark and nothing more — a Spanish page said "24.0 W" — with no thousands
    mark, since a year or a postcode must read as written; a quoted "1.10"
    is text. A dot that may be a thousands mark — 1 to 3 digits, then exactly
    3 — is left alone: INE's CSVs write 1065 votes as 1.065, and the mark
    printed 1,065, another number, exit 0. A total read it as 1.065 too: a
    column whose cells write a decimal comma or a number with two dots is
    read with dots as thousands marks (`groupedColumn`), and a spreadsheet
    cell like 1.065 in a column that does not say stops a total, a rounding
    or a sort, naming both readings; printed, it stays as written, and in a
    chart it is text. mdlive's internal/data does the same (`DecimalMark`).
    `\{\{y\}\}` is two literal braces: pandoc dropped the backslashes and
    counted a placeholder mdbrand did not fill, and the build stopped.
    A ```` ```kpi ```` block is mdlive's syntax, key for key and message for
    message, so one source builds the page and the PDF; a change to either
    parser is told to the other. Its values print as a table's do, and its
    arrows are drawn — a PDF path in XeLaTeX, a polygon in Typst — since
    Latin Modern Math has no ▴ and a body face may lack ▲. spans.lua writes
    nothing for LaTeX outside the block: a beamer frame reads its body as an
    argument, where a macro's `#1` stopped the build.
    mdlive's ```` ```scene ````, ```` ```terminal ```` and ```` ```vegalite
    steps=N ```` printed as their YAML, as a paragraph and at their first
    step, exit 0. A scene's D2 is a figure like a d2 fence's, drawn with
    `--target ''` (a diagram with layers was a directory of SVGs, the one
    asked for absent); a terminal fence loses its info string; a stepped
    chart's param `step` is set to N, and a mismatch stops as mdlive's does.
    A deck printed the scene once and a talk lost its clicks: the slide is
    written once per view (`expandScenes`), each a copy of the figure with
    `View` set — d2 `--target` its board, each part's group (class = base64
    of its d2 id) given mdlive's opacity — and `say:` as the caption, since
    as a paragraph pandoc's .pptx moved it to an untitled slide of its own.
    `highlight:`, `degraded`, `ok` and `at:` printed nothing and `down` only
    faded: the groups take mdlive's classes and its CSS, renamed, with
    `!important` over d2's inline stroke-width; down's ✕ and at's ring are
    drawn from the shape's box, scaled by the text over d2's 16, and every
    view is padded alike, since d2's clip cut a mark at the edge.
    → `internal/data/*_test.go`, `internal/fig/vega_test.go`,
    `testdata/data.md`, `testdata/kpi.md`, `traps/kpi-*.md`, `testdata/scenes.md`, `testdata/scene-deck.md`, `testdata/scene-marks.md`, `traps/scene-step-name.md`, `traps/scene-empty.md`, `traps/chart-steps-no-param.md`, `testdata/literal-chars.md`, and `testdata/traps/unknown-data-key.md`,
    `table-typo.md`, `chart-mixed-data.md`.

14. **No page break leaves fewer than `tex.TableKeep` rows of a table on
    either side.** pandoc writes every table as a longtable, which may break
    after any row: a three-row table put its caption, header and first row at
    the foot of a page. mdbrand rewrites the row ends of pandoc's `.tex` to
    `\\*` where a break would orphan rows, between pandoc and xelatex — the
    one place both hand-written and data tables pass. In Spanish, tables are
    *Tabla*: babel's default *Cuadro* is appended over in the preamble,
    because pandoc loads babel before it and `es-tabla` cannot be passed.
    A row cannot break at all: one taller than the page was cut at its foot,
    the rest of the cell and the rows after it gone, exit 0. longtable's
    output routine reads `\badness`, which TeX leaves at 1000000 for a page
    that overflows, and reports it to the log.
    longtable also starts every table with `\@colroom` reset to the whole
    column, forgetting a figure already at the top of the page: a figure set
    after it printed past the foot of the paper, the text below with it, exit
    0 — an observatorio report lost a chart and a paragraph. The preamble
    drops that reset, and any page TeX overfills while shipping it out
    (`has occurred while \output is active`) stops the build by number.
    A heading straight above a table was left at the foot: longtable breaks
    after it when the header and first rows do not fit. The break is written
    to the .aux by heading number and the next pass breaks before the
    heading; xelatex runs again while a pass finds a new one. A hand-written
    `|---|---|` gave every column the same width once a row passed 72
    characters; equal dashes are rewritten from the cells, a citation
    measured as the number it prints — by its key, one column took the width
    of eight and a header overflowed. Shares by text alone gave a column of
    dates 3% beside two of sentences and "Pendiente" ran 19pt over: each
    column first gets its longest word, or a cell of 12 characters whole,
    and only a table past an assumed 80-character measure is shared again,
    so one that fits keeps its dashes byte for byte. Where the longest words
    alone fill that measure, each column gets its longest word and no more:
    sized by its longest cells, a sentence column took half the table, the
    quarters 5% each, and XeLaTeX broke "T2-27" at its hyphen while Typst
    ran three of them together, exit 0.
    → `internal/tex/tables_test.go`, `testdata/table-least.md`, the page checks on `testdata/data.md`,
    `traps/table-row-tall.md`, `testdata/floats-table.md`,
    `testdata/heading-table.md`, `internal/data/pipe_test.go`.

15. **A .docx asks only for the faces the bundle declares, and uses only what
    Google Docs keeps.** A .docx carries no fonts, so `fonts.office` is
    required of a named bundle, and Repair refuses a package naming any other
    face: pandoc's reference names Aptos and Consolas, which Word and Docs
    substitute in silence. Cover and letterhead are inline paragraphs, table
    rules sit on cells, sizes are direct formatting: Google's importer drops
    anchored frames and table styles. Columns are never narrower than their
    longest word, code measured in the mono face — `report` broke in Docs when
    it was measured as prose. Every `pPr`/`rPr` is normalised to schema order
    and checked, because Word alone refuses a file out of order and nothing
    here runs Word: pandoc 3.1 writes `<w:bCs/>` before `<w:b/>`.
    pandoc's bullets are private-use characters in Symbol and Wingdings, so
    Repair redraws every bulleted level in the body face; until it did, no
    document with a list built as a .docx, and no fixture had one. A cell's
    and a table's properties are held to the same order: a spanned cell came
    out tcW, tcBorders, gridSpan. Notes are parts of their own and are
    coloured like the body; code is checked against the mono face. pandoc's
    LaTeX template prints `abstract:` before the include-before body — above
    the cover — so mdbrand lifts it out of the front matter and puts it after
    the cover in both outputs. A formula the .docx would print as TeX stops
    it; raw LaTeX it drops warns. A `\newpage` was dropped too, and a
    report for readers in Word ran its sections together: spans.lua marks
    each break and Repair sets pageBreakBefore on the next paragraph, which,
    like `\clearpage`, adds no blank page where one already starts — after
    the contents, or at the end.
    → `internal/docx/docx_test.go`, `testdata/pagebreak.md`, the docx section of `scripts/torture.sh`
    (read back through LibreOffice), `traps/pdf-picture.md`.

16. **The PDF's text layer reads as its text.** Inter's contextual
    alternates swap `( ) [ ] { } : < >` beside capitals for case forms its
    cmap puts at private-use code points, and xdvipdfmx builds ToUnicode
    from that cmap: "(SD1)" printed right and reached Turnitin as U+EE4E SD1
    U+EE4F, in every Inter document. calt is off through pandoc's
    `mainfontoptions` — pandoc loads the face a second time through
    `\babelfont`, so a `\setmainfont` of our own is undone — and on the
    display faces. The PDF is read back with pdftotext, and a private-use
    character the source does not hold stops the build.
    The same read finds every heading: a table in a kept block held the
    page as a float, and a section, its heading and its table never printed,
    exit 0. spans.lua reports each heading's text; folded to letters and
    digits on both sides, each must appear as often as the document prints
    it, twice when it is in the contents, or the build stops naming it.
    → `internal/build/build_test.go`, `internal/build/headings_test.go`,
    the brackets check in `testdata/torture.md`.

17. **A colour pandoc would drop is refused.** `color=`, `colour=`,
    `style=`, `bgcolor=` and `background=`, in any case, vanish on both
    writers from a span, div, heading, code or link, so the words printed
    black and the build exited 0. `[words]{.accent}` is the one colour, the brand's
    `colors.accent` (its primary by default), through
    `internal/build/spans.lua` for both outputs; the filter reports everything
    else on stderr and the build stops naming `.accent`. It also reports each
    accent it sets, and only then is the colour measured against white: Amplía's
    orange is 2.4:1 as words. Under 4.5:1 a deck stops and a page warns — pale
    accents have always printed, and a document that built must still build —
    both naming the darker shade of the same hue that passes. The filter names
    `brandAccent` only when the bundle declares one, so a bundle without it
    keeps its `.tex` byte for byte. Named colours, `[Rojo]{.ko}`, take the
    same road and the same measure: `ok`, `ko` and `muted` are built in,
    `colors.named` adds or replaces, and each is written as `\textcolor[HTML]`
    so the preamble never names one. pandoc keeps any class, so one a slip
    from a colour's name (`.kko`, `.OK`) stops naming it; one far from all of
    them is someone else's and passes. Raw HTML went the same way — an `<img>`
    or `<table>` gone whole, `<b>` plain — so the filter reports each opening
    tag, comments aside, and the build names its Markdown form.
    → `internal/build/build_test.go`, `internal/build/slides_test.go`,
    `traps/span-colour.md`, `traps/accent-pale.md`, `traps/raw-html.md`,
    `testdata/named-colours.md`, `traps/named-colour-typo.md`.

18. **A slide that does not fit stops the build, by its title.** beamer sets
    the excess over the footer or off the page and exits 0; the log's
    `Overfull \vbox … at line N` points at the frame's `\end{frame}`, the
    title is read from its `\begin{frame}`, and the cover slides — which are
    not frame environments — are named as such rather than as the slide
    before them. An HTML comment above the first `##` became an empty frame,
    every number after it one too high; spans.lua drops comments for beamer.
    A title slide that a tall logo fills is told the
    `slides.logo_width_cover` that fits, measured from the mark's shape: a
    square one at the default 34 mm was 18 mm over, and the title was blamed. Figures on a slide are sized for the frame (140 × 48 mm,
    8.5–14 pt) and written with both width and height, because pandoc's
    beamer writer otherwise adds `keepaspectratio` and shrinks a tall one in
    silence. Display faces take `Ligatures=TeX` there, since pandoc writes a
    frame title's em dash as `---`; the caption package, which pandoc loads
    for any table, numbered every caption until the deck set its label
    format itself. A cover ground is held to WCAG contrast: 4.5:1 for its
    type, 3:1 for each fill of an SVG logo.
    Width too: a word too wide for a column ran across the one beside it,
    exit 0. Its `Overfull \hbox` names a line of beamer's `.vrb` for a
    fragile frame, so the footline writes each slide's title and number to
    the log, and the mark right before the page's `[N` takes the warnings
    since the last page. A figure in a `::: column` is sized for pandoc's
    share of it (0.48 when no width), not for the frame. The footer's text
    is measured against the logo and "99 / 99" at `\begin{document}`, and a
    note's own overflow stops `--to notes`.
    → `internal/build/slides_test.go`, `internal/brand/slides_test.go`,
    `internal/tex/tex_test.go`, `internal/build/notes_test.go`,
    `testdata/slides.md`, `traps/slide-*.md` (`slide-cover-logo.md` with
    `testdata/brands/square-logo`), `traps/notes-wide.md`.

19. **A bundle says which mdbrand it needs, and no key in it is dropped.** A
    bundle is shared and the reader's binary is not the author's: v0.16
    skipped `slides:` and `colors.accent` in silence. `requires:` is checked
    against the running version before anything else, so a key from the
    future reads as "upgrade" and not as a typo; then every key is walked
    against the structs' yaml tags and an unknown one stops the build by its
    dotted path, with the nearest real key. An unstamped build is `dev` and is
    never compared, which is why CI checks out every tag and stamps the
    version as a release does — without it, `traps/brand-future.md` builds.
    → `internal/brand/keys_test.go`, `traps/brand-typo.md`,
    `traps/brand-future.md`.

20. **A chart prints numbers and months in the document's language.** In a
    Spanish document Vega printed `30,000` and `Jan`, exit 0. Every obvious
    route drops the locale in silence: the CLIs hand the view
    `{number: null, time: null}`, which overwrites a spec's `config.locale`;
    vl2svg's `-f`/`-t` pass the file's text, not its object (`-f` loses the
    grouping, `-t` crashes); vega-cli's own were a stub before 6.4.0. So a
    decimal-comma `lang` compiles with vl2vg and renders with `vg2svg -f -t`,
    after a probe that renders `format(1000, ',')` and stops unless it reads
    `1.000`. English keeps vl2svg, byte for byte. Reported upstream as
    vega/vega#4361 and vega/vega-lite#9955. French printed `10,000` — fr had
    no separators at all — and German `Jan`: month names came only for
    Spanish. The others are d3-time-format's tables, embedded unchanged, and
    a dated chart in a language with none stops rather than print English.
    → `internal/fig/locale_test.go`, `testdata/locale.md`, `testdata/locale-fr.md`.

21. **A figure takes the brand where its author did not choose.** Charts came
    out in Vega's blue and Noto Sans and diagrams in d2's, on pages in the
    brand's colours. Vega gets a `config` filled only where the spec's own is
    silent, at any depth; d2 gets `theme-overrides` and
    `dark-theme-overrides` appended unless the source has its own — d2 merges
    an appended `vars` with the author's, so a `layout-engine` survives, and
    the dark set matters because d2 writes it into a prefers-color-scheme block
    that would otherwise keep d2's blue. Fills use the primary as it is; lines
    and points are darkened to WCAG's 3:1 for graphics only when it falls
    short; the d2 tints stop where the text colour on the deepest would fall
    under 4.5:1. The chart font is the body face only when fontconfig has it.
    Charts change width by a millimetre because Vega measures text in that
    face; the labels' point size does not move. An author's `**.` glob reaches
    the appended `vars` block and d2 refuses the file, so the copy rewrites
    each such line level by level on the same line (luchando.org's essays
    stopped building over it).
    → `internal/fig/theme_test.go`, the figure-colour checks on `testdata/slides.md`.

22. **A style the face lacks stops the build.** Dosis has no italic: every
    `*emphasis*` in a wolfops document printed upright, exit 0, and the only
    witness was NFSS's `Font shape … undefined … using … instead`. That
    warning is read, and a substitution that loses italic, bold or small caps
    fails naming family and style; one that keeps the style (bx for b, sl for
    it) does not. `fonts.synthesize: [italic, bold]` is the bundle's way out —
    fontspec's AutoFakeSlant/AutoFakeBold, which act only where the face has
    no such style — because a slanted regular changes how the brand looks and
    that is its author's call. fontspec resolves a missing bold italic to the
    upright bold and says nothing, so that one case still passes.
    → `internal/build/build_test.go`, `internal/brand/brand_test.go`,
    `traps/missing-style.md`.

23. **A picture prints at a resolution its pixels can hold.** LaTeX scales a
    PNG to the width it is given, and a 120-pixel picture across the measure
    printed at 18 ppi, exit 0. `pdfimages -list` reads the placed ppi off the
    finished PDF: under 72 stops, under 150 warns. Only the document's own
    PNG and JPEG are judged, recognised by their size in pixels, because
    rsvg-convert rasterises a figure's shadows at 72 ppi and five real
    documents carry those.
    → `internal/build/build_test.go`, `traps/picture-low-res.md`.

24. **A block kept together is kept, or the build says why not.**
    `::: {.keep}` is set in a box, measured, and the room for it reserved
    as needspace does before the box is unpacked, so its footnotes still
    reach the page's foot; a card of a heading and five paragraphs had left
    its heading and a line at the foot of a page. A block taller than the
    text height cannot be kept: the macro reports it to the log by number,
    spans.lua names each number on stderr, and the build stops by heading.
    The macros are written before the first block only, so a document
    without one keeps its .tex byte for byte. In a .docx, bookmarks mark the
    block and Repair sets keepNext and keepLines on its paragraphs.
    Headings take the same reservation: page.keep_heading_lines (3 by
    default) lines and the heading's own three, before every \section to
    \subsubsection, because LaTeX alone kept only two lines and a heading
    with a one-line paragraph sat at the foot with it.
    A table in a kept block left longtable's end-of-table \penalty-30000 in
    the box; unpacked, LaTeX's output routine took it for a float and held
    the page with no goal — the section before the block and the table never
    printed, and the next figure came out before its heading, exit 0. Inside
    the box that penalty is +10000. longtable also starts a table on a new
    page when its first rows do not fit what is left of the page — in the
    box, the page the block was read on: a block after a full page went to
    the next whole, with a break inside it, its heading and paragraph alone
    on a page and the table on the next. In the box that check is off.
    → `internal/build/build_test.go`, `internal/docx/docx_test.go`,
    `internal/tex/tex_test.go`, `testdata/keep.md`, `testdata/keep-table.md`,
    `testdata/keep-table-moved.md`,
    `testdata/headings.md`,
    `traps/keep-*.md`.

25. **A `.pptx` is laid out by the reader, so what can be measured is set
    and what cannot is estimated and warned.** pandoc's pptx writer fits a
    figure to its placeholder whatever width it was given, prints `. . .` as
    text, keeps two of three columns, moves a second figure to an untitled
    slide and drops the master's media files, all at exit 0. Figures are
    rasterised at the PDF's size × 1.5875 (the 160 × 90 mm frame on the 254 ×
    142.875 mm slide) and Repair writes that size from the PNG's pixels;
    pauses go with a warning; three columns, two figures, a page style and a
    face outside fonts.office stop the build. Text overflow is read off
    LibreOffice's rendering — it draws past the box and the page clips — and
    warns by slide, unless the PDF was built beside it and measured the same
    slide. spans.lua marks `.accent` with private-use characters only for
    `FORMAT == "pptx"`, so the PDF and the .docx do not move by a byte.
    Unmeasured: PowerPoint and Google Slides themselves.
    → `internal/pptx/pptx_test.go`, the pptx section of `scripts/torture.sh`
    (read back through LibreOffice Impress), `traps/pptx-*.md`.

26. **An `.epub` is reflowed by the reader, so what the page measured has no
    counterpart, and what the document sets is checked again for a 6" grey
    screen.** pandoc's epub3 writer wrote an empty `<dc:date>` for a Spanish
    `date:`, which epubcheck refuses, and printed `[words]{.accent}` plain,
    both at exit 0. mdbrand writes the date and a stable identifier through
    `--epub-metadata`, keeps the accent as a class from spans.lua's epub
    branch only, and validates every package with epubcheck: an error stops
    the build by its code. Figures are placed again in an 80 × 100 mm box by
    `fig.Fit` — the SVG does not depend on the box, so the PDF's files are not
    touched — and rasterised at 300 ppi. Scaled down, an A4 chart's labels
    fell to 4–5 pt in every Marginalia manual: `fig.Narrow` draws a Vega-Lite
    chart again, into its own files, with the "width" that sets them in the
    middle of the band, or the narrowest plot that still reads (120 px).
    Play Books clipped a four-column table's last column whole, so table
    cells drop pandoc's A4 widths and may break a long word. Everything measured against the
    assumed screen warns: labels under the floor on that column, two data
    colours of a chart within 15 L* (Amplía's grey and blue were one bar),
    code past 45 columns, a table wider than the column, MathML. No face is
    embedded or named. Unmeasured: any real device, and Send-to-Kindle.
    → `internal/epub/epub_test.go`, `internal/fig/fit_test.go`, the epub
    section of `scripts/torture.sh`, `traps/epub-*.md`.

27. **A thesis's rules are behaviour, read back off the PDF.** The UPM's
    template is a Word file: three fixed pages, roman numbers from the
    credits page and arabic from the first chapter, a Resumen and an Abstract
    of at most 4000 characters of plain text, figures and tables numbered by
    chapter, appendices lettered. pandoc's template calls `\mainmatter` before
    the body, where the front parts are; babel's Spanish prints roman numbers
    in capitals; `-V toc=false` is the string "false", which is true; and a
    summary's `##` under an unnumbered chapter printed as "0.1" — all at exit
    0. So the preamble swallows pandoc's `\mainmatter`, the build writes the
    contents and lists itself, passes `es-lcroman`, unnumbers the summaries'
    sections, counts each summary on pandoc's AST as Word counts and stops
    over 4000 or on a citation, formula or footnote in it, and `torture.sh`
    reads the page numbers off the PDF: none on the first two, i on the
    third, 1 at the first chapter. The school's names come from the bundle's
    `thesis:` section and an abbreviated one stops. Cross-references are
    pandoc-crossref's, run before citeproc and refused when built for
    another pandoc (exit 3); mdbrand used to drop a figure's `{#fig:x}` with
    its source, so the id is carried to the rendered figure; and in LaTeX a
    reference to nothing is a silent `\ref`, so the log's undefined labels
    are named as cross-references. A .docx or an .epub has no LaTeX to number
    anything: Repair numbered the captions over crossref's ("Figura 1:
    Figura 2.1"), an unlabelled table had no number, an appendix printed as
    chapter 3, and pandoc's epub writer left a link to a figure in another
    chapter dangling, which epubcheck refused. So crossref numbers the
    headings too, autolabels.lua labels every captioned float first, each
    appendix carries its letter as a label — dropped once crossref has read it,
    since pandoc 3.1 wrote label="A" into the .epub's HTML and epubcheck
    refused it —, Repair leaves the captions alone,
    and an .epub's numbers are not links.
    A report or a note was left out: XeLaTeX printed "{#eq:x}" beside its
    formula, and under Typst the PDF numbered while the .docx and .epub
    printed "See @fig:a.", exit 0. One that labels or refers to a figure,
    table, equation or section (`labelsCrossref`) runs pandoc-crossref as a
    thesis does, through the document rather than by chapter; one without a
    label does not, and its outputs keep every byte. A deck and a letter
    number nothing, and `{#eq:x}` printed beside the formula on a slide, in a
    letter and in the .pptx: it stops them by line (`unnumberedLabels`). A
    labelled figure without a caption is not numbered, and the build stopped
    naming the reference as leading nowhere; it stops naming the figure.
    Every language but English printed the Spanish words — a German report
    read "Wie figura 1 zeigt" on both engines, its captions "Figure 1:" in
    XeLaTeX, where babel loads "nil" in silence without German's files, and
    Typst's own "Fig. 1" in French. `refWordsByLang` holds each language's
    words for crossref's prefixes, typst.lua and both engines' captions;
    the captions are set only beyond es and en, whose .tex keeps its bytes.
    babel without the language's patterns says so only in the log — "No
    hyphenation patterns were preloaded", or "nil" with no language read
    after it (pandoc 3.1 loads nil first and imports the language, so nil
    alone is no sign) — and nothing is hyphenated, exit 0. The build warns
    naming the package: the text is right, so a document that built still
    builds. CI installs the fixtures' languages, which it had lacked. And `@sec:x` to a
    heading without a number printed "section" bare in XeLaTeX and stopped
    Typst in its own words: it stops by line (`unnumberedSections`).
    → `internal/build/thesis_test.go`, `internal/brand/thesis_test.go`,
    `testdata/thesis.md`, `traps/thesis-*.md`, `testdata/crossref.md`,
    `traps/crossref-missing.md`, `traps/slide-eq-label.md`, `traps/crossref-no-caption.md`, `traps/crossref-picture-no-caption.md`, `testdata/crossref-de.md`, `internal/build/refwords_test.go`, `internal/build/langsec_test.go`, `traps/crossref-sec-unnumbered.md`.

28. **Typst is a second engine, chosen per document, and held to the
    first's checks.** `engine: typst` (flag > front matter > configuration,
    default latex) typesets the PDF and the notes; nothing on XeLaTeX's path
    moves by a byte for it, and spans.lua's Typst branches are reached only
    when `FORMAT == "typst"`. Typst is silent where XeLaTeX's log spoke: a
    missing glyph borrowed a system face, a face without italic printed
    upright, code ran off the margin, all at exit 0. So Typst sees only the
    bundle's faces (a private font directory, `--ignore-system-fonts`), the
    glyphs are checked per role before compiling, a fallback that lacks a
    style the text asks for stops, the template measures slides, kept blocks
    and code and panics with an `MDBRAND-` message the build names, and the
    PDF is read back — pdffonts for a face nobody chose, the text layer, the
    headings, the measure, the pictures' resolution. Raw LaTeX stops the
    build rather than vanish. Its contents list as deep as pandoc's
    toc-depth, so the headings check counts the same entries on both.
    Libertinus Serif, the built-in bundle's body where Inter is absent, is
    Typst's own face and fontconfig has no charset for it: ☐ came out of the
    code face, exit 0, on every machine without Inter — CI's. Typst is asked
    instead, a character to a page, and pdffonts reads which face set each.
    pandoc before 3.7 cites with strings Typst 0.15 refuses, and 3.6 printed
    a citation as "a cross-reference to nothing": a Typst build stops on it
    (exit 3). Typst's template set every page at 10pt, so an IB essay whose
    `fontsize: 12pt` XeLaTeX honoured came out five pages short, exit 0:
    fontsize is honoured, and a variable only XeLaTeX's template reads
    (monofont, indent, documentclass…) stops the build by name.
    A word wider than its column ran into the next one, "T4-26T1-27T2-27",
    exit 0: the read-back measures the margin, not the neighbour. A rule on
    every table cell measures its unbreakable runs in the cell's own style,
    leaves each that passes into the next column's inset as metadata, and
    one query at the document's end stops the build naming them all — half
    the excess each side when the cell is centred. pandoc centres every
    table, and a column with no alignment of its own inherited it: a deck's
    cells and some of a report's printed centred where XeLaTeX's are left,
    so typst.lua makes such a column left. A word wider than its column is
    hyphenated, as XeLaTeX does ("pyhomoge-neity"), at ten times Typst's
    hyphen cost, set optimally: at the default, words that fit a line were
    broken too. A run that hyphenation breaks once, into two lines at the
    cell's width, is not reported; one cut into three or more is. A header
    is never hyphenated ("% vo-tos").
    Typst numbers a thesis itself, so pandoc-crossref is required only of
    an output that takes its numbers from it: XeLaTeX's PDF, the .docx, the
    .epub.
    The Go template writes a pandoc template, where `$` opens a variable: a
    title holding "$100" stopped the build in pandoc's parser. Every `$` in
    the template's data is doubled.
    Typst numbered every display formula, where XeLaTeX numbers only a
    labelled `{#eq:x}`: an IB essay's own "\qquad (11)" printed beside
    Typst's (11), and its unnumbered formulas took numbers its text never
    cited, exit 0. Only a labelled equation is numbered.
    A group, `[@fig:a; @fig:b]`, printed as its source, brackets and all,
    and a lone reference's prefix was dropped ("figura 1" where XeLaTeX read
    "véase 1"), exit 0: typst.lua writes pandoc-crossref's words — a run of
    one kind takes its word once, plural for more than one, a prefix in the
    word's place — and both engines print the same.
    → `testdata/fontsize.md`, `traps/typst-latex-var.md`, `testdata/literal-chars.md`,
    `traps/table-cell-over.md`, `testdata/table-header.md`, `testdata/equations.md`,
    `testdata/crossref.md`.
    → `internal/build/typst_fonts_test.go`, and `MDBRAND_ENGINE=typst just
    torture`, which CI's document-typst job runs with its own pandoc. A
    check that reads XeLaTeX's .tex or log is skipped there, saying so; a
    trap marked `@typst` names the defect in Typst's measure, and one marked
    `prints@typst` must print whole where the defect does not exist.

29. **A PDF standard is Typst's to keep, or the build stops.** `pdf_standard`
    (document, else bundle) hands Typst `--pdf-standard`, and Typst refuses
    a file that would not conform. Typst 0.15 cannot embed a PDF under any
    of them, and every figure was the PDF rsvg-convert drew: under a
    standard, figures and PDF logos are redrawn by pdftocairo as SVGs with
    their text in outlines, and an author's PDF picture stops the build.
    pandoc's Typst writer writes no alt text, which PDF/UA requires of every
    picture and formula: typst.lua writes each image with its description —
    a figure's caption — and each formula with its TeX, and a picture with
    none stops the build by file. Under XeLaTeX a standard stops the build:
    a PDF that only claimed PDF/A would be refused where it is filed. Nothing
    changes for a document without one.
    → `testdata/pdf-standard.md` (the XMP's pdfaid and pdfuaid, tagging),
    `traps/pdf-standard-*.md`.

30. **Both engines set the same page, by an editor's rules.** Typst's
    template took its sizes as given and its leading from the cap height, and
    pandoc's LaTeX template scaled every display face to the body's x-height:
    Typst's running heads were 6.6% smaller, its subtitle 7mm lower, its
    headings Gotham where XeLaTeX's were Inter, its paragraphs 3.7pt apart
    where XeLaTeX's were 6, and the PDFs read as two products. XeLaTeX set
    bold in Inter ExtraBold and code in Latin Modern Mono Light, and at 10pt
    on a 22mm margin a line held 98 characters. So: 11pt by default for a
    page style and a 25mm default margin (85 a line); headings in the body's
    bold at article's table of sizes; fontconfig's weight-700 face as bold;
    display sizes scaled to the body's x-height on both; code in DejaVu Sans
    Mono at 0.9, floor 7pt; baselines at article's baselineskip ×
    linestretch, paragraphs half of it apart, headings spaced in the body's
    ex, header at headsep and footer 30pt below the text; table heads bold;
    a link measured by its text when columns are shared. Each was measured
    off both PDFs with mutool's structured text, to within 2%.
    → `testdata/fontsize.md`, the torture fixtures on both engines.

31. **No page ends on a heading or a table's caption, and the PDF is read
    back for it.** In XeLaTeX a heading straight below another broke the page
    itself when its room did not fit, and the first heading sat alone at the
    foot of an IB essay and of alea's book: one after a heading (`\if@nobreak`)
    now marks the heading above it in the .aux, and the next pass breaks there.
    In Typst a table long enough to break broke between its caption and its
    first row, the heading and caption at the foot of a client report and an
    offer: the caption, header and first TableKeep rows are measured and
    reserved as a sticky unbreakable block, taken back by as much. XeLaTeX's
    club and widow penalties of 150 let a paragraph's first line sit alone at
    a foot; they are 10000, with `\brokenpenalty`, on a ragged bottom.
    spans.lua reports each table's caption as it does headings, and the
    finished PDF's rows are read by height: the running footer is the height
    most pages end at, and a page whose last row above it is a heading
    (starting at the text's left edge, after nothing but its number) or a
    caption (after its label) stops the build, on both engines.
    Typst set each figure where it was written, and one that did not fit
    went over and left up to 116mm blank at a page's foot — an observatorio
    report ran two pages past XeLaTeX's. A figure floats (`placement:
    auto`) to the top or foot of its page or the next, as XeLaTeX's do;
    tables stay in the flow, since they break. A breaking table's last
    TableKeep rows are a footer that does not repeat, which Typst sets whole:
    table 3 of that report left one row overleaf, after two charts.
    A table rebuilt for that is a new element, and the template's show-set
    rules reach it again: a size in em printed a report's annex at 7pt where
    XeLaTeX sets 9, so a table's size is absolute.
    XeLaTeX, at article's float fractions, made a page of figures of any page
    half full of them and put four charts two pages past their text: a page
    of figures must now be 85% full, and a figure may take 85% of a page of
    text.
    A section that opens with its chart left its heading alone at the foot
    on both engines, and a client report stopped building on it. An author's
    `\newpage` left earlier figures waiting at the top of the new page:
    spans.lua writes it, and `\pagebreak`, as `\clearpage` in LaTeX, and
    typst.lua as a weak `#pagebreak`: a strong one after the contents
    printed a blank page. Where
    the chart did not fit under its heading, it floated: in Typst a figure
    straight under a heading is set in the flow, where the sticky heading
    goes with it; in XeLaTeX each heading writes its number and sheet to the
    .aux (`\@xsect` wrapped — etoolbox cannot patch it), the build reads the
    PDF, marks the last heading on a page that ends on one as the preamble
    marks one above a table, and sets the document again, three rounds at
    most.
    On CI, in Latin Modern, that fixture had more pages of figures alone than
    of text, and its charts' labels more rows at one x than the prose: the
    footer is the lowest height two pages end at, not the commonest, and the
    left edge is counted on lines of 40 characters or more — or no page was
    judged and nothing moved.
    → `internal/build/pagefoot_test.go`, `testdata/heading-chain.md`,
    `testdata/caption-table.md` (its tables' size included),
    `testdata/heading-figure.md`, `testdata/pagebreak.md`.

32. **A failed build shows itself where the reader is looking.** It left the
    last good PDF as it was, and a reader with it open in a viewer saw the
    old document as if nothing had happened: the error was in a terminal, or
    in an agent's transcript, found hours later. The build still exits
    non-zero and publishes nothing new, but the PDF it would have written
    opens on a red page drawn by rsvg-convert — no engine that may be what
    failed — with the message, and the source lines around a line it names
    (`failedLine`; a line inside a d2 block is the block's, not the
    Markdown's), then the last good pages, joined by poppler's pdfunite.
    A viewer that reloads keeps the reader on their page, where the first
    page's mark went unseen: every old page is framed in red under a strip,
    through pdftocairo's SVG and rsvg-convert, since no tool here draws over
    a PDF — its text in outlines, a stale preview. The page carries
    `MDBRAND BUILD FAILED`, so a second failure replaces it rather than
    stacking, and the good build is kept clean in the user's cache
    (`lastgood/`) at the first failure, with its time, so the next failure
    stamps that copy and not the stamped pages again. A wrong command line (exit 2) built
    nothing to show. The .docx, .pptx and .epub are left as they were.
    → `internal/build/failpage_test.go`, the error-page check in
    `scripts/torture.sh`.

Tests must not depend on what the machine has installed. Two did: one asserted
against a real Gotham that only exists on one laptop, another was rescued by a
fontconfig hit. Use invented face names like `MdbrandTestFace-Regular.otf`.

## Working on it

```sh
just build          # or: go build -o mdbrand .
just check          # gofmt -w . && go vet && golangci-lint && go test
just lint           # golangci-lint alone, pinned in CI to the same version
just torture        # builds testdata/ and reads what came out — needs the toolchain
just example        # writes every example out of the binary and builds it
just install        # into ~/.local/bin, version from git describe
just skill          # dev symlink of SKILL.md into ~/.claude/skills/mdbrand
just shots          # regenerates the README pictures from examples/ (freeze, vhs, ffmpeg)
```

`just example` matters: every example says `brand: none` and is written out of
the binary by `mdbrand example`, so it proves the tool works on a machine with
no bundle configured and that what an agent is handed still builds.

**`just torture` matters more, and is the check to reach for first.** Every
defect this tool has shipped was invisible to `go test` and plain in a PDF or a
XeLaTeX log, so the fixtures assert on those instead of on Go values:
`testdata/torture.md` gathers every shape that has ever gone wrong and must come
out with no warning, no overfull line and no missing glyph, and every document
in `testdata/traps/` must fail with the words that name the fix. When a real
document finds something new, the fix is not finished until its shape is in
`testdata/`. Both run in CI, and a release will not publish without them.

**When a build misbehaves, `--work ./out` keeps everything**: the generated
`preamble.tex`, `before.tex`, `after.tex`, the rewritten Markdown, every figure
and the full XeLaTeX log. Read the log before theorising.

Verifying a change to the LaTeX or the sizing means looking at the PDF, not at
the exit code: `pdftoppm -f 1 -l 1 -r 75 -png out.pdf p` and open it.
`pdffonts out.pdf` says which faces were really embedded; `pdfinfo` gives page
size and count.

### The template gotcha

`internal/tex/templates/*.tmpl` are Go templates producing LaTeX, so **a doubled
opening brace anywhere — comments included — starts a template action.** Write
`\begingroup … \endgroup` instead of a nested brace group. And a trailing `%`
before a `{{-` trim swallows the rest of the line, closing brace and all.

## Releasing

A `v*` tag is the whole procedure. `.github/workflows/release.yml` runs the
tests, cross-compiles linux and darwin × amd64/arm64 plus windows/amd64 with no
cgo, archives each with LICENSE and README, writes checksums and publishes the
release. windows/arm64 is left out on purpose: add it to the target list only
when someone asks for it.

```sh
just check && just torture && just example
git tag -a vX.Y.Z -m "…" && git push origin vX.Y.Z
gh run watch --exit-status "$(gh run list --workflow=release --limit 1 --json databaseId --jq '.[0].databaseId')"
```

`ci.yml` runs gofmt/vet/lint/test on every push to main, and deliberately uses the
same action versions as the release workflow so a bad bump surfaces there first.
Both also build the fixtures, through the composite action in
`.github/actions/document-toolchain`, which pins the d2 version because the
fixtures assert behaviour that belongs to it. A second job, document-typst,
runs them with engine typst after `.github/actions/typst-toolchain`, which
pins Typst and replaces Ubuntu's pandoc 3.1.3 — in that job only, since the
XeLaTeX fixtures assert on 3.1.3 — with one whose Typst writer works.

## Keep these in step

A user-visible change usually touches several places, and forgetting one is the
common failure:

- **README.md** — for people installing and using it: install, the first
  build, commands, styles, configuration. The reference is **`manual/`**, a
  page per subject; a feature's prose goes in its subject's page, and a new
  subject gets a row in the README's Reference table. The README once held it
  all, 1,700 lines repeating `--help`, and that is where it went stale.
- **SKILL.md** — for agents. It is embedded in the binary, so a release ships
  it; re-run `mdbrand skill install --force` after upgrading a copy.
- **`--help` text** — treated as the manual, both for humans and for agents
  driving the tool without reading a file.
- **README pictures** — `just shots` whenever the result line, an error message
  or the examples change; a screenshot of output the tool no longer prints is
  documentation that lies.
- **`examples/`** — the agent starts from these (`mdbrand example`), so a
  feature is not finished until the example nearest to it shows it. A new
  example needs its directory, an entry in `catalogue` (`cmd/example.go`)
  and a row in the README and SKILL tables; a new kind of file beside one
  needs the `//go:embed` patterns in `main.go` widened — `main_test.go`
  fails until it is.
- **`testdata/contract/`** — the keys, options, commands, flags and exit
  statuses others depend on, each checked by a test. After a deliberate
  change run `just contract`; a removal goes in the release notes.
- **`mdbrand doctor`** — every dependency it names carries an install command
  *and* the project's own page. Check a URL with curl before writing it down;
  a dead link in an install guide is worse than none.

## Conventions

- Code, comments, identifiers, docs and commit messages in **English**.
- Comments explain **why**, and especially what a line is defending against.
  The code says what it does.
- Tests after implementing, and only where a failure would be silent: the sizing
  maths, precedence, path resolution, escaping. No trivial tests.
- Never commit or push without being asked. Present the change first.
- No `Co-Authored-By` trailers.
