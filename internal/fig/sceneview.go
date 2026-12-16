package fig

import (
	"encoding/base64"
	"fmt"
	"html"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/carlosprados/mdbrand/internal/brand"
	"github.com/carlosprados/mdbrand/internal/doc"
)

// A deck prints a scene one slide per click, each the diagram as mdlive's
// page leaves it: what is not yet shown gone, a shape that is down or off
// faded, the rest faded where the step focuses. d2 names every shape and
// connection in its SVG by a class, the base64 of its id, so a view is a
// list of opacities on those groups, and of classes its CSS strokes. The
// opacities, strokes and marks are mdlive's own.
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

// sceneInk is the brand's colours for what a click marks, as #RRGGBB.
type sceneInk struct{ accent, ok, ko string }

// sceneInkOf takes mdlive's word colours: the accent, ok and ko, each
// darkened until it reads at 4.5:1 on white, as mdlive does on its ground.
func sceneInkOf(b *brand.Brand) sceneInk {
	accent, named := "1F6FEB", brand.DefaultNamed // the built-in bundle's primary
	if b != nil {
		accent, named = b.Colors.Accent, b.Colors.Named
	}
	word := func(hex string) string {
		if brand.Contrast(hex, "FFFFFF") < 4.5 {
			hex = brand.Darken(hex, 4.5)
		}
		return "#" + strings.TrimPrefix(hex, "#")
	}
	return sceneInk{accent: word(accent), ok: word(named["ok"]), ko: word(named["ko"])}
}

// sceneStyle is mdlive's CSS for a lit part and a shape's state, the
// classes renamed: d2 writes stroke-width inline, which only !important
// overrides.
const sceneStyle = `<style type="text/css"><![CDATA[
.mdbrand-lit .shape > :first-child, .mdbrand-lit path.connection { stroke: %[1]s !important; stroke-width: 4px !important; }
.mdbrand-s-down .shape > :first-child { stroke: %[3]s !important; stroke-dasharray: 8 5; stroke-width: 3px !important; }
.mdbrand-s-degraded .shape > :first-child { stroke: %[1]s !important; stroke-dasharray: 8 5; stroke-width: 3px !important; }
.mdbrand-s-ok .shape > :first-child { stroke: %[2]s !important; stroke-width: 4px !important; }
]]></style>`

// sceneView writes one click into a d2 SVG: opacities, the strokes of a
// lit part and of a state, a down shape's cross and the token's ring.
func sceneView(svg string, v *doc.SceneView, ink sceneInk) (string, error) {
	shapes, edges := d2Parts(svg)
	b := d2Board{shapes, edges, v}
	for _, id := range v.Own {
		if _, err := b.classes(id); err != nil {
			return "", err
		}
	}
	opacity := b.opacities()
	classes := b.marks()
	out := d2ClassRe.ReplaceAllStringFunc(svg, func(g string) string {
		c := d2ClassRe.FindStringSubmatch(g)[1]
		if extra := classes[c]; extra != "" {
			g = `<g class="` + c + " " + extra + `"`
		}
		if o, ok := opacity[c]; ok {
			return g + ` opacity="` + strconv.FormatFloat(o, 'f', -1, 64) + `"`
		}
		return g
	})
	if len(classes) > 0 || v.At != "" || slices.Contains(slices.Collect(maps.Values(v.States)), "down") {
		out = b.draw(out, svg, opacity, ink)
	}
	return padSVG(out, b.markRoom(svg)), nil
}

// markRoom is how far a cross or a ring on any shape the scene marks would
// reach past d2's drawing, side by side: left, top, right, bottom. d2's clip
// cut them at the edge. It is the scene's, not the click's, so every slide
// keeps the same room and the diagram neither jumps nor shrinks; a scene
// that marks nothing at an edge keeps its size.
func (b d2Board) markRoom(svg string) [4]float64 {
	var room [4]float64
	m := innerSVGRe.FindStringSubmatch(svg)
	if m == nil {
		return room
	}
	f := func(s string) float64 { v, _ := strconv.ParseFloat(s, 64); return v }
	ix, iy, iw, ih := f(m[6]), f(m[7]), f(m[8]), f(m[9])
	u := markUnit(svg)
	ring, cross := 6*u+1.5, 11*u
	for _, id := range b.v.Marked {
		c, ok := b.shapes[id]
		if !ok {
			continue
		}
		x, y, w, h, ok := shapeBox(svg, c)
		if !ok {
			continue
		}
		room[0] = max(room[0], ix-(x-ring))
		room[1] = max(room[1], iy-(y-max(ring, cross)))
		room[2] = max(room[2], x+w+max(ring, cross)-(ix+iw))
		room[3] = max(room[3], y+h+ring-(iy+ih))
	}
	return room
}

