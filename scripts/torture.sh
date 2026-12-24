#!/usr/bin/env bash
# Builds the fixture documents in testdata/ and reads what came out of them.
#
# The unit tests cover the arithmetic; this covers the artifact. Every defect
# this tool has shipped — a code block past the margin, a glob that refused to
# compile, a path resolved twice — was invisible to `go test` and obvious in a
# PDF or in a XeLaTeX log. So: one document that must come out clean, and a
# directory of documents that must each fail with the words that name the fix.
#
# Needs the full toolchain (`mdbrand doctor`). Run it before releasing; CI runs
# it on every push.
set -uo pipefail
# grep -q stops at its first match and closes the pipe; under pipefail the
# writer's SIGPIPE then failed a check that had passed ("no toc.ncx", once).
# has reads its whole input.
has() { grep "$@" >/dev/null; }
# A CDPATH in the environment makes `cd` echo where it landed, which would end
# up inside the path below.
unset CDPATH

root="$(cd -P "$(dirname "$0")/.." && pwd)"
bin="$root/mdbrand"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

failures=0
ok()   { printf '  \033[32mok\033[0m    %s\n' "$1"; }
skip() { printf '  \033[33mskip\033[0m  %s\n' "$1"; }

# MDBRAND_ENGINE=typst runs the same fixtures through Typst. A check that reads
# XeLaTeX's own artefacts — its .tex, its log — has a Typst counterpart where
# the defect exists there, and is skipped, saying so, where it cannot.
engine="${MDBRAND_ENGINE:-latex}"
latex() { [ "$engine" = latex ]; }
bad()  { printf '  \033[31mFAIL\033[0m  %s\n' "$1"; failures=$((failures + 1)); }

[ -x "$bin" ] || { echo "no binary at $bin — run just build first"; exit 1; }
# The reader's configuration never reaches the fixtures: an `engine: typst`
# in it built the XeLaTeX run with Typst, and every LaTeX check failed. CI has
# none, so this run is CI's. (XDG_CONFIG_HOME would also hide mise's, which
# gives vl2svg its node.)
: >"$work/empty-config.yaml"
printf '#!/bin/sh\nexec "%s" --config "%s" "$@"\n' "$bin" "$work/empty-config.yaml" >"$work/mdbrand"
chmod +x "$work/mdbrand"
bin="$work/mdbrand"

# ---------------------------------------------------------------- the clean one
echo "testdata/torture.md — must come out clean"
out="$("$bin" build "$root/testdata/torture.md" --brand none \
	--work "$work/torture" -o "$work/torture.pdf" 2>&1)"
status=$?
log="$work/torture/torture.log"

if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi

# A warning is a defect here: this document is made of the shapes that used to
# produce them. The one exception is the body-font fallback, and it is an
# exception on purpose — CI deliberately does not install Inter, so the default
# bundle's "works on a machine with nothing on it" path is exercised on every
# push instead of being asserted once and assumed forever.
warnings="$(printf '%s\n' "$out" | grep '^  !' | grep -v 'the default bundle set this document in ')"
if [ -n "$warnings" ]; then
	bad "warnings, and this document must produce none:"
	printf '%s\n' "$warnings" | sed 's/^/        /'
else
	ok "no warnings beyond the body-font fallback"
fi

if ! latex; then
	skip "XeLaTeX's log and .tex: Typst's own checks ran in the build"
elif [ -f "$log" ]; then
	n="$(grep -c 'Overfull \\hbox' "$log")"
	[ "$n" -eq 0 ] && ok "no overfull line" || bad "$n overfull line(s) in the log"
	n="$(grep -c 'Missing character' "$log")"
	[ "$n" -eq 0 ] && ok "no missing glyph" || bad "$n missing glyph(s) in the log"
	# Links printed as body text: they worked, and nothing on the page said so.
	grep -qF 'urlcolor={brandLink}' "$work/torture/torture.tex" \
		&& ok "links are coloured, not hidden" \
		|| bad "the .tex does not colour links — pandoc's hidelinks is back"
	grep -qF 'hyperfootnotes=false' "$work/torture/torture.tex" \
		&& ok "footnote marks keep the text colour" \
		|| bad "footnote marks are painted as links"
else
	bad "no XeLaTeX log at $log"
fi

# Five figures, by three routes and five source shapes: a fence using vars, a
# side file that imports another, one carrying the old ** glob lines, a
# Vega-Lite spec, and an SVG already rendered.
# The summary line, not the progress one: each figure is announced twice.
n="$(printf '%s\n' "$out" | grep -c '^  fig .*mm')"
[ "$n" -eq 5 ] && ok "five figures rendered" || bad "$n figure(s) rendered, want 5"

if command -v pdfinfo >/dev/null; then
	pages="$(pdfinfo "$work/torture.pdf" 2>/dev/null | awk '/^Pages:/{print $2}')"
	[ "${pages:-0}" -ge 2 ] && ok "$pages pages" || bad "PDF has ${pages:-no} pages, want 2 or more"
else
	echo "  --    pdfinfo absent, page count not checked"
fi

# Rendered is not placed. The counts above come from what mdbrand said; these
# come from the PDF, which is the only witness that matters: a figure can render
# perfectly and never reach the page, and a citation can resolve to "(key?)"
# while everything exits 0.
if command -v pdftotext >/dev/null; then
	text="$(pdftotext "$work/torture.pdf" - 2>/dev/null)"
	missing=""
	# The colon is in the pattern on purpose: it used to come back as U+EE47,
	# Inter's case form, which was the text-layer defect showing.
	for caption in "Figure 1:" "Figure 2:" "Figure 3:" "Figure 4:" "Figure 5:" "Figure 6:"; do
		printf '%s' "$text" | has -F "$caption" || missing="$missing $caption"
	done
	[ -z "$missing" ] && ok "all six figures placed in the PDF" \
		|| bad "the PDF has no$missing — rendered, but never placed"

	# The chart's labels come only from its CSV: an empty chart has axes and
	# no p99.
	printf '%s' "$text" | has -F "p99" \
		&& ok "the chart drew its data file" \
		|| bad "the chart has no p99 — its data never loaded"

	printf '%s' "$text" | has -F "Prados Hijón" \
		&& ok "the bibliography printed" \
		|| bad "the bibliography is not in the PDF"

	printf '%s' "$text" | has -E '\([A-Za-z0-9]+\?\)' \
		&& bad "an unresolved citation key printed as (key?)" \
		|| ok "no unresolved citation"

	# Inter's case forms printed right and copied as U+EE4E/U+EE4F. The build
	# refuses that itself now; this is the witness that the text survives.
	flat="$(printf '%s' "$text" | tr -s '[:space:]' ' ')"
	printf '%s' "$flat" | has -F "(SD1) and (Fox Business, 2026) and [ABC]" \
		&& ok "brackets beside capitals copy as themselves" \
		|| bad "brackets beside capitals do not survive text extraction"

	# The cover, top to bottom: reference under the subtitle, then author and
	# date at the foot, then the label. The .docx is held to the same order.
	pdftotext -f 1 -l 1 "$work/torture.pdf" - 2>/dev/null | tr -s '[:space:]' ' ' \
		| has -F "Ref. MDB-0001 mdbrand September 2026 Confidential & internal" \
		&& ok "the cover sets reference, author, date and label in order" \
		|| bad "the cover's reference, author, date and label are out of order"

	# The running header prints short_title; the cover keeps the full title.
	last="$(pdftotext -f "$pages" -l "$pages" "$work/torture.pdf" - 2>/dev/null)"
	printf '%s' "$last" | has -F "Torture, short" \
		&& ok "the running header prints short_title" \
		|| bad "the running header does not print short_title"

	# The cover's confidentiality label repeats in every footer: the last page
	# is the one furthest from the cover, so it is the witness.
	last="$(pdftotext -f "$pages" -l "$pages" "$work/torture.pdf" - 2>/dev/null)"
	printf '%s' "$last" | has -F "Confidential & internal" \
		&& ok "the confidentiality label prints in the footer of the last page" \
		|| bad "the last page has no confidentiality label in its footer"
else
	echo "  --    pdftotext absent, PDF contents not checked"
fi

# ------------------------------------------------------------------ word count
# The number is worked out by hand in the document. What is asserted is the PDF:
# the count printed where {{words}} was, in the subtitle and in the body, and
# the placeholder left as written inside a code span.
echo
echo "testdata/wordcount.md — the count, as printed"
out="$("$bin" build "$root/testdata/wordcount.md" -o "$work/wordcount.pdf" 2>&1)"
status=$?
if [ $status -ne 0 ]; then
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
elif command -v pdftotext >/dev/null; then
	text="$(pdftotext "$work/wordcount.pdf" - 2>/dev/null)"
	n="$(printf '%s\n' "$text" | grep -c '35 palabras')"
	[ "$n" -eq 2 ] && ok "35 words, printed in the subtitle and the body" \
		|| bad "want \"35 palabras\" twice in the PDF, found $n; the build said: $(printf '%s' "$out" | head -1)"
	printf '%s' "$text" | has -F '{{words}}' \
		&& ok "a placeholder in a code span left as written" \
		|| bad "the placeholder in a code span was filled"
else
	echo "  --    pdftotext absent, PDF contents not checked"
fi

# ------------------------------------------------------------------------- toc
# article's contents box a number in 1.5em; "10." in bold, "10.4." and
# "10.10." overran it and printed against their titles, with no warning in the
# log. pdftotext reads the touching pair as one word.
echo
echo "testdata/toc.md — two-digit numbers in the contents"
out="$("$bin" build "$root/testdata/toc.md" -o "$work/toc.pdf" 2>&1)"
status=$?
if [ $status -ne 0 ]; then
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
elif command -v pdftotext >/dev/null; then
	text="$(pdftotext "$work/toc.pdf" - 2>/dev/null)"
	# The trailing dot is spanish.ldf's: without texlive-lang-spanish, as on
	# CI, babel's generic Spanish writes "10.10.10" and no dot.
	printf '%s\n' "$text" | has -E '^10\.10\.10\.? Subsubsecci' \
		&& ok "the contents reach the third level" \
		|| bad "the contents have no 10.10.10 entry: $(printf '%s\n' "$text" | grep -E '^10\.' | cut -c1-30 | tr '\n' '|')"
	touching="$(printf '%s\n' "$text" | grep -E '^[0-9]+(\.[0-9]+)*\.?[[:alpha:]]' | cut -c1-30)"
	[ -z "$touching" ] && ok "every contents number clears its title" \
		|| bad "contents numbers against their titles: $(printf '%s' "$touching" | tr '\n' '|')"
else
	echo "  --    pdftotext absent, PDF contents not checked"
fi

# ------------------------------------------------------------------ references
# Entries in the front matter are a source: before, citeproc ran only for a
# bibliography: file, and the citation printed as "[@knuth1984, p. 3]".
echo
echo "testdata/references.md — citing from the front matter"
out="$("$bin" build "$root/testdata/references.md" -o "$work/references.pdf" 2>&1)"
status=$?
if [ $status -ne 0 ]; then
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
elif command -v pdftotext >/dev/null; then
	text="$(pdftotext "$work/references.pdf" - 2>/dev/null | tr -s '[:space:]' ' ')"
	printf '%s' "$text" | has -F '[@' \
		&& bad "a citation printed as written: $(printf '%s' "$text" | grep -oF '[@' | head -1)" \
		|| ok "no citation printed as written"
	printf '%s' "$text" | has -F 'The TeXbook' \
		&& ok "the reference list printed" \
		|| bad "the reference list is not in the PDF"
else
	echo "  --    pdftotext absent, PDF contents not checked"
fi

# ------------------------------------------------------------------------ data
# Values from testdata/data/, printed where the document asked for them: in the
# title, the prose and a caption, merged keys included, and every Markdown
# character of the data printed as itself. The phrases avoid < > and the
# colon, which beside capitals once copied as Inter's private-use case forms;
# the build refuses that now, so the avoidance is history, not a limitation.
echo
echo "testdata/data.md — data values and tables, as printed"
out="$("$bin" build "$root/testdata/data.md" --work "$work/data" -o "$work/data.pdf" 2>&1)"
status=$?
if [ $status -ne 0 ]; then
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
else
	# A generated table sized to the letter pushed "vCPU" past its column
	# by 3pt — under the warning threshold, so the log is read directly.
	warnings="$(printf '%s\n' "$out" | grep '^  !' | grep -v 'the default bundle set this document in ')"
	[ -z "$warnings" ] && ok "no warnings" || bad "warnings: $warnings"
	# On Typst the build itself measures every line against the text width.
	if latex; then
		n="$(grep -c 'Overfull \\hbox' "$work/data/data.log")"
		[ "$n" -eq 0 ] && ok "no overfull line, tables included" || bad "$n overfull line(s) in the log"
	fi
