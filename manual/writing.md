# Writing: word count, citations, cross-references, colour, keeping things together

Part of the [mdbrand](../README.md) manual.

## Word count

Every build counts the words and prints the number on its result line.
`{{words}}` puts it in the PDF — in the body, in any front matter field (so on
the cover or in the header), or in a figure caption — grouped the way the
document's `lang` writes thousands: `4.512` for `es`, `4,512` for `en`.

A whole essay, the way the [`ensayo`](../examples/ensayo/ensayo.md) example does it:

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

![The essay counted by the default criterion and by all](../assets/readme/wordcount.png)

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

## Citations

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

## Cross-references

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
in the PDF, the `.docx` and the `.epub`, on either engine, and the caption
"Figure 1:". A group, `[@fig:a; @fig:b; @tbl:x]`, prints "figures 1, 2,
table 1" — the word once per kind, plural for more than one, numbers in
the order written; `[-@fig:a; -@fig:b]` prints "1, 2", and a prefix takes
the word's place: `[see @fig:a]` is "see 1". In the document's `lang`:

| lang | in the text | caption |
|---|---|---|
| en | figure, table, equation, section | Figure, Table |
| es | figura, tabla, ecuación, sección | Figura, Tabla |
| de | Abbildung, Tabelle, Gleichung, Abschnitt | Abbildung, Tabelle |
| fr | figure, tableau, équation, section | Figure, Tableau |
| it | figura, tabella, equazione, sezione | Figura, Tabella |
| pt | figura, tabela, equação, secção (pt-BR: seção) | Figura, Tabela |
| ca | figura, taula, equació, secció | Figura, Taula |
| nl | figuur, tabel, vergelijking, sectie | Figuur, Tabel |

Any other language prints the Spanish words. Only a labelled formula is numbered, as in LaTeX: a hand-written
`\qquad (3)` stays as it is. The numbers come from
[pandoc-crossref](https://github.com/lierdakil/pandoc-crossref), the release
built for your pandoc; Typst's PDF numbers by itself. A document without a
label never runs it. A reference to a label nothing carries stops the build,
where pandoc would print `¿fig:x?` and exit 0. A labelled figure needs a
caption, since only a captioned one is numbered; one without stops the build
by its line. `@sec:x` needs a numbered heading: a report or note numbers
its sections only with `numbersections: true`, and never a heading marked
`{-}` or `.unnumbered`; a reference to one stops the build by its line. A
deck or a letter does not number: write "Figure 3". An
equation labelled there, `{#eq:x}`, stops the build by its line, since it
would print beside the formula.

## Names a document must not print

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

## Coloured words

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

## Blocks that must not break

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

## Headings stay with their text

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

## Column widths

A pipe table wider than 72 characters takes its column widths from the
separator's dashes, so `|---|---|---|` made every column equal and a column of
names wrapped to four lines beside numbers with room to spare. When every run
of dashes is the same length, mdbrand sizes the columns from their cells, as
it does for ```` ```table ```` blocks: each column first gets its longest
word, or a cell of up to 12 characters whole (a date, a label), and the rest
of the measure is shared by how much text each holds; a citation is measured
as the number it prints. Dashes of different lengths are
the author's widths and are kept.

## A picture on the cover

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
