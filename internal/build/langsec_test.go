package build

import (
	"strings"
	"testing"
)

// babel's "nil" is a warning only where the document named a language.
func TestBabelMissing(t *testing.T) {
	log := "Package babel Info: You haven't specified a language as a class or package\n(babel)             option. I'll load 'nil'. Reported on input line 4342."
	if w := babelMissing(log, "de-AT"); !strings.Contains(w, "texlive-lang-german") {
		t.Errorf("de-AT: %q", w)
	}
	if w := babelMissing(log, ""); w != "" {
		t.Errorf("no lang: %q", w)
	}
	if w := babelMissing("babel loaded spanish", "es"); w != "" {
		t.Errorf("es present: %q", w)
	}
	// pandoc 3.1: nil first, then the language imported.
	imported := log + "\n(/usr/share/texlive/texmf-dist/tex/generic/babel/locale/es/babel-\nes.ini)"
	if w := babelMissing(imported, "es"); w != "" {
		t.Errorf("imported after nil: %q", w)
	}
	ubuntu := log + "\n (/usr/share/texlive/texmf-dist/tex/generic/babel/locale/es/babel-spanish.tex)\nPackage babel Info: Importing data for spanish\n(babel)             from babel-es.ini. Reported on input line 54."
	if w := babelMissing(ubuntu, "es"); w != "" {
		t.Errorf("imported by babel 24.1: %q", w)
	}
	patterns := "Package babel Warning: No hyphenation patterns were preloaded for\n(babel)                the language 'Spanish' into the format."
	if w := babelMissing(patterns, "es"); !strings.Contains(w, "texlive-lang-spanish") {
		t.Errorf("no patterns: %q", w)
	}
}

// A reference to a heading kept out of the numbering stops even where the
// document numbers its sections; one to a numbered heading passes.
func TestUnnumberedSections(t *testing.T) {
	body := "# Setup {#sec:setup}\n\n# Notes {#sec:notes -}\n\n# More {.unnumbered #sec:more}\n\n"
	if err := unnumberedSections("note", true, body+"See @sec:setup.\n", "x.md", 1); err != nil {
		t.Errorf("numbered heading: %v", err)
	}
	for _, ref := range []string{"@sec:notes", "@sec:more"} {
		err := unnumberedSections("note", true, body+"See "+ref+".\n", "x.md", 1)
		if err == nil || !strings.Contains(err.Error(), "line 7: "+ref) {
			t.Errorf("%s: %v", ref, err)
		}
	}
	if err := unnumberedSections("note", false, body+"See @sec:setup.\n", "x.md", 1); err == nil {
		t.Error("unnumbered document: no error")
	}
	if err := unnumberedSections("thesis", false, body+"See @sec:setup.\n", "x.md", 1); err != nil {
		t.Errorf("thesis: %v", err)
	}
}
