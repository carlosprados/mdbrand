package fig

import (
	"encoding/base64"
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"

	"github.com/carlosprados/mdbrand/internal/doc"
)

// A deck prints a scene one slide per click, each the diagram as mdlive's
// page leaves it: what is not yet shown gone, a shape that is down or off
// faded, the rest faded where the step focuses. d2 names every shape and
// connection in its SVG by a class, the base64 of its id, so a view is a
// list of opacities on those groups. The opacities are mdlive's own.
const (
	opacityGone = 0
	opacityDim  = 0.18
	opacityOff  = 0.2
	opacityDown = 0.55
)

var (
	d2ClassRe = regexp.MustCompile(`<g class="([A-Za-z0-9+/]+=*)"`)
	d2EdgeRe  = regexp.MustCompile(`^(?:(.*)\.)?\((.+?) (->|<-|<->|--) (.*?)\)\[(\d+)\]$`)
)

type d2Edge struct{ class, src, dst string }

// d2Parts reads a d2 SVG's shapes, by id, and its connections.
func d2Parts(svg string) (shapes map[string]string, edges []d2Edge) {
	shapes = map[string]string{}
	for _, m := range d2ClassRe.FindAllStringSubmatch(svg, -1) {
		raw, err := base64.StdEncoding.DecodeString(m[1])
		if err != nil {
			continue
		}
		id := html.UnescapeString(string(raw))
		if e := d2EdgeRe.FindStringSubmatch(id); e != nil {
			pre := ""
			if e[1] != "" {
				pre = e[1] + "."
			}
			src, dst := pre+e[2], pre+e[4]
			if e[3] == "<-" {
				src, dst = dst, src
			}
			edges = append(edges, d2Edge{m[1], src, dst})
			continue
		}
		if _, seen := shapes[id]; !seen {
			shapes[id] = m[1]
		}
	}
	return shapes, edges
}

// d2Board is one board's parts, and the view printed on it.
type d2Board struct {
	shapes map[string]string
	edges  []d2Edge
	v      *doc.SceneView
}

// classes resolves a shape, or a connection written "a -> b".
func (b d2Board) classes(name string) ([]string, error) {
	where := "diagram"
	if b.v.Board != "" {
		where = "board " + b.v.Board
	}
	name = strings.TrimSpace(name)
	if f := strings.Fields(name); len(f) == 3 && (f[1] == "->" || f[1] == "<-" || f[1] == "--" || f[1] == "<->") {
		var out []string
		for _, e := range b.edges {
			if e.joins(f[0], f[2]) {
				out = append(out, e.class)
			}
		}
		if len(out) == 0 {
			return nil, fmt.Errorf("step %d: the scene's %s has no connection %q", b.v.Step, where, name)
		}
		return out, nil
	}
	if c, ok := b.shapes[name]; ok {
		return []string{c}, nil
	}
	return nil, fmt.Errorf("step %d: the scene's %s has no shape %q", b.v.Step, where, name)
}

func (e d2Edge) joins(a, b string) bool {
	return (e.src == a && e.dst == b) || (e.src == b && e.dst == a)
}

// set is the classes of names; one a step on another board wrote may not
// be on this one, and changes nothing here, as on mdlive's page.
func (b d2Board) set(ids []string) map[string]bool {
	out := map[string]bool{}
	for _, id := range ids {
		cs, _ := b.classes(id)
		for _, c := range cs {
			out[c] = true
		}
	}
	return out
}

// opacities is each faded or gone part's opacity, the lowest that applies.
func (b d2Board) opacities() map[string]float64 {
	v := b.v
	opacity := map[string]float64{}
	lower := func(c string, o float64) {
		if cur, ok := opacity[c]; !ok || o < cur {
			opacity[c] = o
		}
	}
	for id, s := range v.States {
		o := map[string]float64{"off": opacityOff, "down": opacityDown}[s]
		for c := range b.set([]string{id}) {
			if o > 0 {
				lower(c, o)
			}
		}
	}
	gone, dim, focus := b.set(v.Gone), b.set(v.Dim), b.set(v.Focus)
	// A packet's path is in focus with the connections between its shapes.
	for i := 1; i < len(v.Focus); i++ {
		for _, e := range b.edges {
			if e.joins(v.Focus[i-1], v.Focus[i]) {
				focus[e.class] = true
			}
		}
	}
	var all []string
	for _, c := range b.shapes {
		all = append(all, c)
	}
	for _, e := range b.edges {
		all = append(all, e.class)
		// A connection to a shape not there is not there either.
		if gone[b.shapes[e.src]] || gone[b.shapes[e.dst]] {
			gone[e.class] = true
		}
	}
	for _, c := range all {
		switch {
		case gone[c]:
			lower(c, opacityGone)
		case dim[c], v.Focus != nil && !focus[c]:
			lower(c, opacityDim)
		}
	}
	return opacity
}

// sceneView writes one click's opacities into a d2 SVG.
func sceneView(svg string, v *doc.SceneView) (string, error) {
	shapes, edges := d2Parts(svg)
	b := d2Board{shapes, edges, v}
	for _, id := range v.Own {
		if _, err := b.classes(id); err != nil {
			return "", err
		}
	}
	opacity := b.opacities()
	return d2ClassRe.ReplaceAllStringFunc(svg, func(g string) string {
		c := d2ClassRe.FindStringSubmatch(g)[1]
		if o, ok := opacity[c]; ok {
			return g + ` opacity="` + strconv.FormatFloat(o, 'f', -1, 64) + `"`
		}
		return g
	}), nil
}
