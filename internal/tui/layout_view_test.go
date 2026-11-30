package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"github.com/Decsr/decsr-tui/internal/config"
	"github.com/Decsr/decsr-tui/internal/ui"
)

var matrix = [][2]int{{200, 50}, {120, 40}, {100, 30}, {80, 24}, {70, 45}, {60, 20}, {45, 18}, {30, 10}}

// workspaceModel is a model with three commits, one changed file and a
// live agent session.
func workspaceModel(t *testing.T) *Model {
	t.Helper()
	m := newTestModel(t, fakeAgent())
	commitFile(t, m, "b.txt", "b1\nb2\n", "second")
	commitFile(t, m, "c.txt", "c1\nc2\n", "third")
	writeFile(t, m.repo.Dir, "a.txt", strings.Replace(lines(10), "line3", "changed", 1))
	press(m, "R")
	pump(m, agentTickMsg{})
	return m
}

func resize(m *Model, w, h int) { pump(m, tea.WindowSizeMsg{Width: w, Height: h}) }

// checkView fails unless the view is exactly h lines of at most w cells.
func checkView(t *testing.T, m *Model, w, h int) []string {
	t.Helper()
	ls := strings.Split(m.View(), "\n")
	if len(ls) != h {
		t.Fatalf("%dx%d: %d lines", w, h, len(ls))
	}
	for i, l := range ls {
		if ansi.StringWidth(l) > w {
			t.Fatalf("%dx%d: line %d is %d cells: %q", w, h, i, ansi.StringWidth(l), ansi.Strip(l))
		}
	}
	return ls
}

func TestWorkspaceFitsEverySize(t *testing.T) {
	for _, theme := range []string{ui.ThemeDark, ui.ThemeLight} {
		useTheme(t, theme)
		m := workspaceModel(t)
		for _, sz := range matrix {
			for p := panelID(0); p < numPanels; p++ {
				f := pk(p)
				name := fmt.Sprintf("%s %dx%d focus %s", theme, sz[0], sz[1], f)
				resize(m, sz[0], sz[1])
				press(m, f)
				ls := checkView(t, m, sz[0], sz[1])
				if strings.Contains(ansi.Strip(ls[0]), "…") {
					t.Fatalf("%s: the header is cut: %q", name, ansi.Strip(ls[0]))
				}
				if foot := strings.TrimRight(ansi.Strip(ls[len(ls)-1]), " "); !strings.HasSuffix(foot, "help") {
					t.Fatalf("%s: the footer lacks its anchor: %q", name, foot)
				}
				lay := m.layout()
				if lay.side != sideStrip && len(lay.panels) > 0 {
					v := plain(m)
					for i, n := range panelNames {
						if !strings.Contains(v, fmt.Sprintf("%d %s", i+1, n)) {
							t.Fatalf("%s: panel %d %s missing:\n%s", name, i+1, n, v)
						}
					}
					continue
				}
				strip := ansi.Strip(ls[2+lay.strip.y])
				for i := range panelNames {
					if !strings.Contains(strip, fmt.Sprint(i+1)) {
						t.Fatalf("%s: strip lacks %d: %q", name, i+1, strip)
					}
				}
				want := fmt.Sprintf("%d %s", int(m.focus)+1, panelNames[m.focus])
				if !strings.Contains(strip, want) {
					t.Fatalf("%s: strip lacks %q: %q", name, want, strip)
				}
			}
		}
	}
}

func TestTitleRows(t *testing.T) {
	m := workspaceModel(t)
	resize(m, 80, 24)
	v := plain(m)
	for _, want := range []string{pn(pBranches) + " · main", pn(pCommits) + " · " + m.commits.commits[0].Short, pn(pStash) + " · 0", pn(pAgent) + " · ● live"} {
		if !strings.Contains(v, want) {
			t.Fatalf("missing %q in\n%s", want, v)
		}
	}
	press(m, pk(pBranches))
	if v := plain(m); !strings.Contains(v, pn(pFiles)+" · 1") {
		t.Fatalf("missing the file count in\n%s", v)
	}
	c := newTestModel(t, fakeAgent())
	resize(c, 80, 24)
	press(c, pk(pBranches))
	if v := plain(c); !strings.Contains(v, pn(pFiles)+" · clean") {
		t.Fatalf("missing clean in\n%s", v)
	}
}

