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
that does not fit stops the build by its title. See [Slides](manual/slides.md#slides).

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
| A heading or a table's caption alone at the foot of a page, its text overleaf | The PDF is read back on both engines; the heading moves to the next page, or the build stops naming it |
| `See @fig:a.` printed as written in a .docx, or `{#eq:x}` beside its formula, exit 0 | Figures, tables, equations and sections numbered in every output; a reference to nothing, a labelled figure without a caption, or an equation label in a deck stops the build by its line |
| Typst borrows a system face for a missing glyph, prints a face without italic upright, runs code off the margin — silently | Typst sees only the bundle's faces, and the PDF is read back: faces, text layer, headings, measure |
| A client's name left in a document that must not carry it | `forbid: [Globex]` stops the build naming the file and line the word is on |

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
(`{#fig:x}`, see [Cross-references](manual/writing.md#cross-references)) built as a `.docx`,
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

### Styles

| Style | Shape |
|---|---|
| `report` | Cover page with logo, a rule in the brand's primary, title, subtitle, author and date; running header with logo from page 2; optional table of contents |
| `note` | No cover: title block at the top of page 1, header from page 1. For internal notes |
| `letter` | Letterhead, recipient block, place and date, subject, greeting; signature appended after the body |
| `slides` | A 16:9 deck, 160 × 90 mm: title slide, a cover slide per section, a footer with the logo, the title and the slide number. See [Slides](manual/slides.md#slides) |
| `thesis` | A UPM doctoral thesis: three fixed pages, front parts, chapters and appendices in files of their own. See [A doctoral thesis](manual/thesis.md#a-doctoral-thesis) |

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

## Reference

Everything else is in [`manual/`](manual/), one page per subject. The same
ground is covered for agents by `mdbrand <command> --help` and the skill
(`mdbrand skill show`), which ship inside the binary.

| Page | What it covers |
|---|---|
| [Writing](manual/writing.md) | `{{words}}` and its criteria, citations, cross-references (`{#fig:x}`, `[@fig:x]`), names a document must not print (`forbid`), coloured words, blocks kept together, headings kept with their text, column widths, a picture on the cover |
| [Data](manual/data.md) | `{{data…}}` values, ```` ```table ```` blocks, ```` ```kpi ```` cards, CSV, decimal marks and thousands |
| [Diagrams and charts](manual/figures.md) | D2 and Vega-Lite, how a figure is sized for legible labels, `mdbrand diagrams` |
| [The page, Typst, PDF/A](manual/page.md) | Line length, type and spacing on both engines; `engine: typst`; `pdf_standard` |
| [Slides](manual/slides.md) | `style: slides`, sections, columns, pauses, speaker notes, the `slides:` section of a bundle |
| [A doctoral thesis](manual/thesis.md) | `style: thesis`: the UPM's fixed pages, summaries, chapters in files, appendices |
| [Word, PowerPoint and e-readers](manual/outputs.md) | `--to docx`, `--to pptx`, `--to epub`: what each keeps, measures and warns about |
| [Brand bundles](manual/brands.md) | `brand.yaml` and its keys, fonts, logos, `requires:`, `mdbrand brand validate` |
| [Someone else's template](manual/audit.md) | `mdbrand audit` on a PDF mdbrand did not build |
| [Troubleshooting](manual/troubleshooting.md) | The messages a build most often stops with, and their fixes |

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
