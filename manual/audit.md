# A PDF from someone else's template

Part of the [mdbrand](../README.md) manual.

## A PDF from someone else's template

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
