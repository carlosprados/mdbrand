# Slides

Part of the [mdbrand](../README.md) manual.

## Slides

![Four slides of the charla example: the title slide, a diagram, a chart and two columns](../assets/readme/slides.png)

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

`art` is an SVG, a PDF, a PNG or — since it is often a photograph — a JPEG,
which the PDF and the .pptx carry as it is: a cover photo as a PNG made each
deck ten times the size. A logo is line art, which JPEG blurs, so the marks
stay refused as JPEGs.

A square or tall mark at the default 34 mm is 34 mm high, a third of the
slide, and fills the title slide by itself. When the title slide does not fit
and drawing the mark narrower would make the room, the build says so with the
width that fits — `slides.logo_width_cover: 13mm` — rather than blame the
title.
