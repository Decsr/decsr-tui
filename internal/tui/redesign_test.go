package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestRedesignBreakpointsRenderClean(t *testing.T) {
	sizes := []struct {
		name string
		w, h int
		dock bool
		arr  arrangement
	}{
		{"wide-120x32", 120, 32, false, arrSide},
		{"std-80x24", 80, 24, false, arrSide},
		{"stacked-60x24", 60, 24, false, arrStacked},
		{"dock-60x24", 60, 24, true, arrStacked},
		{"single-50x20", 50, 20, false, arrSingle},
	}
	for _, tc := range sizes {
		t.Run(tc.name, func(t *testing.T) {
			m := newTestModelOpts(t, fakeAgent(), Options{Dock: tc.dock})
			writeFile(t, m.repo.Dir, "a.txt", "line1\nchanged\n")
			press(m, "R")
			pump(m, agentTickMsg{})
			resize(m, tc.w, tc.h)
			if got := m.layout().arr; got != tc.arr {
				t.Fatalf("arr = %v, want %v", got, tc.arr)
			}
			checkView(t, m, tc.w, tc.h)
		})
	}
}

func TestLeftRightAndTabFocusToggle(t *testing.T) {
	m := newTestModel(t, nil)
	writeFile(t, m.repo.Dir, "dir/one.go", "package d\n")
	press(m, "R", "1")
	drain(m, m.ensureExplorer())
	m.syncLists()
	resize(m, 100, 30)

	// Cursor starts on expanded directory "dir/" in Explorer. Pressing left collapses it.
	if path, isDir, ok := m.selExplorer(); !ok || !isDir || path != "dir" {
		t.Fatalf("expected dir/ selected, got path=%q isDir=%v ok=%v", path, isDir, ok)
	}
	press(m, "left")
	if !m.explorer.collapsed["dir"] || m.mainFocus {
		t.Fatalf("left should collapse dir/: collapsed=%v mainFocus=%v", m.explorer.collapsed["dir"], m.mainFocus)
	}
	// Right expands collapsed directory first.
	press(m, "right")
	if m.explorer.collapsed["dir"] || m.mainFocus {
		t.Fatalf("right should expand dir/: collapsed=%v mainFocus=%v", m.explorer.collapsed["dir"], m.mainFocus)
	}
	// Left on a file (not collapsible) moves focus to Left Preview.
	press(m, "j", "left")
	if !m.mainFocus {
		t.Fatal("left on file should move focus to Left Preview pane")
	}
	// Right from Left Preview returns focus to Right Sidebar.
	press(m, "right")
	if m.mainFocus {
		t.Fatal("right from Left Preview should return focus to Right Sidebar")
	}
}

func TestInlineFilterLiveKeepAndClear(t *testing.T) {
	m := newTestModel(t, nil)
	writeFile(t, m.repo.Dir, "alpha.go", "package a\n")
	writeFile(t, m.repo.Dir, "beta.go", "package b\n")
	press(m, "R", "3")
	resize(m, 100, 30)

	press(m, "/")
	if !m.filtering {
		t.Fatal("/ should enter inline filter mode without popup")
	}
	if m.popup != nil {
		t.Fatal("inline filter must not open a blocking popup")
	}
	typeText(m, "beta")
	its := m.items(pSCM, 40)
	if len(its) != 1 || !strings.Contains(its[0].plain, "beta.go") {
		t.Fatalf("live filter expected [beta.go], got %+v", its)
	}
	if !strings.Contains(plain(m), "/ beta") {
		t.Fatalf("panel should render inline filter bar:\n%s", plain(m))
	}

	press(m, "enter")
	if m.filtering || m.scm.list.filter != "beta" {
		t.Fatalf("enter should keep filter: filtering=%v filter=%q", m.filtering, m.scm.list.filter)
	}

	press(m, "esc")
	if m.scm.list.filter != "" {
		t.Fatalf("esc should clear filter, got %q", m.scm.list.filter)
	}
}

func TestFuzzyCommandPalette(t *testing.T) {
	if sc, ok := fuzzyMatch("agt", "Open Agents (Live Sessions)"); !ok || sc <= 0 {
		t.Fatalf("expected fuzzyMatch hit, ok=%v sc=%d", ok, sc)
	}
	if _, ok := fuzzyMatch("zzz", "Open Agents (Live Sessions)"); ok {
		t.Fatal("unexpected fuzzy match for zzz")
	}

	m := workspaceModel(t)
	resize(m, 100, 30)
	press(m, "ctrl+p")
	if m.popup == nil || m.popup.kind != pkPalette {
		t.Fatalf("ctrl+p did not open palette: %+v", m.popup)
	}
	typeText(m, "Open Agents")
	if len(m.popup.filtered) == 0 || !strings.Contains(m.popup.filtered[0].label, "Agents") {
		t.Fatalf("palette top result mismatch: %+v", m.popup.filtered)
	}
	if box := ansi.Strip(m.View()); !strings.Contains(box, "Command Palette") {
		t.Fatalf("palette title missing from view")
	}
	press(m, "enter")
	if m.popup != nil || m.activity != actAgents {
		t.Fatalf("executing palette command should close popup and switch to Agents: popup=%v act=%v", m.popup != nil, m.activity)
	}

	press(m, ":")
	if m.popup == nil || m.popup.kind != pkPalette {
		t.Fatalf(": should open palette")
	}
	press(m, "esc")
	if m.popup != nil {
		t.Fatal("esc should close palette")
	}
}

func TestMouseHoverScrollMainPane(t *testing.T) {
	m := newTestModel(t, nil)
	var big strings.Builder
	for i := 0; i < 60; i++ {
		big.WriteString("line content\n")
	}
	writeFile(t, m.repo.Dir, "long.txt", big.String())
	press(m, "R", "3")
	m.selectSCMChild(pFiles, "long.txt")
	resize(m, 100, 20)
	m.syncMain()

	mainR := m.layout().main
	pump(m, tea.MouseMsg{X: mainR.x + 4, Y: 1 + mainR.y + 3, Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown})
	if m.main.scroll == 0 {
		t.Fatal("mouse wheel over left preview pane should scroll it")
	}
	if m.mainFocus {
		t.Fatal("hover-scroll should not steal focus from the right sidebar")
	}
}