fi
if [ $status -eq 0 ] && command -v pdftotext >/dev/null; then
	# -layout reads a table by its rows: without it, a cell on two lines made
	# pdftotext take the first column as a block of its own.
	text="$(pdftotext -layout "$work/data.pdf" - 2>/dev/null | sed 's/\xc2\xa0/ /g' | tr -s '[:space:]' ' ')"
	for phrase in \
		"ofrece 4 vCPU, 16 GiB de RAM y 100 GB" \
		"a 0,192 €/hora" \
		"hereda 50 GB de disco de la familia m5" \
		'1.500 $ *neto* para @acme' \
		"[aparte] & ~ ^" \
		"Latencia para ACME" \
		"{{data.maquinas[m5.large].cpu}}" \
		"m5.xlarge 4 16 GiB 0,192" \
		"RAM 8 GiB 16 GiB 16 GiB Disco 50 GB 100 GB 100 GB" \
		"Instancias m5 para ACME" \
		"Ávila 5 2100 Burgos 4 1875,25" \
		"24 GiB 0,288"; do
		printf '%s' "$text" | has -F -- "$phrase" \
			&& ok "prints \"$phrase\"" \
			|| bad "the PDF lacks \"$phrase\""
	done
	# The three-row table used to split: caption, header and one row at the
	# foot of page 1, two rows alone on page 2. Wherever it lands, it lands
	# whole — the page holding its first row holds its last and its caption.
	pages="$(pdfinfo "$work/data.pdf" 2>/dev/null | awk '/^Pages:/{print $2}')"
	whole=""
	for p in $(seq 1 "${pages:-1}"); do
		pt="$(pdftotext -f "$p" -l "$p" "$work/data.pdf" - 2>/dev/null)"
		if printf '%s' "$pt" | has -F Zamora; then
			printf '%s' "$pt" | has -F Burgos && printf '%s' "$pt" | has -F "Tabla 3" && whole=yes
		fi
	done
	[ -n "$whole" ] && ok "a short table is never split across pages" \
		|| bad "the Sedes table is split across a page break"

	# Charted by name, the CSV's decimal commas are numbers: three bars. Read
	# as text, Vega-Lite drew Ávila alone and exited 0.
	n="$(grep -o 'sede: [^"]*"' "$work/data/fig01.svg" 2>/dev/null | wc -l)"
	[ "$n" -eq 3 ] && ok "the chart by name draws all three bars" \
		|| bad "the chart by name drew $n bar(s), want 3"

	printf '%s' "$text" | has -E 'Cuadro [0-9]' \
		&& bad "a table is labelled Cuadro" \
		|| ok "tables are labelled Tabla in Spanish"

	# A note with neither author nor date opened its line with a middle dot:
	# "· Uso interno". The footer prints the label alone too, so the
	# witness is the dot, not the label.
	first="$(pdftotext -f 1 -l 1 "$work/data.pdf" - 2>/dev/null)"
	printf '%s' "$first" | has -F '· Uso interno' \
		&& bad "a note's label line opens with a middle dot" \
		|| ok "a note's label stands alone when there is no author or date"
elif [ $status -eq 0 ]; then
	echo "  --    pdftotext absent, PDF contents not checked"
fi

# ------------------------------------------------------------------ the letter
# The letter style had no fixture until the .docx needed one: letterhead,
# recipient, place and date, greeting, a table, signature — on one page.
echo
echo "testdata/letter.md — the letter style"
out="$("$bin" build "$root/testdata/letter.md" -o "$work/letter.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ] && command -v pdftotext >/dev/null; then
	pages="$(pdfinfo "$work/letter.pdf" 2>/dev/null | awk '/^Pages:/{print $2}')"
	[ "${pages:-0}" -eq 1 ] && ok "one page" || bad "the letter takes ${pages:-no} pages, want 1"
	text="$(pdftotext "$work/letter.pdf" - 2>/dev/null | tr -s '[:space:]' ' ')"
	# The letterhead page has no footer: the label lived nowhere on a
	# one-page letter.
	for phrase in "ACME Industrial S.A." "Madrid, 3 de octubre de 2026" "Confidencial" "Estimados señores:" "Ana Ruiz Sánchez"; do
		printf '%s' "$text" | has -F -- "$phrase" && ok "prints \"$phrase\"" || bad "the letter lacks \"$phrase\""
	done
fi

# abstract: was printed above the cover, by pandoc's template, and dropped
# from the .docx with the title block; numbersections numbered the PDF and
# not the .docx.
echo
echo "testdata/abstract.md — the abstract after the cover, numbered sections"
out="$("$bin" build "$root/testdata/abstract.md" --to pdf,docx -o "$work/abstract.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	pdftotext -f 1 -l 1 "$work/abstract.pdf" - | has -F "Resumen" && bad "the abstract is on the cover" || ok "the cover holds no abstract"
	pdftotext -f 2 -l 2 "$work/abstract.pdf" - | has -F "El resumen va detrás" && ok "the abstract follows the cover" || bad "the abstract is not on page 2"
	xml="$(unzip -p "$work/abstract.docx" word/document.xml)"
	grep -qF 'El resumen va detrás' <<<"$xml" && ok "the .docx holds the abstract" || bad "the .docx lost the abstract"
	grep -qE '<w:t[^>]*>1</w:t>.*Primera sección' <<<"$xml" && ok "the .docx numbers its sections" || bad "the .docx's sections are not numbered"
	# title: "Un informe con *resumen*" printed its asterisks on the cover and
	# in the header of both outputs.
	pdftotext "$work/abstract.pdf" - | has -F '*resumen*' && bad "the PDF prints the title's Markdown" || ok "the PDF sets the title's Markdown"
	grep -qF '*resumen*' <<<"$xml" && bad "the .docx prints the title's Markdown" || ok "the .docx drops the title's Markdown"
fi

# keep: a card of a heading and five paragraphs broke wherever the page
# ended, its heading and a line at the foot. Each ::: {.keep} must start and
# end on one page, its footnote with it, and the .docx must keep it together.
echo
echo "testdata/kpi.md — key figures as boxes, mdlive's syntax"
out="$("$bin" build "$root/testdata/kpi.md" --to pdf,docx -o "$work/kpi.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	txt="$(pdftotext "$work/kpi.pdf" - | tr -s '[:space:]' ' ')"
	# The digits as written, the marks of Spanish, a minus sign, the unit bound.
	missing=""
	for v in "16 GiB" "13,60 W" "1.250.000 €" "+12,5 %" "−0,8 W" "0,340 $" "−0,012" "Situación a 30 de noviembre"; do
		has -F "$v" <<<"$txt" || missing="$missing \"$v\""
	done
	[ -z "$missing" ] && ok "every figure prints as a table would print it" || bad "the PDF lacks$missing"
	# The arrows are drawn, not typed: no face is asked for a glyph it may lack.
	has -F "▲" <<<"$txt" && bad "the PDF's arrows are characters" || ok "the PDF's arrows are drawn"
	has -F "label:" <<<"$txt" && bad "a kpi block printed as code" || ok "no kpi block printed as code"
	xml="$(unzip -p "$work/kpi.docx" word/document.xml)"
	grep -qF "▲" <<<"$xml" && grep -qF "1.250.000" <<<"$xml" && ok "the .docx has the boxes as a table" || bad "the .docx lacks the boxes"
fi
# pandoc's pptx writer moved the caption after the cards' table to a slide of
# its own, untitled, exit 0: the caption is the table's, so it stays.
if command -v soffice >/dev/null; then
	out="$("$bin" build "$root/testdata/kpi-deck.md" --to pptx -o "$work/kpi-deck.pptx" 2>&1)" || bad "the kpi deck does not build as a .pptx"
	(cd "$work" && timeout 120 soffice --headless --convert-to pdf --outdir "$work/lo-kpi" kpi-deck.pptx >/dev/null 2>&1)
	if [ -f "$work/lo-kpi/kpi-deck.pdf" ]; then
		[ "$(pdfinfo "$work/lo-kpi/kpi-deck.pdf" | awk '/^Pages/ {print $2}')" = 2 ] &&
			pdftotext -f 2 -l 2 "$work/lo-kpi/kpi-deck.pdf" - | has -F "A 30 de noviembre" &&
			ok "the .pptx keeps the cards' caption on their slide" || bad "the .pptx moved the cards' caption to a slide of its own"
	else
		bad "LibreOffice did not read the kpi deck"
	fi
fi

echo "testdata/slide-background.md — a background mdlive paints and a PDF cannot"
out="$("$bin" build "$root/testdata/slide-background.md" -o "$work/slide-background.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
has -F '"Painted" asks for background-color' <<<"$out" && ok "the build names the slide whose background the PDF drops" || bad "a slide's background was dropped in silence"
has -F '"Plain"' <<<"$out" && bad "a slide without a background was named" || ok "a slide without one is not named"

echo "testdata/keep.md — blocks that do not break across pages"
out="$("$bin" build "$root/testdata/keep.md" --to pdf,docx -o "$work/keep.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	pages="$(pdfinfo "$work/keep.pdf" | awk '/^Pages/ {print $2}')"
	page_of() {
		for p in $(seq 1 "$pages"); do
			pdftotext -f "$p" -l "$p" "$work/keep.pdf" - | has -F "$1" && { echo "$p"; return; }
		done
	}
	split=""
	for i in $(seq -w 1 12); do
		[ "$(page_of "F$i ·")" = "$(page_of "FIN-F$i")" ] || split="$split F$i"
	done
	[ -z "$split" ] && ok "every card starts and ends on one page" || bad "cards split across pages:$split"
	[ "$(page_of "F05 ·")" = "$(page_of "The note stays")" ] && ok "a card's footnote is on its page" || bad "a card's footnote left its page"
	xml="$(unzip -p "$work/keep.docx" word/document.xml)"
	grep -qF '_mdbrandKeep' <<<"$xml" && bad "the .docx keeps mdbrand's marks" || ok "the .docx drops mdbrand's marks"
	[ "$(grep -o '<w:keepNext/>' <<<"$xml" | wc -l)" -eq 72 ] && ok "the .docx keeps each card's paragraphs with the next" || bad "the .docx does not keep the cards together"
fi

# A table in a kept block left longtable's end penalty in the box, and on the
# page LaTeX's output routine took it for a float: the text before the block
# and the table were lost, and the next figure printed before its heading.
echo
echo "testdata/keep-table.md — a kept table, then a figure in a later section"
out="$("$bin" build "$root/testdata/keep-table.md" -o "$work/keep-table.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	text="$(pdftotext "$work/keep-table.pdf" -)"
	has -F "Before the table" <<<"$text" && has -F "tool5" <<<"$text" &&
		ok "the section before the block and the table print" || bad "text before a kept table is missing from the PDF"
	pages="$(pdfinfo "$work/keep-table.pdf" | awk '/^Pages/ {print $2}')"
	page_of() {
		for p in $(seq 1 "$pages"); do
			pdftotext -f "$p" -l "$p" "$work/keep-table.pdf" - | has -F "$1" && { echo "$p"; return; }
		done
	}
	head="$(page_of "HEADING-BEFORE-FIGURE")" fig="$(page_of "TALL-FIGURE")"
	[ -n "$head" ] && [ -n "$fig" ] && [ "$fig" -ge "$head" ] &&
		ok "the figure follows its heading" || bad "the figure (page $fig) prints before its heading (page $head)"
fi

# fontsize: an IB essay must print at 12pt. Typst's template set every
# document at 10pt whatever the front matter said, exit 0 — five pages short.
echo
echo "testdata/fontsize.md — the document's fontsize is the size printed"
out="$("$bin" build "$root/testdata/fontsize.md" -o "$work/fontsize.pdf" 2>&1)"
status=$?
if [ $status -ne 0 ]; then
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
elif command -v mutool >/dev/null; then
	size="$(mutool draw -F stext -o - "$work/fontsize.pdf" 1 2>/dev/null | grep -o 'size="[0-9.]*"' |
		sort | uniq -c | sort -rn | head -1 | grep -o '[0-9.]*"' | tr -d '"')"
	awk -v s="${size:-0}" 'BEGIN { exit !(s > 11.5 && s < 12.5) }' \
		&& ok "the body prints at 12pt" || bad "the body prints at ${size:-no}pt, want 12pt"
else
	skip "mutool is not installed: the printed size is not read"
fi

# Named colours: a table that sorts its rows into kinds wanted more than the
# accent. Each prints in its colour in every output, set where pandoc would
# otherwise drop it, and none reaches the preamble.
echo
echo "testdata/named-colours.md — words in a colour by name"
out="$("$bin" build "$root/testdata/named-colours.md" --to pdf,docx,epub --work "$work/named" -o "$work/named.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	for hex in 2E7D32 C62828 6B6B6B; do
		if latex; then
			grep -qF "\\textcolor[HTML]{$hex}" "$work/named/named-colours.tex" && ok "the PDF sets $hex" || bad "the .tex does not set $hex"
		else
			grep -qF "#text(fill: rgb(\"#$hex\"))[" "$work/named/named-colours.typ" && ok "the PDF sets $hex" || bad "the .typ does not set $hex"
		fi
	done
	if latex; then
		grep -qF 'Colour-' "$work/named/preamble.tex" && bad "a named colour reached the preamble" || ok "the preamble names no named colour"
	fi
	xml="$(unzip -p "$work/named.docx" word/document.xml)"
	grep -qF '<w:rStyle w:val="Colour-ko"/><w:color w:val="C62828"/>' <<<"$xml" \
		&& ok "the .docx colours the runs, not only the style" || bad "the .docx leaves a named colour to its style"
	css="$(unzip -p "$work/named.epub" 'EPUB/styles/*.css')"
	grep -qF '.muted { color: #6B6B6B; }' <<<"$css" && ok "the .epub's stylesheet colours .muted" || bad "the .epub's stylesheet lacks .muted"
