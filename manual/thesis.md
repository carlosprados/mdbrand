# A doctoral thesis

Part of the [mdbrand](../README.md) manual.

## A doctoral thesis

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
