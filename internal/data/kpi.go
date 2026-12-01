package data

import (
	"fmt"
	"math/big"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/carlosprados/mdbrand/internal/words"
	"gopkg.in/yaml.v3"
)

// A ```kpi block is a row of key figures as boxes. Its syntax is mdlive's,
// key for key and message for message, so one source builds the page and the
// PDF: a change to either parser is told to the other. A value is a number, a
// text, or a data path (data.file.key), so the box prints the figure the
// tables print and nobody copies it by hand. A change carries its sign and an
// arrow, never colour alone.
//
// The block becomes nested pandoc divs, and spans.lua lays them out for each
// output: boxes in a row on the page, a table where the reader's program
// sets the layout. The change's colour is the named colour ok or ko, so it
// takes the road — and the contrast check — every named colour takes.

var kpiKeys = []string{"label", "value", "unit", "decimals", "delta", "delta_unit", "better", "note"}

var kpiAttrRe = regexp.MustCompile(`(\w+)\s*=\s*"([^"]*)"|(\w+)\s*=\s*(\S+)`)

// kpiBlock is the ```kpi fence whose info string is info, its body being body.
func (s *Store) kpiBlock(info, body, lang string) (string, error) {
	caption := ""
	for _, m := range kpiAttrRe.FindAllStringSubmatch(info, -1) {
		k, v := m[1], m[2]
		if k == "" {
			k, v = m[3], m[4]
		}
		if k != "caption" {
			return "", fmt.Errorf("```kpi: unknown attribute %s: the block takes caption=\"…\"", k)
		}
		caption = v
	}
	name := "```kpi"
	if caption != "" {
		name += fmt.Sprintf(" %q", caption)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(body), &doc); err != nil {
		return "", fmt.Errorf("%s: not a YAML list of cards: %w", name, err)
	}
	var list *yaml.Node
	if len(doc.Content) == 1 {
		list = doc.Content[0]
	}
	if list == nil || list.Kind != yaml.SequenceNode || len(list.Content) == 0 {
		return "", fmt.Errorf("%s: no cards: write a list, one `- label: …, value: …` per card", name)
	}
	var b strings.Builder
	b.WriteString("\n:::::: {.mdbrand-kpis}\n")
	for i, n := range list.Content {
		card, err := s.kpiCard(n, lang)
		if err != nil {
			return "", fmt.Errorf("%s, card %d: %w", name, i+1, err)
		}
		b.WriteString(card)
	}
	if caption != "" {
		fmt.Fprintf(&b, "\n:::: {.mdbrand-kpi-caption}\n%s\n::::\n", escapeMarkdown(Value{Text: caption}))
	}
	b.WriteString("\n::::::\n")
	return b.String(), nil
}

func (s *Store) kpiCard(n *yaml.Node, lang string) (string, error) {
	if n.Kind != yaml.MappingNode {
		return "", fmt.Errorf("a card is a mapping of label, value and the rest")
	}
	m := map[string]*yaml.Node{}
	var unknown []string
	for i := 0; i+1 < len(n.Content); i += 2 {
		k := n.Content[i].Value
		if !slices.Contains(kpiKeys, k) {
			unknown = append(unknown, k)
		}
		m[k] = n.Content[i+1]
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		return "", fmt.Errorf("unknown key %s: the keys are %s", strings.Join(unknown, ", "), strings.Join(kpiKeys, ", "))
	}
	str := func(k string) string {
		if v := m[k]; v != nil && v.ShortTag() != "!!null" {
			return v.Value
		}
		return ""
	}
	label, unit, note, deltaUnit, better := str("label"), str("unit"), str("note"), str("delta_unit"), str("better")
	if label == "" {
		return "", fmt.Errorf("no label: every card says what its figure counts")
	}
	if str("value") == "" {
		return "", fmt.Errorf("%q has no value", label)
	}
	decimals := -1
	if d := m["decimals"]; d != nil {
		v, err := strconv.Atoi(d.Value)
		if d.ShortTag() != "!!int" || err != nil || v < 0 || v > 10 {
			return "", fmt.Errorf("%q: decimals %v is not a whole number from 0 to 10", label, d.Value)
		}
		decimals = v
	}
	switch better {
	case "", "up", "down", "none":
	default:
		return "", fmt.Errorf("%q: better %q — it is up (a rise is good, the default), down or none", label, better)
	}

	num, text, err := s.kpiValue(m["value"], lang)
	if err != nil {
		return "", fmt.Errorf("%q: value: %w", label, err)
	}
	shown := escapeMarkdown(text)
	if num != nil {
		shown = kpiNumber(num, places(text.Text, num, decimals), false, lang)
	}
	if unit != "" {
		// A no-break space: the unit never wraps away from its number.
		shown += " " + escapeMarkdown(Value{Text: unit})
	}

	var c strings.Builder
	c.WriteString("\n::::: {.mdbrand-kpi}\n")
	fmt.Fprintf(&c, "\n:::: {.mdbrand-kpi-label}\n%s\n::::\n", escapeMarkdown(Value{Text: label}))
	fmt.Fprintf(&c, "\n:::: {.mdbrand-kpi-value}\n%s\n::::\n", shown)
	if m["delta"] != nil && m["delta"].ShortTag() != "!!null" {
		d, dtext, err := s.kpiValue(m["delta"], lang)
		if err != nil {
			return "", fmt.Errorf("%q: delta: %w", label, err)
		}
		if d == nil {
			return "", fmt.Errorf("%q: delta %q is not a number: a change is signed, so it must be one", label, dtext.Text)
		}
		colour, arrow := "muted", "="
		if d.Sign() != 0 {
			arrow = "▲"
			if d.Sign() < 0 {
				arrow = "▼"
			}
			switch good := (d.Sign() > 0) == (better != "down"); {
			case better == "none":
			case good:
				colour = "ok"
			default:
				colour = "ko"
			}
		}
		t := kpiNumber(d, places(dtext.Text, d, decimals), true, lang)
		if deltaUnit != "" {
			t += " " + escapeMarkdown(Value{Text: deltaUnit})
		}
		fmt.Fprintf(&c, "\n:::: {.mdbrand-kpi-delta}\n[%s %s]{.%s}\n::::\n", arrow, t, colour)
	}
	if note != "" {
		fmt.Fprintf(&c, "\n:::: {.mdbrand-kpi-note}\n%s\n::::\n", escapeMarkdown(Value{Text: note}))
	}
	c.WriteString("\n:::::\n")
	return c.String(), nil
}