func TestScreenModes(t *testing.T) {
	m := workspaceModel(t)
	press(m, "+")
	if m.mode != modeHalf || m.layout().panels[0].w != 60 {
		t.Fatalf("mode %v, panel width %d", m.mode, m.layout().panels[0].w)
	}
	press(m, "+")
	if m.mode != modeFull || m.layout().main.w != 0 {
		t.Fatalf("mode %v, main width %d", m.mode, m.layout().main.w)
	}
	if !strings.Contains(plain(m), pn(pBranches)) {
		t.Fatal("full mode lost the title rows")
	}
	press(m, "+")
	if m.mode != modeNormal {
		t.Fatalf("mode %v, want normal", m.mode)
	}
	press(m, "_")
	if m.mode != modeFull {
		t.Fatalf("mode %v, want full", m.mode)
	}

	press(m, "+", "+") // normal, then half
	press(m, pk(pFiles), "enter")
	lay := m.layout()
	if m.main.stg == nil || lay.strip.h != 1 || len(lay.panels) != 0 || lay.main.h != 35 {
		t.Fatalf("staging in half mode: stg=%v strip=%+v panels=%d main=%+v", m.main.stg != nil, lay.strip, len(lay.panels), lay.main)
	}
	press(m, "esc")
	if m.main.stg != nil || m.mode != modeHalf {
		t.Fatalf("staging %v, mode %v", m.main.stg != nil, m.mode)
	}

	press(m, "/", "+")
	if m.mode != modeHalf {
		t.Fatalf("mode changed under a popup: %v", m.mode)
	}
	press(m, "esc")
}

func TestTooSmall(t *testing.T) {
	m := workspaceModel(t)
	check := func(label string, sz [2]int) {
		t.Helper()
		want := fmt.Sprintf("Terminal too small: %d x %d (need 30 x 8)", sz[0], sz[1])
		if got := strings.Join(strings.Fields(plain(m)), " "); !strings.Contains(got, want) {
			t.Fatalf("%s %v: %q", label, sz, got)
		}
		checkView(t, m, sz[0], sz[1])
	}
	sizes := [][2]int{{29, 7}, {30, 7}, {29, 8}}
	for _, sz := range sizes {
		resize(m, sz[0], sz[1])
		check("screen", sz)
	}
	resize(m, 80, 24)
	press(m, "?")
	for _, sz := range sizes {
		resize(m, sz[0], sz[1])
		check("popup", sz)
		resize(m, 80, 24)
		if !strings.Contains(plain(m), "Keybindings") {
			t.Fatal("the help popup did not come back")
		}
	}
	press(m, "esc")
	resize(m, 30, 8)
	if strings.Contains(plain(m), "Terminal too small") {
		t.Fatal("30 x 8 is big enough")
	}
}