fi

# A layered chart whose time scale gets a literal domain in one layer and a
# data one in another: Vega reports an empty extent for Vega-Lite's own field
# "data", and a Gantt that drew whole stopped the build.
echo
echo "testdata/vega-layer-domain.md — Vega-Lite's own fields are not the author's"
out="$("$bin" build "$root/testdata/vega-layer-domain.md" -o "$work/vega-layer-domain.pdf" 2>&1)"
status=$?
[ $status -eq 0 ] && ok "builds" || { bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'; }

# data-named: a second project's data/ under a name of its own, read by a
# placeholder, a table and a chart alike.
echo
echo "testdata/data-named.md — named data roots"
out="$("$bin" build "$root/testdata/data-named.md" -o "$work/data-named.pdf" 2>&1)"
status=$?
if [ $status -ne 0 ]; then
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
elif command -v pdftotext >/dev/null; then
	text="$(pdftotext "$work/data-named.pdf" - 2>/dev/null | tr -s '[:space:]' ' ')"
	for phrase in "ACME: División Norte. De la raíz con nombre: Wu wei, con peso 5" "p06 Wu wei 5"; do
		case "$text" in *"$phrase"*) ok "prints: $phrase" ;; *) bad "missing: $phrase" ;; esac
	done
fi

# floats beside a table: longtable forgot a figure at the top of its page, and
# a later figure printed past the foot of the paper with the text below it,
# exit 0. An observatorio report lost a chart and a paragraph that way.
echo
echo "testdata/floats-table.md — a table under a figure leaves the page whole"
if ! latex; then
	skip "longtable's \\@colroom, and a fixture in raw LaTeX figures: XeLaTeX's alone"
else
out="$("$bin" build "$root/testdata/floats-table.md" -o "$work/floats-table.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds, no page set past the paper"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	pdftotext "$work/floats-table.pdf" - | has -F "WITNESS paragraph after the fourth figure" &&
		ok "the text after the last figure is on the page" || bad "the text after the last figure is off the page"
fi
fi

# A table whose longest words fill the measure was sized by its longest
# cells: the quarters got 5% of it, XeLaTeX broke "T2-27" at its hyphen and
# Typst set the three quarters into one another, with no warning at all.
echo
echo "testdata/table-least.md — no column narrower than its longest word"
out="$("$bin" build "$root/testdata/table-least.md" -o "$work/table-least.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ] && ! grep '^  !' <<<"$out" | has -v 'the default bundle set this document in '; then ok "builds, no warning"; else
	bad "build failed or warned (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	t="$(pdftotext -layout "$work/table-least.pdf" -)"
	miss=""
	for w in T4-26 T1-27 T2-27 Condicionado; do has -w -- "$w" <<<"$t" || miss="$miss $w"; done
	[ -z "$miss" ] && ok "every quarter and status prints whole, apart from its neighbour" ||
		bad "broken or run together:$miss"
fi

# A table over pages repeats its header, as longtable's \endhead does and
# Typst's table.header: a reader on page two must not count back.
echo
echo "testdata/table-header.md — a long table repeats its header on every page"
out="$("$bin" build "$root/testdata/table-header.md" -o "$work/table-header.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s
' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	pages="$(pdfinfo "$work/table-header.pdf" | awk '/^Pages/ {print $2}')"
	bare=""
	for p in $(seq 1 "$pages"); do
		t="$(pdftotext -f "$p" -l "$p" "$work/table-header.pdf" -)"
		has -E '^K[0-9]+$' <<<"$t" && ! has -x Clave <<<"$t" && bare="$bare $p"
	done
	[ "$pages" -gt 1 ] && [ -z "$bare" ] && ok "every page of its $pages starts with the header" ||
		bad "pages with rows and no header:${bare:- (one page only)}"
fi

# A kept block holding a table went to the next page whole, with a break
# inside it before the table: longtable measured the page the block was read
# on. Sixteen blocks after ever longer paragraphs, so one meets a page's foot
# in any face; each heading shares its page with its table's first row.
echo
echo "testdata/keep-table-moved.md — a kept block moved to the next page keeps its table"
out="$("$bin" build "$root/testdata/keep-table-moved.md" -o "$work/keep-table-moved.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	pages="$(pdfinfo "$work/keep-table-moved.pdf" | awk '/^Pages/ {print $2}')"
	split=""
	for i in $(seq -w 1 16); do
		hp="" rp=""
		for p in $(seq 1 "$pages"); do
			t="$(pdftotext -f "$p" -l "$p" "$work/keep-table-moved.pdf" -)"
			[ -z "$hp" ] && grep -qF "Kept block $i" <<<"$t" && hp=$p
			[ -z "$rp" ] && grep -qF "ROW-$i" <<<"$t" && rp=$p
		done
		[ "$hp" = "$rp" ] || split="$split $i"
	done
	[ -z "$split" ] && ok "every kept block has its table on its heading's page" ||
		bad "kept blocks split before their table:$split"
fi

# Names a tool writes for its user, escaped: \{\{y\}\} stopped the build,
# pandoc reading a placeholder that mdbrand did not fill, and a $ in the
# title stopped Typst's in pandoc's template parser.
echo
echo "testdata/literal-chars.md — escaped braces and a dollar print as written"
out="$("$bin" build "$root/testdata/literal-chars.md" -o "$work/literal-chars.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	t="$(pdftotext -layout "$work/literal-chars.pdf" -)"
	has -F 'LITERAL-CELL {{y}}' <<<"$t" && has -F '$100 {{y}} @ops' <<<"$t" &&
		ok "the braces and the dollar print in the cell and the title" ||
		bad "the braces or the dollar are not in the PDF as written"
fi

# equations: Typst numbered every display formula, (1) to (33) beside an IB
# essay's own "\qquad (11)", every hand number twice, exit 0. Only a labelled
# equation is numbered, on both engines.
echo
echo "testdata/equations.md — an unlabelled formula takes no number"
out="$("$bin" build "$root/testdata/equations.md" -o "$work/equations.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	nums="$(pdftotext "$work/equations.pdf" - | grep -o '([0-9]\{1,3\})' | tr '\n' ' ')"
	[ "$nums" = "(13) " ] && ok "the hand number prints once, and nothing else is numbered" ||
		bad "equation numbers are '$nums', want '(13) '"
fi

# crossref: outside a thesis only Typst's PDF numbered a label; XeLaTeX
# printed "{#eq:x}" beside the formula, and the .docx and .epub "See @fig:a.",
# exit 0 all. pandoc-crossref now numbers a report or note that labels.
echo
echo "testdata/crossref.md — labels outside a thesis are numbered in every output"
out="$("$bin" build "$root/testdata/crossref.md" --to pdf,docx,epub -o "$work/crossref.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	for f in crossref.pdf crossref.docx crossref.epub; do
		case $f in
			*.pdf) t="$(pdftotext "$work/$f" - | tr '\n' ' ')" ;;
			# crossref joins "figure" and its number with a no-break space.
			*) t="$(pandoc "$work/$f" -t plain | tr '\n' ' ' | sed 's/\xc2\xa0/ /g')" ;;
		esac
		if has -F 'As figure 1 draws, the result in table 1 follows from equation 1' <<<"$t" &&
			! has -E '@(fig|tbl|eq):|\{#eq:' <<<"$t"; then
			ok "$f: the references read figure 1, table 1, equation 1"
		else
			bad "$f: references not numbered: $(grep -oE '.{0,30}(@|\{#)(fig|tbl|eq):.{0,20}' <<<"$t" | head -2)"
		fi
		# Typst printed a group as its source, "[@fig:flow; …]", and dropped
		# a lone reference's prefix, exit 0: crossref's words on every output.
		if has -F 'Grouped, figures 1, 2, table 1 read as one, and see 2 keeps' <<<"$t"; then
			ok "$f: a group reads figures 1, 2, table 1, and a prefix replaces the word"
		else
			bad "$f: a group or a prefixed reference misprinted: $(grep -oE 'Grouped,.{0,60}' <<<"$t" | head -1)"
		fi
	done
fi

# Every language but English printed Spanish references, "Wie figura 1
# zeigt", and XeLaTeX English captions where babel lacked German, exit 0.
echo
echo "testdata/crossref-de.md — a German document's references and captions are German"
out="$("$bin" build "$root/testdata/crossref-de.md" --to pdf,docx,epub -o "$work/crossref-de.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	for f in crossref-de.pdf crossref-de.docx crossref-de.epub; do
		case $f in
			*.pdf) t="$(pdftotext "$work/$f" - | tr '\n' ' ')" ;;
			*) t="$(pandoc "$work/$f" -t plain | tr '\n' ' ' | sed 's/\xc2\xa0/ /g')" ;;
		esac
		if has -F 'Wie Abbildung 1 zeigt, folgt das Ergebnis in Tabelle 1 aus Gleichung 1' <<<"$t" &&
			has -F 'Abbildung 1: Ein Ablauf' <<<"$t" && has -F 'Tabelle 1: Größen' <<<"$t" &&
			! has -E 'figura|tabla|ecuación|Figure 1|Table 1' <<<"$t"; then
			ok "$f: Abbildung 1, Tabelle 1, Gleichung 1, in the text and the captions"
		else
			bad "$f: not German: $(grep -oE '.{0,20}(figura|tabla|ecuación|Figure 1|Table 1).{0,20}' <<<"$t" | head -2)"
		fi
	done
fi

# scene-deck: a deck printed a scene once, at rest, and a talk told click
# by click lost every step. It is a slide per click: before the first one
# (a step shows something), then each, the say: under the diagram, the
# .pptx the same. Standby is shown at click 3; board after draws Rebuilt.
echo
echo "testdata/scene-deck.md — a deck prints a scene a slide per click"
out="$("$bin" build "$root/testdata/scene-deck.md" --to pdf,pptx -o "$work/scene-deck.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	pg() { pdftotext -f "$1" -l "$1" "$work/scene-deck.pdf" - 2>/dev/null | tr '\n' ' '; }
	pages="$(pdfinfo "$work/scene-deck.pdf" | awk '/^Pages:/ {print $2}')"
	if [ "$pages" = 7 ] && ! has -F Standby <<<"$(pg 2)" && has -F 'Requests go to the primary' <<<"$(pg 3)" &&
		has -F 'Standby' <<<"$(pg 5)" && has -F 'The standby takes over' <<<"$(pg 5)" &&
		has -F Rebuilt <<<"$(pg 6)" && ! has -F Rebuilt <<<"$(pg 5)" && has -F 'After the scene' <<<"$(pg 7)"; then
		ok "the PDF: a slide before the first click and one per click, standby shown at its click, the board at its"
	else
		bad "the PDF's slides are not the scene's clicks ($pages pages)"
	fi
	slides="$(unzip -Z1 "$work/scene-deck.pptx" | grep -cE '^ppt/slides/slide[0-9]+\.xml$')"
	if [ "$slides" = 7 ] && unzip -p "$work/scene-deck.pptx" ppt/slides/slide5.xml | has -F 'The standby takes over'; then
		ok "the .pptx: the same 7 slides, each click's words on its own"
	else
		bad "the .pptx has $slides slides, or a click's words are not on its slide"
	fi
fi

# scene-marks: highlight:, state degraded and ok, and at: printed nothing,
# and down only faded. Each click's SVG carries mdlive's marks: the lit
# connection, the token's ring from its step on, down's cross on its step
# alone, ok taking a shape back to plain and painting a plain one.
echo
echo "testdata/scene-marks.md — a scene's highlight, states and token print"
out="$("$bin" build "$root/testdata/scene-marks.md" --work "$work/scene-marks" -o "$work/scene-marks.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	m="$work/scene-marks"
	if has -F ' mdbrand-lit"' <"$m/fig01.svg" && has -F ' mdbrand-s-degraded"' <"$m/fig02.svg" &&
		has -F ' mdbrand-s-down"' <"$m/fig03.svg" && has -F 'r="11"' <"$m/fig03.svg" &&
		! has -F 'r="11"' <"$m/fig04.svg" && ! has -F ' mdbrand-s-down"' <"$m/fig04.svg" &&
		has -F ' mdbrand-s-ok"' <"$m/fig05.svg" &&
		[ "$(cat "$m"/fig0[1-5].svg | grep -o 'rx="[0-9.]*" fill="none"' | wc -l)" = 5 ]; then
		ok "each click: the lit part, the state's stroke, down's cross on its step, the ring on all five"
	else
		bad "a click's marks are missing: see $m/fig01.svg … fig05.svg"
	fi
fi