// kpiValue is a number, or a text when it is not one. A data path is looked
// up, and is a number when the data's text reads as one in the document's
// language, as a table reads it. A YAML number keeps the digits it was
// written with: 13.60 is not 13.6.
func (s *Store) kpiValue(n *yaml.Node, lang string) (*big.Rat, Value, error) {
	if n.Kind != yaml.ScalarNode {
		return nil, Value{}, fmt.Errorf("a value is a number, a text or a data path, not a list or a mapping")
	}
	switch n.ShortTag() {
	case "!!int", "!!float":
		if r, ok := parseNumber(n.Value, "."); ok {
			return r, Value{Text: n.Value}, nil
		}
		return nil, Value{}, fmt.Errorf("%s is not a number this tool reads", n.Value)
	case "!!str":
		if !strings.HasPrefix(n.Value, "data.") && !strings.HasPrefix(n.Value, "data[") {
			return nil, Value{Text: n.Value}, nil
		}
		got, err := s.Lookup(n.Value)
		if err != nil {
			return nil, Value{}, err
		}
		_, dec := words.Separators(lang)
		if r, ok := parseNumber(got.Text, dec); ok {
			return r, Value{Text: normalNumber(got.Text, dec)}, nil
		}
		return nil, got, nil
	}
	return nil, Value{Text: n.Value}, nil
}

// normalNumber is a number's text with a decimal point, for counting the
// decimals it was written with.
func normalNumber(s, dec string) string {
	s = strings.TrimSpace(s)
	if dec == "," && strings.Count(s, ",") == 1 && !strings.Contains(s, ".") {
		s = strings.Replace(s, ",", ".", 1)
	}
	return s
}

// places is the decimals a number prints with: as asked, else as many as its
// text was written with, so 13.60 keeps its zero. An exponent has no written
// places, and gets as many as its value needs.
func places(text string, r *big.Rat, asked int) int {
	if asked >= 0 {
		return asked
	}
	if !strings.ContainsAny(text, "eE") {
		_, frac, _ := strings.Cut(text, ".")
		return len(frac)
	}
	n := 0
	for n < 10 && !new(big.Rat).Mul(r, pow10(n)).IsInt() {
		n++
	}
	return n
}

// kpiNumber prints r as a table prints it — the language's marks, exact
// rounding — with the given decimals. A negative has a minus sign, not a
// hyphen; signed puts + before a rise.
func kpiNumber(r *big.Rat, decimals int, signed bool, lang string) string {
	out := strings.TrimPrefix(formatDecimal(new(big.Rat).Abs(r), decimals, lang), "-")
	switch {
	case r.Sign() < 0 && strings.Trim(out, "0., ") != "":
		out = "−" + out
	case signed && r.Sign() > 0:
		out = "+" + out
	}
	return out
}

func pow10(n int) *big.Rat {
	return new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil))
}
