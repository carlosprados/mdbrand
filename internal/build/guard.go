package build

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/carlosprados/mdbrand/internal/forbid"
	"gopkg.in/yaml.v3"
)

// rules is what this document must not name: configuration's list for every
// document, its list for the document's bundle, and the front matter's own.
func (p *prepared) rules() ([]forbid.Rule, error) {
	byBrand := map[string]any{}
	if p.o.ForbidBrand != nil {
		m, ok := p.o.ForbidBrand.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("forbid_brand in mdbrand's config.yaml is not a mapping. Fix: one list per bundle name, \"forbid_brand: {acme: [Globex]}\"")
		}
		byBrand = m
	}
	var rules []forbid.Rule
	for _, src := range []struct {
		v      any
		origin string
	}{
		{p.o.Forbid, "forbid in mdbrand's config.yaml"},
		// viper lowers a mapping's keys, so the bundle's name is looked up lowered.
		{byBrand[strings.ToLower(p.b.Name)], "forbid_brand." + p.b.Name + " in mdbrand's config.yaml"},
		{p.d.Meta.Options.Forbid, "mdbrand.forbid in the front matter"},
	} {
		r, err := forbid.Compile(src.v, src.origin)
		if err != nil {
			return nil, err
		}
		rules = append(rules, r...)
	}
	return rules, nil
}

// guard stops a document whose source, or a file it reads, names what it
// must not: before anything is typeset, with the line to fix. The bundle's
// own files are not the author's text, and a .bib or .csl prints only what
// is cited, so a shared bibliography would stop documents that never cite
// the entry: those are left out.
func (p *prepared) guard(files []string) error {
	rules, err := p.rules()
	if err != nil || len(rules) == 0 {
		return err
	}
	// Counted from the front matter as it is now, the line was one short:
	// "Globex" on line 9 was reported on line 8.
	first := max(p.d.BodyLine, 1)
	hits := forbid.Lines(rules, p.d.Body, p.d.Path, first)
	var meta map[string]any
	if yaml.Unmarshal([]byte(p.d.FrontMatter), &meta) == nil {
		// The list itself names every word it forbids.
		if o, ok := meta["mdbrand"].(map[string]any); ok {
			delete(o, "forbid")
		}
		hits = append(hits, forbid.Meta(rules, meta, p.d.Path)...)
	}
	input := mustAbs(p.o.Input)
	seen := map[string]bool{input: true}
	for _, f := range files {
		ext := strings.ToLower(filepath.Ext(f))
		if seen[f] || ext == ".bib" || ext == ".csl" || p.b.Dir != "" && strings.HasPrefix(f, p.b.Dir+string(filepath.Separator)) {
			continue
		}
		seen[f] = true
		raw, err := os.ReadFile(f)
		if err != nil || !utf8.Valid(raw) {
			continue // a picture, or a file reported missing already
		}
		hits = append(hits, forbid.Lines(rules, string(raw), f, 1)...)
	}
	if len(hits) == 0 {
		return nil
	}
	var s strings.Builder
	fmt.Fprintf(&s, "the document would name what it must not; %d place(s):", len(hits))
	for i, h := range hits {
		fmt.Fprintf(&s, "\n  %d. %s", i+1, h)
	}
	s.WriteString("\nFix: take each out of the source or its data (a client's data reproduced for a demo is renamed, not shown)")
	return errors.New(s.String())
}
