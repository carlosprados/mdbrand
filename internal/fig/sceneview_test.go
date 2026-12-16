package fig

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/carlosprados/mdbrand/internal/doc"
)

func g(id string) string { return `<g class="` + base64.StdEncoding.EncodeToString([]byte(id)) + `">` }

// A gone shape takes its connections with it; a faded one keeps them; an
// inherited name missing from the board changes nothing, while one the
// step writes itself stops naming it.
func TestSceneView(t *testing.T) {
	svg := g("a") + g("b") + g("c") + g("(a -&gt; b)[0]") + g("(b -&gt; c)[0]")
	out, err := sceneView(svg, &doc.SceneView{Gone: []string{"c", "old"}, States: map[string]string{"a": "off"}}, sceneInkOf(nil))
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]string{"a": `opacity="0.2"`, "c": `opacity="0"`, "(b -&gt; c)[0]": `opacity="0"`} {
		if !strings.Contains(out, strings.TrimSuffix(g(id), ">")+" "+want+">") {
			t.Errorf("%s: want %s in %s", id, want, out)
		}
	}
	if strings.Contains(out, strings.TrimSuffix(g("b"), ">")+" opacity") || strings.Contains(out, strings.TrimSuffix(g("(a -&gt; b)[0]"), ">")+" opacity") {
		t.Errorf("b or a -> b faded: %s", out)
	}
	focused, err := sceneView(svg, &doc.SceneView{Focus: []string{"a", "b"}}, sceneInkOf(nil))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(focused, strings.TrimSuffix(g("(a -&gt; b)[0]"), ">")+" opacity") || !strings.Contains(focused, strings.TrimSuffix(g("c"), ">")+` opacity="0.18"`) {
		t.Errorf("focus: %s", focused)
	}
	_, err = sceneView(svg, &doc.SceneView{Step: 2, Own: []string{"x"}}, sceneInkOf(nil))
	if err == nil || !strings.Contains(err.Error(), `step 2: the scene's diagram has no shape "x"`) {
		t.Errorf("own name: %v", err)
	}
}

// A path's box reads H and V as one coordinate each: d2's cylinder.
func TestShapeBox(t *testing.T) {
	svg := `<g class="YQ=="><g class="shape" ><path d="M 150 24 C 150 0 195 0 200 0 C 205 0 250 0 250 24 V 94 C 250 118 205 118 200 118 C 195 118 150 118 150 94 V 24 Z" /></g></g>`
	x, y, w, h, ok := shapeBox(svg, "YQ==")
	if !ok || x != 150 || y != 0 || w != 100 || h != 118 {
		t.Errorf("box %v %v %v %v %v", x, y, w, h, ok)
	}
}

// The room grows d2's inner and outer boxes alike, side by side, and the outer size in
// proportion, so the sizing reads the same scale.
func TestPadSVG(t *testing.T) {
	svg := `<?xml version="1.0"?><svg xmlns="x" viewBox="0 0 400 200" width="200" height="100"><svg class="d2-1 d2-svg" width="400" height="200" viewBox="-9 -9 400 200"></svg></svg>`
	want := `<?xml version="1.0"?><svg xmlns="x" viewBox="0 0 410.00 220.00" width="205.00" height="110.00"><svg class="d2-1 d2-svg" width="410.00" height="220.00" viewBox="-9.00 -29.00 410.00 220.00"></svg></svg>`
	if got := padSVG(svg, [4]float64{0, 20, 10, 0}); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}