var (
	outerSVGRe = regexp.MustCompile(`(<svg[^>]*?viewBox=")0 0 ([0-9.]+) ([0-9.]+)("[^>]*?width=")([0-9.]+)(" height=")([0-9.]+)(")`)
	innerSVGRe = regexp.MustCompile(`(<svg class="d2-[^"]*" width=")([0-9.]+)(" height=")([0-9.]+)(" viewBox=")(-?[0-9.]+) (-?[0-9.]+) ([0-9.]+) ([0-9.]+)(")`)
)

// padSVG widens d2's drawing by room units, left, top, right and bottom.
// The outer width and height grow in proportion, so the sizing reads the
// same scale.
func padSVG(svg string, room [4]float64) string {
	if room == [4]float64{} {
		return svg
	}
	l, t, r, bt := room[0], room[1], room[2], room[3]
	o := outerSVGRe.FindStringSubmatchIndex(svg)
	i := innerSVGRe.FindStringSubmatchIndex(svg)
	if o == nil || i == nil {
		return svg
	}
	f := func(idx []int, k int) float64 { v, _ := strconv.ParseFloat(svg[idx[2*k]:idx[2*k+1]], 64); return v }
	vw, vh, ow, oh := f(o, 2), f(o, 3), f(o, 5), f(o, 7)
	iw, ih, ix, iy, ivw, ivh := f(i, 2), f(i, 4), f(i, 6), f(i, 7), f(i, 8), f(i, 9)
	dw, dh := l+r, t+bt
	inner := svg[i[2]:i[3]] + num(iw+dw) + svg[i[6]:i[7]] + num(ih+dh) + svg[i[10]:i[11]] +
		num(ix-l) + " " + num(iy-t) + " " + num(ivw+dw) + " " + num(ivh+dh) + svg[i[20]:i[21]]
	outer := svg[o[2]:o[3]] + "0 0 " + num(vw+dw) + " " + num(vh+dh) + svg[o[8]:o[9]] +
		num(ow*(vw+dw)/vw) + svg[o[12]:o[13]] + num(oh*(vh+dh)/vh) + svg[o[16]:o[17]]
	return svg[:o[0]] + outer + svg[o[1]:i[0]] + inner + svg[i[1]:]
}

// marks is the classes mdlive's CSS styles each part by: lit, or its state.
func (b d2Board) marks() map[string]string {
	out := map[string]string{}
	add := func(c, class string) {
		if out[c] != "" {
			out[c] += " "
		}
		out[c] += class
	}
	for c := range b.set(b.v.Lit) {
		add(c, "mdbrand-lit")
	}
	for id, s := range b.v.States {
		if s == "down" || s == "degraded" || s == "ok" {
			for c := range b.set([]string{id}) {
				add(c, "mdbrand-s-"+s)
			}
		}
	}
	return out
}

// draw adds the stylesheet, and the cross on each down shape and the ring
// round the token, at the end of d2's inner <svg>, over the parts. A shape
// that is gone, or not on this board, gets neither, as nothing marks it.
func (b d2Board) draw(out, orig string, opacity map[string]float64, ink sceneInk) string {
	var layer strings.Builder
	fmt.Fprintf(&layer, sceneStyle, ink.accent, ink.ok, ink.ko)
	// mdlive sizes its marks in screen pixels beside d2's 16-unit text;
	// mdbrand sets the text larger, so the marks grow with it.
	u := markUnit(orig)
	visible := func(id string) (float64, float64, float64, float64, bool) {
		c, ok := b.shapes[id]
		if !ok {
			return 0, 0, 0, 0, false
		}
		if o, set := opacity[c]; set && o == opacityGone {
			return 0, 0, 0, 0, false
		}
		return shapeBox(orig, c)
	}
	for _, id := range sortedNames(b.v.States) {
		if b.v.States[id] != "down" {
			continue
		}
		if x, y, w, _, ok := visible(id); ok {
			fmt.Fprintf(&layer, `<g transform="translate(%s %s) scale(%s)"><circle cx="0" cy="0" r="11" fill="%s"/>`+
				`<path d="M-3.5-3.5L3.5 3.5M3.5-3.5L-3.5 3.5" fill="none" stroke="#FFFFFF" stroke-width="2.6" stroke-linecap="round"/></g>`,
				num(x+w), num(y), num(u), ink.ko)
		}
	}
	if x, y, w, h, ok := visible(b.v.At); ok {
		p := 6 * u
		fmt.Fprintf(&layer, `<rect x="%s" y="%s" width="%s" height="%s" rx="%s" fill="none" stroke="%s" stroke-width="%s"/>`,
			num(x-p), num(y-p), num(w+2*p), num(h+2*p), num(8*u), ink.accent, num(3.0))
	}
	// d2 nests its drawing in a second <svg>: the layer closes it.
	end := strings.LastIndex(out, "</svg>")
	if end < 0 {
		return out
	}
	if inner := strings.LastIndex(out[:end], "</svg>"); inner >= 0 {
		end = inner
	}
	return out[:end] + layer.String() + out[end:]
}

