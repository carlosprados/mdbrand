package build

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The excerpt is drawn from the line an error names in a source: the file
// it names beside the document, or the document itself; a line inside a d2
// block counts in the block, not in the Markdown, and draws none.
func TestFailedLine(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "doc.md")
	if err := os.WriteFile(filepath.Join(dir, "ch2.md"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for msg, want := range map[string]string{
		"doc.md line 11: @sec:setup refers…":            input + ":11",
		"line 9: figure #fig:flow has no caption":       input + ":9",
		"chapters/ch2.md line 3: something":             filepath.Join(dir, "ch2.md") + ":3",
		"line 3 of the d2 block captioned \"Flujo\": x": "",
		"1 colour(s) asked for":                         "",
	} {
		file, n, ok := failedLine(input, msg)
		got := ""
		if ok {
			got = file + ":" + strconv.Itoa(n)
		}
		if got != want {
			t.Errorf("%q: got %q, want %q", msg, got, want)
		}
	}
}

// A line that fits keeps its spacing, which lays out a list of fixes; a
// long one breaks at spaces and keeps its indent.
func TestWrap(t *testing.T) {
	if got := wrap("  [a]{.ok}   [b]{.ko}", 40); len(got) != 1 || got[0] != "  [a]{.ok}   [b]{.ko}" {
		t.Errorf("short line: %q", got)
	}
	got := wrap("  one two three four", 10)
	if strings.Join(got, "|") != "  one two|  three|  four" {
		t.Errorf("long line: %q", got)
	}
}

// The message is the build's own words, and those hold <, & and quotes.
func TestFailSVGEscapes(t *testing.T) {
	svg := failSVG("doc.md", `raw HTML <img src="a.png"> & more`, time.Now(), "", false)
	if strings.Contains(svg, "<img") || !strings.Contains(svg, "&lt;img src=&#34;a.png&#34;&gt; &amp; more") {
		t.Errorf("not escaped: %s", svg)
	}
}

// The stamp goes inside the page's own <svg>, sized to it, after what it
// covers, so it is drawn over the page.
func TestStampSVG(t *testing.T) {
	page := `<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg" width="595.28" height="841.89" viewBox="0 0 595.28 841.89"><g/></svg>`
	got, ok := stampSVG(page, time.Date(2026, 12, 21, 9, 5, 0, 0, time.UTC), "2026-12-21 08:00:00")
	if !ok || !strings.HasSuffix(got, "</svg>") || !strings.Contains(got, `<g/><rect x="3" y="3" width="589.28" height="835.89"`) ||
		!strings.Contains(got, "MDBRAND BUILD FAILED 09:05:00 — this page is the last good build, of 2026-12-21 08:00:00") {
		t.Errorf("stamp: %s", got)
	}
	if _, ok := stampSVG("<svg></svg>", time.Now(), ""); ok {
		t.Error("a page with no size was stamped")
	}
}
