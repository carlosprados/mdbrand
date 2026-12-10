# Data: values, tables and key figures from YAML, JSON and CSV

Part of the [mdbrand](../README.md) manual.

## Data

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
