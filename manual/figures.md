# Diagrams and charts

Part of the [mdbrand](../README.md) manual.

## Diagrams and charts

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

## mdlive's scenes, terminals and stepped charts

[mdlive](https://github.com/carlosprados/mdlive) presents the same Markdown as a
page, where a diagram, a console session or a chart is told one click at a
time. mdbrand prints each at rest, so the talk and its PDF come from one
source:

- **```` ```scene ````** — the body is YAML: `d2: |` with the diagram, or
  `diagram: path.d2`, the `steps:` mdlive clicks through and their `speed:`. The diagram is
  drawn and sized like any `d2` fence, with its `caption=` and its label
  (`{#fig:x}`, numbered in a report or note); the steps are not printed, and
  a `board:` they switch to is not drawn: the PDF has the root board. A scene
  with neither `d2:` nor `diagram:`, or both, stops the build by its line.
  In a deck the slide holding a scene is printed once per click, as mdlive
  plays it — in the PDF and the `.pptx` alike: first the scene before any
  click (when a step shows something), then each click. What `show:` has
  not shown yet, or `hide:` took away, is gone with its connections. A
  `state:` looks as on mdlive's page: `down` red dashes, faded to 0.55 and
  a ✕ on its corner; `degraded` dashes in the accent; `off` faded to 0.2;
  `ok` a green outline — or, on a shape already in a state, back to plain.
  A step's `highlight:` strokes its shapes or connections in the accent;
  `at:` rings its shape in the accent from that step on, the talk's "you
  are here". Everything outside a step's `focus:` and whatever it names in
  `dim:` fades (0.18); `board:` draws that d2 layer; the step's `say:` is
  the diagram's caption. The colours are the brand's accent and its named
  `ok` and `ko`, darkened to 4.5:1 where they fall short. Every click keeps
  the same margin round the diagram for the marks, so it does not move.
  Packets, badges, counters and the log move or grow on a screen and are
  not printed; nor is `zoom:` — a close-up would set each slide's labels at
  another size, so the slide shows the whole diagram. A step that names a shape or connection its board lacks
  stops the build by step; one slide holds one scene.
- **```` ```terminal ````** — a session, commands after the prompt and their
  output below, prints as a code listing; `title=`, `prompt=` and `speed=` are mdlive's.
- **```` ```vegalite steps=N ````**, or `{steps=N}` after a linked spec —
  the spec declares a param named `step` (0 at first, N after the last
  click), and mdbrand sets it to N, so the chart prints as the talk ends. A
  `steps=N` without the param, or the param without `steps=N`, stops the
  build: the clicks would change nothing.

