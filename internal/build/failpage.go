package build

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/carlosprados/mdbrand/internal/doc"
	"github.com/carlosprados/mdbrand/internal/run"
)

// A build that failed left the last good PDF where it was, and a reader with
// it open saw the old document as if nothing had happened: the error was in a
// terminal, or in an agent's transcript, and found hours later. So a failed
// build puts the error where the reader is looking. The PDF opens on a page
// that names the failure, its fix and the source lines it points at, and the
// last good build's pages follow it, each framed in red under a strip that
// says the build failed: a viewer that reloads keeps the reader on the page
// they were reading, and a mark on the first page alone went unseen. The
// build still exits non-zero: nothing broken is passed as good, and nothing
// new is published.

// failMarker is on every error page, so the next failure replaces it rather
// than stacking a second one over the first.
const failMarker = "MDBRAND BUILD FAILED"

// failPage writes the error page over the build's PDF, ahead of the last
// good pages, and returns its path; "" when the build writes no PDF or the
// page cannot be drawn, which never hides the error itself.
func failPage(o Options, failed error, now time.Time) string {
	out := failedPDFPath(o)
	if out == "" || run.Missing("rsvg-convert") != nil {
		return ""
	}
	dir, err := os.MkdirTemp("", "mdbrand-fail-")
	if err != nil {
		return ""
	}
	defer os.RemoveAll(dir)
	// poppler's tools run in the temporary directory: a relative path to the
	// last good PDF led nowhere, and the page went out alone.
	old, when := lastGood(mustAbs(out))
	svg := filepath.Join(dir, "fail.svg")
	page := filepath.Join(dir, "fail.pdf")
	if os.WriteFile(svg, []byte(failSVG(o.Input, failed.Error(), now, when, old != "")), 0o644) != nil ||
		run.Quiet(dir, "rsvg-convert", "-f", "pdf", "-o", page, svg) != nil {
		return ""
	}
	if old != "" {
		joined := filepath.Join(dir, "joined.pdf")
		if run.Quiet(dir, "pdfunite", page, stampPages(dir, old, now, when), joined) == nil {
			page = joined
		}
	}
	if copyFile(page, out) != nil {
		return ""
	}
	return out
}

// failedPDFPath is where the build would have written its PDF. The front
// matter may be the thing that failed, and then the flag, the configuration
// and the default still say whether a PDF was asked for.
func failedPDFPath(o Options) string {
	var fm []string
	if d, err := doc.Read(o.Input); err == nil {
		fm = d.Meta.Options.Formats
	}
	formats, err := pickFormats(o.Formats, fm, o.DefaultFormats)
	if err != nil || !slices.Contains(formats, "pdf") {
		return ""
	}
	out, err := outputPath(o, "pdf", len(formats))
	if err != nil {
		return ""
	}
	return out
}

// lastGood is a clean copy of the last good build and when it was made, or
// "" when there is none. The PDF at out is that build unless an earlier
// failure marked it; then the copy kept in the cache at that failure is, and
// its pages are stamped once, not again over their own stamp.
func lastGood(out string) (pdf, when string) {
	cache := goodCachePath(out)
	st, err := os.Stat(out)
	if err != nil || cache == "" || run.Missing("pdftotext", "pdfunite") != nil {
		// No PDF: a copy kept for an earlier one would show another document.
		if cache != "" {
			os.Remove(cache)
		}
		return "", ""
	}
	first, err := run.Stdout("", "pdftotext", "-l", "1", out, "-")
	if err != nil {
		return "", ""
	}
	if !strings.Contains(string(first), failMarker) {
		if os.MkdirAll(filepath.Dir(cache), 0o755) != nil || copyFile(out, cache) != nil {
			return "", ""
		}
		_ = os.Chtimes(cache, st.ModTime(), st.ModTime())
		return cache, st.ModTime().Format("2006-01-02 15:04:05")
	}
	kept, err := os.Stat(cache)
	if err != nil {
		return "", ""
	}
	return cache, kept.ModTime().Format("2006-01-02 15:04:05")
}

// goodCachePath is where the last good build of out is kept while it fails:
// one file per output, named by its path.
func goodCachePath(out string) string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	sum := sha256.Sum256([]byte(out))
	return filepath.Join(dir, "mdbrand", "lastgood", hex.EncodeToString(sum[:8])+".pdf")
}

