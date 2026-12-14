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
			for a := activityView(0); a < numActivities; a++ {
				name := fmt.Sprintf("%s %dx%d act %d", theme, sz[0], sz[1], a)
				resize(m, sz[0], sz[1])
				pump(m, keyMsgFromString(fmt.Sprint(int(a)+1)))
				if a == actSearch {
					press(m, "esc")
				}
				ls := checkView(t, m, sz[0], sz[1])
				if strings.Contains(ansi.Strip(ls[0]), "…") {
					t.Fatalf("%s: the header is cut: %q", name, ansi.Strip(ls[0]))
				}
				if foot := strings.TrimRight(ansi.Strip(ls[len(ls)-1]), " "); !strings.HasSuffix(foot, "help") {
					t.Fatalf("%s: the footer lacks its anchor: %q", name, foot)
				}
			}
		}
	}
}

func TestPanelTitlesAndCounts(t *testing.T) {
	m := workspaceModel(t)
	resize(m, 100, 30)
	press(m, "3")
	if v := plain(m); !strings.Contains(v, "SOURCE CONTROL · 1") || !strings.Contains(v, "CHANGES (1)") {
		t.Fatalf("missing Source Control count in\n%s", v)
	}
	c := newTestModel(t, fakeAgent())
	resize(c, 100, 30)
	press(c, "3")
	if v := plain(c); !strings.Contains(v, "working tree clean") {
		t.Fatalf("missing clean empty state in\n%s", v)
	}
	press(m, "5")
	if v := plain(m); !strings.Contains(v, "Sessions · follow") {
		t.Fatalf("missing Sessions · follow in\n%s", v)
	}
}

func TestScreenModes(t *testing.T) {
	m := workspaceModel(t)
	resize(m, 120, 40)
	press(m, "+")
	if m.mode != modeHalf || m.layout().panels[0].w != 58 {
		t.Fatalf("mode %v, panel width %d", m.mode, m.layout().panels[0].w)
	}
	press(m, "+")
	if m.mode != modeFull || m.layout().main.w != 0 {
		t.Fatalf("mode %v, main width %d", m.mode, m.layout().main.w)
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
	if m.main.stg == nil || len(lay.panels) != 1 || lay.main.w != 59 || lay.main.h != 38 {
		t.Fatalf("staging in half mode: stg=%v panels=%d main=%+v", m.main.stg != nil, len(lay.panels), lay.main)
	}
	press(m, "esc")
	if m.main.stg != nil || m.mode != modeHalf {
		t.Fatalf("staging %v, mode %v", m.main.stg != nil, m.mode)
	}

	press(m, "ctrl+p", "+")
	if m.mode != modeHalf {
		t.Fatalf("mode changed under palette popup: %v", m.mode)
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

func TestMouseActivityBarAndRightSidebar(t *testing.T) {
	m := workspaceModel(t)
	resize(m, 100, 24)
	press(m, "3")

	// Click Explorer icon (index 0) on far-right Activity Bar.
	bar := m.layout().actBar
	pump(m, tea.MouseMsg{X: bar.x + 1, Y: 1 + bar.y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	if m.activity != actExplorer {
		t.Fatalf("click far-right Activity Bar Explorer: activity=%v", m.activity)
	}

	// Narrow stacked mode: click Activity icon on row 0 top bar.
	resize(m, 65, 24)
	hb := narrowActivityBounds(m.w, m.icons())[actAgents]
	pump(m, tea.MouseMsg{X: (hb.start + hb.end) / 2, Y: 0, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	if m.activity != actAgents {
		t.Fatalf("click narrow top bar Agents: activity=%v", m.activity)
	}

	// Click Left Preview pane to focus it.
	resize(m, 100, 24)
	mainR := m.layout().main
	pump(m, tea.MouseMsg{X: mainR.x + 2, Y: 1 + mainR.y + 2, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	if !m.mainFocus {
		t.Fatal("clicking Left Preview pane should focus it")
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
	if l := ansi.Strip(ls[8-2]); !strings.Contains(l, "╰") {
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
	resize(m, 90, 24)
	press(m, "3")
	v := ansi.Strip(m.View())
	if !strings.Contains(v, "[G]") {
		t.Fatalf("wide activity bar lacks ASCII bracket marker [G]:\n%s", v)
	}
	resize(m, 65, 24)
	head := ansi.Strip(strings.Split(m.View(), "\n")[0])
	if !strings.Contains(head, "[3 G]") {
		t.Fatalf("narrow top bar lacks ASCII bracket marker [3 G]: %q", head)
	}
}
