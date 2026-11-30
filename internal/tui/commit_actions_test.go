package tui

import (
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/Decsr/decsr-tui/internal/config"
	"github.com/Decsr/decsr-tui/internal/git"
)

// linesModel is main (X Y Z init) and side (S1 S2 on top of init), main
// checked out, so the all-branches log has two tips.
func linesModel(t *testing.T) *Model {
	t.Helper()
	m := newTestModel(t, nil)
	d := m.repo.Dir
	commitFile(t, m, "z.txt", "z", "Z")
	commitFile(t, m, "y.txt", "y", "Y")
	commitFile(t, m, "x.txt", "x", "X")
	gitIn(t, d, "checkout", "-q", "-b", "side", "HEAD~3")
	commitFile(t, m, "s1.txt", "1", "S1")
	commitFile(t, m, "s2.txt", "2", "S2")
	gitIn(t, d, "checkout", "-q", "main")
	press(m, "R")
	return m
}

// selSubject is the subject of the selected commit.
func selSubject(m *Model) string {
	c, _ := m.selCommit()
	return c.Subject
}

func TestMoveKeepsTheCursorInAllBranches(t *testing.T) {
	m := linesModel(t)
	press(m, pk(pCommits), "ctrl+g")
	selectCommit(t, m, "Y")
	d := m.repo.Dir
	steps := []struct {
		key  string
		want []string
	}{
		{"ctrl+j", []string{"X", "Z", "Y", "init"}},
		{"ctrl+k", []string{"X", "Y", "Z", "init"}},
		{"ctrl+k", []string{"Y", "X", "Z", "init"}},
		{"ctrl+k", []string{"Y", "X", "Z", "init"}},
	}
	for i, s := range steps {
		press(m, s.key)
		wantSubjects(t, d, s.want...)
		if got := selSubject(m); got != "Y" {
			t.Fatalf("step %d: selected %q, want Y", i, got)
		}
		if m.popup != nil {
			t.Fatalf("step %d: popup %+v", i, m.popup)
		}
	}
}

func TestMoveWaitsForTheFirst(t *testing.T) {
	m := linesModel(t)
	press(m, pk(pCommits))
	selectCommit(t, m, "Y")
	c, _ := m.selCommit()
	_, cmd := m.Update(keyMsgFromString("ctrl+j"))
	if !m.commits.moving || m.moveCommit(c, 1) != nil {
		t.Fatalf("moving %v, a second move was accepted", m.commits.moving)
	}
	drain(m, cmd)
	wantSubjects(t, m.repo.Dir, "X", "Z", "Y", "init")
	if m.commits.moving || m.commits.wantKey != "" || selSubject(m) != "Y" {
		t.Fatalf("moving %v wantKey %q selected %q", m.commits.moving, m.commits.wantKey, selSubject(m))
	}
}

func TestDrillCopiesArePastedOldestFirst(t *testing.T) {
	m := linesModel(t)
	press(m, pk(pBranches))
	selBranchRow(m, "side")
	press(m, "enter")
	press(m, "C", "j", "C")
	var got []string
	for _, c := range m.clip {
		got = append(got, c.Subject)
	}
	if strings.Join(got, " ") != "S1 S2" {
		t.Fatalf("clip %v", got)
	}
	press(m, pk(pCommits), "V", "y")
	if s := subjects(t, m.repo.Dir); s[0] != "S2" || s[1] != "S1" {
		t.Fatalf("log %v", s)
	}
}

func TestRefusalFollowsTheRowsShown(t *testing.T) {
	m := graphModel(t)
	press(m, pk(pCommits), "ctrl+g")
	_, cmd := m.Update(keyMsgFromString("ctrl+g"))
	if m.commits.all || rowOf(m, "S") == "" {
		t.Fatalf("all %v, S row %q", m.commits.all, rowOf(m, "S"))
	}
	if v := plain(m); !strings.Contains(v, "5 Commits · all") {
		t.Fatalf("title lost during the reload:\n%s", v)
	}
	selectCommit(t, m, "S")
	press(m, "i")
	if m.todo != nil || !strings.Contains(ansi.Strip(m.noticeLine()), "is not in the history of main") {
		t.Fatalf("todo %v, notice %q", m.todo, ansi.Strip(m.noticeLine()))
	}
	writeFile(t, m.repo.Dir, "extra.txt", "e")
	gitIn(t, m.repo.Dir, "add", "extra.txt")
	press(m, "F")
	if got := subjects(t, m.repo.Dir)[0]; got != "M" {
		t.Fatalf("last subject %q", got)
	}
	for _, b := range m.bindings() {
		if b.key == "r" {
			t.Fatalf("short list still has r: %v", m.bindings())
		}
	}
	drain(m, cmd)
	if v := plain(m); strings.Contains(v, "5 Commits · all") {
		t.Fatalf("title kept after the reload:\n%s", v)
	}
}

func TestTodoRefusedWhenHeadMoved(t *testing.T) {
	m := graphModel(t)
	press(m, pk(pCommits))
	gitIn(t, m.repo.Dir, "checkout", "-q", "side")
	selectCommit(t, m, "C")
	press(m, "i")
	if m.todo != nil || !strings.Contains(ansi.Strip(m.noticeLine()), "is not in the history of") {
		t.Fatalf("todo %v, notice %q", m.todo, ansi.Strip(m.noticeLine()))
	}
}