// stampPages frames every page of pdf in red under a strip that says the
// build failed. No tool here draws over a PDF: each page goes to an SVG
// through pdftocairo, takes the stamp, and comes back through rsvg-convert,
// its text in outlines — these pages are a stale preview, not the document.
// The pages go unstamped when a tool is missing or refuses them.
func stampPages(dir, pdf string, now time.Time, when string) string {
	if run.Missing("pdfseparate", "pdftocairo") != nil ||
		run.Quiet(dir, "pdfseparate", pdf, filepath.Join(dir, "old-%04d.pdf")) != nil {
		return pdf
	}
	pages, _ := filepath.Glob(filepath.Join(dir, "old-*.pdf"))
	slices.Sort(pages)
	var svgs []string
	for _, pg := range pages {
		svg := strings.TrimSuffix(pg, ".pdf") + ".svg"
		raw, err := run.Stdout(dir, "pdftocairo", "-svg", pg, "-")
		if err != nil {
			return pdf
		}
		stamped, ok := stampSVG(string(raw), now, when)
		if !ok || os.WriteFile(svg, []byte(stamped), 0o644) != nil {
			return pdf
		}
		svgs = append(svgs, svg)
	}
	stale := filepath.Join(dir, "stale.pdf")
	if run.Quiet(dir, "rsvg-convert", append([]string{"-f", "pdf", "-o", stale}, svgs...)...) != nil {
		return pdf
	}
	return stale
}

var svgSizeRe = regexp.MustCompile(`<svg[^>]*?width="([0-9.]+)(?:pt)?"[^>]*?height="([0-9.]+)(?:pt)?"`)

// stampSVG draws the frame and the strip over one page, in its own points.
func stampSVG(svg string, now time.Time, when string) (string, bool) {
	m := svgSizeRe.FindStringSubmatch(svg)
	end := strings.LastIndex(svg, "</svg>")
	if m == nil || end < 0 {
		return "", false
	}
	w, _ := strconv.ParseFloat(m[1], 64)
	h, _ := strconv.ParseFloat(m[2], 64)
	words := fmt.Sprintf("%s %s — this page is the last good build, of %s. The error is on page 1.",
		failMarker, now.Format("15:04:05"), when)
	stamp := fmt.Sprintf(`<rect x="3" y="3" width="%.2f" height="%.2f" fill="none" stroke="%s" stroke-width="6"/>`+
		`<rect x="0" y="0" width="%.2f" height="20" fill="%s"/>`+
		`<text x="%.2f" y="13.5" text-anchor="middle" font-size="8.5" font-weight="bold" fill="#FFFFFF" font-family="DejaVu Sans, Liberation Sans, Arial, sans-serif">%s</text>`,
		w-6, h-6, failRed, w, failRed, w/2, html.EscapeString(words))
	return svg[:end] + stamp + svg[end:], true
}

// sourceLineRe finds the line an error names: "x.md line 12", "line 12:".
// "line 3 of the d2 block" counts inside a block, not in the Markdown, and
// is left out.
var sourceLineRe = regexp.MustCompile(`(?:(\S+\.(?:md|markdown|qmd))[:,]? )?line (\d+)( of)?`)

// failedLine is the file and line an error points at, the document itself
// when it names no file; ok is false when it names no line in a source.
func failedLine(input, msg string) (file string, line int, ok bool) {
	for _, m := range sourceLineRe.FindAllStringSubmatch(msg, -1) {
		if m[3] != "" {
			continue
		}
		n, _ := strconv.Atoi(m[2])
		file = input
		if m[1] != "" {
			file = m[1]
			if _, err := os.Stat(file); err != nil {
				file = filepath.Join(filepath.Dir(input), filepath.Base(m[1]))
			}
		}
		return file, n, n > 0
	}
	return "", 0, false
}

// The page is A4 in points, drawn as an SVG for rsvg-convert, which every
// figure already goes through: no engine that may be what failed.
const (
	failW, failH   = 595.0, 842.0
	failMargin     = 40.0
	failMono       = 8.5
	failLead       = 11.5
	failCols       = 98 // DejaVu Sans Mono at 8.5pt across the measure
	failMaxLines   = 58
	failExcerpt    = 4 // lines either side of the one named
	failRed        = "#B3261E"
	failRedPale    = "#FCE8E6"
	failTextColour = "#1C1B1F"
)

