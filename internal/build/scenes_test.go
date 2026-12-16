package build

import (
	"strings"
	"testing"

	"github.com/carlosprados/mdbrand/internal/doc"
)

// A deck's scene slide is written once per view, its heading's id kept on
// the first copy only; the view before any click is a slide only when a
// step shows something.
func TestExpandScenes(t *testing.T) {
	f := &doc.Fig{Kind: "d2", Placeholder: "@@MDBRAND_FIG_0@@", Index: 0, Scene: []doc.SceneView{{}, {Say: "one"}, {Say: "two"}}}
	body := "## Intro {#intro .x}\n\n@@MDBRAND_FIG_0@@\n\n## Next\n\ntext"
	out, figs, err := expandScenes(body, []*doc.Fig{f}, "d.md", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(figs) != 2 || figs[0].Caption != "one" || figs[1].View.Say != "two" {
		t.Fatalf("figs: %+v", figs)
	}
	want := "## Intro {#intro .x}\n\n@@MDBRAND_FIG_1@@\n\n## Intro {.x}\n\n@@MDBRAND_FIG_2@@\n\n## Next\n\ntext"
	if out != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
	f.Scene[0].Gone = []string{"c"}
	if _, figs, _ = expandScenes(body, []*doc.Fig{f}, "d.md", 1); len(figs) != 3 {
		t.Errorf("view before the first click: %d figs", len(figs))
	}
	two := "## S\n\n@@MDBRAND_FIG_0@@\n\n@@MDBRAND_FIG_1@@\n"
	g := *f
	g.Placeholder, g.Index = "@@MDBRAND_FIG_1@@", 1
	if _, _, err := expandScenes(two, []*doc.Fig{f, &g}, "d.md", 1); err == nil || !strings.Contains(err.Error(), "two scenes") {
		t.Errorf("two scenes: %v", err)
	}
}