# scenes: mdlive's ```scene, ```terminal and ```vegalite steps=N printed as
# their YAML, as a paragraph, and at their first step, exit 0. The PDF is
# each at rest: the diagram's root board, the session as a listing, the
# chart at its last step (the bar "Qthree" appears only at step 2).
echo
echo "testdata/scenes.md — mdlive's scenes, terminals and stepped charts print at rest"
out="$("$bin" build "$root/testdata/scenes.md" --to pdf,docx,epub -o "$work/scenes.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	t="$(pdftotext "$work/scenes.pdf" - | tr '\n' ' ')"
	for want in 'As figure 1 draws' Firewall Sensor Office 'PS> mdbrand build' Qthree; do
		if has -F "$want" <<<"$t"; then ok "the PDF prints \"$want\""; else bad "the PDF lacks \"$want\""; fi
	done
	if has -E 'steps:|packet:|Branchlayer|title=|speed' <<<"$t"; then
		bad "the PDF prints a scene's YAML, a layer or a fence's attributes: $(grep -oE '.{0,20}(steps:|packet:|Branchlayer|title=|speed).{0,20}' <<<"$t" | head -2)"
	else
		ok "no steps, layer or attribute printed"
	fi
	for f in scenes.docx scenes.epub; do
		t="$(pandoc "$work/$f" -t plain | tr '\n' ' ' | sed 's/\xc2\xa0/ /g')"
		if has -F 'As figure 1 draws' <<<"$t" && has -F 'PS> mdbrand build' <<<"$t" && ! has -E 'steps:|packet:|speed' <<<"$t"; then
			ok "$f: the scene is a numbered figure and the session a listing"
		else
			bad "$f: scene or terminal not as in the PDF"
		fi
	done
fi

# headings: a heading whose first paragraph is one line long sat at the foot
# of a page with that line, the rest overleaf. Each must share its page with
# the start of its second paragraph.
echo
echo "testdata/headings.md — headings keep their text on their page"
out="$("$bin" build "$root/testdata/headings.md" -o "$work/headings.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	pages="$(pdfinfo "$work/headings.pdf" | awk '/^Pages/ {print $2}')"
	alone=""
	for i in $(seq -w 1 30); do
		hp="" sp=""
		for p in $(seq 1 "$pages"); do
			t="$(pdftotext -f "$p" -l "$p" "$work/headings.pdf" -)"
			[ -z "$hp" ] && grep -qF "H$i section" <<<"$t" && hp=$p
			[ -z "$sp" ] && grep -qF "Second $i" <<<"$t" && sp=$p
		done
		[ "$hp" = "$sp" ] || alone="$alone H$i"
	done
	[ -z "$alone" ] && ok "no heading is left at the foot without its text" || bad "headings alone at the foot:$alone"
fi

# A heading straight above a table: longtable broke the page after it when
# the header and first rows did not fit. Each heading shares its page with
# its table's first row; six did not before the fix.
echo
echo "testdata/heading-table.md — a heading goes over with its table"
out="$("$bin" build "$root/testdata/heading-table.md" -o "$work/heading-table.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	pages="$(pdfinfo "$work/heading-table.pdf" | awk '/^Pages/ {print $2}')"
	alone=""
	for i in $(seq -w 1 24); do
		hp="" rp=""
		for p in $(seq 1 "$pages"); do
			t="$(pdftotext -f "$p" -l "$p" "$work/heading-table.pdf" -)"
			[ -z "$hp" ] && grep -qF "T$i heading" <<<"$t" && hp=$p
			[ -z "$rp" ] && grep -qF "R${i}x1" <<<"$t" && rp=$p
		done
		[ "$hp" = "$rp" ] || alone="$alone T$i"
	done
	[ -z "$alone" ] && ok "no heading is left at the foot above its table" || bad "headings alone above a table:$alone"
fi

# A run of headings: XeLaTeX broke the page between two of them when the
# second's room did not fit, and the first sat alone at the foot.
echo
echo "testdata/heading-chain.md — a run of headings goes over with its text"
out="$("$bin" build "$root/testdata/heading-chain.md" -o "$work/heading-chain.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	pages="$(pdfinfo "$work/heading-chain.pdf" | awk '/^Pages/ {print $2}')"
	split=""
	for i in $(seq -w 1 24); do
		hp="" tp=""
		for p in $(seq 1 "$pages"); do
			t="$(pdftotext -f "$p" -l "$p" "$work/heading-chain.pdf" -)"
			[ -z "$hp" ] && grep -qF "H$i first" <<<"$t" && hp=$p
			[ -z "$tp" ] && grep -qF "P${i}x1" <<<"$t" && tp=$p
		done
		[ "$hp" = "$tp" ] || split="$split H$i"
	done
	[ -z "$split" ] && ok "every run of headings shares its page with its text" || bad "runs of headings apart from their text:$split"
fi

# A table long enough to break: Typst broke it between its caption and its
# first row, and the heading and caption sat at the foot; and before its last
# row, which went over alone.
echo
echo "testdata/caption-table.md — a caption goes over with its table's first rows"
out="$("$bin" build "$root/testdata/caption-table.md" -o "$work/caption-table.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	pages="$(pdfinfo "$work/caption-table.pdf" | awk '/^Pages/ {print $2}')"
	declare -A first=()
	for p in $(seq 1 "$pages"); do
		while read -r w; do
			[ -z "${first[$w]:-}" ] && first[$w]=$p
		done < <(pdftotext -f "$p" -l "$p" "$work/caption-table.pdf" - | grep -oE 'C[0-9]{2} heading|Caption C[0-9]{2}|C[0-9]{2}r[368]' | tr ' ' _)
	done
	apart="" tail=""
	for i in $(seq -w 1 24); do
		a="${first[C${i}_heading]:-x}" b="${first[Caption_C$i]:-y}" c="${first[C${i}r3]:-z}"
		{ [ "$a" = "$b" ] && [ "$b" = "$c" ]; } || apart="$apart C$i"
		[ "${first[C${i}r6]:-x}" = "${first[C${i}r8]:-y}" ] || tail="$tail C$i"
	done
	[ -z "$apart" ] && ok "every heading shares its page with its caption and three rows" || bad "captions apart from their tables:$apart"
	[ -z "$tail" ] && ok "every table's last three rows share a page" || bad "tables whose last rows broke apart:$tail"
	# The rows kept together are a table Typst rebuilt, and an em size applied
	# to it twice printed 7pt; XeLaTeX's footnotesize at 11pt is 9.
	if command -v mutool >/dev/null; then
		size="$(mutool draw -F stext -o - "$work/caption-table.pdf" 2>/dev/null | grep -o 'size="[0-9.]*"' |
			sort | uniq -c | sort -rn | head -1 | grep -o '[0-9.]*"' | tr -d '"')"
		awk -v s="${size:-0}" 'BEGIN { exit !(s > 8.5 && s < 9.2) }' \
			&& ok "the tables print at about 9pt" || bad "the tables print at ${size:-no}pt, want about 9pt"
	fi
fi

# A section that opens with its chart: the chart floated to the next page
# and its heading sat alone at the foot, on both engines — after an author's
# \newpage that left earlier figures waiting, and wherever the chart did not
# fit under the heading.
echo
echo "testdata/heading-figure.md — a heading goes over with the figure it opens with"
out="$("$bin" build "$root/testdata/heading-figure.md" -o "$work/heading-figure.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	pages="$(pdfinfo "$work/heading-figure.pdf" | awk '/^Pages/ {print $2}')"
	declare -A at=()
	for p in $(seq 1 "$pages"); do
		while read -r w; do
			[ -z "${at[$w]:-}" ] && at[$w]=$p
		done < <(pdftotext -f "$p" -l "$p" "$work/heading-figure.pdf" - | grep -oE 'F[0-9]{2} opens|Chart of F[0-9]{2}' | tr ' ' _)
	done
	apart=""
	for i in $(seq -w 0 12); do
		[ "${at[F${i}_opens]:-x}" = "${at[Chart_of_F$i]:-y}" ] || apart="$apart F$i"
	done
	[ -z "$apart" ] && ok "every heading shares its page with its figure" || bad "headings apart from their figure:$apart"
fi

# An author's \newpage: a .docx dropped it and ran the sections together, and
# Typst's break printed a blank page where a page already started. Like
# \clearpage, a break is weak everywhere: five pages on every output.
echo
echo "testdata/pagebreak.md --to pdf,docx — \\newpage breaks the page, and never twice"
out="$("$bin" build "$root/testdata/pagebreak.md" --to pdf,docx -o "$work/pagebreak.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	printf '%s\n' "$out" | has -F "raw LaTeX" && bad "the .docx still drops a \\newpage" || ok "no word of a \\newpage dropped"
	n="$(pdfinfo "$work/pagebreak.pdf" | awk '/^Pages/ {print $2}')"
	[ "$n" -eq 5 ] && ok "the PDF has 5 pages, no blank one" || bad "the PDF has $n pages, want 5"
	xml="$(unzip -p "$work/pagebreak.docx" word/document.xml)"
	[ "$(grep -o '<w:pageBreakBefore/>' <<<"$xml" | wc -l)" -eq 3 ] && ok "the .docx breaks before each of 3 blocks" \
		|| bad "the .docx has $(grep -o '<w:pageBreakBefore/>' <<<"$xml" | wc -l) page-break-before, want 3"
	grep -qF '_mdbrandBreak' <<<"$xml" && bad "the .docx keeps mdbrand's marks" || ok "the .docx drops mdbrand's marks"
	if command -v soffice >/dev/null; then
		(cd "$work" && timeout 120 soffice --headless --convert-to pdf --outdir "$work/lo-break" pagebreak.docx >/dev/null 2>&1)
		n="$(pdfinfo "$work/lo-break/pagebreak.pdf" 2>/dev/null | awk '/^Pages/ {print $2}')"
		[ "${n:-0}" -eq 5 ] && ok "LibreOffice lays the .docx out on 5 pages" || bad "LibreOffice lays the .docx out on ${n:-no} pages, want 5"
	fi
fi

# ----------------------------------------------------------------- the locale
# A chart in a Spanish document wrote 30,000 and Jan. Its locale only reaches
# Vega through vl2vg and vg2svg -f -t, and only from vega-cli 6.4.0; the
# axis labels are read back from the SVG, which pdftotext may split.
echo
echo "testdata/locale.md — a chart in the document's language"
out="$("$bin" build "$root/testdata/locale.md" --work "$work/locale" -o "$work/locale.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	svg="$work/locale/fig00.svg"
	for want in ">10.000<" ">ene<" ">abr<"; do
		grep -qF -- "$want" "$svg" && ok "the chart prints ${want//[<>]/}" || bad "the chart lacks ${want//[<>]/}"
	done
	for unwanted in ">10,000<" ">Jan<"; do
		grep -qF -- "$unwanted" "$svg" && bad "the chart prints ${unwanted//[<>]/}, in English" || ok "no ${unwanted//[<>]/}"
	done
fi

# French: no thousands mark at all until fr had separators, and month names
# only Spanish had. d3's own tables, embedded; the space is a no-break one.
echo
echo "testdata/locale-fr.md — a chart in French"
out="$("$bin" build "$root/testdata/locale-fr.md" --work "$work/locale-fr" -o "$work/locale-fr.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	svg="$work/locale-fr/fig00.svg"
	for want in $'>10\u00a0000<' ">janv.<" ">avr.<"; do
		grep -qF -- "$want" "$svg" && ok "the chart prints ${want//[<>]/}" || bad "the chart lacks ${want//[<>]/}"
	done
fi

# ------------------------------------------------------------- a csv by url
# A chart whose data url pointed at a Spanish export drew one bar: Vega's CSV
# reader splits on commas alone. The rows now come through the document's
# parser, so every site is a bar and its label is in the SVG.
echo
echo "testdata/chart-url.md — a Spanish CSV linked by url"
out="$("$bin" build "$root/testdata/chart-url.md" --work "$work/chart-url" -o "$work/chart-url.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	for want in ">Zamora<" ">Ávila<" ">Burgos<"; do
		grep -qF -- "$want" "$work/chart-url/fig00.svg" && ok "the chart has a bar for ${want//[<>]/}" || bad "the chart lacks ${want//[<>]/}"
	done
fi

# A picture inside a figure — an <image> in a linked SVG, a Vega image mark —
# was left behind in the source's directory when rsvg-convert read the copy in
# the work directory, and the PDF had an empty frame. Both must print.
echo
echo "testdata/svg-image.md — pictures inside figures"
out="$("$bin" build "$root/testdata/svg-image.md" --work "$work/svg-image" -o "$work/svg-image.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	n="$(pdfimages -list "$work/svg-image.pdf" | tail -n +3 | wc -l)"
	[ "$n" -ge 2 ] && ok "both pictures are in the PDF" || bad "the PDF holds $n of the 2 pictures"
fi