func failSVG(input, msg string, now time.Time, goodAt string, good bool) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%gpt" height="%gpt" viewBox="0 0 %g %g">`, failW, failH, failW, failH)
	fmt.Fprintf(&b, `<rect width="%g" height="%g" fill="#FFFFFF"/>`, failW, failH)
	fmt.Fprintf(&b, `<rect width="%g" height="92" fill="%s"/>`, failW, failRed)
	text := func(x, y, size float64, weight, colour, family, s string) {
		fmt.Fprintf(&b, `<text x="%g" y="%g" font-size="%g" font-weight="%s" fill="%s" font-family="%s" xml:space="preserve">%s</text>`,
			x, y, size, weight, colour, family, html.EscapeString(s))
	}
	sans, mono := "DejaVu Sans, Liberation Sans, Arial, sans-serif", "DejaVu Sans Mono, Liberation Mono, monospace"
	text(failMargin, 40, 20, "bold", "#FFFFFF", sans, failMarker)
	text(failMargin, 62, 10, "normal", "#FFFFFF", sans, fmt.Sprintf("%s — %s", filepath.Base(input), now.Format("2006-01-02 15:04:05")))
	note := "There is no earlier build to show: this page is the whole PDF."
	if good {
		note = "The pages after this one are the last good build, of " + goodAt + ", not this source."
	}
	text(failMargin, 78, 10, "normal", "#FFFFFF", sans, note)

	y := 120.0
	rows := 0
	for para := range strings.SplitSeq(strings.TrimRight(msg, "\n"), "\n") {
		for _, l := range wrap(para, failCols) {
			if rows == failMaxLines {
				text(failMargin, y, failMono, "normal", failTextColour, mono, "…")
				return b.String() + "</svg>"
			}
			text(failMargin, y, failMono, "normal", failTextColour, mono, l)
			y += failLead
			rows++
		}
	}
	if file, n, ok := failedLine(input, msg); ok {
		excerpt(&b, text, file, n, y+failLead, mono)
	}
	return b.String() + "</svg>"
}

// excerpt draws the lines around line n of file, the named one on a red
// ground.
func excerpt(b *strings.Builder, text func(x, y, size float64, weight, colour, family, s string), file string, n int, y float64, mono string) {
	raw, err := os.ReadFile(file)
	if err != nil {
		return
	}
	lines := strings.Split(string(raw), "\n")
	if n > len(lines) {
		return
	}
	text(failMargin, y, 10, "bold", failTextColour, "DejaVu Sans, sans-serif", fmt.Sprintf("%s, line %d", filepath.Base(file), n))
	y += failLead + 4
	for i := max(1, n-failExcerpt); i <= min(len(lines), n+failExcerpt); i++ {
		l := strings.ReplaceAll(lines[i-1], "\t", "    ")
		if len([]rune(l)) > failCols-6 {
			l = string([]rune(l)[:failCols-7]) + "…"
		}
		weight := "normal"
		if i == n {
			fmt.Fprintf(b, `<rect x="%g" y="%g" width="%g" height="%g" fill="%s"/>`, failMargin-4, y-failMono, failW-2*failMargin+8, failLead, failRedPale)
			weight = "bold"
		}
		text(failMargin, y, failMono, weight, failTextColour, mono, fmt.Sprintf("%4d  %s", i, l))
		y += failLead
	}
}

// wrap breaks a line at spaces into lines of at most n characters, a word
// longer than that on a line of its own, cut.
func wrap(s string, n int) []string {
	if len([]rune(s)) <= n {
		return []string{s}
	}
	var out []string
	indent := s[:len(s)-len(strings.TrimLeft(s, " "))]
	line := ""
	for w := range strings.FieldsSeq(s) {
		switch {
		case line == "":
			line = indent + w
		case len([]rune(line))+1+len([]rune(w)) <= n:
			line += " " + w
		default:
			out = append(out, line)
			line = indent + w
		}
		for len([]rune(line)) > n {
			r := []rune(line)
			out = append(out, string(r[:n]))
			line = string(r[n:])
		}
	}
	return append(out, line)
}
