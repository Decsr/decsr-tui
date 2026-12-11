package tui

import (
	"testing"

	"github.com/Decsr/decsr-tui/internal/config"
	"github.com/Decsr/decsr-tui/internal/git"
)

func TestHelpPopupScrolls(t *testing.T) {
	m := newTestModel(t, nil)
	m.w, m.h = 80, 12
	press(m, "?")
	if m.popup == nil || m.popup.kind != pkHelp {
		t.Fatalf("expected help popup, got %+v", m.popup)
	}
	topView := m.popupBox(80, 12)
	press(m, "j", "j", "j")
	if m.popup.scroll != 3 {
		t.Fatalf("expected scroll 3, got %d", m.popup.scroll)
	}
	scrolledView := m.popupBox(80, 12)
	if scrolledView == topView {
		t.Fatal("expected help popup view to change after scrolling")
	}
}

func TestCtrlCQuitsFromPopup(t *testing.T) {
	m := newTestModel(t, nil)
	press(m, "B")
	if m.popup == nil {
		t.Fatal("expected popup open")
	}
	press(m, "ctrl+c")
	if !m.quit {
		t.Fatal("expected ctrl+c to quit even when a popup is open")
	}
}

func TestNavLeftClosesDrillWithoutMainFocus(t *testing.T) {
	m := newTestModel(t, nil)
	press(m, pk(pBranches), "enter")
	if m.branches.drill == nil {
		t.Fatal("expected branch drill open")
	}
	m.mainFocus = false
	press(m, "left")
	if m.branches.drill != nil {
		t.Fatal("expected left to close branch drill")
	}
	if m.mainFocus {
		t.Fatal("expected left closing branch drill not to steal focus to main pane")
	}
}

func TestDuplicateStashSubjectsSelectDistinctStashes(t *testing.T) {
	m := newTestModel(t, nil)
	m.stashes.stashes = []git.Stash{
		{Index: 0, Ref: "stash@{0}", Subject: "WIP on main"},
		{Index: 1, Ref: "stash@{1}", Subject: "WIP on main"},
	}
	m.stashes.list.key = "stash@{1}"
	s, ok := m.selStash()
	if !ok || s.Index != 1 || s.Ref != "stash@{1}" {
		t.Fatalf("expected stash@{1} (index 1), got %+v ok=%v", s, ok)
	}
}

func TestCustomCommandScopedOutOfExplorer(t *testing.T) {
	m := newTestModel(t, nil)
	m.cfg.CustomCommands = []config.Custom{
		{Key: "x", Context: "files", Description: "file-only", Command: "true"},
		{Key: "g", Context: "global", Description: "global-cmd", Command: "true"},
	}
	m.focus = pFiles
	m.activity = actExplorer
	if got := m.context(); got != "global" {
		t.Fatalf("expected global context in Explorer, got %q", got)
	}
	here := m.customHere()
	if len(here) != 1 || here[0].Description != "global-cmd" {
		t.Fatalf("expected only global custom command in Explorer, got %+v", here)
	}
}

func TestSearchOneCharClearsStaleHits(t *testing.T) {
	m := newTestModel(t, nil)
	writeFile(t, m.repo.Dir, "hello.go", "package main\nfunc main() {}\n")
	gitIn(t, m.repo.Dir, "add", "hello.go")
	gitIn(t, m.repo.Dir, "commit", "-q", "-m", "add hello.go")

	press(m, "2", "/")
	typeText(m, "pa")
	if len(m.search.hits) == 0 {
		t.Fatal("expected hits for 2-char query")
	}
	press(m, "backspace")
	if len(m.search.hits) != 0 {
		t.Fatalf("expected stale hits cleared when backspaced to 1 char, got %d", len(m.search.hits))
	}
}
