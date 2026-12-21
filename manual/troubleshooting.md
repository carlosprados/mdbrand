# Troubleshooting

Part of the [mdbrand](../README.md) manual.

## Troubleshooting

**The PDF opens on a red `MDBRAND BUILD FAILED` page** — the last build
failed. The page holds the same message the terminal printed, with its fix,
and, when the message names a line, the source lines around it with that one
marked; the pages after it are the last good build, whose time the page
gives, each framed in red under a strip that says the build failed — a
viewer that reloads keeps you on the page you were reading, where a mark on
the first page alone went unseen. Their text is in outlines: they are a stale
preview, not the document. Nothing of the failed build is in it. Fix the source and build again:
the next good build replaces the whole file. A failed build left the old PDF
as it was until v0.48, and a reader with it open saw the old document as if
nothing had happened; the error was in a terminal, or an agent's
transcript, found hours later. The .docx, .pptx and .epub are still left as
they were.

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

**`XeLaTeX has no hyphenation patterns for lang "de"`** (a warning) — TeX Live has
no files for the document's language, so babel loaded none and XeLaTeX
hyphenated nothing; the words are right, the right margin is ragged with
long words. Install the language (Debian/Ubuntu `texlive-lang-german`,
`-french`, `-italian`, `-portuguese`, `-european` for Dutch; tlmgr
`collection-lang…`), or build with `--engine typst`, which carries its own.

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