# A cover picture: set between the logo and the title, sized to the height
# the title block leaves, the whole cover on one page — the foot was once
# pushed alone onto a second one. The .epub's cover is that page, so a
# reader's library shows the title; built alone, it typesets the cover apart.
echo
echo "testdata/cover.md --to pdf,docx,epub — a picture on the cover"
out="$("$bin" build "$root/testdata/cover.md" --to pdf,docx,epub -o "$work/cover.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	# The runner has neither Inter nor the office faces: those two warnings are
	# the machine's, and every other is the cover's.
	warnings="$(printf '%s\n' "$out" | grep '^  !' | grep -v 'the default bundle set this document in ' |
		grep -v "is not installed here, so the .docx's characters were not checked")"
	[ -z "$warnings" ] && ok "no warnings" || bad "warnings: $warnings"
	pdfimages -f 1 -l 1 -list "$work/cover.pdf" | has -E ' 1200 +1800 ' && ok "the picture is on the cover" || bad "the cover has no picture"
	page1="$(pdftotext -f 1 -l 1 "$work/cover.pdf" -)"
	has -F 'generated for this fixture' <<<"$page1" && ok "the credit is under it" || bad "the credit is not on the cover"
	has -F '25 October 2026' <<<"$page1" && ok "the foot stays on the cover page" || bad "the cover's foot left its page"
	unzip -p "$work/cover.epub" EPUB/content.opf | has 'properties="cover-image"' \
		&& ok "the .epub declares a cover image" || bad "the .epub has no cover image"
	unzip -l "$work/cover.docx" | has -E 'word/media/.*\.jpe?g' && ok "the .docx carries the picture" || bad "the .docx has no picture"
fi
out="$("$bin" build "$root/testdata/cover.md" --to epub -o "$work/cover-alone.epub" 2>&1)"
status=$?
if [ $status -eq 0 ] && [ -z "$(printf '%s\n' "$out" | grep '^  !' | grep -v 'the default bundle set this document in ')" ]; then
	ok "the .epub alone typesets its cover apart, without warnings"
else
	bad "--to epub alone (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi

# style thesis: the UPM's template, read back off the PDF. The three fixed
# pages carry no number but the credits page, which is i; the initial pages
# are roman and the first chapter is 1; figures and tables are numbered by
# chapter and the appendix is lettered. pandoc's template put \mainmatter
# before the front parts and babel's Spanish printed the roman numbers in
# capitals: both would show here.
echo
echo "testdata/thesis.md — a UPM doctoral thesis"
out="$("$bin" build "$root/testdata/thesis.md" --brands-dir "$root/testdata/brands" -o "$work/thesis.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	printf '%s\n' "$out" | has '^  !' && bad "warnings: $(printf '%s\n' "$out" | grep '^  !')" || ok "no warnings"
	pdfinfo "$work/thesis.pdf" | has 'Page size: *595.* x 841.* pts (A4)' && ok "A4" || bad "not A4"
	foot() { pdftotext -f "$1" -l "$1" -layout "$work/thesis.pdf" - | grep -v '^\s*$' | tail -1 | sed 's/^ *//;s/ *$//'; }
	head1() { pdftotext -f "$1" -l "$1" "$work/thesis.pdf" - | grep -v '^\s*$' | head -1; }
	[ "$(foot 1)" = "Madrid, 2029" ] && [ "$(foot 2)" = "Madrid, 2029" ] && ok "cubierta and portada carry no number" || bad "pages 1-2 end with '$(foot 1)', '$(foot 2)'"
	[ "$(foot 3)" = "i" ] && ok "the credits page is i" || bad "page 3 ends with '$(foot 3)', want i"
	pages="$(pdfinfo "$work/thesis.pdf" | awk '/^Pages/{print $2}')"
	ch1=""; app=""
	for n in $(seq 1 "$pages"); do
		case "$(head1 "$n")" in "Capítulo 1") ch1=$n ;; "Anexo A") app=$n ;; esac
	done
	[ -n "$ch1" ] && [ "$(foot "$ch1")" = "1" ] && ok "Capítulo 1 is page 1" || bad "Capítulo 1 on page '${ch1}' numbered '$( [ -n "$ch1" ] && foot "$ch1")'"
	[ -n "$app" ] && ok "the appendix is Anexo A" || bad "no page opens with Anexo A"
	text="$(pdftotext "$work/thesis.pdf" -)"
	for want in "Tabla de Contenido" "Lista de Figuras" "Lista de Tablas" "Figura 2.1" "Tabla A.1" "Bajo la dirección de:" "(Codirector)" \
		"La tabla 1.1 resume" "la figura 2.1 dibuja" "la ecuación 1.1" "en el capítulo 1:"; do
		has -F "$want" <<<"$text" && ok "prints $want" || bad "never prints $want"
	done
	pdftotext -f 4 -l "$((ch1 - 1))" -layout "$work/thesis.pdf" - | has -E '^ *[IVX]+$' \
		&& bad "upper-case roman page numbers" || ok "roman page numbers in lower case"
	has -F "0.1" <<<"$(pdftotext -f 4 -l "$((ch1 - 1))" "$work/thesis.pdf" -)" \
		&& bad "a summary's section is numbered 0.1" || ok "the summaries' sections are unnumbered"
fi

# pandoc-crossref is a filter on pandoc's own data: one built for another
# pandoc must stop the build as the environment's fault, naming the version.
# Under engine typst only the .docx and the .epub take their numbers from it.
mkdir -p "$work/stub-crossref"
printf '#!/bin/sh\necho "pandoc-crossref v0.3.0 built with Pandoc v3.0.1"\n' >"$work/stub-crossref/pandoc-crossref"
chmod +x "$work/stub-crossref/pandoc-crossref"
stubto=pdf
latex || stubto=docx
out="$(PATH="$work/stub-crossref:$PATH" "$bin" build "$root/testdata/thesis.md" --brands-dir "$root/testdata/brands" --to "$stubto" -o "$work/stub.$stubto" 2>&1)"
status=$?
[ $status -eq 3 ] && printf '%s\n' "$out" | has -F "pandoc-crossref was built for pandoc 3.0.1" \
	&& ok "a pandoc-crossref built for another pandoc stops the build, exit 3" \
	|| { bad "mismatched pandoc-crossref (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'; }

# The same thesis with its chapters and appendix in files of their own, a
# figure linked from ../diagramas/ — a path that means something only from
# the chapter's directory — and the front parts in another directory: the
# assembled thesis must print exactly the one-file thesis's text.
echo
echo "testdata/thesis-parts/tesis.md — the thesis from its parts"
out="$("$bin" build "$root/testdata/thesis-parts/tesis.md" --brands-dir "$root/testdata/brands" -o "$work/thesis-parts.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ] && [ -f "$work/thesis.pdf" ]; then
	cmp -s <(pdftotext "$work/thesis.pdf" -) <(pdftotext "$work/thesis-parts.pdf" -) \
		&& ok "prints the one-file thesis's text, character for character" || bad "the parts print a different thesis"
fi

# The thesis for the director's Word and the owner's e-reader. No LaTeX
# numbers anything there, so pandoc-crossref numbers the chapters, figures
# and tables, and the appendix by its letter; Repair numbered the captions a
# second time ("Figura 1: Figura 2.1"), and an unlabelled table had no number
# at all. The .docx opens with the portada's data; the .epub has no fixed
# page, and a cross-chapter link in it failed epubcheck.
echo
echo "testdata/thesis.md --to docx,epub — the thesis for Word and an e-reader"
out="$("$bin" build "$root/testdata/thesis.md" --brands-dir "$root/testdata/brands" --to docx,epub -o "$work/thesis-r" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds, and epubcheck passes"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	printf '%s\n' "$out" | has -F "the page numbers to quote are the PDF's" && ok "the .docx says its page numbers are not the PDF's" || bad "no word on the .docx's page numbers"
	# crossref ties "figura" to its number with a no-break space.
	docx="$(pandoc "$work/thesis-r.docx" -t plain --wrap=none 2>/dev/null | sed 's/\xc2\xa0/ /g')"
	epub="$(pandoc "$work/thesis-r.epub" -t plain --wrap=none 2>/dev/null | sed 's/\xc2\xa0/ /g')"
	for want in "la figura 2.1 dibuja" "la ecuación 1.1" "en el capítulo 1:" "Figura 2.1: Un agente" \
		"Tabla A.1: Respuestas" "A Cuestionario" "1.1 Motivación" "Resumen"; do
		has -F "$want" <<<"$docx" && ok ".docx prints $want" || bad ".docx never prints $want"
		has -F "$want" <<<"$epub" && ok ".epub prints $want" || bad ".epub never prints $want"
	done
	for want in "TESIS DOCTORAL" "Bajo la dirección de:" "Madrid, 2029"; do
		has -F "$want" <<<"$docx" && ok ".docx's title block prints $want" || bad ".docx's title block lacks $want"
	done
	has -E "Figura [0-9]+: Figura" <<<"$docx" && bad ".docx numbers its captions twice" || ok ".docx numbers each caption once"
	has -F "TESIS DOCTORAL" <<<"$epub" && bad ".epub prints the fixed pages" || ok ".epub leaves the fixed pages out"