var fontSizeRe = regexp.MustCompile(`font-size:([0-9.]+)px`)

// markUnit is the diagram's units to one of mdlive's pixels: its largest
// text over d2's default 16.
func markUnit(svg string) float64 {
	size := 16.0
	for _, m := range fontSizeRe.FindAllStringSubmatch(svg, -1) {
		if v, err := strconv.ParseFloat(m[1], 64); err == nil && v > size {
			size = v
		}
	}
	return size / 16
}

func num(f float64) string { return strconv.FormatFloat(f, 'f', 2, 64) }

func sortedNames(m map[string]string) []string {
	out := slices.Collect(maps.Keys(m))
	slices.Sort(out)
	return out
}

var (
	shapeHeadRe = regexp.MustCompile(`^<g class="[^"]*"[^>]*><g class="shape"\s*>\s*<(rect|path|ellipse|circle|polygon)\b([^>]*)>`)
	attrRe      = regexp.MustCompile(`\b(x|y|width|height|cx|cy|r|rx|ry|d|points)="([^"]*)"`)
	pathTokRe   = regexp.MustCompile(`[A-Za-z]|-?(?:\d+\.?\d*|\.\d+)(?:[eE][-+]?\d+)?`)
)

// shapeBox is the bounding box of a d2 shape's outline, its .shape's first
// child, as mdlive's getBBox reads it. d2 writes absolute coordinates.
func shapeBox(svg, class string) (x, y, w, h float64, ok bool) {
	i := strings.Index(svg, `<g class="`+class+`"`)
	if i < 0 {
		return 0, 0, 0, 0, false
	}
	m := shapeHeadRe.FindStringSubmatch(svg[i:])
	if m == nil {
		return 0, 0, 0, 0, false
	}
	a := map[string]string{}
	for _, kv := range attrRe.FindAllStringSubmatch(m[2], -1) {
		a[kv[1]] = kv[2]
	}
	f := func(k string) float64 { v, _ := strconv.ParseFloat(a[k], 64); return v }
	switch m[1] {
	case "rect":
		return f("x"), f("y"), f("width"), f("height"), true
	case "circle":
		return f("cx") - f("r"), f("cy") - f("r"), 2 * f("r"), 2 * f("r"), true
	case "ellipse":
		return f("cx") - f("rx"), f("cy") - f("ry"), 2 * f("rx"), 2 * f("ry"), true
	case "polygon":
		return pointsBox(strings.Fields(strings.ReplaceAll(a["points"], ",", " ")), nil)
	}
	return pointsBox(nil, pathTokRe.FindAllString(a["d"], -1))
}

// pointsBox bounds a list of x y numbers, or a path's absolute commands:
// H takes an x, V a y, A ends on its last two of seven, the rest on pairs.
func pointsBox(pairs, path []string) (x, y, w, h float64, ok bool) {
	minX, minY, maxX, maxY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	addX := func(v float64) { minX, maxX = math.Min(minX, v), math.Max(maxX, v) }
	addY := func(v float64) { minY, maxY = math.Min(minY, v), math.Max(maxY, v) }
	var nums []float64
	flush := func(cmd string) {
		switch cmd {
		case "H":
			for _, v := range nums {
				addX(v)
			}
		case "V":
			for _, v := range nums {
				addY(v)
			}
		case "A":
			for i := 6; i < len(nums); i += 7 {
				addX(nums[i-1])
				addY(nums[i])
			}
		default:
			for i := 1; i < len(nums); i += 2 {
				addX(nums[i-1])
				addY(nums[i])
			}
		}
		nums = nums[:0]
	}
	for _, t := range pairs {
		v, _ := strconv.ParseFloat(t, 64)
		nums = append(nums, v)
	}
	cmd := ""
	for _, t := range path {
		if v, err := strconv.ParseFloat(t, 64); err == nil {
			nums = append(nums, v)
			continue
		}
		flush(cmd)
		cmd = t
	}
	flush(cmd)
	if math.IsInf(minX, 0) || math.IsInf(minY, 0) {
		return 0, 0, 0, 0, false
	}
	return minX, minY, maxX - minX, maxY - minY, true
}
