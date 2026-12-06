// Package forbid stops a document that names what must not reach its reader: a
// client, another client's data reproduced in a lab, an internal key, a
// product that is not to be named outside. Nothing is listed by default: a
// generic pattern (ABC-123) also matches standards and protocols, so each
// owner, brand or source lists its own.
package forbid

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

// Rule is one entry, compiled, with where it was declared.
type Rule struct {
	Label  string // as written: the word, or the pattern
	Origin string // "config", "config, brand amplia", "front matter"
	re     *regexp.Regexp
	word   bool // re's first group is the word, its edges outside
}

// Compile reads a YAML list: a string is a word or phrase, matched whole and
// ignoring case; {pattern: re} is a Go regular expression, as written.
func Compile(v any, origin string) ([]Rule, error) {
	if v == nil {
		return nil, nil
	}
	list, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("%s: forbid is not a list. Fix: write one entry per line, \"- Acme\" or \"- pattern: '\\bPROJ-\\d+\\b'\"", origin)
	}
	var rules []Rule
	for _, e := range list {
		switch x := e.(type) {
		case string:
			w := strings.TrimSpace(x)
			if w == "" {
				return nil, fmt.Errorf("%s: forbid has an empty entry", origin)
			}
			rules = append(rules, Rule{Label: w, Origin: origin, re: word(w), word: true})
		case map[string]any:
			p, ok := x["pattern"].(string)
			if !ok || len(x) != 1 {
				return nil, fmt.Errorf("%s: forbid entry %v: Fix: a word as text, or {pattern: '<regular expression>'}", origin, x)
			}
			re, err := regexp.Compile(p)
			if err != nil {
				return nil, fmt.Errorf("%s: forbid pattern %q: %w", origin, p, err)
			}
			rules = append(rules, Rule{Label: p, Origin: origin, re: re})
		default:
			return nil, fmt.Errorf("%s: forbid entry %v is neither a word nor {pattern: …}", origin, e)
		}
	}
	return rules, nil
}

// word matches w whole, ignoring case. \b is ASCII in Go: «Ñandú» would
// match inside a longer word, so the edges are any letter or digit.
func word(w string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)(?:^|[^\p{L}\p{N}_])(` + regexp.QuoteMeta(w) + `)(?:$|[^\p{L}\p{N}_])`)
}

// Hit is one place a rule matched.
type Hit struct {
	Rule    Rule
	Where   string // "informe.md line 12", "informe.md front matter title"
	Context string
}

func (h Hit) String() string {
	return fmt.Sprintf("%s names %q, forbidden by %s: «%s»", h.Where, h.Rule.Label, h.Rule.Origin, h.Context)
}

// Lines finds every rule in text, line by line; where names the file. first
// is the number of text's first line.
func Lines(rules []Rule, text, where string, first int) []Hit {
	var hits []Hit
	for i, line := range strings.Split(text, "\n") {
		for _, r := range rules {
			if loc := r.find(line); loc != nil {
				hits = append(hits, Hit{r, fmt.Sprintf("%s line %d", where, first+i), context(line, loc)})
			}
		}
	}
	return hits
}

// Text finds every rule in text as a whole, once per rule.
func Text(rules []Rule, text, where string) []Hit {
	var hits []Hit
	for _, r := range rules {
		if loc := r.find(text); loc != nil {
			hits = append(hits, Hit{r, where, context(text, loc)})
		}
	}
	return hits
}

func (r Rule) find(s string) []int {
	m := r.re.FindStringSubmatchIndex(s)
	if m == nil {
		return nil
	}
	if r.word { // the word, without the edges matched around it
		return m[2:4]
	}
	return m[:2]
}

// context is the match with a little of either side, on one line.
func context(s string, loc []int) string {
	a, b := loc[0], loc[1]
	for n := 0; a > 0 && n < 30; n++ {
		_, w := utf8.DecodeLastRuneInString(s[:a])
		a -= w
	}
	for n := 0; b < len(s) && n < 30; n++ {
		_, w := utf8.DecodeRuneInString(s[b:])
		b += w
	}
	out := strings.Join(strings.Fields(s[a:b]), " ")
	if a > 0 {
		out = "…" + out
	}
	if b < len(s) {
		out += "…"
	}
	return out
}

// Meta finds the rules in the front matter's values, naming each key.
func Meta(rules []Rule, meta map[string]any, file string) []Hit {
	var hits []Hit
	var walk func(v any, key string)
	walk = func(v any, key string) {
		switch x := v.(type) {
		case string:
			hits = append(hits, Text(rules, x, fmt.Sprintf("%s front matter %s", file, key))...)
		case map[string]any:
			keys := make([]string, 0, len(x))
			for k := range x {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				walk(x[k], strings.TrimPrefix(key+"."+k, "."))
			}
		case []any:
			for i, c := range x {
				walk(c, fmt.Sprintf("%s[%d]", key, i))
			}
		}
	}
	walk(meta, "")
	return hits
}
