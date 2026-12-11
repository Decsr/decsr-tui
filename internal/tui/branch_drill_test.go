package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// selBranchRow puts the cursor of the Branches list on the row with that key.
func selBranchRow(m *Model, key string) {
	m.branches.list.key = key
	m.syncLists()
}

// drillSubjects are the subjects of the commits of the open branch drill.
func drillSubjects(m *Model) string {
	if m.branches.drill == nil {
		return "<no drill>"
	}
	var s []string
	for _, c := range m.branches.drill.commits {
		s = append(s, c.Subject)
	}
	return strings.Join(s, " ")
}

func TestBranchDrillDown(t *testing.T) {
	m := graphModel(t)
	press(m, pk(pBranches))
	selBranchRow(m, "feat")
	press(m, "enter")
	if got := drillSubjects(m); got != "F1 B init" {
		t.Fatalf("drill subjects %q", got)
	}
	v := plain(m)
	if !strings.Contains(v, "Branches › feat") || strings.Contains(v, "Remotes") {
		t.Fatalf("title in\n%s", v)
	}
	if f := lastLine(m); !strings.Contains(f, "files") || !strings.Contains(f, "copy") {
		t.Fatalf("footer %q", f)
	}
	f1 := shortOf(m, "F1")
	if m.main.title != "Commit "+f1 {
		t.Fatalf("main title %q", m.main.title)
	}
	press(m, "enter")
	its := m.items(pBranches, 40)
	if len(its) != 1 || !strings.Contains(its[0].plain, "f1.txt") {
		t.Fatalf("file rows %+v", its)
	}
	if v := plain(m); !strings.Contains(v, "› feat › "+f1) {
		t.Fatalf("title in\n%s", v)
	}
	press(m, "enter")
	if !m.mainFocus {
		t.Fatal("the diff has no focus")
	}
	press(m, "esc", "esc")
	if m.branches.drill == nil || m.branches.drill.sub != nil {
		t.Fatal("not at the commit level")
	}
	press(m, "esc")
	if m.branches.drill != nil || m.branches.list.key != "feat" {
		t.Fatalf("drill %v, key %q", m.branches.drill, m.branches.list.key)
	}
}

func TestTagDrillDown(t *testing.T) {
	m := graphModel(t)
	press(m, pk(pBranches), "]", "]")
	selBranchRow(m, "v1")
	press(m, "enter")
	if got := drillSubjects(m); !strings.HasPrefix(got, "M ") {
		t.Fatalf("drill subjects %q", got)
	}
	if v := plain(m); !strings.Contains(v, "Branches › v1") {
		t.Fatalf("title in\n%s", v)
	}
}

func TestRemoteBranchDrillDown(t *testing.T) {
	m := graphModel(t)
	gitIn(t, m.repo.Dir, "update-ref", "refs/remotes/origin/feat", strings.TrimSpace(gitIn(t, m.repo.Dir, "rev-parse", "feat")))
	press(m, "R", pk(pBranches), "]")
	selBranchRow(m, "origin/feat")
	press(m, "enter")
	if got := drillSubjects(m); got != "F1 B init" {
		t.Fatalf("drill subjects %q", got)
	}
}

func TestDrillIsReadOnly(t *testing.T) {
	m := graphModel(t)
	d := m.repo.Dir
	press(m, pk(pBranches))
	selBranchRow(m, "side")
	press(m, "enter")
	state := func() string {
		return gitIn(t, d, "log", "--all", "--format=%H") + "|" + gitIn(t, d, "branch", "--list")
	}
	before := state()
	for _, k := range strings.Split(" |n|d|M|r|u|s|e|i|A|V|t|g|[|]", "|") {
		press(m, k)
		if m.popup != nil || m.todo != nil {
			t.Fatalf("key %q opened a popup or a todo", k)
		}
		if m.branches.drill == nil || m.branches.drill.name != "side" {
			t.Fatalf("key %q left the drill", k)
		}
		if state() != before {
			t.Fatalf("key %q changed the repository", k)
		}
	}
	press(m, "R")
	if m.popup != nil {
		t.Fatal("R opened a popup")
	}
	press(m, "C")
	if len(m.clip) != 1 {
		t.Fatalf("clipboard %d", len(m.clip))
	}
	marked := false
	for _, it := range m.items(pBranches, 60) {
		if strings.Contains(ansi.Strip(it.styled), "+ "+shortOf2(m, "S")) {
			marked = true
		}
	}
	if !marked {
		t.Fatal("the row of S has no mark")
	}
	press(m, pk(pCommits), "V", "y")
	if got := subjects(t, d)[0]; got != "S" {
		t.Fatalf("first subject %q", got)
	}
}

// shortOf2 is the short hash of the commit of the open drill with that subject.
func shortOf2(m *Model, subject string) string {
	for _, c := range m.branches.drill.commits {
		if c.Subject == subject {
			return c.Short
		}
	}
	return ""
}

func TestDrillReloadsAfterAChange(t *testing.T) {
	m := graphModel(t)
	d := m.repo.Dir
	press(m, pk(pBranches))
	selBranchRow(m, "side")
	press(m, "enter")
	gitIn(t, d, "branch", "-f", "side", strings.TrimSpace(gitIn(t, d, "rev-parse", "main^1")))
	press(m, "R")
	if got := drillSubjects(m); !strings.HasPrefix(got, "C ") {
		t.Fatalf("drill subjects %q", got)
	}
	gitIn(t, d, "branch", "-D", "side")
	press(m, "R")
	if m.branches.drill != nil {
		t.Fatal("the drill of a deleted branch is open")
	}
	if !strings.Contains(m.note.text, "side") {
		t.Fatalf("notice %q", m.note.text)
	}
}

