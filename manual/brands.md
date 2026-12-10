# Brand bundles

Part of the [mdbrand](../README.md) manual.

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

thesis:                        # optional; only style thesis reads it — see
  university: Universidad Politécnica de Madrid    # thesis.md
  centre: Escuela Técnica Superior de Ingenieros de Telecomunicación

pdf_standard: [a-2b, ua-1]     # optional; Typst only, unless a document names
                               # its own — see page.md#pdfa-and-pdfua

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
