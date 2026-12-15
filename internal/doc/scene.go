package doc

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/carlosprados/mdbrand/internal/mdtext"
	"gopkg.in/yaml.v3"
)

// scene is the body of mdlive's ```scene block: a D2 diagram, inline or in
// a file, and the steps a talk clicks through. The PDF is the scene at rest,
// so only the diagram is read; the steps and the animation's speed are
// mdlive's, and are not checked here beyond being there. A key mdlive adds
// stops the build until it is listed: v0.4.12's speed did.
type scene struct {
	D2      string    `yaml:"d2"`
	Diagram string    `yaml:"diagram"`
	Steps   yaml.Node `yaml:"steps"`
	Speed   yaml.Node `yaml:"speed"`
}

// sceneSource writes or finds the D2 a scene draws. A block printed as its
// YAML, "steps:" and all, at exit 0, until mdbrand read it.
func sceneSource(content []string, line int, path, srcDir, baseDir string, idx int) (src, dir string, fenced bool, err error) {
	var s scene
	dec := yaml.NewDecoder(bytes.NewReader([]byte(strings.Join(content, "\n"))))
	dec.KnownFields(true)
	if err := dec.Decode(&s); err != nil {
		return "", "", false, fmt.Errorf("%s line %d: the scene is not mdlive's YAML (d2: or diagram:, and steps:): %w", path, line, err)
	}
	switch {
	case s.D2 != "" && s.Diagram != "":
		return "", "", false, fmt.Errorf("%s line %d: the scene has both d2: and diagram:; keep one", path, line)
	case s.Diagram != "":
		p := s.Diagram
		if !filepath.IsAbs(p) {
			p = filepath.Join(baseDir, p)
		}
		if _, err := os.Stat(p); err != nil {
			return "", "", false, fmt.Errorf("%s line %d: the scene's diagram: %s is not there", path, line, s.Diagram)
		}
		return p, filepath.Dir(p), false, nil
	case strings.TrimSpace(s.D2) != "":
		src = filepath.Join(srcDir, fmt.Sprintf("fig%02d.d2", idx))
		if err := os.WriteFile(src, []byte(s.D2), 0o644); err != nil {
			return "", "", false, err
		}
		return src, baseDir, true, nil
	}
	return "", "", false, fmt.Errorf("%s line %d: the scene draws nothing: give it d2: | and the diagram, or diagram: path.d2", path, line)
}

// terminalFence is the opening line of mdlive's ```terminal block with its
// info string dropped, or "". pandoc read `terminal title="demo"` as no
// fence at all and printed the session as a paragraph, exit 0; a plain
// listing is what a page holds of a session replayed click by click.
func terminalFence(line string) string {
	trimmed := strings.TrimLeft(line, " ")
	fence := mdtext.Fence(trimmed)
	if fence == "" || len(line)-len(trimmed) > 3 {
		return ""
	}
	info := strings.Fields(trimmed[len(fence):])
	if len(info) == 0 || info[0] != "terminal" {
		return ""
	}
	return line[:len(line)-len(trimmed)] + fence
}