func TestCustomContextInADrill(t *testing.T) {
	cfg := config.Default()
	cfg.CustomCommands = []config.Custom{
		{Key: "X", Context: "branches", Description: "on branch", Command: "true", Output: "log"},
		{Key: "Z", Context: "commits", Description: "on commit", Command: "true", Output: "log"},
	}
	m := graphModel(t)
	m.cfg = cfg
	press(m, pk(pBranches))
	selBranchRow(m, "feat")
	press(m, "enter")
	if m.context() != "commits" {
		t.Fatalf("context %q", m.context())
	}
	c := m.branches.drill.commits[0]
	if c.Subject != "F1" || m.tmplData().SelectedCommit != c.Hash {
		t.Fatalf("SelectedCommit %q, want %q", m.tmplData().SelectedCommit, c.Hash)
	}
	var names []string
	for _, cc := range m.customHere() {
		names = append(names, cc.Description)
	}
	if strings.Join(names, ",") != "on commit" {
		t.Fatalf("custom here %v", names)
	}
	press(m, "esc")
	if m.context() != "branches" {
		t.Fatalf("context after esc %q", m.context())
	}
}

func TestPushKeyInATagDrill(t *testing.T) {
	m := graphModel(t)
	press(m, pk(pBranches), "]", "]")
	selBranchRow(m, "v1")
	press(m, "enter")
	if m.branches.drill == nil {
		t.Fatal("no drill")
	}
	press(m, "P")
	if m.popup != nil || m.net != nil {
		t.Fatalf("popup %+v net %v", m.popup, m.net)
	}
}

func TestHostileFileNameIsSanitized(t *testing.T) {
	rows := commitFileItems(&commitSub{files: []git.ChangedFile{{Status: 'A', Path: "a\x1b[31mb\x07.txt"}}})
	if len(rows) != 1 || rows[0].key != "a\x1b[31mb\x07.txt" {
		t.Fatalf("rows %+v", rows)
	}
	for _, bad := range []string{"\x1b[31m", "\x1b]0;", "\x07"} {
		if strings.Contains(rows[0].styled, bad) {
			t.Fatalf("row holds %q: %q", bad, rows[0].styled)
		}
	}
}

func TestTitleSaysAllAt80Columns(t *testing.T) {
	m := graphModel(t)
	pump(m, tea.WindowSizeMsg{Width: 80, Height: 24})
	press(m, pk(pCommits), "ctrl+g")
	for _, l := range strings.Split(plain(m), "\n") {
		if strings.Contains(l, "5 Commits") {
			if !strings.Contains(l, "5 Commits · all") || strings.Contains(l, "…") {
				t.Fatalf("title line %q", l)
			}
			return
		}
	}
	t.Fatal("no title line")
}

func TestFirstChipIsCutToTheRoom(t *testing.T) {
	m := newTestModel(t, nil)
	row := func(refs string, w int) string {
		cs := []git.Commit{{Hash: "abc1234abc", Short: "abc1234", Refs: refs}}
		return ansi.Strip(m.commitRows(cs, buildLanes(cs), w)[0].styled)
	}
	if got := row("refs/heads/feat/login", 20); got != "◯ abc1234 [feat/lo…]" {
		t.Fatalf("row %q", got)
	}
	if got := row("HEAD -> refs/heads/feat/login", 20); !strings.Contains(got, "[*feat/l…]") || lenW(got) > 20 {
		t.Fatalf("row %q", got)
	}
	if got := row("refs/heads/feat/login", 15); strings.Contains(got, "[") || !strings.Contains(got, "+1") {
		t.Fatalf("row %q", got)
	}
}

func TestCtrlGKeepsTheSelection(t *testing.T) {
	m := graphModel(t)
	press(m, pk(pCommits))
	selectCommit(t, m, "init")
	for i := 0; i < 2; i++ {
		press(m, "ctrl+g")
		if got := selSubject(m); got != "init" {
			t.Fatalf("after toggle %d selected %q", i+1, got)
		}
	}
}

func TestMoveAcrossTheTipsKeepsTheCursor(t *testing.T) {
	m := linesModel(t)
	press(m, pk(pCommits), "ctrl+g")
	selectCommit(t, m, "Z")
	press(m, "ctrl+j")
	wantSubjects(t, m.repo.Dir, "X", "Y", "init", "Z")
	if got := selSubject(m); got != "Z" {
		t.Fatalf("selected %q, want Z", got)
	}
}

func TestMoveKeepsTheCursorWhenTheTipsSwap(t *testing.T) {
	m := newTestModel(t, nil)
	d := m.repo.Dir
	t.Setenv("GIT_COMMITTER_DATE", "2098-01-01T00:00:00")
	commitFile(t, m, "z.txt", "z", "Z")
	commitFile(t, m, "y.txt", "y", "Y")
	commitFile(t, m, "x.txt", "x", "X")
	t.Setenv("GIT_COMMITTER_DATE", "2097-01-01T00:00:00")
	gitIn(t, d, "checkout", "-q", "-b", "side", "HEAD~3")
	commitFile(t, m, "s1.txt", "1", "S1")
	commitFile(t, m, "s2.txt", "2", "S2")
	gitIn(t, d, "checkout", "-q", "main")
	os.Unsetenv("GIT_COMMITTER_DATE")
	press(m, "R", pk(pCommits), "ctrl+g")
	listed := func() string {
		var s []string
		for _, c := range m.commits.commits {
			s = append(s, c.Subject)
		}
		return strings.Join(s, " ")
	}
	if got := listed(); got != "X Y Z S2 S1 init" {
		t.Fatalf("listed %q before the move", got)
	}
	selectCommit(t, m, "Y")
	press(m, "ctrl+j")
	if got := listed(); got != "S2 S1 X Z Y init" {
		t.Fatalf("listed %q after the move", got)
	}
	if got := selSubject(m); got != "Y" {
		t.Fatalf("selected %q, want Y", got)
	}
}
