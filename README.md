# mdbrand

Markdown in, branded A4 PDF out, in one command — reports, notes and letters,
a UPM doctoral thesis, or, with `style: slides`, a branded 16:9 deck for a
technical talk and its speaker notes. The same source also builds as a
`.docx` for Word or Google Docs, a `.pptx` and an `.epub`.

It is built to be driven by an AI agent first — Claude Code writes the
Markdown, mdbrand turns it into the document and refuses, naming the fix,
whatever would print wrong — and by people as well. Its help text, its agent
skill and its worked examples ship inside the binary.

![The report example's cover and first page, and the essay's cover with its word count](assets/readme/pages.png)

```console
$ mdbrand build informe.md
informe.pdf  (7 pages, 2841 words by ib, brand amplia, style report)
  fig arquitectura.d2      38×63 mm   text 12.0pt
  fig latencia.vl.json    127×60 mm   text 12.0pt
```

pandoc and XeLaTeX — or Typst, per document — do the typesetting. mdbrand supplies the part you otherwise
rebuild from scratch every time: a cover with your logo, a running header with
your logo, D2 diagrams and Vega-Lite charts rendered and **sized so their text
is legible on paper**, and a build that refuses to hand you a PDF with holes in
it.

The identity lives in a *brand bundle* outside the tool — a directory with a
`brand.yaml`, a logo and colours — so the same document publishes under another
identity by changing one word.

The same document also builds as a Word file, `--to docx`, for the readers who
need one — Google Docs included. The PDF stays the reference; the `.docx` keeps
as much of it as Word can hold.

