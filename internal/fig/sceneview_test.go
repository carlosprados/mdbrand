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
	out, err := sceneView(svg, &doc.SceneView{Gone: []string{"c", "old"}, States: map[string]string{"a": "off"}})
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
	focused, err := sceneView(svg, &doc.SceneView{Focus: []string{"a", "b"}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(focused, strings.TrimSuffix(g("(a -&gt; b)[0]"), ">")+" opacity") || !strings.Contains(focused, strings.TrimSuffix(g("c"), ">")+` opacity="0.18"`) {
		t.Errorf("focus: %s", focused)
	}
	_, err = sceneView(svg, &doc.SceneView{Step: 2, Own: []string{"x"}})
	if err == nil || !strings.Contains(err.Error(), `step 2: the scene's diagram has no shape "x"`) {
		t.Errorf("own name: %v", err)
	}
}
