package doc

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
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
func sceneSource(content []string, line int, path, srcDir, baseDir string, idx int) (src, dir string, fenced bool, views []SceneView, err error) {
	var s scene
	dec := yaml.NewDecoder(bytes.NewReader([]byte(strings.Join(content, "\n"))))
	dec.KnownFields(true)
	if err := dec.Decode(&s); err != nil {
		return "", "", false, nil, fmt.Errorf("%s line %d: the scene is not mdlive's YAML (d2: or diagram:, and steps:): %w", path, line, err)
	}
	if views, err = s.views(); err != nil {
		return "", "", false, nil, fmt.Errorf("%s line %d: the scene's steps: %w", path, line, err)
	}
	src, dir, fenced, err = s.source(line, path, srcDir, baseDir, idx)
	return src, dir, fenced, views, err
}

func (s scene) source(line int, path, srcDir, baseDir string, idx int) (src, dir string, fenced bool, err error) {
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

// SceneView is what one click of a scene leaves on screen, as mdlive's
// scene.js folds it: what show: has not yet shown or hide: took away is
// gone, a shape's state holds until changed, the board and at: hold; dim:,
// focus:, highlight: and say: belong to the step alone. Names are d2's ids, "a -> b" for a
// connection. The first view is the scene before any click.
type SceneView struct {
	Board  string
	Gone   []string
	Dim    []string
	Focus  []string          // nil: no focus, everything at full strength
	States map[string]string // down, degraded, off or ok
	Lit    []string          // highlight: drawn in the accent
	At     string            // the state machine's token, ringed
	Say    string
	// Own are the names the step itself writes, checked against its board;
	// one inherited from a step on another board may not be there, as on
	// mdlive's page, where it changes nothing.
	Own []string
	// Marked is every shape any step puts down or at: the room their marks
	// take is kept on every click, so the diagram does not move.
	Marked []string
	// Step is the click, from 1; 0 is the scene before any.
	Step int
}

// names is mdlive's "a name or a list of names".
type names []string

func (n *names) UnmarshalYAML(v *yaml.Node) error {
	if v.Kind == yaml.ScalarNode {
		*n = names{v.Value}
		return nil
	}
	var l []string
	if err := v.Decode(&l); err != nil {
		return fmt.Errorf("line %d: a name or a list of names", v.Line)
	}
	*n = l
	return nil
}

type scenePacket struct {
	From string `yaml:"from"`
	To   string `yaml:"to"`
	Path names  `yaml:"path"`
}

type packets []scenePacket

func (p *packets) UnmarshalYAML(v *yaml.Node) error {
	if v.Kind == yaml.MappingNode {
		var one scenePacket
		if err := v.Decode(&one); err != nil {
			return err
		}
		*p = packets{one}
		return nil
	}
	var l []scenePacket
	if err := v.Decode(&l); err != nil {
		return err
	}
	*p = l
	return nil
}

// sceneStep holds the keys a printed step shows; the rest (log, badge,
// count, repeat, speed…) move or grow on a screen, and mdlive checks
// them. zoom is left out on purpose: a close-up would set each slide's
// labels at another size, and the page prints the whole diagram.
type sceneStep struct {
	Show   names             `yaml:"show"`
	Hide   names             `yaml:"hide"`
	Dim    names             `yaml:"dim"`
	Focus  names             `yaml:"focus"`
	State  map[string]string `yaml:"state"`
	Board  string            `yaml:"board"`
	Say    string            `yaml:"say"`
	Packet packets           `yaml:"packet"`
	Lit    names             `yaml:"highlight"`
	At     string            `yaml:"at"`
}

func (s scene) views() ([]SceneView, error) {
	if s.Steps.Kind == 0 {
		return nil, nil
	}
	var steps []sceneStep
	if err := s.Steps.Decode(&steps); err != nil {
		return nil, err
	}
	gone, marked := sceneWide(steps)
	states := map[string]string{}
	board, at := "", ""
	views := []SceneView{{Gone: sortedKeys(gone), States: map[string]string{}}}
	for n, st := range steps {
		if st.Board != "" {
			board = st.Board
			if board == "root" {
				board = ""
			}
		}
		for _, id := range st.Show {
			delete(gone, id)
		}
		for _, id := range st.Hide {
			gone[id] = true
		}
		for id, v := range st.State {
			// ok on a shape in a state takes it back to plain, as mdlive's
			// state() does; on a plain one it paints it ok.
			if v == "ok" && states[id] != "" {
				delete(states, id)
				continue
			}
			states[id] = v
		}
		if st.At != "" {
			at = st.At
		}
		v := SceneView{Board: board, Gone: sortedKeys(gone), Dim: st.Dim, Lit: st.Lit, At: at, Say: st.Say, States: map[string]string{}, Step: n + 1}
		v.Own = slices.Concat(st.Show, st.Hide, st.Dim, st.Lit)
		if st.At != "" {
			v.Own = append(v.Own, st.At)
		}
		for id := range st.State {
			v.Own = append(v.Own, id)
		}
		for id, s := range states {
			v.States[id] = s
		}
		if len(st.Focus) > 0 && st.Focus[0] != "none" && st.Focus[0] != "all" {
			v.Focus = append(v.Focus, st.Focus...)
			for _, p := range st.Packet {
				v.Focus = append(v.Focus, p.Path...)
				if p.From != "" {
					v.Focus = append(v.Focus, p.From, p.To)
				}
			}
		}
		views = append(views, v)
	}
	for i := range views {
		views[i].Marked = sortedKeys(marked)
	}
	return views, nil
}

// sceneWide is what holds before the first click, everything a later step
// shows being gone, and every shape a cross or a ring marks at some step.
func sceneWide(steps []sceneStep) (gone, marked map[string]bool) {
	gone, marked = map[string]bool{}, map[string]bool{}
	for _, st := range steps {
		for _, id := range st.Show {
			gone[id] = true
		}
		for id, s := range st.State {
			if s == "down" {
				marked[id] = true
			}
		}
		if st.At != "" {
			marked[st.At] = true
		}
	}
	return gone, marked
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}