fi
# The ETSIT publishes its escudo as a PDF, which a .docx cannot hold; the
# thesis's .docx draws no escudo, and stopped on it anyway.
out="$("$bin" build "$root/testdata/thesis.md" --brands-dir "$root/testdata/brands" --brand thesis-pdf-escudo --to docx -o "$work/thesis-pdf-escudo.docx" 2>&1)"
status=$?
[ $status -eq 0 ] && ok "a PDF escudo does not stop the thesis's .docx" \
	|| { bad "PDF escudo, .docx (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'; }

# mdbrand audit reads a PDF something else built — a mandated template, a
# journal's class — with the checks a build makes on its own. A clean one
# passes in silence; one with a defect of each kind names every one.
echo
echo "testdata/audit — a PDF mdbrand did not build"
mkdir -p "$work/audit"
for t in clean defects; do
	(cd "$root/testdata/audit" && for pass in 1 2; do
		xelatex -interaction=nonstopmode -output-directory="$work/audit" "$t.tex" >/dev/null 2>&1
	done)
done
out="$("$bin" audit "$work/audit/clean.pdf" --paper a4 --max-pages 1 --body-until References 2>&1)"
status=$?
if [ $status -eq 0 ] && ! printf '%s\n' "$out" | has '^  [!✗]'; then
	ok "a clean PDF passes, without a warning"
else
	bad "clean.pdf (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
out="$("$bin" audit "$work/audit/defects.pdf" --paper a4 --max-pages 1 --body-until References 2>&1)"
status=$?
[ $status -eq 1 ] && ok "a PDF with defects exits 1" || bad "defects.pdf: exit $status, want 1"
for phrase in "the paper is letter, and a4 was asked for" \
	'pages up to "References", and the limit is 1' \
	"text under 6pt" \
	"the PDF has no title" \
	"picture(s) under 72 ppi" \
	"☐ (U+2610) missing from" \
	'\ref{sec:nowhere}' \
	"overflow the measure by more than 5pt"; do
	printf '%s\n' "$out" | has -F "$phrase" && ok "names: $phrase" || bad "never says: $phrase"
done

out="$("$bin" audit "$work/audit/clean.pdf" --anonymous 2>&1)"
status=$?
[ $status -eq 1 ] && printf '%s\n' "$out" | has -F 'names its author, "Nombre Apellido", and the submission is anonymous' \
	&& ok "--anonymous stops a PDF that names its author" || { bad "--anonymous (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'; }

# Markdown about Markdown: a d2 fence inside a ````markdown sample was
# rendered as a figure, and a picture link in code printed this machine's
# absolute path. Both are examples and must print as written.
echo
echo "testdata/code-samples.md — figures and pictures inside code"
out="$("$bin" build "$root/testdata/code-samples.md" --work "$work/code-samples" -o "$work/code-samples.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	text="$(pdftotext -layout "$work/code-samples.pdf" -)"
	grep -qF '```d2 caption="An example"' <<<"$text" && ok "the d2 sample prints as code" || bad "the d2 sample was not printed as code"
	# Inline code may break at its slash: the count reads the text unwrapped.
	[ "$(tr -d '\n' <<<"$text" | grep -oF '![Picture](diagrams/picture.png)' | wc -l)" -eq 2 ] && ok "both picture samples print as written" || bad "a picture sample was rewritten"
	n="$(pdfimages -list "$work/code-samples.pdf" | awk 'NR>2 && $3=="image"' | wc -l)"
	[ "$n" -eq 1 ] && ok "the picture in prose is placed, once" || bad "the PDF holds $n pictures, want 1"
fi

# ------------------------------------------------------------------- the deck
# style slides: a beamer deck from the deck bundle, which is set in DejaVu so
# it builds anywhere and carries every slides key. Each check is a defect the
# deck shipped with while it was being built: captions numbered once a table
# loaded the caption package, an em dash printed as three hyphens in a frame
# title, the confidential label's colour running into the footer.
echo
echo "testdata/slides.md — the slides style"
out="$("$bin" build "$root/testdata/slides.md" --brands-dir "$root/testdata/brands" \
	--to pdf,notes --work "$work/slides" -o "$work/slides.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
warnings="$(printf '%s\n' "$out" | grep '^  !')"
[ -z "$warnings" ] && ok "no warnings" || { bad "warnings, and this deck must produce none:"; printf '%s\n' "$warnings" | sed 's/^/        /'; }
if [ $status -eq 0 ] && command -v pdftotext >/dev/null; then
	if latex; then
		log="$work/slides/slides.log"
		n="$(grep -c 'Overfull' "$log")"
		[ "$n" -eq 0 ] && ok "nothing overfull, across or down" || bad "$n overfull box(es) in the log"
		n="$(grep -c 'Missing character' "$log")"
		[ "$n" -eq 0 ] && ok "no missing glyph" || bad "$n missing glyph(s) in the log"
	fi
	info="$(pdfinfo "$work/slides.pdf" 2>/dev/null)"
	printf '%s' "$info" | has -E 'Page size: *453\.54[0-9]* x 255\.1[12][0-9]* pts' && ok "16:9, 160 × 90 mm" \
		|| bad "the page is not beamer's 16:9 frame: $(printf '%s' "$info" | grep 'Page size')"
	pages="$(printf '%s' "$info" | awk '/^Pages:/{print $2}')"
	# Nine slides; the last one has a pause and two incremental points, so it
	# takes three pages that share its number.
	[ "${pages:-0}" -eq 11 ] && ok "9 slides on 11 pages" || bad "${pages:-no} pages, want 11"
	first="$(pdftotext -f 9 -l 9 "$work/slides.pdf" - 2>/dev/null | tr -s '[:space:]' ' ')"
	printf '%s' "$first" | has -F "Said first" && ! printf '%s' "$first" | has -F "revealed" \
		&& ok "what a pause hides is not in the text layer" || bad "page 9 is not the pause's first overlay: $first"
	last="$(pdftotext -f 11 -l 11 "$work/slides.pdf" - 2>/dev/null | tr -s '[:space:]' ' ')"
	printf '%s' "$last" | has -E "revealed third.* 9 ?/ ?9 ?$" \
		&& ok "every overlay carries its slide's number, out of slides, not pages" \
		|| bad "the last overlay is not numbered 9 / 9: $last"
	third="$(pdftotext -f 3 -l 3 "$work/slides.pdf" - 2>/dev/null | tr -s '[:space:]' ' ')"
	printf '%s' "$third" | has -E " 3 ?/ ?9 ?$" \
		&& ok "the first slide after the covers is 3 / 9" || bad "page 3 is not numbered 3 / 9: $third"
	text="$(pdftotext "$work/slides.pdf" - 2>/dev/null | tr -s '[:space:]' ' ')"
	printf '%s' "$text" | has -F "A diagram — wide and low" && ok "a dash in a frame title prints as a dash" \
		|| bad "the frame title's dash is not an em dash"
	for absent in "---" "Figure 1" "Speaker notes"; do
		printf '%s' "$text" | has -F -- "$absent" && bad "the deck prints \"$absent\"" || ok "no \"$absent\" on any slide"
	done
	# The bundle's colors.accent differs from its primary, so accented words
	# take a colour of their own.
	if latex; then accented='\textcolor{brandAccent}{accented phrase}' src="$work/slides/slides.tex"
	else accented='#text(fill: brand-accent)[accented phrase]' src="$work/slides/slides.typ"; fi
	grep -qF "$accented" "$src" \
		&& ok "accented words print in colors.accent" || bad "accented words are not in colors.accent"
	# Figures take the bundle's colours: Vega's and d2's own blue used to sit
	# on a page in the brand's.
	grep -qi 'fill="#E8710A"' "$work/slides/fig01.svg" && ok "the chart's bars are in the primary" \
		|| bad "the chart's bars are not in the bundle's primary"
	grep -qi '#3A3F44' "$work/slides/fig00.svg" && ! grep -qi '#0D32B2' "$work/slides/fig00.svg" \
		&& ok "the diagram is in the bundle's colours, not d2's blue" || bad "the diagram keeps d2's own colours"
	# The label is orange; the title and number beside it must not be.
	if latex; then
		grep -qF '\begingroup\color{brandPrimary}Internal\endgroup' "$work/slides/slides.tex" \
			&& ok "the confidential label keeps its colour to itself" || bad "the confidential label's colour is not grouped"
	fi
	# The speaker notes: one page per content slide, pauses collapsed, two to
	# an A4 sheet, numbered out of the deck's own total.
	notes="$work/slides-notes.pdf"
	ninfo="$(pdfinfo "$notes" 2>/dev/null)"
	printf '%s' "$ninfo" | has -E 'Page size: *595\.2(8|76) x 841\.89 pts' && ok "the notes are on A4" \
		|| bad "the notes are not A4: $(printf '%s' "$ninfo" | grep 'Page size')"
	npages="$(printf '%s' "$ninfo" | awk '/^Pages:/{print $2}')"
	[ "${npages:-0}" -eq 3 ] && ok "six content slides, two to a sheet: 3 pages" || bad "${npages:-no} pages of notes, want 3"
	ntext="$(pdftotext "$notes" - 2>/dev/null | tr -s '[:space:]' ' ')"
	printf '%s' "$ntext" | has -F "Speaker notes: never on the slide." && ok "the note is beside its slide" \
		|| bad "the speaker note is missing from the notes"
	printf '%s' "$ntext" | has -E "3 ?/ ?9" && printf '%s' "$ntext" | has -E "9 ?/ ?9" \
		&& ok "notes are numbered out of the deck's total" || bad "the notes' numbers are not out of 9"
	printf '%s' "$ntext" | has -F "revealed third" && ok "a slide with pauses is shown whole" \
		|| bad "the pauses slide is not shown whole in the notes"
fi

# -------------------------------------------------------------------- the docx
# The same fixtures as .docx files. A .docx has no log: it is laid out by
# whatever opens it. LibreOffice, rendering it to PDF, is the witness — not
# Word, not Google Docs, but it reads the same OOXML, and the defects that
# found this format (a word broken across a narrow column, a face nobody
# declared) show in what it draws.
echo
echo "docx — the fixtures as Word documents"
for f in torture data letter; do
	out="$("$bin" build "$root/testdata/$f.md" --brand none --to docx -o "$work/$f.docx" 2>&1)"
	status=$?
	if [ $status -eq 0 ]; then ok "$f.docx builds"; else
		bad "$f.docx: build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
	fi
	# torture's 101-column block fits LaTeX's mono at 8pt and no 0.6em face:
	# the .docx says so, which is the point of saying so.
	warnings="$(printf '%s\n' "$out" | grep '^  !' | grep -v 'code block(s) stay past the measure' \
		| grep -v 'were not checked against it')"
	[ -z "$warnings" ] && ok "$f.docx: no unexpected warning" || bad "$f.docx warns: $warnings"
	# pandoc writes a picture's path into pic:cNvPr, and mdbrand makes it
	# absolute: a handed-in document carried the author's home directory.
	if command -v unzip >/dev/null && [ $status -eq 0 ]; then
		unzip -p "$work/$f.docx" word/document.xml | has -E 'descr="(/|[A-Za-z]:\\)' \
			&& bad "$f.docx carries a local path in a picture's descr" \
			|| ok "$f.docx: no local path inside"
	fi
done

if command -v soffice >/dev/null && command -v pdffonts >/dev/null && command -v fc-match >/dev/null; then
	(cd "$work" && timeout 300 soffice --headless --convert-to pdf --outdir "$work/lo" \
		torture.docx data.docx letter.docx >/dev/null 2>&1)
	# Every face LibreOffice embedded must be what fontconfig gives for one of
	# the three the bundle declares. pandoc's reference names Aptos and
	# Consolas; either one sneaking back shows up here as a face of its own.
	allowed=""
	for face in "Arial" "Courier New"; do
		allowed="$allowed $(fc-match -f '%{family[0]}' "$face" | tr -d ' ')"
	done
	for f in torture data letter; do
		[ -f "$work/lo/$f.pdf" ] || { bad "LibreOffice did not render $f.docx"; continue; }
		stray=""
		# pdffonts prints PostScript names — ArialMT, CourierNewPS-BoldMT,
		# LiberationSans — which begin with the family, spaces dropped.
		for font in $(pdffonts "$work/lo/$f.pdf" | awk 'NR>2{print $1}' | sed 's/^[A-Z]*+//; s/-.*//' | sort -u); do
			known=""
			for a in $allowed; do case "$font" in "$a"*) known=yes ;; esac; done
			# Math is set in Word's own equation face, wherever the document has any.
			[ -z "$known" ] && [ "$font" != "OpenSymbol" ] && stray="$stray $font"
		done
		[ -z "$stray" ] && ok "$f.docx: only the declared faces ($allowed )" \
			|| bad "$f.docx: faces nobody declared:$stray"
	done

	text="$(pdftotext "$work/lo/data.pdf" - 2>/dev/null | sed 's/\xc2\xa0/ /g' | tr -s '[:space:]' ' ')"
	# The note's title block carried no author, date or label in the .docx:
	# only the PDF printed them.
	# Twice on the first page: under the title and in the footer.
	n="$(pdftotext -f 1 -l 1 "$work/lo/data.pdf" - 2>/dev/null | grep -c 'Uso interno')"
	[ "$n" -eq 2 ] && ok "data.docx: the note's label line, as the PDF has it" \
		|| bad "data.docx: \"Uso interno\" $n time(s) on page 1, want 2 (title block and footer)"
	for phrase in "m5.xlarge" "m5.large" "Uso recomendado" "Tabla 1:" "Figura 1:" "Ávila 5 2100"; do
		printf '%s' "$text" | has -F -- "$phrase" && ok "data.docx prints \"$phrase\" whole" \
			|| bad "data.docx lacks \"$phrase\" — a word broken across a column?"
	done
	pages="$(pdfinfo "$work/lo/data.pdf" 2>/dev/null | awk '/^Pages:/{print $2}')"
	whole=""
	for p in $(seq 1 "${pages:-1}"); do
		pt="$(pdftotext -f "$p" -l "$p" "$work/lo/data.pdf" - 2>/dev/null)"
		if printf '%s' "$pt" | has -F Zamora; then
			printf '%s' "$pt" | has -F Burgos && printf '%s' "$pt" | has -F "Tabla 3" && whole=yes
		fi
	done
	[ -n "$whole" ] && ok "data.docx: a short table is never split across pages" \
		|| bad "data.docx: the Sedes table is split across a page break"
	pages="$(pdfinfo "$work/lo/letter.pdf" 2>/dev/null | awk '/^Pages:/{print $2}')"
	[ "${pages:-0}" -eq 1 ] && ok "letter.docx: one page" || bad "letter.docx takes ${pages:-no} pages, want 1"
	pdftotext "$work/lo/letter.pdf" - 2>/dev/null | has -F "Confidencial" \
		&& ok "letter.docx: the confidentiality label prints" \
		|| bad "letter.docx: the confidentiality label is nowhere in the letter"
	text="$(pdftotext "$work/lo/torture.pdf" - 2>/dev/null | tr -s '[:space:]' ' ')"
	# The .docx cover put reference and label together under the subtitle, in
	# bold primary; the PDF sets the label at the foot.
	printf '%s' "$text" | has -F "Ref. MDB-0001 mdbrand September 2026 Confidential & internal" \
		&& ok "torture.docx: the cover follows the PDF's order" \
		|| bad "torture.docx: the cover's reference, author, date and label are out of the PDF's order"
	pages="$(pdfinfo "$work/lo/torture.pdf" 2>/dev/null | awk '/^Pages:/{print $2}')"
	pdftotext -f "$pages" -l "$pages" "$work/lo/torture.pdf" - 2>/dev/null | has -F "Confidential & internal" \
		&& ok "torture.docx: the confidentiality label prints in the last page's footer" \
		|| bad "torture.docx: the last page has no confidentiality label in its footer"
	printf '%s' "$text" | has -F "Contents What this is Code blocks" \
		&& ok "torture.docx: the contents are filled before Word updates them" \
		|| bad "torture.docx: the table of contents is empty"
else
	echo "  --    soffice, pdffonts or fc-match absent: the .docx files were built, not read"
fi

# -------------------------------------------------------------------- the pptx
# The deck as an editable .pptx, beside the PDF: the PDF must not move for it,
# and the .pptx must carry the brand's faces only, its footer, the accent,
# and no pause printed as text.
echo
echo "testdata/slides.md --to pdf,pptx — the deck as an editable .pptx"
out="$("$bin" build "$root/testdata/slides.md" --brands-dir "$root/testdata/brands" \
	--to pdf,pptx -o "$work/slides-pptx.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	cmp -s <(pdftotext "$work/slides.pdf" -) <(pdftotext "$work/slides-pptx.pdf" -) \
		&& ok "the PDF deck is the same with a .pptx beside it" || bad "the PDF deck changed when a .pptx was built beside it"
	if command -v unzip >/dev/null; then
		xml="$(unzip -p "$work/slides-pptx.pptx" 'ppt/slides/*.xml')"
		grep -qF '. . .' <<<"$xml" && bad "a pause printed as text in the .pptx" || ok "no pause printed as text"
		grep -q $'\xee\x80\x80\|\xee\x80\x81' <<<"$xml" && bad "an accent mark left in the .pptx" || ok "the accent marks are resolved"
		grep -qF 'val="A8520A"' <<<"$xml" && ok "the accent is coloured" || bad "the accent lost its colour"
	fi
	if command -v soffice >/dev/null && command -v pdffonts >/dev/null; then
		(cd "$work" && timeout 300 soffice --headless --convert-to pdf --outdir "$work/lo-pptx" slides-pptx.pptx >/dev/null 2>&1)
		lo="$work/lo-pptx/slides-pptx.pdf"
		if [ -f "$lo" ]; then
			[ "$(pdfinfo "$lo" | awk '/^Pages/ {print $2}')" = 9 ] && ok "nine slides, as the PDF deck counts them" || bad "the .pptx does not hold the deck's nine slides"
			stray="$(pdffonts "$lo" | awk 'NR>2{print $1}' | sed 's/^[A-Z]*+//' | grep -v '^DejaVuSans' | sort -u | tr '\n' ' ')"
			[ -z "$stray" ] && ok "only the bundle's office faces" || bad "faces nobody declared: $stray"
			pdftotext -f 3 -l 3 "$lo" - | has -F "Decks & frames" && ok "the footer carries the running title" || bad "the footer lost its running title"
		else
			bad "LibreOffice did not render the .pptx"
		fi
	else
		echo "  --    soffice or pdffonts absent: the .pptx was built, not read"
	fi
fi

# A photograph as slides.art: a JPEG, carried as it is into the PDF (whose
# covers embed it with DCT, not re-encoded) and into the .pptx (as a .jpg
# part with its content type, which PowerPoint requires).
echo
echo "testdata/slides.md --brand deck-photo --to pdf,pptx — a JPEG as the cover art"
out="$("$bin" build "$root/testdata/slides.md" --brands-dir "$root/testdata/brands" --brand deck-photo \
	--to pdf,pptx -o "$work/slides-photo.pdf" 2>&1)"
status=$?
if [ $status -eq 0 ]; then ok "builds"; else
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
fi
if [ $status -eq 0 ]; then
	if command -v pdfimages >/dev/null; then
		pdfimages -f 1 -l 1 -list "$work/slides-photo.pdf" | awk 'NR>2 && $4==240 && $5==480' | has -w jpeg \
			&& ok "the title slide carries the photograph as a JPEG" || bad "the title slide lost the photograph, or re-encoded it"
	fi
	if command -v unzip >/dev/null; then
		unzip -l "$work/slides-photo.pptx" | has -F 'ppt/media/mdbrand-art.jpg' && ok "the .pptx holds the art as a .jpg" || bad "the .pptx lacks mdbrand-art.jpg"
		unzip -p "$work/slides-photo.pptx" '\[Content_Types\].xml' | has -F 'Extension="jpg" ContentType="image/jpeg"' \
			&& ok "the .pptx declares jpg" || bad "the .pptx does not declare jpg, and PowerPoint refuses it"
	fi
fi

# -------------------------------------------------------------------- the epub
# The document for an e-reader, beside the PDF: the PDF must not move for it,
# and the package must validate (the build runs epubcheck), carry a date and
# a language, the accent as a class, every figure, and the nav out of the
# reading order.
echo
echo "testdata/torture.md --to pdf,epub — the document for an e-reader"
out="$("$bin" build "$root/testdata/torture.md" --to pdf,epub -o "$work/torture-epub.pdf" 2>&1)"
status=$?
if [ $status -ne 0 ]; then
	bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
else
	ok "builds, and epubcheck finds the package valid"
	cmp -s <(pdftotext "$work/torture.pdf" -) <(pdftotext "$work/torture-epub.pdf" -) \
		&& ok "the PDF is the same with an .epub beside it" || bad "the PDF changed when an .epub was built beside it"
	opf="$(unzip -p "$work/torture-epub.epub" EPUB/content.opf)"
	grep -q '<dc:date[^>]*>[0-9]' <<<"$opf" && ok "dc:date is a date" || bad "dc:date is empty"
	grep -q '<dc:language>en' <<<"$opf" && ok "dc:language from lang" || bad "dc:language is wrong"
	grep -q 'itemref idref="nav"' <<<"$opf" && bad "the nav is a page in the reading order" || ok "the nav is the reader's menu, not a page"
	unzip -l "$work/torture-epub.epub" | has 'toc.ncx' && ok "toc.ncx for EPUB 2 readers" || bad "no toc.ncx"
	pages="$(unzip -p "$work/torture-epub.epub" 'EPUB/text/*.xhtml')"
	grep -q 'class="accent"' <<<"$pages" && ok "[words]{.accent} kept as a class" || bad "the accent printed plain"
	n="$(grep -o '<img src="../media/' <<<"$pages" | wc -l)"
	[ "$n" -eq 6 ] && ok "six pictures, every figure" || bad "$n pictures, want 6"
	grep -q 'mdbrandKeep\|\\textcolor' <<<"$pages" && bad "LaTeX in the .epub's text" || ok "no LaTeX in the text"
fi

# A chart sized for A4 is drawn again for the e-reader's column, narrower,
# so its labels keep their size instead of shrinking with the picture.
out="$("$bin" build "$root/testdata/data.md" --to epub -o "$work/data.epub" 2>&1)"
if [ $? -ne 0 ]; then
	bad "testdata/data.md --to epub failed"; printf '%s\n' "$out" | sed 's/^/        /'
else
	printf '%s\n' "$out" | has "under the .*floor on an e-reader" \
		&& bad "data.md's charts were shrunk, not drawn again: $(printf '%s\n' "$out" | grep floor)" \
		|| ok "data.md's charts drawn again for the column, labels legible"
fi

# ------------------------------------------------------------------- the traps
# file · expected exit (ok|fail) · a phrase the message must carry · extra args
traps=(
	"kpi-delta.md|fail|delta \"subiendo\" is not a number"
	"kpi-key.md|fail|unknown key detla: the keys are label, value"
	"wide-code.md|ok|columns, where"
	"illegible-figure.md|fail|below the 8.0pt floor"
	"illegible-figure.md|fail|layout-engine: elk"
	"illegible-figure.md|fail|1. lay it out taller than wide: direction: down"
	"illegible-figure-scaled.md|fail|It already renders at scale=0.33, so a lower scale is not the way out"
	"missing-glyph.md|fail|no glyph for"
	"missing-citation.md|fail|no entry for"
	"header-includes.md|fail|header-includes"
	"missing-picture.md|fail|pictures not found"
	"missing-data.md|fail|data that is not there"
	"unknown-data-key.md|fail|the ones that exist are m5.large, m5.xlarge"
	"table-typo.md|fail|has no field \"famila\"; the fields are"
	"forbid-line.md|fail|forbid-line.md line 9 names \"Globex\""
	"chart-mixed-data.md|fail|coste: 1 number(s) and \"1250,5\", \"1875,25\""
	"chart-url-mixed.md|fail|data \"../data/sedes.csv\" mixes numbers and text"
	"unknown-placeholder.md|fail|the ones that exist are {{words}}"
	"wordcount-typo.md|fail|the keys are base and include"
	"absent-body-font.md|fail|fontconfig cannot find it|--brand ghost --brands-dir $root/testdata/brands"
	"absent-body-font.md|fail|names no fonts.office|--to docx --brand ghost --brands-dir $root/testdata/brands"
	"pdf-picture.md|fail|a .docx cannot hold one|--to docx --brand none"
	"span-colour.md|fail|[words]{.accent}"
	"span-colour.md|fail|[words]{.accent}|--to docx --brand none"
	"named-colour-typo.md|fail|.kko on \"Rojo\" — did you mean .ko?"
	"named-colour-typo.md|fail|.OK on \"Verde\" — did you mean .ok?|--to docx --brand none"
	"display-glyph.md|fail|display face (fonts.office.display), has no glyph|--to docx --brands-dir $root/testdata/brands"
	"missing-style.md|fail@latex|DejaVuSans: small caps|--brands-dir $root/testdata/brands"
	"missing-style.md|fail@typst|DejaVu Sans has no small caps|--brands-dir $root/testdata/brands"
	"d2-hash.md|fail|line 1 of the d2 block captioned \"Custodia de claves\": b: B. HSM con PKCS#11 {"
	"d2-syntax.md|fail|line 3 of the d2 block captioned \"Flujo de altas\", column 1:"
	# [@fig:arq] is the cross-reference it is, not a citation, on every output.
	"cite-no-source.md|fail|1 citation(s) but nothing to cite them from"
	"cite-no-source.md|fail|1 citation(s) but nothing to cite them from|--to docx --brand none"
	"crossref-missing.md|fail|1 cross-reference(s) to nothing: @fig:nope"
	"slide-eq-label.md|fail|line 15: {#eq:energy} labels an equation, and a deck numbers none"
	"crossref-no-caption.md|fail|line 9: figure #fig:flow has no caption"
	"crossref-picture-no-caption.md|fail|line 9: figure #fig:photo has no caption"
	"crossref-sec-unnumbered.md|fail|line 11: @sec:setup refers to a section, and this document's sections are not numbered"
	"scene-empty.md|fail|line 9: the scene draws nothing"
	"scene-step-name.md|fail|step 2: the scene's diagram has no shape \"standy\""
	"chart-steps-no-param.md|fail|has steps=2 and no param named step, so its clicks would change nothing"
	"slide-eq-label.md|fail|labels an equation, and a letter numbers none|--style letter"
	"crossref-missing.md|fail|1 cross-reference(s) to nothing: @fig:nope|--to docx --brand none"
	"crossref-missing.md|fail|1 cross-reference(s) to nothing: @fig:nope|--to epub --brand none"
	"dead-anchor.md|fail|#setup — did you mean #set-up?"
	"dead-anchor.md|fail|#setup — did you mean #set-up?|--to docx --brand none"
	"raw-html.md|fail|width=\"200\"> — write ![caption](picture.png)"
	"raw-html.md|fail|<br> — write a backslash at the end of the line|--to docx --brand none"
	"svg-image-missing.md|fail|no-such.png: not found at"
	"chart-field-typo.md|fail|\"sedes\" — did you mean \"sede\"?"
	"colour-attrs.md|fail|Color=\"red\" on \"Plazos\""
	"colour-attrs.md|fail|background=\"black\" on \"make deploy\"|--to docx --brand none"
	"picture-low-res.md|fail|picture(s) stretched past what their pixels can print"
	"undefined-ref.md|fail@latex|\\ref{tab:costes}"
	"undefined-ref.md|fail@typst|raw LaTeX that Typst cannot set: \\ref"
	"typst-latex-var.md|fail@typst|sets indent, which XeLaTeX's template reads and Typst's"
	"pdf-standard-latex.md|fail|needs engine typst: XeLaTeX cannot promise PDF/A or PDF/UA"
	"pdf-standard-noalt.md|fail@typst|picture(s) without a description"
	"pdf-standard-pdfpicture.md|fail@typst|a PDF picture cannot go into a PDF/A or PDF/UA document"
	"table-row-tall.md|fail@latex|taller than a page"
	# Typst breaks a row across pages: the defect does not exist there.
	"table-row-tall.md|prints@typst|This row never reached the PDF."
	"table-cell-over.md|fail@typst|set into the next column or the margin:"
	"fig-width-tall.md|fail|Lower width= to 86mm"
	"fig-width-unit.md|fail|width=400px is not a width mdbrand can place"
	"off-paper.md|fail@latex|run off the paper"
	"off-paper.md|prints@typst|for the tables. The rest of the line was cut"
	"wide-code-off-paper.md|fail|run off the paper"
	"header-too-short.md|fail@latex|Raise page.headheight by at least 165pt|--brands-dir $root/testdata/brands"
	"header-too-short.md|fail@typst|for it: it would print across the page's edge. Raise page.margin|--brands-dir $root/testdata/brands"
	"confidential-too-long.md|fail|too wide for the footer"
	"confidential-too-long.md|ok|the .docx footer fits about|--to docx --brand none"
	"title-too-long.md|fail|Set mdbrand.short_title"
	"unknown-option.md|fail|did you mean confidential?"
	"slide-overflow.md|fail|run past the bottom of the frame"
	"slide-overflow.md|fail|\"Twenty points\""
	"slide-overflow.md|fail|a .docx is a page|--to docx --brand none"
	"slide-contrast.md|fail|under the 4.5:1|--brands-dir $root/testdata/brands"
	"note-too-long.md|fail|\"Short slide, long speech\""
	"note-too-long.md|fail@latex|room for 17 lines"
	# Typst's numbers follow the body face, which differs where Inter is absent.
	"note-too-long.md|fail@typst|lines beside its slide. Cut it"
	"notes-on-page.md|fail|speaker notes belong to a deck"
	"slide-figure-room.md|fail|\"A diagram under its argument\""
	"slide-figure-room.md|fail@latex|put width=71mm on its block"
	"slide-figure-room.md|fail@typst|on its block — its labels stay at"
	"slide-figure.md|fail|below the 8.5pt floor"
	"slide-figure.md|fail|direction: right at the root"
	# Slide 2 on both engines: the HTML comment above the first ## made an
	# empty frame of its own in beamer, and this was slide 3.
	"slide-wide.md|fail|slide 2 \"Two columns\""
	"slide-column-figure.md|fail|It is 67×"
	"slide-footer.md|fail|the slides' footer is"
	"slide-cover-logo.md|fail@latex|slides.logo_width_cover: 13mm|--brand square-logo --brands-dir $root/testdata/brands"
	"slide-cover-logo.md|fail@typst|mm in the bundle, or|--brand square-logo --brands-dir $root/testdata/brands"
	"notes-wide.md|fail|\"A slide\"|--to pdf,notes --brand none"
	"list-deep.md|fail@latex|a list nests deeper than LaTeX can set"
	"list-deep.md|prints@typst|five"
	"accent-pale.md|fail|Set colors.accent|--brands-dir $root/testdata/brands"
	"accent-pale.md|ok|Set colors.accent|--style note --brands-dir $root/testdata/brands"
	"brand-typo.md|fail|colors.acent is not a setting mdbrand reads — did you mean accent?|--brands-dir $root/testdata/brands"
	"brand-future.md|fail|requires mdbrand 99.0 or later|--brands-dir $root/testdata/brands"
	"pptx-three-columns.md|fail|a .pptx holds two|--to pptx --brand none"
	"pptx-two-figures.md|fail|\"Two at once\" holds 2 figures|--to pptx --brand none"
	"pptx-on-page.md|fail|a .pptx is a deck|--to pptx --brand none"
	"epub-on-slides.md|fail|an .epub is a document an e-reader reflows|--to epub --brand none"
	"epub-figure-wide.md|ok|on an e-reader's 80 mm column its smallest label prints at|--to epub --brand none"
	"epub-grey-series.md|ok|fig00.vl.json #1565C0 and #5D6266 (L* 43 and 41)|--to epub --brand none"
	"epub-math-heading.md|ok|the formulas are written as MathML|--to epub --brand none"
	"keep-too-tall.md|fail|\"The long card\": "
	"keep-slides.md|fail|::: {.keep} on a slide"
	"keep-nested.md|fail|::: {.keep} inside another"
	"cover-missing.md|fail|no such picture beside the document"
	"cover-on-note.md|fail|style note has none"
	"cover-typo.md|fail|did you mean credit?"
	"cover-no-room.md|fail|of height for mdbrand.cover.image"
	"thesis-no-director.md|fail|mdbrand.thesis.directors is missing|--brands-dir $root/testdata/brands"
	"thesis-director-string.md|fail|a director is a mapping of name, position and institution|--brands-dir $root/testdata/brands"
	"thesis-no-resumen.md|fail|a UPM thesis needs mdbrand.thesis.resumen|--brands-dir $root/testdata/brands"
	"thesis-resumen-long.md|fail|characters including spaces, and the UPM allows 4000|--brands-dir $root/testdata/brands"
	"thesis-resumen-cite.md|fail|the Resumen holds a citation (@mdbrand2026)|--brands-dir $root/testdata/brands"
	"thesis-abstract-math.md|fail|the Abstract holds a formula|--brands-dir $root/testdata/brands"
	"thesis-abstract-spanish.md|ok|reads as Spanish|--brands-dir $root/testdata/brands"
	"thesis-part-heading.md|fail|front parts are headless|--brands-dir $root/testdata/brands"
	"thesis-programme-unknown.md|fail|is not one of the programmes brand|--brands-dir $root/testdata/brands"
	"thesis-lang-fr.md|fail|a UPM thesis is written in Spanish or English|--brands-dir $root/testdata/brands"
	"thesis-letter-paper.md|fail|and a UPM thesis is A4|--brands-dir $root/testdata/brands"
	"thesis-centre-abbreviated.md|fail|holds ETSI|--brands-dir $root/testdata/brands"
	"thesis-centre-disagrees.md|fail|the bundle's is the official name|--brands-dir $root/testdata/brands"
	"thesis-on-report.md|fail|build it with style: thesis, or drop thesis:|--brands-dir $root/testdata/brands"
	"thesis-chapter-two-heads.md|fail|holds 2 chapters (# Uno, # Dos): one chapter per file|--brands-dir $root/testdata/brands"
	"thesis-part-front-matter.md|fail|thesis/with-front-matter.md: a part carries no front matter|--brands-dir $root/testdata/brands"
	"thesis-body-and-chapters.md|fail|has a body, and mdbrand.thesis.chapters names the chapters' files|--brands-dir $root/testdata/brands"
	"thesis-chapters-none.md|fail|thesis/capitulos/*.md matches no file beside the document|--brands-dir $root/testdata/brands"
	"thesis-xref-undefined.md|fail|cross-reference(s) to nothing: @fig:nope|--brands-dir $root/testdata/brands"
	"thesis-xref-undefined.md|fail|cross-reference(s) to nothing: @fig:nope|--to docx --brands-dir $root/testdata/brands"
	"thesis-xref-undefined.md|fail|cross-reference(s) to nothing: @fig:nope|--to epub --brands-dir $root/testdata/brands"
)

echo
echo "testdata/traps — each must fail, naming the fix"
for t in "${traps[@]}"; do
	IFS='|' read -r file want phrase extra <<<"$t"
	# want@engine holds for that engine alone: the same defect is named in
	# Typst's own measure, or does not exist there and prints whole.
	case "$want" in *@*) [ "${want#*@}" = "$engine" ] || continue; want="${want%@*}" ;; esac
	# shellcheck disable=SC2086 — the extra arguments are meant to split.
	ext=pdf
	case "$extra" in *"--to docx"*) ext=docx ;; *"--to pptx"*) ext=pptx ;; *"--to epub"*) ext=epub ;; esac
	out="$("$bin" build "$root/testdata/traps/$file" ${extra:---brand none} \
		-o "$work/${file%.md}.$ext" 2>&1)"
	status=$?
	case "$want" in
		ok)   [ $status -eq 0 ] || bad "$file: exit $status, want a build that warns and succeeds" ;;
		fail) [ $status -ne 0 ] || bad "$file: exit 0, want the build to stop" ;;
		prints)
			if [ $status -eq 0 ] && pdftotext "$work/${file%.md}.pdf" - 2>/dev/null | tr -s '[:space:]' ' ' | has -F "$phrase"; then
				ok "$file prints whole: \"$phrase\""
			else
				bad "$file: exit $status, or the PDF lacks \"$phrase\". It said:"
				printf '%s\n' "$out" | sed 's/^/        /'
			fi
			continue ;;
	esac
	if printf '%s\n' "$out" | has -F "$phrase"; then
		ok "$file says \"$phrase\""
	else
		bad "$file never says \"$phrase\". It said:"
		printf '%s\n' "$out" | sed 's/^/        /'
	fi
