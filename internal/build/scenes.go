package build

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/carlosprados/mdbrand/internal/doc"
	"github.com/carlosprados/mdbrand/internal/mdtext"
)

// expandScenes prints a deck's scene as mdlive plays it, a slide per
// click: the slide holding the scene is written once per view, under the
// same title, each copy with the diagram as that click leaves it and the
// step's say: as its caption. The deck printed the diagram at rest, and a talk
// told click by click lost every step but the last. The view before the
// first click is a slide only when a step shows something, so it differs.
// A page keeps the diagram at rest: it has no clicks.
func expandScenes(body string, figs []*doc.Fig, path string, first int) (string, []*doc.Fig, error) {
	if !slices.ContainsFunc(figs, func(f *doc.Fig) bool { return len(f.Scene) > 1 }) {
		return body, figs, nil
	}
	lines := strings.Split(body, "\n")
	starts := slideStarts(lines)
	var out []string
	next := len(figs)
	for s := range starts {
		from, to := starts[s], len(lines)
		if s+1 < len(starts) {
			to = starts[s+1]
		}
		slide := lines[from:to]
		f, err := sceneOn(slide, figs, path, first+from)
		if err != nil {
			return "", nil, err
		}
		if f == nil {
			out = append(out, slide...)
			continue
		}
		views := f.Scene
		if len(views[0].Gone) == 0 {
			views = views[1:]
		}
		for i := range views {
			c := *f
			c.Scene, c.View = nil, &views[i]
			c.Index, c.Placeholder = next, fmt.Sprintf("@@MDBRAND_FIG_%d@@", next)
			next++
			figs = append(figs, &c)
			copyOf := slices.Clone(slide)
			if i > 0 {
				copyOf[0] = dropHeadingID(copyOf[0])
			}
			// say: is the figure's caption: as a paragraph, pandoc's .pptx
			// moved it to a slide of its own, untitled.
			if say := views[i].Say; say != "" {
				c.Caption = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(f.Caption), ".") + ". " + say)
				if strings.TrimSpace(f.Caption) == "" {
					c.Caption = say
				}
			}
			for j, l := range copyOf {
				if strings.TrimSpace(l) == f.Placeholder {
					copyOf[j] = strings.Replace(l, f.Placeholder, c.Placeholder, 1)
				}
			}
			out = append(out, copyOf...)
		}
	}
	// The scene's own figure is drawn no more: its copies are.
	figs = slices.DeleteFunc(figs, func(f *doc.Fig) bool { return len(f.Scene) > 1 })
	return strings.Join(out, "\n"), figs, nil
}

// headingAttrsRe is a heading's attributes, {#id .class key=value}.
var headingAttrsRe = regexp.MustCompile(`\s*\{([^{}]*)\}\s*$`)

// dropHeadingID takes the #id out of a heading's attributes: a copy of the
// slide must not carry it again, or a link to it would have two targets.
func dropHeadingID(line string) string {
	m := headingAttrsRe.FindStringSubmatchIndex(line)
	if m == nil || !strings.HasPrefix(line, "#") {
		return line
	}
	var keep []string
	for _, a := range strings.Fields(line[m[2]:m[3]]) {
		if !strings.HasPrefix(a, "#") {
			keep = append(keep, a)
		}
	}
	if len(keep) == 0 {
		return line[:m[0]]
	}
	return line[:m[0]] + " {" + strings.Join(keep, " ") + "}"
}

// slideStarts are the lines a slide begins on: a heading of level 1 or 2
// (pandoc's --slide-level=2) or a rule, outside code. The first is 0, the
// text before any heading.
func slideStarts(lines []string) []int {
	starts := []int{0}
	fence := ""
	for i, l := range lines {
		t := strings.TrimLeft(l, " ")
		if fence != "" {
			if strings.HasPrefix(strings.TrimSpace(t), fence) && strings.Trim(strings.TrimSpace(t), fence[:1]) == "" {
				fence = ""
			}
			continue
		}
		if f := mdtext.Fence(t); f != "" && len(l)-len(t) <= 3 {
			fence = f
			continue
		}
		if i > 0 && (strings.HasPrefix(l, "# ") || strings.HasPrefix(l, "## ") || strings.TrimSpace(l) == "---") {
			starts = append(starts, i)
		}
	}
	return starts
}

// sceneOn is the scene on a slide, or nil; two on one slide stop the
// build, as a copy per pair of clicks would be no talk anyone gave.
func sceneOn(slide []string, figs []*doc.Fig, path string, line int) (*doc.Fig, error) {
	var found *doc.Fig
	for _, l := range slide {
		for _, f := range figs {
			if len(f.Scene) > 1 && strings.Contains(l, f.Placeholder) {
				if found != nil {
					return nil, fmt.Errorf("%s line %d: this slide has two scenes, and a deck prints a slide per click of one: give each its own slide", path, line)
				}
				found = f
			}
		}
	}
	return found, nil
}