// nameOfRef is the Name of the listed branch whose full ref is ref.
func nameOfRef(t *testing.T, m *Model, ref string) string {
	t.Helper()
	for _, b := range m.branches.all {
		if b.Ref == ref {
			return b.Name
		}
	}
	t.Fatalf("no branch %s", ref)
	return ""
}

// tagNameOfRef is the Name of the listed tag whose full ref is ref.
func tagNameOfRef(t *testing.T, m *Model, ref string) string {
	t.Helper()
	for _, x := range m.tags {
		if x.Ref == ref {
			return x.Name
		}
	}
	t.Fatalf("no tag %s", ref)
	return ""
}

func TestDrillBranchNamedHeads(t *testing.T) {
	m := graphModel(t)
	d := m.repo.Dir
	gitIn(t, d, "branch", "heads/x", strings.TrimSpace(gitIn(t, d, "rev-parse", "main~2")))
	press(m, "R", pk(pBranches))
	selBranchRow(m, nameOfRef(t, m, "refs/heads/heads/x"))
	press(m, "enter")
	if got := drillSubjects(m); got != "B init" {
		t.Fatalf("drill subjects %q", got)
	}
}

func TestDrillReloadsATag(t *testing.T) {
	m := graphModel(t)
	d := m.repo.Dir
	press(m, pk(pBranches), "]", "]")
	selBranchRow(m, "v1")
	press(m, "enter")
	gitIn(t, d, "tag", "-f", "v1", strings.TrimSpace(gitIn(t, d, "rev-parse", "main~2")))
	press(m, "R")
	if got := drillSubjects(m); !strings.HasPrefix(got, "B ") {
		t.Fatalf("drill subjects %q", got)
	}
	gitIn(t, d, "tag", "-d", "v1")
	press(m, "R")
	if m.branches.drill != nil {
		t.Fatal("the drill of a deleted tag is open")
	}
	if !strings.Contains(m.note.text, "v1") {
		t.Fatalf("notice %q", m.note.text)
	}
}

func TestDrillSameNameBranchAndTag(t *testing.T) {
	m := graphModel(t)
	d := m.repo.Dir
	gitIn(t, d, "branch", "v1", strings.TrimSpace(gitIn(t, d, "rev-parse", "main~2")))
	press(m, "R", pk(pBranches))
	selBranchRow(m, nameOfRef(t, m, "refs/heads/v1"))
	press(m, "enter")
	if got := drillSubjects(m); got != "B init" {
		t.Fatalf("branch drill %q", got)
	}
	press(m, "esc", "]", "]")
	selBranchRow(m, tagNameOfRef(t, m, "refs/tags/v1"))
	press(m, "enter")
	if got := drillSubjects(m); !strings.HasPrefix(got, "M ") {
		t.Fatalf("tag drill %q", got)
	}
	press(m, "esc", "[", "[")
	selBranchRow(m, nameOfRef(t, m, "refs/heads/v1"))
	pump(m, tea.WindowSizeMsg{Width: 120, Height: 40})
	var txt strings.Builder
	for _, s := range m.main.secs {
		txt.WriteString(s.text)
	}
	if !strings.Contains(txt.String(), " B (") || strings.Contains(txt.String(), " M (") {
		t.Fatalf("main pane:\n%s", txt.String())
	}
}

func TestDrillFilter(t *testing.T) {
	m := graphModel(t)
	press(m, pk(pBranches))
	selBranchRow(m, "feat")
	press(m, "enter", "/")
	typeText(m, "init")
	press(m, "enter")
	its := m.items(pBranches, 60)
	if len(its) != 1 || strings.Contains(ansi.Strip(its[0].styled), "◯") {
		t.Fatalf("rows %+v", its)
	}
}

func TestBranchTabsFitOrGo(t *testing.T) {
	m := graphModel(t)
	for W := 30; W <= 60; W++ {
		box := ansi.Strip(m.panelBox(panelRect{id: pBranches, rect: rect{w: W, h: 12}}))
		ls := strings.Split(box, "\n")
		fullOK := strings.Contains(box, "Worktrees") && strings.Contains(box, "Commits")
		compactOK := strings.Contains(box, "Branch") && strings.Contains(box, "Commits")
		tabRow := ""
		if len(ls) > 1 {
			tabRow = ls[1]
		}
		fits := (fullOK || compactOK) && !strings.Contains(tabRow, "…")
		gone := !strings.Contains(box, "Remotes") && !strings.Contains(box, "Remote") && strings.Contains(ls[0], "History · Local")
		if !fits && !gone {
			t.Fatalf("W=%d neither whole nor gone:\n%s", W, box)
		}
		if W == 60 && !fits || W == 30 && !gone {
			t.Fatalf("W=%d fits %v gone %v:\n%s", W, fits, gone, box)
		}
	}
}

func TestBranchTabsBoundary(t *testing.T) {
	m := graphModel(t)
	bar := func(W int) bool {
		box := ansi.Strip(m.panelBox(panelRect{id: pBranches, rect: rect{w: W, h: 12}}))
		return strings.Contains(box, "Commits") && (strings.Contains(box, "Worktrees") || strings.Contains(box, "Tree"))
	}
	if !bar(44) || bar(43) {
		t.Fatalf("bar at 44: %v, at 43: %v", bar(44), bar(43))
	}
}