done

# PDF/A and PDF/UA, which only Typst can promise: a figure placed as a PDF
# broke both, and PDF/UA wants every picture and formula read out.
if ! latex; then
	echo
	echo "testdata/pdf-standard.md — PDF/A-2b and PDF/UA-1, figures included"
	out="$(cd "$root/testdata" && "$bin" build pdf-standard.md -o "$work/pdf-standard.pdf" 2>&1)"
	status=$?
	if [ $status -ne 0 ]; then
		bad "build failed (exit $status)"; printf '%s\n' "$out" | sed 's/^/        /'
	else
		meta="$(pdfinfo -meta "$work/pdf-standard.pdf" 2>/dev/null)"
		has -F 'pdfaid:part>2' <<<"$meta" && ok "the XMP declares PDF/A-2" || bad "no PDF/A-2 in the XMP"
		has -F 'pdfuaid:part>1' <<<"$meta" && ok "the XMP declares PDF/UA-1" || bad "no PDF/UA-1 in the XMP"
		pdfinfo "$work/pdf-standard.pdf" 2>/dev/null | has -E '^Tagged: +yes' && ok "the PDF is tagged" || bad "the PDF is not tagged"
	fi
fi

# Typst numbers a thesis itself: its PDF builds where pandoc-crossref is
# built for another pandoc, which would stop XeLaTeX's (exit 3).
if ! latex; then
	echo
	echo "testdata/thesis.md — engine typst needs no pandoc-crossref for the PDF"
	mkdir -p "$work/fakexr"
	printf '#!/bin/sh\necho "pandoc-crossref v0 built with Pandoc v1.0"\n' >"$work/fakexr/pandoc-crossref"
	chmod +x "$work/fakexr/pandoc-crossref"
	if (cd "$root/testdata" && PATH="$work/fakexr:$PATH" "$bin" build thesis.md --brands-dir "$root/testdata/brands" \
		-o "$work/thesis-noxr.pdf" >/dev/null 2>&1); then
		ok "the thesis's PDF builds beside a mismatched pandoc-crossref"
	else
		bad "the thesis's PDF still asks for pandoc-crossref under engine typst"
	fi