func TestMouseOnCollapsedPanels(t *testing.T) {
	m := workspaceModel(t)
	resize(m, 80, 24)
	press(m, pk(pFiles))
	wheel := tea.MouseMsg{X: 5, Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown}
	click := tea.MouseMsg{X: 5, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft}
	row := 0
	for _, pr := range m.layout().panels {
		if pr.id == pCommits {
			row = pr.y
		}
	}
	wheel.Y, click.Y = 2+row, 2+row
	cur := m.commits.list.cur
	pump(m, wheel)
	if m.focus != pFiles || m.commits.list.cur != cur {
		t.Fatalf("a wheel on a title row acted: focus %v cur %d", m.focus, m.commits.list.cur)
	}
	pump(m, click)
	if m.focus != pCommits {
		t.Fatalf("focus %v, want Commits", m.focus)
	}

	s := workspaceModel(t)
	writeFile(t, s.repo.Dir, "n1.txt", "x\n")
	writeFile(t, s.repo.Dir, "n2.txt", "x\n")
	press(s, "R")
	resize(s, 30, 10)
	press(s, pk(pFiles), "j", "j", "j")
	last := len(s.files.files) - 1
	if last < 2 || s.files.list.cur != last {
		t.Fatalf("files %d, cursor %d", len(s.files.files), s.files.list.cur)
	}
	s.View() // lays out the panel window the mouse reads
	for _, b := range []tea.MouseButton{tea.MouseButtonLeft, tea.MouseButtonWheelDown} {
		pump(s, tea.MouseMsg{X: 5, Y: 2, Action: tea.MouseActionPress, Button: b})
		if s.focus != pFiles || s.files.list.cur != last {
			t.Fatalf("strip, button %v: focus %v cur %d", b, s.focus, s.files.list.cur)
		}
	}
	pump(s, tea.MouseMsg{X: 5, Y: 3, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	if s.focus != pFiles || s.files.list.cur != last {
		t.Fatalf("top border: focus %v cur %d", s.focus, s.files.list.cur)
	}
	pump(s, tea.MouseMsg{X: 5, Y: 4, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	if s.files.list.cur != 0 {
		t.Fatalf("first content row: cur %d, want 0", s.files.list.cur)
	}
}

func TestStagingKeepsBottomBorder(t *testing.T) {
	m := workspaceModel(t)
	press(m, pk(pFiles), "enter")
	resize(m, 30, 8)
	if m.main.stg == nil {
		t.Fatal("staging view closed")
	}
	ls := checkView(t, m, 30, 8)
	if l := ansi.Strip(ls[8-3]); !strings.Contains(l, "╰") {
		t.Fatalf("no bottom border: %q", l)
	}
}

func TestCustomKeyBeforeScreenMode(t *testing.T) {
	cfg := config.Default()
	cfg.CustomCommands = []config.Custom{{Key: "+", Context: "files", Description: "hi", Command: "echo hi", Output: "log"}}
	m := newTestModelOpts(t, nil, Options{Config: cfg})
	writeFile(t, m.repo.Dir, "a.txt", strings.Replace(lines(10), "line3", "changed", 1))
	press(m, "R", pk(pFiles), "+")
	if m.mode != modeNormal || !strings.Contains(strings.Join(m.log.last(5), "\n"), "echo hi") {
		t.Fatalf("custom command did not run: mode %v, log %q", m.mode, m.log.last(5))
	}
	press(m, "enter", "+")
	if m.main.stg == nil || m.mode != modeHalf {
		t.Fatalf("staging %v, mode %v", m.main.stg != nil, m.mode)
	}
	press(m, "esc", pk(pBranches), "+")
	if m.mode != modeFull {
		t.Fatalf("mode %v on Branches, want full", m.mode)
	}
}

func TestResizeKeepsModalUsable(t *testing.T) {
	open := map[string]struct {
		keys []string
		is   func(*Model) bool
	}{
		"staging":      {[]string{pk(pFiles), "enter"}, func(m *Model) bool { return m.main.stg != nil }},
		"todo":         {[]string{pk(pCommits), "i"}, func(m *Model) bool { return m.todo != nil }},
		"help":         {[]string{"?"}, func(m *Model) bool { return m.popup != nil }},
		"branch drill": {[]string{pk(pBranches), "enter"}, func(m *Model) bool { return m.branches.drill != nil }},
		"branch drill files": {[]string{pk(pBranches), "enter", "enter"}, func(m *Model) bool {
			return m.branches.drill != nil && m.branches.drill.sub != nil
		}},
	}
	for name, o := range open {
		t.Run(name, func(t *testing.T) {
			m := workspaceModel(t)
			press(m, o.keys...)
			if !o.is(m) {
				t.Fatal("did not open")
			}
			for _, sz := range append([][2]int{{29, 7}}, matrix...) {
				resize(m, sz[0], sz[1])
				checkView(t, m, sz[0], sz[1])
				if !o.is(m) {
					t.Fatalf("closed at %v", sz)
				}
			}
		})
	}
}

func TestStripWithoutColour(t *testing.T) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.Ascii)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })
	m := workspaceModel(t)
	resize(m, 30, 10)
	press(m, pk(pFiles))
	if l := ansi.Strip(strings.Split(m.View(), "\n")[2]); !strings.Contains(l, "["+pn(pFiles)+"]") {
		t.Fatalf("strip: %q", l)
	}
}

func TestLongBranchInTitleRow(t *testing.T) {
	m := workspaceModel(t)
	name := strings.Repeat("b", 60)
	gitIn(t, m.repo.Dir, "checkout", "-q", "-b", name)
	press(m, "R")
	resize(m, 80, 24)
	press(m, pk(pFiles))
	ls := checkView(t, m, 80, 24)
	found := false
	for _, l := range ls {
		if p := ansi.Strip(l); strings.Contains(p, pn(pBranches)) {
			found = true
			if !strings.Contains(p, "…") {
				t.Fatalf("branch title row not cut: %q", p)
			}
		}
	}
	if !found {
		t.Fatal("no Branches title row")
	}
}