And with `style: slides` the same Markdown, bundle and figures make a 16:9
deck for a technical talk: `#` opens a section, `##` is a slide, and a slide
that does not fit stops the build by its title. See [Slides](#slides).

While you write, `mdbrand build informe.md --watch` rebuilds on every save, and
`{{words}}` anywhere in the document prints its word count, by the
International Baccalaureate's rules unless you choose others. The pages above
come from two of the worked examples, built with no bundle at all; start any
document from the nearest one with `mdbrand example`.

## Why it exists

Every A4 document meant re-deriving the same decisions and re-discovering the
same traps. They are now the tool's behaviour, not something to remember:

| The trap | What mdbrand does |
|---|---|
| `pdflatex` chokes on the Unicode these documents are full of | XeLaTeX by default, never pdflatex; Typst is the one alternative (`engine: typst`) |
| A font without the glyph prints **nothing**, and only the LaTeX log knows (`DejaVu Serif` has no `☐` or `⏱`; Latin Modern no `↔` or `≈`) | mdbrand runs XeLaTeX itself, reads the log, and **fails** naming each missing character and font |
| A d2 `\|md\|` block becomes a `<foreignObject>` and `rsvg-convert` drops it silently | Detected before rendering; the build stops and says why |
| A picture inside an SVG or a Vega image mark, linked by a relative path, leaves an empty frame | Resolved against the source and embedded in the figure; a missing or remote one stops the build by name |
| `rsvg-convert` 2.40, the usual Windows build, prints an SVG `<mask>` (every labelled d2 connection) as a black box | The build stops naming the version and the fix; `mdbrand doctor` marks it `TOO OLD` |
| d2's own PDF export downloads a Playwright driver from URLs that 404 | Never used: source → SVG → `rsvg-convert` → PDF |
| `vl2pdf` writes points equal to the spec's pixels, so charts come out 33% off the SVG route | Same SVG route for both, so 1px = 0.75pt everywhere |
| A diagram scaled to fit takes its text down with it — under ~5 cm tall on A4 nothing is readable | Every figure is placed inside a legibility band and the build fails, with the fix, if it cannot be |
| A vector logo that is really a 120×51 px PNG in an SVG coat, or artwork outside the `viewBox` that converts to a blank page | `mdbrand brand validate` diagnoses both |
| A chart whose data file cannot be opened: `vl2svg` warns, draws empty axes and exits 0 — and it looks for a fenced chart's `data/x.csv` in a temporary directory | Every `data.url` resolved against the document before rendering; a missing file or a remote URL stops the build by name |
| A short table split by a page break: caption, header and one row at the foot of a page, the rest alone on the next | No break leaves fewer than three rows on either side, so a table of five rows or fewer moves whole; in Spanish it is a *Tabla*, not babel's *Cuadro* |
| A table row taller than a page: 433 words of a 1,200-word cell printed, the rest and the next row gone, exit 0 | The build stops naming the page; a row cannot break, so the text goes into more rows or the body |
| A dark-themed diagram landing on white paper because the SVG asked the reader's OS | Both d2 themes pinned light; no dark-mode rules injected into Vega output |
| A slide with more on it than fits: beamer sets the rest over the footer or off the page, and exits 0 | `style: slides` reads the log and stops, naming each slide by its title and how many millimetres too tall it is |

A build that would hand over a defective PDF stops instead, and says what to
change:

![A build stopping on a character the font lacks, naming the character, the font and the fix](assets/readme/trap.png)

## Install

### From a release

Every `v*` tag builds and publishes binaries automatically: Linux and macOS on
amd64 and arm64, Windows on amd64. This takes whichever release is current, so
it does not go stale:

```sh
v=$(curl -fsSL https://api.github.com/repos/carlosprados/mdbrand/releases/latest \
      | grep -o '"tag_name": *"[^"]*"' | cut -d'"' -f4)
curl -fsSL "https://github.com/carlosprados/mdbrand/releases/download/$v/mdbrand_${v}_linux_amd64.tar.gz" | tar xz
install -Dm755 mdbrand ~/.local/bin/mdbrand
mdbrand version
```

Swap `linux_amd64` for `linux_arm64`, `darwin_amd64`, `darwin_arm64` or
`windows_amd64` (that one is a `.zip`). Checksums are attached to each release
as `mdbrand_<version>_checksums.txt`.

### From source

[Go](https://go.dev/dl/) 1.26 or newer:

```sh
go install github.com/carlosprados/mdbrand@latest
```

Or from a clone:

```sh
git clone https://github.com/carlosprados/mdbrand
cd mdbrand && just install     # builds and installs into ~/.local/bin
```

`just install` needs [just](https://just.systems) (`apt install just`,
`brew install just`); `PREFIX=/opt/tools just install` puts the binary in
`/opt/tools/bin` instead. Without just, `go build -o mdbrand .` is all it does.

Then check the toolchain — `doctor` prints the install command for anything
absent:

```sh
mdbrand doctor
```

### Dependencies — Linux

Required for every build:

| Tool | What it does here | Debian / Ubuntu | Fedora | Arch |
|---|---|---|---|---|
| **[pandoc](https://pandoc.org)** ([install](https://pandoc.org/installing.html)) | Markdown → LaTeX | `apt install pandoc` | `dnf install pandoc` | `pacman -S pandoc` |
| **[XeLaTeX](https://tug.org/texlive/)** (or [MiKTeX](https://miktex.org)) | LaTeX → PDF, with Unicode — for `engine: latex`, the default | `apt install texlive-xetex` | `dnf install texlive-xetex` | `pacman -S texlive-xetex` |
| **[rsvg-convert](https://gitlab.gnome.org/GNOME/librsvg)** | SVG → vector PDF for figures | `apt install librsvg2-bin` | `dnf install librsvg2-tools` | `pacman -S librsvg` |

LaTeX packages, all on [CTAN](https://ctan.org):
[fancyhdr](https://ctan.org/pkg/fancyhdr),
[geometry](https://ctan.org/pkg/geometry),
[fontspec](https://ctan.org/pkg/fontspec),
[etoolbox](https://ctan.org/pkg/etoolbox),
[microtype](https://ctan.org/pkg/microtype),
[caption](https://ctan.org/pkg/caption),
[fvextra](https://ctan.org/pkg/fvextra) (code blocks),
[Latin Modern](https://ctan.org/pkg/lm) (`lmodern`, which pandoc's template loads),
[xcolor](https://ctan.org/pkg/xcolor) and, for a bundle that declares
`fonts.fallback`, [newunicodechar](https://ctan.org/pkg/newunicodechar); for
`style: slides`, the [beamer](https://ctan.org/pkg/beamer) class.
On Debian/Ubuntu they arrive with:

```sh
apt install texlive-latex-base texlive-latex-recommended texlive-latex-extra texlive-xetex lmodern
```

Required only if a document contains diagrams:

| Tool | What it does here | Install |
|---|---|---|
| **[d2](https://d2lang.com)** | Renders `.d2` diagrams ([install guide](https://d2lang.com/tour/install), [language tour](https://d2lang.com/tour/intro)) | `curl -fsSL https://d2lang.com/install.sh \| sh -s --` (or `brew install d2`) |
| **[vl2svg](https://vega.github.io/vega-lite/)** | Renders Vega-Lite charts ([CLI source](https://github.com/vega/vega/tree/main/packages/vega-cli), [chart docs](https://vega.github.io/vega-lite/docs/)); in a document whose `lang` writes a decimal comma, `vl2vg` and `vg2svg` from vega-cli **6.4.0 or later** | `npm i -g vega-cli@latest vega-lite` |

Recommended: **[pdftotext](https://poppler.freedesktop.org/)** from poppler
(`apt install poppler-utils`, `dnf install poppler-utils`, `pacman -S poppler`).
Each PDF is read back through it: a text layer that would copy as garbage, a
heading that never printed and a page that ends on a heading stop the build.
Without it a XeLaTeX build warns that none of that was checked; under
`engine: typst` it is required, with poppler's `pdffonts`.

For a thesis, and for a document that labels a figure, table or equation
(`{#fig:x}`, see [Cross-references](#cross-references)) built as a `.docx`,
an `.epub` or XeLaTeX's PDF:
**[pandoc-crossref](https://github.com/lierdakil/pandoc-crossref/releases)**,
the release built for the pandoc you run — a missing or mismatched one stops
the build (exit 3).

Optional: **LibreOffice** (`soffice`, `apt install libreoffice-impress-nogui`),
which `--to pptx` renders the deck with to estimate the slides whose text does
not fit, and **[mutool](https://mupdf.com/)** (`apt install mupdf-tools`),
which `mdbrand audit` reads text sizes with.

For `engine: typst` only: **[typst](https://github.com/typst/typst/releases)**,
which takes XeLaTeX's place and needs none of the LaTeX packages
(`cargo install --locked typst-cli`, `brew install typst`, or a binary from its
releases), poppler's `pdffonts` and `pdftotext` (above), and **pandoc 3.7 or later**: an older pandoc writes Typst that Typst
refuses or reads wrong, so the build stops (exit 3) and says so. Ubuntu 24.04's
apt pandoc is 3.1.3; take a `.deb` from
[pandoc's releases](https://github.com/jgm/pandoc/releases).

For `--to epub` only: **[epubcheck](https://www.w3.org/publishing/epubcheck/)**,
which validates every package (`apt install epubcheck`, `brew install
epubcheck`, or the jar from its [releases](https://github.com/w3c/epubcheck/releases)
with Java 11 or later).

Fonts: the body font named in the bundle must be installed and must cover the
glyphs you type. [Inter](https://rsms.me/inter/) is a good default
(`apt install fonts-inter`). A bundle whose body face is missing stops the build
by name rather than letting XeLaTeX substitute one nobody chose; `--brand none`
is the exception, and falls back to Latin Modern with a warning, because the
built-in bundle is the one that has to work on a machine with nothing on it.
Code is set in [DejaVu Sans Mono](https://dejavu-fonts.github.io/)
(`apt install fonts-dejavu-core`); a machine without it keeps pandoc's Latin
Modern Mono. Installed fonts are discovered through
[fontconfig](https://www.freedesktop.org/wiki/Software/fontconfig/), so
`fc-cache -f` after dropping files into `~/.local/share/fonts` is all it takes.

### Dependencies — Windows

Phase 2: not yet verified on Windows. The pieces exist — MiKTeX or TeX Live
ships `xelatex`, pandoc and d2 have Windows builds, `librsvg` is the awkward one
and usually arrives through MSYS2. Expect to install:

```powershell
winget install JohnMacFarlane.Pandoc     # https://pandoc.org/installing.html
winget install MiKTeX.MiKTeX             # https://miktex.org
scoop install d2                         # https://d2lang.com/tour/install
npm i -g vega-cli@latest vega-lite       # https://vega.github.io/vega-lite/ (vega-cli 6.4.0+)
# rsvg-convert: MSYS2 -> pacman -S mingw-w64-x86_64-librsvg
#   MSYS2: https://www.msys2.org  ·  librsvg: https://gitlab.gnome.org/GNOME/librsvg
```

Take `rsvg-convert` from MSYS2, not the 2.40 build most other Windows installs
carry: 2.40 prints every SVG `<mask>` as a black box, and d2 masks each
labelled connection. A build stops on it, and `mdbrand doctor` marks it
`TOO OLD`.

A bundle written on Linux usually travels unchanged: `fonts.display.path` is a
list of candidates, relative ones resolve inside the bundle, and absolute ones
expand `~` and `$VARS` — so add a Windows candidate to the list rather than
rewriting the bundle. Reports of what actually breaks are welcome.

## Your first PDF

Nothing to configure and no brand bundle needed — `brand: none` uses the
built-in defaults:

```sh
mdbrand new informe.md --title "Mi primer informe"
mdbrand build informe.md
```

![mdbrand build: the pipeline's steps, then the PDF with its pages, words and the size of each figure](assets/readme/build.png)

`new` writes a document that already builds: front matter filled in, plus a D2
diagram and a Vega-Lite chart. Neither declares a font size: mdbrand sizes the
labels itself, so they stay legible on paper. Replace the prose with yours and
run `build` again.

A deck starts the same way, and comes out as slides with a section of its own,
two columns and speaker notes to copy:

```sh
mdbrand new charla.md --style slides --title "Arquitectura de WolfOps"
mdbrand build charla.md
```

Then **look at the result** — an exit code says nothing about whether the cover
is right:

```sh
pdftoppm -f 1 -l 1 -r 110 -png informe.pdf page   # page-1.png
```

When you have an identity of your own, one word switches the document over:
`brand: none` becomes `brand: amplia`. Nothing else in the document changes.

### Worked examples

Seven worked examples travel inside the binary, one for each kind of document,
and every one builds on a bare machine. Start from the nearest instead of an
empty file:

```sh
mdbrand example                  # list them
mdbrand example carta            # write carta.md here
mdbrand example datos ./oferta   # write datos.md and its data/ into ./oferta
mdbrand build carta.md
```

| Example | For | What it shows |
|---|---|---|
| [`informe`](examples/informe/informe.md) | A report or proposal | `report`: cover with reference and confidential label, table of contents, D2 diagram, chart, table, code |
| [`nota`](examples/nota/nota.md) | An internal note, also for Word or Google Docs | `note` with `formats: [pdf, docx]`: title block, header from page 1, a diagram and a table with a status column in named colours, in both |
| [`carta`](examples/carta/carta.md) | A formal letter | `letter`: letterhead, recipient, place and date, subject, greeting, signature |
| [`datos`](examples/datos/datos.md) | Numbers kept in data files | `{{data…}}` values, `table` blocks filtered, sorted, totalled and transposed, a CSV linked whole, a chart reading the same data |
| [`ensayo`](examples/ensayo/ensayo.md) | An essay with a word limit | `{{words}}` on the cover, `{.nocount}` sections, a bibliography and citations |
| [`charla`](examples/charla/charla.md) | A talk | `slides` with `formats: [pdf, notes]`: sections, figures for the frame, columns, pauses, incremental lists, speaker notes |
| [`tesis`](examples/tesis/tesis.md) | A UPM doctoral thesis | `thesis`: the three fixed pages, front parts, chapters and an appendix in files of their own, cross-references, the director's `.docx` |

```sh
mdbrand example ensayo && mdbrand build ensayo.md --watch   # edit it: the cover keeps count
```

## Commands

| Command | What it does |
|---|---|
| `mdbrand build <doc.md>` | Build the PDF. `--to pdf,docx,pptx,epub,notes` which outputs · `-o` output path · `--brand` · `--style` · `--engine latex\|typst` · `--work <dir>` keep the LaTeX and log · `-q` only the result line · `-w`/`--watch` rebuild on every save · `--wordcount ib\|all` · `--allow-missing-glyphs` |
| `mdbrand example [name] [dir]` | List the worked examples, or write one out to start from. `--show` prints it instead |
| `mdbrand new <doc.md>` | Scaffold a bare document that already builds. `--title` · `--subtitle` · `--author` · `--brand` · `--style` · `--toc` |
| `mdbrand diagrams <doc.md>` | Figure sizes and smallest label size, without building, with the document's brand and style (a slide's frame is not a page). `--brand` · `--style` override them · `--out <dir>` also keeps the rendered PDFs |
| `mdbrand audit <doc.pdf>` | Check a PDF mdbrand did not build — a university's or a journal's LaTeX template, Overleaf — with the checks a build makes on its own: missing glyphs, undefined references, overfull lines and pages from the log beside it; private-use characters in the text layer, lines cut at the sheet's edge, faces not embedded or Type 3, pictures under 72/150 ppi from the PDF. `--max-pages N` · `--body-until References` measures the body · `--paper a4\|letter` · `--anonymous` · `--log <file>`; with mutool, text under 6pt |
| `mdbrand data <doc.md> [path]` | The data files a document can print, with their shape; or what one path names |
| `mdbrand doctor` | Check the toolchain — beamer for decks, vega-cli 6.4.0 for charts in a decimal-comma language included — and the installed bundles; prints the install command for anything missing |
| `mdbrand brand list` · `show` · `validate` · `new` · `path` | Create and diagnose brand bundles: unknown keys, `requires:`, the slides section's contrast, the logo and fonts. `validate` takes a name or a bundle's directory (`./acme`) |
| `mdbrand config` · `config init` | What settings are in effect and where they came from |
| `mdbrand skill install [--dir d]` · `show` · `path` | Install the agent skill, so an AI assistant drives the tool correctly |
| `mdbrand version` | Which build this is |

Flags always beat the front matter, so a one-off never means editing the
document: `mdbrand build informe.md --style note -o /tmp/borrador.pdf`.

`mdbrand <command> --help` is the complete manual for that command.

The exit status says who has to act, so a script or an agent knows the next
step before it reads the message:

| Status | Meaning | Next step |
|---|---|---|
| 0 | Built | — |
| 1 | The document or its bundle would make a defective PDF | Read the message: it names the fix |
| 2 | The command line is wrong: a flag, an argument, a file that is not there, an unknown command | Check the command |
| 3 | The machine lacks something the document asks for: a tool, a font, a bundle | `mdbrand doctor` |

## Use

### One document, no flags

Front matter carries everything, so the command stays the same forever:

```yaml
---
title: "Iniciativas de Inteligencia Artificial"
subtitle: "Qué tendremos, cómo las usaremos y en qué se basa"
author: "Departamento de Tecnología — Amplía Soluciones S.L."
date: "7 de septiembre de 2026"
lang: es-ES
toc: true
toc-depth: 2
numbersections: true
bibliography: refs.bib   # optional: one path, or a list of them
csl: apa.csl             # optional, alongside a bibliography
mdbrand:
  brand: amplia
  style: report          # report | note | letter | slides | thesis
  engine: latex          # optional: typst typesets the PDF instead; see Typst below
  reference: "Oferta AS-2164-26"
  confidential: "Confidencial"   # every style; see below for where it prints
  short_title: "Oferta Acme"     # optional; the running header, when the title is too long for it
  cover:                         # optional, report only: a picture on the cover
    image: portada.jpg           # JPEG or PNG, relative to the document
    credit: "Eugène Delacroix, 1844 (dominio público)"   # optional, small under it
---
```

Everything under `mdbrand:` is checked: a key no option reads stops the build,
naming the option it was probably meant to be. The rest of the front matter is
pandoc's and passes through untouched. Title, subtitle, author, date and
`short_title` may carry inline Markdown — `title: "*Hamlet* and power"` — set
on the cover and in the header of the PDF; the `.docx` prints their text.

```sh
mdbrand new informe.md --title "…" --toc   # scaffold, front matter already right
mdbrand build informe.md                   # build
```

### Watch while you write

```sh
zathura informe.pdf &                  # any viewer that reloads on change
mdbrand build informe.md --watch -q    # -q: one line per build
```

![--watch through an edit that adds six words, a misspelt placeholder that stops the build, and the fix](assets/readme/watch.gif)

Builds once, then rebuilds on every change to a file the build read: the
document, its linked figures and pictures, the bibliography and CSL, and the
bundle's `brand.yaml` and logos. The set comes from each build, so a figure you
link now is watched from the next save. Leave a viewer that reloads on change
open beside the editor: zathura, evince and okular do it out of the box, Skim
on macOS once "check for file changes" is on in its preferences.

A failed build prints its error and leaves the last good PDF in place; the fix
triggers the next build. The PDF is replaced by rename, so the viewer never
reads a half-written file. `Ctrl-C` stops it.

It watches directories and filters by path, so editors that save by renaming a
temporary over the file (Neovim, VS Code) are seen. Not watched: files a `.d2`
pulls in with `@import`, fonts, and mdbrand's own configuration.

### Word count

Every build counts the words and prints the number on its result line.
`{{words}}` puts it in the PDF — in the body, in any front matter field (so on
the cover or in the header), or in a figure caption — grouped the way the
document's `lang` writes thousands: `4.512` for `es`, `4,512` for `en`.

A whole essay, the way the [`ensayo`](examples/ensayo/ensayo.md) example does it:

```markdown
---
title: "¿Puede una máquina leer un plano?"
subtitle: "Monografía · {{words}} palabras"
lang: es-ES
mdbrand: {brand: none, style: report}
---

# Introducción

Este texto tiene {{words}} palabras, y la portada lo repite.

# Apéndice {.nocount}

Nada de lo que cuelga de este título entra en la cuenta.
```

![The essay counted by the default criterion and by all](assets/readme/wordcount.png)

The default criterion is the International Baccalaureate's for the Extended
Essay and the TOK essay, which is also what journals call the main text:

| Counts | Does not count |
|---|---|
| Prose, lists, headings | Front matter, cover, table of contents |
| Block quotes | Code blocks, figures and their captions |
| Footnotes with content | Tables, mathematics |
| | Citations, and notes that only cite |
| | The bibliography, and anything marked `{.nocount}` |

`{.nocount}` on a heading leaves out its whole section, subsections included —
appendices, acknowledgements, an abstract counted against its own limit. A
`::: {.nocount}` div does the same for any stretch of text.

Another criterion, per document or for one build:

```yaml
mdbrand:
  wordcount: all          # every word printed, bibliography included
```

```yaml
mdbrand:
  wordcount:
    base: ib
    include: [captions, tables]
```

Parts: `captions`, `tables`, `footnotes` (every note, citations in it
included), `citations`, `references`, `code`, `math` (one word per formula).
`--wordcount all` replaces the document's criterion entirely. A misspelt key,
profile or part stops the build rather than count by a criterion nobody chose.

The result line carries the count on every build, placeholder or not, so a
limit can be checked without opening the PDF:

```sh
n=$(mdbrand build ensayo.md -q | grep -o '[0-9]* words' | cut -d' ' -f1)
[ "$n" -le 4000 ] || echo "over the limit: $n words"
```

`{{words}}` is a placeholder, not a template language: inside code or
mathematics it is left as written, and a `{{name}}` that does not exist stops
the build. Word processors disagree with each other by a percent or two over
dashes, numbers and URLs, and this count is no different — near a hard limit,
leave a margin.

### Data

Figures a document quotes — machine types, rates, a client's name — can live in
files beside it, the way Hugo reads `data/`:

```
propuesta/
├── propuesta.md
└── data/
    ├── cliente.yaml
    └── maquinas.yaml
```

```yaml
# data/maquinas.yaml
_base: &base {familia: m5, disco: 50}
m5.large:  {<<: *base, cpu: 2, ram: 8,  precio: 0.096}
m5.xlarge: {<<: *base, cpu: 4, ram: 16, precio: 0.192}
```

```markdown
---
title: "Oferta para {{data.cliente.nombre}}"
---

La m5.xlarge ofrece {{data.maquinas[m5.xlarge].cpu}} vCPU y
{{data.maquinas[m5.xlarge].ram}} GiB, a {{data.maquinas[m5.xlarge].precio}} €/hora.
```

The file name is the namespace (`data/aws/ec2.csv` is `data.aws.ec2`), and the
path goes on into the file: a key, a list index from 0, or the `id` of a record.
Brackets take any key, which catalogues need because their ids carry dots.
YAML, JSON, CSV and TSV; YAML anchors and `<<` merges are followed. A key
starting with `_`, like `_base` above, is scaffolding: it merges and answers
when named, but no listing or error message offers it as an entry.

What it guards against:

- **A key that is not there stops the build**, listing the ones that are. A
  template engine prints nothing, and the sentence reaches the client with a
  hole in it.
- **A value prints as written.** `0.10` stays `0.10`, where decoding to a number
  prints `0.1`; and `1.500 $ *neto*` prints those characters, where Markdown
  would open a formula at the `$`. Tag a YAML value `!md` when it is Markdown.
  A bare number takes the document's decimal mark and nothing else: in Spanish
  `24.0` prints `24,0`, while `2025` and `28001` get no thousands mark. Quote
  it (`"1.10"`) when it is a version, not a number. A dot that may be a
  thousands mark (`1.065`, as INE's exports write 1065) is left as written.
  A CSV column that writes `1.333.535` or `1,90` is read with its dots as
  thousands marks, so its total is right; a `1.065` in a column that does not
  say stops a total, a `decimals:` or a sort, asking for `1065` or `1,065`.
- **A CSV from a spreadsheet** is read with its separator detected (`;` from a
  Spanish Excel), its BOM stripped, and stopped by line if it is Latin-1 or a
  row has the wrong number of fields — each of which otherwise reads as data.
- **In the front matter** the value is placed into the YAML, not its text, so a
  client called `ACME: División Norte` does not break it. Quote the scalar that
  holds the placeholder.

`mdbrand: {data: [../catalogo, tarifas.json]}` replaces `data/` with other
directories or files, resolved against the document, so one catalogue serves
several proposals. A root given a name keeps its files apart from the
document's own: with `data: [data, {tao: ../tao-te-king/data}]`, that project's
`principios.yaml` is `{{data.tao.principios[p06].name}}`, `source:
tao.principios` in a table and `"data": {"name": "tao.principios"}` in a chart.
A name two roots answer to stops the build. `mdbrand data propuesta.md` lists what the document can reach
and reads every file, and `mdbrand data propuesta.md 'data.maquinas[m5.large]'`
shows one entry. Data files are watched by `build -w`.

**Tables** come from the same data, declared in a fenced block:

````markdown
```table
source: maquinas
where: {familia: m5}          # or rows: [m5.large, m5.xlarge], in that order
columns:
  id: Tipo
  cpu: vCPU
  ram: {label: RAM, unit: GiB}
  precio: {label: "€/hora", decimals: 3}
sort: -ram                    # one field; a leading - descends
total: [ram, precio]          # a closing Total row
caption: Instancias m5 para {{data.cliente.nombre}}
```
````

| Tipo | vCPU | RAM | €/hora |
|:--|--:|--:|--:|
| m5.xlarge | 4 | 16 GiB | 0,192 |
| m5.large | 2 | 8 GiB | 0,096 |
| **Total** | | 24 GiB | 0,288 |

- The source is a mapping of records (its key is the `id` column), a list of
  records, a CSV, or a single record. Without `columns`, every field shows.
- `transpose: true` turns records into columns — the comparison a proposal
  ends with. The first column becomes the header row.
- Numbers align right by themselves. `unit` is bound to the number with a
  no-break space; `decimals` rounds exactly (halves away from zero, never
  through a float) and writes the result in the document's `lang`: `0,192` in
  Spanish, `0.192` in English.
- A decimal comma in the data (`0,085`, as a Spanish spreadsheet exports it) is
  a number only when the document's `lang` writes one. Reading it everywhere
  would turn an English `1,234` into one point two. Thousands marks are read
  only in a column that shows them, and only where `lang` writes a decimal
  comma (see the values above).
- Sorting is numeric when every value is a number, and otherwise follows the
  language's collation, so *Ávila* sorts beside *Avilés* and not after *Zamora*.
- Every mistake stops the build with the names that exist: an id in `rows`, a
  field in `where`, `sort` or `columns`, a filter that leaves nothing, a
  record missing a field (write `field: ~` for an empty cell), text in a
  `decimals` column, an unknown key in the block.
- `total` sums columns exactly — `0.192 + 0.096 + 0.34` is `0.628`, not a
  float's `0.6280000000000001` — in the column's own format; transposed, the
  total is the last column. A blank or non-numeric cell in a summed column
  stops the build: a price nobody filled in would make the total quietly
  smaller than the offer.
- The short form `![Sedes](data/sedes.csv)`, on its own line, is a table of the
  whole file as it is; the text in brackets is the caption.

**Key figures** are boxes from a ```` ```kpi ```` block, in
[mdlive](https://github.com/carlosprados/mdlive)'s syntax so one source builds
the page and the PDF: a YAML list of cards with `label` and `value` (a number,
a text or a data path), and optionally `unit`, `decimals`, `delta`,
`delta_unit`, `better` (`up`, `down`, `none`) and `note`, plus
`caption="…"` on the fence. A value prints as a table would print it; a change
carries its sign, an arrow drawn rather than typed, and the named colour `ok`
or `ko`, so its contrast is checked as theirs is. At most four boxes to a row,
the rows balanced; a .docx, .pptx or .epub gets the rows as a table. An unknown
key, a missing label or value, a change that is not a number and a data path
that leads nowhere stop the build.

**Charts** read the same data by name: `"data": {"name": "sedes"}` in a
Vega-Lite spec is filled with the records a table of `data.sedes` would show,
numbers parsed by the same rule — so a Spanish spreadsheet's `1250,5` is a
number in the chart exactly when it is one in the table. A field the chart plots
that mixes numbers and text stops the build: Vega-Lite drops a value it cannot
read as a number, draws the rest and exits 0. So does a field it plots that the
data does not have — `sedes` for `sede` drew one bar labelled undefined — named
with the nearest column. A name the spec declares itself under `datasets` is
left alone.

It is declared, not programmed: equality is the only filter and there is one
sort key, with no loops, conditions or expressions. Anything that needs them is
prepared before the document, not inside it.

### Citations

Declaring `bibliography:` is the whole switch: pandoc runs with `--citeproc`, so
`@key` and `[@key, p. 42]` resolve and the reference list lands where the
document puts `::: {#refs}`, or at the end. `csl:` selects the style. Entries
written in the front matter under `references:` turn it on as well.

Paths resolve **against the document**, not against the working directory, and a
`.bib` that is not there fails the build by name. So does a citation key with no
entry: pandoc reports those as warnings and exits 0 anyway, which is how `(fml?)`
ends up printed in the middle of a sentence. And so does a `[@key]` in a
document with no bibliography at all, which pandoc would print as written; a
bare `@name` is left alone, since that is how a handle is written.

### Cross-references

````markdown
As @fig:flow draws, @tbl:sizes follows from @eq:energy.

$$E = m c^2$$ {#eq:energy}

```d2 #fig:flow caption="A flow"
a -> b
```

| Size | Value |
|------|-------|
| S    | 1     |

: Sizes {#tbl:sizes}
````

A report, a note and a thesis number what is labelled — `{#fig:x}` on a
figure, `{#tbl:x}` on a table's caption, `{#eq:x}` after a display formula,
`{#sec:x}` on a numbered heading — and `[@fig:x]` or `@fig:x` prints "figure 1"
("figura 1" in Spanish) in the PDF, the `.docx` and the `.epub`, on either
engine. Only a labelled formula is numbered, as in LaTeX: a hand-written
`\qquad (3)` stays as it is. The numbers come from
[pandoc-crossref](https://github.com/lierdakil/pandoc-crossref), the release
built for your pandoc; Typst's PDF numbers by itself. A document without a
label never runs it. A reference to a label nothing carries stops the build,
where pandoc would print `¿fig:x?` and exit 0. A deck or a letter does not
number: write "Figure 3".

### Names a document must not print

A client's name in a demo built for another, a project code in a public
paper: a document that names what it must not stops the build, naming the
file, the line and the rule that matched. Nothing is listed by default, and
three lists add up:

```yaml
# ~/.config/mdbrand/config.yaml
forbid: [Globex]                  # every document
forbid_brand:
  acme: [Initech, ProductoX]      # documents built with the acme bundle
# a document's front matter
mdbrand:
  forbid: [{pattern: '\bPROJ-\d+\b'}]
```

A word matches whole and ignoring case; `{pattern: …}` is a Go regular
expression. The body, the front matter's values and every file the document
reads — data, figures — are checked; the bundle's own files and a `.bib` or
`.csl`, which print only what is cited, are not. mdlive stops on the same
`mdbrand.forbid`. The fix is to take the word out: a client's data reproduced
for a demo is renamed, not shown.

### Coloured words

```markdown
The deadline is [non-negotiable]{.accent}, and the rest is detail.
```

`.accent` sets the words in the bundle's `colors.accent` — its primary, unless
the bundle names a colour for words — in the PDF and the
`.docx` alike — in the `.docx` as an *Accent* character style, with the colour
also on each run, because Google Docs drops character styles when it imports.
The palette is the brand's, not the author's: there is no hex colour. A span,
div, heading, code or link with `color=`, `colour=`, `style=`, `bgcolor=` or
`background=`, in any case, stops the build, and so does a
`::: {.accent}` block, because pandoc drops those attributes on both outputs
and the words would print black without a word of warning.

Words that sort rows into kinds take a **named colour**:

```markdown
| Partida   | Bloque             |
|:----------|:-------------------|
| Licencias | **[Verde]{.ok}**   |
| Viajes    | **[Rojo]{.ko}**    |
| Formación | **[Gris]{.muted}** |
```

Every bundle has `.ok` (green, `2E7D32`), `.ko` (red, `C62828`) and `.muted`
(grey, `6B6B6B`), each 5:1 or more on white. A bundle replaces one by name, or
adds its own, under `colors.named`; a name is written as its class is, and one
pandoc or mdbrand already reads (`keep`, `smallcaps`…) is refused. They go
wherever `.accent` goes — the PDF, a deck, the `.docx` (a *Colour-ok*
character style and the colour on each run), the `.pptx` and the `.epub` — and
are measured the same way. A class within a slip of a colour's name, `.kko` or
`.OK`, stops the build naming the colour meant, because it would print black;
a class far from all of them is pandoc's or another filter's, and is left
alone.

**An accent is type, and type has to be read.** A primary is often drawn as
rules and bullets, where a light orange is fine; set as words on white it can
fall to 2.4:1. When a document uses `.accent`, its colour is measured against
the page: under 4.5:1 a page warns and a deck stops, and both name a darker
shade of the same hue that passes, for `colors.accent`. The primary stays as it
is for everything else.

Links are set in the bundle's `colors.link`, in both outputs, so a reader can
see what is clickable; the contents, citations and footnote marks keep the
text colour. A bundle without `colors.link` prints links in its primary, where
they read as accents — and a light primary, an orange say, is also too pale
for text.

### Blocks that must not break

```markdown
:::: {.keep}
### E07 · Cuarta pared {-}

A card: a heading and the paragraphs that belong under it.
::::
```

LaTeX breaks a page wherever it fills, so a card of a heading and five short
paragraphs could leave its heading and a line at the foot of one page and the
rest on the next. A `.keep` block is set in a box first and measured: when it
does not fit in what is left of the page it starts the next one whole, and
the gap stays at the foot. Its footnotes come with it. Headings, `{{data…}}`
and `.accent` work inside.

A block taller than a page cannot be kept off a page break, so the build stops
and names it by its first heading, with its height and the page's. A `.keep`
inside another, or on a slide (which never breaks), is refused. In the
`.docx` every paragraph of the block is set to keep with the next and keep its
lines together, which Word and Google Docs both honour; the layout there is
the reader's, so a block too long for a page breaks where Word puts it.

### Headings stay with their text

LaTeX keeps a heading with two lines of its first paragraph, so a heading
whose first paragraph is a single line could sit at the foot of a page with
that line, the rest overleaf. mdbrand reserves room before every heading: if
the heading and three lines of text do not fit, it starts the next page. The
bundle's `page.keep_heading_lines` sets the number of lines; `0` turns it off.
Inside a `::: {.keep}` block the block decides. Slides and the `.docx` are
unaffected: a slide never breaks, and Word keeps headings with the next
paragraph by its own styles.

A heading straight above a table is not held by a paragraph: when the
table's header and first rows do not fit under it, the heading goes over to
the next page with them, settled over the xelatex passes.

### Column widths

A pipe table wider than 72 characters takes its column widths from the
separator's dashes, so `|---|---|---|` made every column equal and a column of
names wrapped to four lines beside numbers with room to spare. When every run
of dashes is the same length, mdbrand sizes the columns from their cells, as
it does for ```` ```table ```` blocks: each column first gets its longest
word, or a cell of up to 12 characters whole (a date, a label), and the rest
of the measure is shared by how much text each holds; a citation is measured
as the number it prints. Dashes of different lengths are
the author's widths and are kept.

### Styles

| Style | Shape |
|---|---|
| `report` | Cover page with logo, a rule in the brand's primary, title, subtitle, author and date; running header with logo from page 2; optional table of contents |
| `note` | No cover: title block at the top of page 1, header from page 1. For internal notes |
| `letter` | Letterhead, recipient block, place and date, subject, greeting; signature appended after the body |
| `slides` | A 16:9 deck, 160 × 90 mm: title slide, a cover slide per section, a footer with the logo, the title and the slide number. See [Slides](#slides) |
| `thesis` | A UPM doctoral thesis: three fixed pages, front parts, chapters and appendices in files of their own. See [A doctoral thesis](#a-doctoral-thesis) |

`letter` takes extra front matter:

```yaml
mdbrand:
  style: letter
  to: ["Nombre del destinatario", "Empresa", "Dirección"]
  place: "Madrid"
  greeting: "Estimado equipo:"
  signature: |
    Carlos Javier Prados Hijón
    Amplía Soluciones S.L.
```

`confidential` prints in every style, in the primary: on the cover and in the
footer of every page in a `report`, under the title and in every footer in a
`note`, and under the date in a `letter`, whose first page has no footer. A
label too long to sit left of the page number stops the build. A `.docx` built
alone cannot be measured, since Word sets it in the reader's fonts, so there
a label over about 45 characters is a warning.

### A doctoral thesis

`style: thesis` lays out a doctoral thesis as the UPM's template does — the
template is a Word file, and its rules are behaviour here, not advice:

```yaml
---
title: "Agentes cognitivos distribuidos para el *edge* industrial"
author: "Nombre Apellido Apellido"
date: "2029"                     # the year on the cover
lang: es-ES                      # es or en; nothing else
toc-depth: 2
bibliography: refs.bib
mdbrand:
  brand: upm-etsit               # a bundle with a thesis: section (below)
  style: thesis
  thesis:
    programme: Ingeniería de Sistemas Telemáticos
    degree: Ingeniero de Telecomunicación
    directors:
      - {name: "Dr. Nombre Apellido", position: Catedrático de Universidad, institution: Universidad Politécnica de Madrid}
      - {name: "Dra. Nombre Apellido", position: Profesora Titular, institution: Universidad Politécnica de Madrid, role: codirector}
    funding: "la Agencia Estatal de Investigación, proyecto PID2028-000000"   # optional
    dedication: preliminares/dedicatoria.md            # optional
    acknowledgements: preliminares/agradecimientos.md  # optional
    abstract: preliminares/abstract.md                 # English
    resumen: preliminares/resumen.md                   # Spanish
    acronyms: preliminares/acronimos.md
    chapters: capitulos                                # a directory, a glob or a list
    appendices: anexos/*.md                            # optional
---
```

`chapters:` names the chapters' files — a directory or a glob read in name
order (`01-introduccion.md`, `02-estado.md`…), or a list in the order written
— and `appendices:` the appendices', lettered A, B… Each file holds one
chapter and opens with its `#` title; a link or a picture in it is written
from its own directory, as any Markdown viewer reads it. The master file then
has no body. Without `chapters:`, the master's body holds the chapters, one
per `#`, and the first `# … {.appendix}` and every chapter after it are the
appendices. The build writes the
cubierta, portada and página de créditos with the template's words and nothing
else, the front parts under the template's headings (a part has no heading of
its own; `##` sections are allowed in the summaries), the contents and the
lists of figures and tables, and the references before the appendices. Pages
are numbered as the template asks: nothing on the first two, the credits page
is i, roman to the acronyms, 1 at the first chapter. Figures and tables are
numbered by chapter.

The build stops on a missing field of the three pages or a director without a
position or institution, a Resumen or Abstract over 4000 characters including
spaces (counted as Word counts them) or holding a citation, a formula, a
footnote, a link or a list, a language other than Spanish or English, a paper
other than A4, and a centre written abbreviated. It warns on a symbol in a
summary and on a summary that reads as the other language. The thesis's
identity with the title registered in THESIS cannot be checked from here.

The school's identity lives in its bundle, outside this repository (the
escudos are the university's):

```yaml
thesis:
  university: Universidad Politécnica de Madrid
  centre: Escuela Técnica Superior de Ingenieros de Telecomunicación
  programmes: [Ingeniería de Sistemas Telemáticos]   # optional: then programme must be one
```

Without a bundle (`brand: none`, as `mdbrand example tesis` starts), the
thesis names them itself in `mdbrand.thesis.university` and `centre`; a
bundle that names them too must agree, and the build says so when it does not.

`logo` is the university's escudo, on the cubierta and the portada;
`logo_secondary` the school's, on the portada. Cross-references are pandoc-crossref's, which a thesis requires — the
release built for the running pandoc, which the build checks: label a figure
`![…](x.d2){#fig:arq}` (or ```` ```d2 #fig:arq caption="…" ````), a table
`: Caption {#tbl:x}`, an equation `$$ … $$ {#eq:x}`, a chapter
`# Title {#sec:x}`, and write `[@fig:arq]` — "figura 2.1" in Spanish,
"figure 2.1" in English — or `capítulo [-@sec:x]` for the number alone. A
reference to a label nothing carries stops the build.

`--to docx` writes the thesis for a director who comments in Word: a title
block with the portada's data, the parts in the template's order, Word's own
contents where the PDF's are, and pandoc-crossref's numbers — "figura 2.1",
appendix A, "Tabla A.1". It numbers its pages as Word does, and the build
says so: the page numbers to quote are the PDF's. `--to epub` writes it for
an e-reader, without the three fixed pages and with the same numbers, not
linked. Both build beside the PDF: `--to pdf,docx`.

### A picture on the cover

`mdbrand.cover` sets a JPEG or PNG on a `report`'s cover, between the logo and
the title, with `credit:` small under it. The picture keeps its proportions
inside the measure and the height the logo, the title block and the foot
leave — TeX measures them, since only it knows how many lines the title wraps
to — and never more than 62% of the text height. Under 45 mm of room the
build stops: shorten the title or the subtitle. Its resolution is judged like
any other picture's.

The `.epub`'s cover is the PDF's cover page, rasterised at 1600 px across with
the margins cut: a reader's library shows the cover and nothing else, so the
picture alone would shelve every book without its title. Built without the
PDF, the cover page alone is typeset for it. The `.docx` sets the picture in
its own cover, at a height it can only estimate (110 mm at most). `note`,
`letter` and `slides` have no cover, and refuse the key.

### Slides

![Four slides of the charla example: the title slide, a diagram, a chart and two columns](assets/readme/slides.png)

```yaml
mdbrand:
  style: slides
```

The same Markdown makes a deck, set by beamer in the same XeLaTeX run (or by
Typst, under `engine: typst`), so
the missing-glyph check, the text layer, `{{data…}}`, `{{words}}`,
`[words]{.accent}` and the figures all work as on the page. Its shape:

- `#` opens a section, which gets a cover slide of its own; `##` is one slide.
  Text under a `#` with no `##` becomes a slide titled by the section.
- Columns and speaker notes are pandoc's:

  ```markdown
  :::: columns
  ::: column
  The argument
  :::
  ::: column
  The example
  :::
  ::::

  ::: notes
  Never on the slide.
  :::
  ```

- The notes print on their own: `--to pdf,notes`, or `formats: [pdf, notes]` in
  the front matter, writes `<name>-notes.pdf` beside the deck (`talk-notes.pdf`
  for `talk.md`) — every slide at half size with its note beside it, two to an
  A4 sheet, a slide with pauses shown whole, numbered as the deck's footer
  numbers it. A slide without notes keeps its page, with room to write by hand.
  A note has room for 17 lines, and a longer one stops the build by the slide's
  title rather than run off the sheet.

- Pauses are pandoc's too: `. . .` on a line of its own, or `::: incremental`
  around a list to reveal it point by point. Each step is a page that keeps
  the slide's number, and a slide that does not fit is reported once, by its
  fullest step.
- A slide background, `## Title {background-color="#222629"}` or
  `background-image=…`, is mdlive's: the PDF does not paint it and warns,
  naming the slide; it prints on the bundle's ground.
- The title slide carries `title`, `subtitle`, `author`, `date`, `reference`,
  `confidential` and the bundle's `footer`; `confidential` repeats in every
  slide's footer, beside `short_title` and the slide's number out of the
  total, `8 / 24`. The covers count, so the number is the one in the PDF
  the audience has; a slide with pauses counts once.

**Figures are sized for the frame, not the page**: 140 mm wide, 48 mm tall at
most, and a legibility band of 8.5–14 pt. The floor is the 18 pt that a slide
needs to be read across a room, on beamer's frame, which is shown at about
twice the size of a 13.33 in PowerPoint slide. So a diagram for a slide is
wide and low: `direction: right`, few edge labels, which widen a d2 layout
more than anything else. 48 mm leaves room for the title and a caption and no
more; a figure with a paragraph above it is the usual slide that does not fit.

**A slide that does not fit stops the build**, by title and by how much:

```
mdbrand: 1 slide(s) run past the bottom of the frame, over the footer or off the page:
    "Demasiadas viñetas"                      23.6 mm too tall
```

When the slide holds one figure, the error gives the width that makes room —
the figure's height and its labels shrink with its width — or says that no
width keeps the labels legible and the text needs a slide of its own:

```
    "A diagram under its argument"            13.4 mm too tall
        its figure "Where a job goes" (fig00.d2) is 48 mm tall and the slide has room for 35:
        put width=71mm on its block — its labels stay at 9.4pt
```

The same goes for width. A line too wide for its slide — or for its `:::
column`, where it would run across the column beside it — stops the build by
the slide's number and title; a figure in a column is sized for that column,
pandoc's `width="40%"` or its default 0.48 of the slide; a footer whose
running title and `confidential:` label leave no room for the slide number
stops it, naming `short_title`; and a speaker note holding a word too wide for
its column stops `--to notes`.

A deck is not a page, so `--to docx` refuses `style: slides`.

The bundle's colours, type and logo make the deck. A `slides` section, all of
it optional, adds what only a deck has:

```yaml
slides:
  background: "222629"    # the title and section slides' ground; white without it
  foreground: "F2EDF5"    # the type on it: held to 4.5:1 against the ground
  logo: logo-dark.svg     # a variant of the mark for that ground; else the logo
  art: waves.svg          # bled to the right edge of the title and section slides
  logo_width: 12mm        # in every slide's footer
  logo_width_cover: 34mm  # on the title slide; a square mark wants about 15mm
  diagrams:
    min_text_pt: 8.5
    max_text_pt: 14
```

A projector in a lit room washes out what a monitor shows, so contrast is
measured, not trusted: a `foreground` under 4.5:1 against the `background`
stops a deck, and so does an SVG logo with any fill under 3:1 against it —
`slides.logo` exists for that mark. A raster logo cannot be measured and earns
a warning. A fault in this section stops only decks; `mdbrand brand validate`
shows it for every bundle.

A square or tall mark at the default 34 mm is 34 mm high, a third of the
slide, and fills the title slide by itself. When the title slide does not fit
and drawing the mark narrower would make the room, the build says so with the
width that fits — `slides.logo_width_cover: 13mm` — rather than blame the
title.

### Word and Google Docs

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

### PowerPoint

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

### E-readers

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

### Diagrams and charts

Write them inline, or link a side file. Both are rendered, placed and sized:

````markdown
```d2 caption="Arquitectura del motor"
mesa: Mesa de Teleservicios
og: OpenGate { trainer; inferencer }
mesa -> og.trainer: listas
```

![Latencia por percentil](diagrams/latencia.vl.json)
````

Fence languages: `d2`, and `vegalite` / `vega` / `vl`. Side files: `*.d2`,
`*.vl.json`, `*.vl.yaml`, `*.vega.json`. Per-figure attributes on the fence or
after the link: `caption="…"`, `width=120mm`, `scale=0.4`. `width=` is read in
mm, cm, in or pt, or as a share of the measure (`width=80%`), and anything else
stops the build. An explicit width overrides the sizing, so the build checks
what it leads to: wider than the measure, or taller than the page — where
LaTeX would shrink the figure to fit, labels and all, in silence — stops it,
naming the width that fits. Inside code — a ````` ````markdown ````` sample like the
one above, a `~~~` block, a code span — a fence or a link is an example and
prints as written.

An **`.svg` rendered elsewhere** goes through the same door: linked as
`![caption](figs/x.svg)`, it is checked, sized for legible labels and converted
by `rsvg-convert`, rather than handed to pandoc as `\includesvg` (which needs
Inkscape). PNG, JPEG and PDF pictures stay as they are. Every relative picture
path resolves against the document — inline or by reference (`![x][logo]`),
`.PNG` as `.png`, a path with spaces in `<…>` — and a missing one stops the
build by name. Lists nest four levels deep in the PDF; a fifth stops the build.
A PNG or JPEG is measured where it was printed (`pdfimages`): a small picture
stretched under 72 ppi stops the build, under 150 ppi it warns — LaTeX scales
a 400-pixel screenshot to the measure without a word — and both name the width
at which it would print at 150.

**A chart's data** follows the same rule. `"data": {"url": "data/ventas.csv"}`
resolves against the document in a fenced block, and against the spec's own
file in a linked one, wherever it sits in the spec (layers, concatenations, a
lookup's `from`). A file that is not there stops the build, where `vl2svg` alone
would have drawn an empty chart and exited 0; so does a remote URL, because a
build that depends on the network does not reproduce. The data files are
watched by `build -w` like the document itself. A CSV is read by mdbrand's own
parser, as a table reads it, and handed to the chart as values: a Spanish
export with `;` between fields and decimal commas draws every row in a Spanish
document, and stops an English one naming the field, where Vega's reader
split on commas alone and drew one bar.

**Figures wear the brand.** A chart's bars and areas take the bundle's
primary; its lines, points and rules the same colour, darkened only as far as
3:1 against white when the primary is lighter than that, since a thin line
needs what a filled bar does not. Axes, labels and titles take the text colour,
the grid a tint of the rule, several series a palette that starts with the
primary, and its text the body face when it is installed. A d2 diagram fills
its shapes with tints of the primary, deeper for containers, and draws edges
and labels in the text colour; the tints stop where that text would fall under
4.5:1. Its labels keep fontconfig's default sans: d2 reads only TrueType
files, and brand faces are mostly OpenType. Whatever a spec's own `config`, an `encoding`'s `color`, a `style.fill`
or the source's own `theme-overrides` sets is left alone: only what the author
did not choose comes from the bundle. Sizes are unchanged, so is the
legibility arithmetic. The palette can be fixed in the bundle:

```yaml
figures:
  palette: ["F68E1B", "5D6266", "1565C0", "B35A00", "C8CCCE"]   # one per series
```

**A chart speaks the document's language.** In a document whose `lang` writes
a decimal comma (Spanish, Catalan, Galician, Basque, Portuguese, Italian,
German, Dutch, Danish, French — the same list the tables use), axes print
`30.000` (`30 000` in French), not `30,000`, and months and days are in the
language: `ene`, `janv.`, `Mrz` — Spanish, Catalan, German, French, Italian,
Dutch, Danish and Portuguese, the last seven from d3's own tables. A chart of
dates in a language without one (Galician, Basque) stops the build rather than
print `Jan`. Vega has no way to
take that from the spec: its CLIs overwrite a spec's `config.locale`, and
`vl2svg -f/-t` pass the file's text where an object is wanted. So those charts
are compiled with `vl2vg` and rendered with `vg2svg -f -t`, which works from
vega-cli 6.4.0; before the first one, mdbrand renders a probe and stops if the
installed vega-cli still prints `1,000`. English documents take `vl2svg` as
they always did.

**The label size is mdbrand's to set, not yours.** d2 defaults to 16px, which
the render scale then halves — 8px on the page. mdbrand appends the font-size
globs to a copy of the source before compiling it, sized from the bundle's
`max_text_pt` and the scale in force, and leaves your file alone. Declare a
`font-size` of your own anywhere in the `.d2` and mdbrand adds nothing: that is
you taking the decision back.

If you have `.d2` files carrying the two glob lines the old instructions asked
for, they keep working, at the size they declare. `**.style.font-size` also
matches the keys inside a `vars` block — the brand's colours arrive in one — so
mdbrand rewrites each `**.` line level by level (`*.`, `*.*.`, …) in its copy,
on the same line. A `**.` glob that opens a `{` block cannot be rewritten that
way and stops the build by line number. Deleting the lines is still the better
fix: then mdbrand sizes the labels to the brand's band.

**Containers group, they do not reshape.** In d2 v0.7.1 a `direction:` inside a
container is ignored by dagre and ELK alike — measured, both engines — so a
container will not give you a row of boxes inside a column. Only the root
`direction` is honoured.

**How a figure gets its size.** The width is the largest that satisfies all
three bounds from the bundle: the text measure, `max_text_pt` (so a diagram does
not shout over the body text) and `max_height_mm` (so it does not eat the page).
Then the smallest label must still print at `min_text_pt` or more. If it cannot,
the build fails and names the ways out: lower the `scale` (mdbrand raises the
source font size by the same factor, so the whitespace shrinks and not the
text), try `vars: { d2-config: { layout-engine: elk } }` in the `.d2` — ELK packs
some graphs tighter than dagre, at the cost of routing edges differently — or
split the figure.

**How a code block gets its size.** The same doctrine, one dimension: a fenced
block is placed at the largest size whose longest line stays inside the measure,
stepping down to `\small` and then `\footnotesize` if it must. A block that is
still too wide at the smallest legible size is reported with the two numbers
that let you act — the columns it has and the columns that fit.

A fence that declares a language (```` ```go ````, ```` ```sh ````) is wrapped
instead, with a continuation arrow: you said it is code, and code survives being
folded. A bare fence is never wrapped, because it is as likely to be an ASCII
diagram, and wrapping one destroys its alignment silently. One line cannot be
helped either way: a token with no spaces in it that is longer than the measure,
such as a URL inside a string literal. That one is quoted back at you and is
yours to shorten.

Iterate on a diagram without rebuilding the document:

```console
$ mdbrand diagrams informe.md
brand amplia · style report · measure 160.0 mm · text band 8.0–12.0 pt · max height 150 mm

arquitectura.d2               37.7 × 62.8   mm   text 12.0 pt
latencia.vl.json             126.7 × 60.2   mm   text 12.0 pt
```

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

### PDF/A and PDF/UA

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

## Brand bundles

A bundle is a directory. It lives **outside** any code repository, because a
corporate logo and a commercially licensed font must not end up committed to a
repository by accident. Whether a bundle may carry its own font is a licensing
question, answered by the `fonts.display.path` rules further down.

```
<brands dir>/amplia/
  brand.yaml
  logo.svg
  fonts/otf/          optional, and only if you may redistribute the font
```

```sh
mdbrand brand new amplia        # scaffold it, then it tells you what to drop in
mdbrand brand validate          # diagnose every bundle
mdbrand brand list
mdbrand brand show amplia       # resolved settings, defaults included
mdbrand brand path amplia
```

`brand.yaml`:

```yaml
name: amplia
display_name: Amplía Soluciones S.L.
requires: "0.26"               # optional; the oldest mdbrand this bundle works with
logo: logo.svg                 # vector; an SVG wrapping a PNG will look soft
logo_secondary: cliente.svg    # optional; right of the COVER only, same baseline

colors:
  primary: "F68E1B"            # rules and accents — 6-digit hex, no '#'
  text: "5D6266"               # cover and header type
  rule: "C8CCCE"               # hairlines
  link: "1565C0"               # optional; links — the primary when unset
  accent: "AE6413"             # optional; [words]{.accent} — the primary when unset
  named:                       # optional; [words]{.ok}, beside the built-in
    pending: "8A6D00"          #   ok, ko and muted, which a bundle may redefine

fonts:
  body: Inter                  # fontconfig family
  fallback: Noto Sans Symbols2 # optional; only for the characters body lacks
  synthesize: [italic]         # optional; draw a style body lacks (italic, bold)
  display:                     # optional; cover and header only
    family: Gotham
    regular: Gotham-Light.otf
    bold: Gotham-Medium.otf
    path:                      # candidates; first existing wins, ~ and $VARS expand
      - $MDBRAND_FONT_DIR
      - ~/.local/share/fonts/gotham
  office:                      # the faces a .docx asks for; needed by --to docx
    body: Inter
    display: Montserrat
    mono: Roboto Mono

page:
  papersize: a4
  margin: 25mm
  linestretch: 1.125
  logo_width_cover: 46mm
  logo_width_cover_secondary: 24mm
  logo_width_header: 16mm       # one mark only: at 16mm a second is a smudge
  keep_heading_lines: 3         # a heading starts the next page unless 3 lines
                                # of its text fit below it; 0 turns it off
  # headheight: 22pt            # usually omit: derived from the logo's height
  # headsep: 13pt               # gap between the header rule and the text

diagrams:
  d2_theme: 0                  # light: paper has no prefers-color-scheme
  d2_scale: 0.5                # mdbrand sizes d2 labels from this and max_text_pt
  d2_pad: 8                    # d2's padding around a diagram, in its pixels
  min_text_pt: 8
  max_text_pt: 12
  max_height_mm: 150

figures:                       # optional; colours come from colors: on their own
  palette: ["F68E1B", "5D6266", "1565C0"]   # one per chart series; derived when absent

slides:                        # optional; only style slides reads it — see Slides
  background: "222629"
  foreground: "F2EDF5"
  art: waves.svg

footer: ""                     # optional line under the cover rule
```

**A bundle is read by whatever mdbrand each reader has**, so it can say which
it needs: with `requires: "0.26"`, an older mdbrand stops and names the release
to upgrade to, instead of skipping the settings it does not know and building
a document without them. Set it to the release that introduced the newest
setting the bundle uses. A key that no setting reads stops the build as well,
naming its full path and the nearest real key — `colors.acent` used to vanish
and leave every accent in the primary.

**Leave `headheight` out unless you mean it.** `logo_width_header` is a width,
but what the running header has to reserve is a *height*, and the two differ by
the logo's proportions. mdbrand measures the logo and sets the box itself, so a
square crest gets the room it needs instead of printing across the first line of
every page. Declare `headheight` only to make the header taller than the mark
needs; declare one that cannot hold the mark and the build fails, naming both
ways out. `mdbrand brand validate` reports the value actually used. The typeset
page is checked as well: a header that still comes out taller than its box — a
logo in a PDF whose page size mdbrand cannot read, say — stops the build once it
reaches the text, and warns when it only narrows the gap above it.

**A shared bundle must not carry one machine's absolute path.** `path` is a list
of candidates and the first that exists wins. A **relative** candidate resolves
inside the bundle, so a bundle may ship the font next to `brand.yaml`
(`path: [fonts/otf]`) and a fresh clone then works with nothing installed —
whether you *may* ship it is a licensing question, and a commercial face must
never land in a repository that anyone can read anonymously. Absolute candidates
expand `~` and `$VARS`, so a bundle can name `$MDBRAND_FONT_DIR` and leave the
choice to each machine. If no candidate matches, mdbrand asks **fontconfig**
where that file actually is, which means a font installed the normal way needs
no `path` at all:

```sh
mkdir -p ~/.local/share/fonts/gotham && cp *.otf ~/.local/share/fonts/gotham/
fc-cache -f
```

A missing display font is not an error either: the cover and header fall back to
the body font, so a bundle stays usable on a machine that does not have the
licensed face installed — which is most machines, by design. `mdbrand brand
validate` prints where it looked and every way to fix it.

## Configuration

```sh
mdbrand config          # what is in effect and where it came from
mdbrand config init     # write a starter config file
```

`$XDG_CONFIG_HOME/mdbrand/config.yaml` (default `~/.config/mdbrand/config.yaml`):

```yaml
brands_dir: /home/you/Dropbox/3-Resources/brands
brand: amplia
style: report
engine: latex   # who typesets the PDF when a document does not say: latex or typst
wordcount: ib   # the {{words}} criterion when a document sets none
formats: [pdf]  # what to write when neither --to nor the document says
# forbid: [Globex]        # what no document may name (see "Names a document must not print")
# forbid_brand:           # and what one bundle's documents may not
#   acme: [Initech]
```

Resolution order, later wins: built-in default → config file → `MDBRAND_*`
environment → flag. So `MDBRAND_BRANDS_DIR=/tmp/brands mdbrand build x.md`
works, and so does `--brands-dir`.

No file is the normal case. A file that is there and cannot be read stops every
command with exit 2 — YAML that does not parse, a `--config` that leads nowhere,
a key that is not one of those above (`brnad:` names `brand`) — because read
as no configuration, it would build every document without a `brand:` of its
own unbranded.

With no home directory (some containers and CI runners) and no
`XDG_CONFIG_HOME`, there is no configuration file and no default brands
directory. `--brand none` builds as ever; a named brand needs `--brands-dir` or
`MDBRAND_BRANDS_DIR`, and `config init` or `skill install` without `--dir` stop
and say so, rather than writing `.config/` or `.claude/` into the current
directory.

### A PDF from someone else's template

When the document must be built with a template mdbrand does not own — a
course's arXiv-style `.sty`, a journal's class, a thesis on Overleaf — build it
there, then read the result with the same checks a build makes on its own:

```sh
mdbrand audit sample.pdf --max-pages 10 --body-until References --paper a4
```

It reads the `.log` beside the PDF (Overleaf: *Logs and output files*), or
`--log`: missing glyphs, undefined references and citations, a style the face
lacks, pages overfilled while shipping out — defects, exit 1 — and overfull
lines, a stale run, a log of another build — warnings. And it reads the PDF:
private-use characters in the text layer (what a plagiarism checker sees),
lines cut at the sheet's edge, faces not embedded, pictures under 72 ppi —
defects — and Type 3 faces and pictures under 150 ppi — warnings.
`--body-until` measures the body to the line of the heading that ends it —
"body 9.6 up to References" says how much is left to cut — so a heading at
the top of page 11 is a 10-page body. The PDF's title and author are read
from its properties: none, or a file's name as the title, warns; with
`--anonymous` an author is a defect, since it gives the submission away.
Underfull lines are counted on the summary line, not warned about.

With `mutool` installed (`apt install mupdf-tools`), text under 6pt warns,
read at the size it prints: a figure drawn wide and scaled to the column
brings its labels there. Draw a figure at the width it is placed at — in
matplotlib, `figsize` in inches equal to that width, fonts at 8–9 pt — rather
than scaling it. A figure in a picture (PNG) has no text to measure; look at
it at 100%.

## Troubleshooting

**`the font has no glyph for N character(s)`** — the text uses a character the
body font lacks; it would print as nothing. Change the character (`[ ]` beats a
missing `☐`, and takes a ballpoint tick better), set a `fonts.body` that
covers it, or name a `fonts.fallback` that does: mdbrand compares the two faces'
coverage with the text and sets in the fallback only what the body lacks, so a
character neither face has still stops the build. `--allow-missing-glyphs`
proceeds anyway.

**`link(s) to an anchor nothing in the document carries`** — `[the setup](#setup)`
beside a heading `# Set-up`, whose anchor is `#set-up`: the words print as a
link that leads nowhere, in the PDF and the .docx. The message names the
nearest anchor that exists. Fix the link, or give the heading the anchor you
meant: `# Set-up {#setup}`. A raw `\ref{…}` or `\cite{…}` to a label or key
nothing defines stops the build as well; it would print `??` or `[?]`.

**`raw HTML that neither the PDF nor the .docx prints`** — pandoc drops HTML
when it writes LaTeX or Word: an `<img>` or a `<table>` vanishes whole, a
`<br>` joins its lines, `<b>` prints plain. Each tag is named with the Markdown
that prints it: a backslash at the end of the line, `**bold**`,
`![caption](x.png)`, a pipe table. An HTML comment passes.

**`a table row is taller than a page`** — a row cannot break across pages, so
LaTeX sets it anyway and cuts it at the foot: the rest of the cell and every
row after it never print. Split the text over several rows, or move it into
the body and leave a short summary in the cell.

**`the font has no face for a style the document uses`** — the body face has no
italic, bold or small caps, so those words would print in its regular face:
emphasis that reads as plain text. Dosis has no italic at all. For italic or
bold, declare `fonts.synthesize: [italic]` (or `[bold]`) in the bundle and XeTeX
draws the style from the regular, or choose a `fonts.body` that has it. Small
caps cannot be drawn: drop the `[words]{.smallcaps}` or choose a face with them.

**`its text layer holds private-use characters`** — the page prints right, but
what copy-paste, search or a plagiarism checker reads is garbage at the places
quoted. The face swaps in alternate glyphs it maps to private-use code points.
mdbrand already turns contextual alternates off, which is what fixed Inter's
`(SD1)`; a face that still does it needs replacing in the bundle, and an issue
with the document.

**`slide(s) run past the bottom of the frame`** — a slide holds more than a
16:9 frame does, and beamer would print the rest over the footer or off the
page. Split it with another `##` heading, cut it, or give its figure less
height: in a deck a figure takes up to 48 mm on its own, so one with a
paragraph above it is the usual culprit.

**`requires mdbrand 0.18 or later`** — the bundle was written for a newer
mdbrand than this one. Upgrade from the releases page; do not delete the line,
which would only bring back the silence it exists to end.

**`is not a setting mdbrand reads`** — a key in `brand.yaml` that nothing reads:
a typo, usually, and the message names the nearest real key. If the key is
right, the bundle needs a newer mdbrand, and should say so with `requires:`.

**`the installed vega-cli cannot apply a locale`** — the document's `lang`
writes a decimal comma and vega-cli is older than 6.4.0, whose `-f` and `-t`
read nothing: the charts would print in English. `npm i -g vega-cli@latest`.

**`colour(s) asked for in a way that neither the PDF nor the .docx can print`**
— a `color=` or `style=` attribute, which pandoc drops in silence. Write
`[words]{.accent}`, or a named colour: `[words]{.ok}`.

**`class(es) close to a colour's name that no colour has`** — `[Rojo]{.kko}`
would print black. Use the name it suggests, or add the colour to the
bundle's `colors.named`.

**`would print its smallest label at 6.2pt`** — the figure cannot be placed
legibly. The message says what held it back and the fixes for that: a figure
stopped by the height limit — the usual one on a slide — wants laying out wider
than tall (`direction: right`); one stopped by the width wants a lower
`scale=`, fewer edge labels, ELK, or splitting. A Vega-Lite chart wants larger
label sizes in its spec. Do not declare a d2 `font-size` to force it: that
takes the sizing away from mdbrand.

**`renders a <foreignObject>`** — a d2 `|md|` block. Keep labels short and put
the prose in the document.

**`links picture(s) that would not print`** — an `<image href>` in an SVG, or a
Vega image mark's `url`, names a file that is not there or a remote URL.
A relative path resolves against the SVG's directory (the document's, for a
fenced chart); download a remote picture beside the figure.

**`converted to an empty PDF`** — the logo's artwork sits outside its `viewBox`,
or it uses the invalid `data:img/` MIME type. `mdbrand brand validate` says
which. If the artwork is off-canvas, find its bounding box with
`inkscape --query-all file.svg` and rewrite the root `viewBox` around it.

**`N line(s) overflow the measure`** — each one is quoted with how far past the
measure it went, so it can be found in the Markdown without opening the log. The
usual causes are a wide table and an unbreakable URL. Note that a Markdown
formatter which re-normalises pipe tables to the content width can strangle
columns in the PDF; widen the separators before rebuilding. Inline code is not a
cause: `-`, `/`, `.` and `_` are break points inside `` `code` ``, so a paragraph
ending in a long repo name wraps instead of overflowing.

**`line(s) run off the paper`** — the overflow is wider than the margin, so the
sheet cuts the line: the rest of it is not in the PDF at all. mdbrand reads the
finished PDF with `pdftotext -bbox` and names each word cut at the edge. Write
a URL as `<https://…>` and a path as `` `code` ``, both of which break; shorten
or split a code block; give a table fewer or narrower columns.

**`the front matter sets header-includes`** — mdbrand owns the preamble, and
pandoc's `--include-in-header` (with `--include-before-body` and
`--include-after-body`, which place the design and the cover) *replaces* the
metadata field of the same name. Those keys would therefore be dropped without a
word, so the build stops instead. Put the setting in the brand bundle, where
every document of that identity inherits it.

**`unknown placeholder {{palabras}}`** — only `{{words}}` exists. Placeholders
are spelt without spaces; inside a code span or block they are left as written,
which is how a document can show one.

**`pandoc sees N placeholder(s) in prose and mdbrand filled M`** — the two read
the text around a placeholder differently (an unusual construct next to
mathematics or code), so the build stops rather than print `{{words}}` or put a
number inside a code sample. Move the placeholder into a plain sentence, and
please report the case.

**`the count is not what Word says`** — no two word counters agree on dashes,
numbers, URLs and hyphenated words; a percent or two is normal. Check the
criterion the result line names (`by ib`, `by all`) before anything else: an
appendix without `{.nocount}` is the usual reason for a count that is too high.

**`watch: cannot watch …`** — a file the build names sits in a directory that
does not exist yet, usually a bibliography path with a typo. The build has
already said which; fix the path and save the document.

**Something looks wrong in the LaTeX** — `--work ./out` keeps `preamble.tex`,
`before.tex`, `after.tex`, the rewritten Markdown, every figure and the full
XeLaTeX log.

## Stability

mdbrand is 0.x, but what other people's files and scripts depend on is held
to a contract, and a test fails when the code drifts from it:

| Held stable | Listed in |
|---|---|
| Every key a `brand.yaml` can carry | [`testdata/contract/brand-keys.txt`](testdata/contract/brand-keys.txt) |
| Every option under `mdbrand:` in the front matter | [`testdata/contract/front-matter.txt`](testdata/contract/front-matter.txt) |
| Commands, flags and their types; exit statuses; the values of `style` and `--to` | [`testdata/contract/command-line.txt`](testdata/contract/command-line.txt) |

Something is added to those lists in a minor release. Something leaves them
only with a line in the release notes saying what replaces it; a bundle states
the version it needs with `requires:`, so a reader with an older binary is
told to upgrade rather than shown an unknown key.

Not held stable: the wording of messages — they get more precise every
release, so match on the exit status, not the text — the PDF's bytes, and a
figure's size by a millimetre when its sizing improves.

## For agents

mdbrand is meant to be driven by an agent first. Everything an agent needs is
in the binary, so it works the same on any machine:

- **`mdbrand <command> --help`** is the whole manual; an agent can drive the
  tool from help output without reading this file.
- **`mdbrand example`** hands it a document that already builds for each kind
  of task — report, note, letter, data, essay, talk, thesis — to adapt rather than
  write from nothing.
- **The exit status** says who acts: 1 the document, 2 the command line, 3 the
  machine (see [Commands](#commands)).
- **Every defect stops the build naming the fix**, so the agent's loop is:
  build, apply the fix the message names, build again, then look at the pages.

There is also an agent skill — [`SKILL.md`](SKILL.md) — which states the front
matter, the diagram rules and the traps, so an assistant uses the CLI instead of
improvising a pandoc command line. **It is embedded in the binary**, so a person
who installed a release can install it without cloning anything:

```sh
mdbrand skill install              # ~/.claude/skills/mdbrand/SKILL.md
mdbrand skill install --project    # ./.claude/skills/mdbrand/SKILL.md
mdbrand skill show                 # print it, to pipe elsewhere
mdbrand skill path                 # where install would write
```

Re-run it after upgrading the binary: the installed copy carries the version
that wrote it, so a stale one is visible. Installing refuses to overwrite a
SKILL.md that differs unless you pass `--force`, because in a checkout of this
repository that file is a symlink to the source and writing through it would
edit the repository.

## Development

The tasks live in a [Justfile](Justfile); `just` on its own lists them.

```sh
just build      # the binary, versioned from git describe
just check      # gofmt, go vet, golangci-lint and the unit tests
just torture    # builds testdata/ and reads the PDFs and logs that come out
just example    # writes every example out of the binary and builds it, with no bundle
just shots      # regenerates the pictures in this README from the examples
just install    # into ~/.local/bin, or $PREFIX/bin
```

`just torture` is the check that matters. Every defect this tool has shipped
was invisible to `go test` and obvious in a PDF or a XeLaTeX log, so
`testdata/torture.md` must come out with no warning, no overfull line and no
missing glyph, and each document in `testdata/traps/` must fail with the words
that name the fix. CI runs both on every push, and a release does not publish
without them. The runners are pinned to `ubuntu-24.04`, because the fixtures
assert on what that image's pandoc, XeLaTeX and LibreOffice produce; moving to a
newer image is a change of its own, made with the fixtures green.
[`CLAUDE.md`](CLAUDE.md) has the invariants behind the design, for
people and agents working on the code.

`just shots` needs [freeze](https://github.com/charmbracelet/freeze) and
[vhs](https://github.com/charmbracelet/vhs), plus ffmpeg and ImageMagick. It
builds the examples with `--brand none` in a temporary directory, so no bundle,
logo or licensed font can end up in a published picture.

## Licence

MIT — see [LICENSE](LICENSE). The tool is MIT; the brand bundles you point it at
are yours, and neither logos nor licensed fonts are part of this repository.