fi

# A format that fails publishes nothing, not even the formats before it: a new
# PDF beside the last build's .docx is a pair that no longer matches. The PDF
# it leaves is the error page, which prints no page of the new build.
mkdir -p "$work/atomic"
cp -r "$root/testdata/traps/pdf-picture.md" "$root/testdata/traps/pictures" "$work/atomic/"
if "$bin" build "$work/atomic/pdf-picture.md" --to pdf,docx --brand none >/dev/null 2>&1; then
	bad "pdf-picture.md --to pdf,docx: exit 0, want the build to stop"
elif [ -e "$work/atomic/pdf-picture.pdf" ] && ! pdftotext "$work/atomic/pdf-picture.pdf" - 2>/dev/null | has -F 'MDBRAND BUILD FAILED'; then
	bad "pdf-picture.md --to pdf,docx failed on the .docx but published the PDF"
else
	ok "pdf-picture.md --to pdf,docx publishes nothing when the .docx fails (the PDF is its error page)"
fi

# A failed build left the last good PDF as it was, and a reader with it open
# saw the old document as if nothing had happened. The PDF now opens on an
# error page — the message, and the source lines it names — before the last
# good pages, each framed and stamped, since a viewer that reloads keeps the
# reader where they were; a second failure replaces that page rather than
# adding one, and stamps the clean copy, not the stamped pages again.
mkdir -p "$work/failpage"
fp="$work/failpage/doc.md"
printf -- '---\ntitle: Failing\nmdbrand:\n  brand: none\n---\n\n# One {#sec:one}\n\nText.\n\n# Two\n\nMore text.\n' >"$fp"
"$bin" build "$fp" >/dev/null 2>&1
good="$(pdfinfo "$work/failpage/doc.pdf" 2>/dev/null | awk '/^Pages:/ {print $2}')"
sed -i 's/^More text\.$/See @sec:one./' "$fp"
"$bin" build "$fp" >/dev/null 2>&1
st1=$?
"$bin" build "$fp" >/dev/null 2>&1
st2=$?
pages="$(pdfinfo "$work/failpage/doc.pdf" 2>/dev/null | awk '/^Pages:/ {print $2}')"
first="$(pdftotext -l 1 "$work/failpage/doc.pdf" - 2>/dev/null | tr '\n' ' ')"
second="$(pdftotext -f 2 -l 2 "$work/failpage/doc.pdf" - 2>/dev/null | tr '\n' ' ')"
if [ "$st1" -ne 0 ] && [ "$st2" -ne 0 ] && [ -n "$good" ] && [ "$pages" = $((good + 1)) ] &&
	has -F 'MDBRAND BUILD FAILED' <<<"$first" && has -F 'doc.md, line 13' <<<"$first" &&
	has -F 'See @sec:one.' <<<"$first" && has -F 'last good build, of' <<<"$first" &&
	[ "$(grep -o 'MDBRAND BUILD FAILED' <<<"$second" | wc -l)" = 1 ] && has -F 'The error is on page 1' <<<"$second"; then
	ok "a failed build exits non-zero and its PDF opens on the error and its line, then the last good pages, each stamped once"
else
	bad "error page: exit $st1/$st2, $pages page(s) after $good good; page 1: ${first:0:200}"
fi

# rsvg-convert 2.40 cannot be installed here, so one that reports 2.40.20 is put
# first on the PATH, passing every real conversion through. Exit 3: the fix is
# the machine's, not the document's.
mkdir -p "$work/rsvg-old"
real_rsvg="$(command -v rsvg-convert)"
cat >"$work/rsvg-old/rsvg-convert" <<SHIM
#!/bin/sh
[ "\$1" = --version ] && { echo "rsvg-convert version 2.40.20"; exit 0; }
exec "$real_rsvg" "\$@"
SHIM
chmod +x "$work/rsvg-old/rsvg-convert"
out="$(PATH="$work/rsvg-old:$PATH" "$bin" build "$root/testdata/traps/rsvg-old.md" -o "$work/rsvg-old.pdf" 2>&1)"
status=$?
if [ $status -eq 3 ] && printf '%s\n' "$out" | has -F "mingw-w64-x86_64-librsvg"; then
	ok "rsvg-old.md stops with exit 3 under rsvg-convert 2.40, naming MSYS2's librsvg"
else
	bad "rsvg-old.md under rsvg-convert 2.40: exit $status. It said:"
	printf '%s\n' "$out" | sed 's/^/        /'
fi
# doctor exits non-zero here, by design: read its output before grepping it.
out="$(PATH="$work/rsvg-old:$PATH" "$bin" doctor 2>&1)"
if printf '%s\n' "$out" | has -F "TOO OLD rsvg-convert"; then
	ok "doctor marks rsvg-convert 2.40 TOO OLD"
else
	bad "doctor does not mark rsvg-convert 2.40 TOO OLD"
fi

echo
if [ $failures -eq 0 ]; then
	echo "all clear"
else
	echo "$failures check(s) failed"
	exit 1
fi
