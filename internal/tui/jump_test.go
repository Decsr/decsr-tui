package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/Decsr/decsr-tui/internal/agent"
	"github.com/Decsr/decsr-tui/internal/git"
)

// selFileRow puts the Files cursor on the row with key path.
func selFileRow(m *Model, path string) {
	m.files.list.key = path
	m.syncLists()
}

// drillTo opens the drill of a node by hand on its Steps tab, the cursor on act.
func drillTo(m *Model, sid, node, act string) {
	m.store.unfolded[sid] = true
	m.openDrill(sid, node)
	m.agents.drill.steps.key = act
	m.agents.follow = false
	m.activity, m.sidebarOpen = actAgents, true
	m.focus, m.mainFocus = pAgent, false
	m.syncLists()
}

// fullOf is the full hash of the commit with that subject.
func fullOf(m *Model, subject string) string {
	for _, c := range m.commits.commits {
		if c.Subject == subject {
			return c.Hash
		}
	}
	return ""
}

// secondIsY reports whether Y is the second binding, and its text.
func secondIsY(m *Model) (bool, string) {
	bs := m.bindings()
	if len(bs) > 1 && bs[1].key == "Y" {
		return true, bs[1].desc
	}
	return false, ""
}

// noteNow is the notice line without colours.
func noteNow(m *Model) string { return ansi.Strip(m.noticeLine()) }

// wantStep checks the drill is on the step act of node of sid, on the Steps tab, follow off.
func wantStep(t *testing.T, m *Model, sid, node, act string) {
	t.Helper()
	d := m.agents.drill
	if m.focus != pAgent || m.mainFocus || d == nil || d.sid != sid || d.node != node || d.tab != drillSteps || d.steps.key != act || m.agents.follow {
		t.Fatalf("focus %d main %v drill %+v follow %v; want %s %s step %s", m.focus, m.mainFocus, d, m.agents.follow, sid, node, act)
	}
	if !m.store.unfolded[sid] {
		t.Fatalf("%s is folded", sid)
	}
}

func TestJumpFromAFileToItsStep(t *testing.T) {
	m, _ := linkModel(t)
	press(m, pk(pFiles))
	selFileRow(m, "a.txt")
	press(m, "Y")
	wantStep(t, m, "live1", rootID, "e1")
	press(m, pk(pFiles))
	selFileRow(m, "b.txt")
	press(m, "Y")
	wantStep(t, m, "live1", "sa1", "e2")
}

func TestJumpFromACommitToItsStep(t *testing.T) {
	m, _ := linkModel(t)
	press(m, pk(pCommits))
	selectCommit(t, m, "K")
	press(m, "Y")
	wantStep(t, m, "live1", rootID, "g1")
	press(m, pk(pCommits))
	m.agents.drill = nil
	selectCommit(t, m, "init")
	press(m, "Y")
	if m.focus != pCommits || m.agents.drill != nil || m.popup != nil {
		t.Fatalf("focus %d drill %v popup %v", m.focus, m.agents.drill, m.popup)
	}
}

func TestJumpInABranchCommitList(t *testing.T) {
	m, _ := linkModel(t)
	press(m, pk(pBranches), "enter")
	d := m.branches.drill
	if d == nil {
		t.Fatal("no branch drill")
	}
	d.list.key = fullOf(m, "K")
	m.syncLists()
	press(m, "Y")
	wantStep(t, m, "live1", rootID, "g1")
}

func TestJumpFromAStepToItsFile(t *testing.T) {
	m, _ := linkModel(t)
	drillTo(m, "live1", rootID, "e1")
	press(m, pk(pAgent), "Y")
	if m.focus != pFiles || m.mainFocus || m.files.list.key != "a.txt" {
		t.Fatalf("focus %d key %q", m.focus, m.files.list.key)
	}
	m.files.collapsed["dir"] = true
	m.files.list.filter = "zzz"
	drillTo(m, "live1", "sa1", "e5")
	press(m, pk(pAgent), "Y")
	if m.focus != pFiles || m.files.list.key != "dir/e.txt" || m.files.collapsed["dir"] || m.files.list.filter != "" {
		t.Fatalf("focus %d key %q collapsed %v filter %q", m.focus, m.files.list.key, m.files.collapsed["dir"], m.files.list.filter)
	}
	drillTo(m, "live1", rootID, "e1")
	press(m, pk(pAgent), "]")
	for _, it := range m.items(pAgent, 40) {
		if strings.HasSuffix(it.key, "a.txt") {
			m.agents.drill.files.key = it.key
		}
	}
	m.syncLists()
	press(m, "Y")
	if m.focus != pFiles || m.files.list.key != "a.txt" {
		t.Fatalf("files tab: focus %d key %q", m.focus, m.files.list.key)
	}
}

func TestJumpFromAStepToItsCommit(t *testing.T) {
	m, _ := linkModel(t)
	drillTo(m, "live1", rootID, "g1")
	press(m, pk(pAgent), "Y")
	full := fullOf(m, "K")
	if m.focus != pCommits || m.mainFocus || m.commits.list.key != full {
		t.Fatalf("focus %d key %q want %q", m.focus, m.commits.list.key, full)
	}
	m.commits.sub = &commitSub{hash: full}
	m.commits.list.filter = "zzz"
	press(m, pk(pAgent), "Y")
	if m.focus != pCommits || m.commits.sub != nil || m.commits.list.filter != "" || m.commits.list.key != full {
		t.Fatalf("focus %d sub %v filter %q key %q", m.focus, m.commits.sub, m.commits.list.filter, m.commits.list.key)
	}
}

func TestJumpThatCanNotLand(t *testing.T) {
	m, src := linkModel(t)
	editSnap(src, "live1", func(s *agent.Snapshot) {
		s.Activities = append(s.Activities,
			doneEdit("e8", "/elsewhere/z.txt", linkT0),
			doneEdit("e9", m.repo.Dir+"/k.txt", linkT0))
	})
	tick(m)
	cases := []struct{ act, note string }{
		{"g2", "deadbee is not a commit of this repository"},
		{"e9", "k.txt has no change in the working tree"},
		{"e8", "that file is not in this worktree"},
		{"x1", ""},
		{"u1", ""},
	}
	for _, c := range cases {
		drillTo(m, "live1", rootID, c.act)
		m.note = notice{}
		before := m.note.text
		press(m, "Y")
		wantStep(t, m, "live1", rootID, c.act)
		if c.note == "" {
			if m.note.text != before {
				t.Errorf("%s: note %q", c.act, m.note.text)
			}
		} else if !strings.Contains(noteNow(m), c.note) {
			t.Errorf("%s: note %q, want %q", c.act, noteNow(m), c.note)
		}
	}

	m2, src2, _, wt := twoWorktrees(t)
	writeFile(t, wt, "w.txt", "w\n")
	gitIn(t, wt, "add", "-A")
	gitIn(t, wt, "commit", "-q", "-m", "W")
	tip := strings.TrimSpace(gitIn(t, wt, "rev-parse", "--short", "HEAD"))
	editSnap(src2, "live1", func(s *agent.Snapshot) {
		s.Activities = append(s.Activities, commitStep("w1", tip))
	})
	press(m2, "R")
	tick(m2)
	drillTo(m2, "live1", rootID, "w1")
	press(m2, "Y")
	wantStep(t, m2, "live1", rootID, "w1")
	if n := noteNow(m2); !strings.Contains(n, "is not listed: ctrl+g shows all branches") {
		t.Fatalf("note %q", n)
	}
	press(m2, pk(pCommits), "ctrl+g", pk(pAgent), "Y")
	if m2.focus != pCommits || m2.commits.list.key == "" || !strings.HasPrefix(m2.commits.list.key, tip) {
		t.Fatalf("focus %d key %q tip %s", m2.focus, m2.commits.list.key, tip)
	}
}

func TestJumpKeyInTheFooterOnlyWhenItLands(t *testing.T) {
	m, _ := linkModel(t)
	press(m, pk(pFiles))
	selFileRow(m, "a.txt")
	if ok, _ := secondIsY(m); !ok {
		t.Fatalf("a.txt: keys %q", bindingKeys(m))
	}
	selFileRow(m, "d.txt")
	if strings.Contains(" "+bindingKeys(m)+" ", " Y ") {
		t.Fatalf("d.txt: keys %q", bindingKeys(m))
	}
	press(m, pk(pCommits))
	selectCommit(t, m, "K")
	if ok, _ := secondIsY(m); !ok {
		t.Fatalf("K: keys %q", bindingKeys(m))
	}
	selectCommit(t, m, "init")
	if strings.Contains(" "+bindingKeys(m)+" ", " Y ") {
		t.Fatalf("init: keys %q", bindingKeys(m))
	}
	for _, act := range []string{"x1", "u1", "g2"} {
		drillTo(m, "live1", rootID, act)
		if strings.Contains(" "+bindingKeys(m)+" ", " Y ") {
			t.Fatalf("%s: keys %q", act, bindingKeys(m))
		}
	}
	for act, want := range map[string]string{"e1": "its file", "g1": "its commit"} {
		drillTo(m, "live1", rootID, act)
		bs := m.bindings()
		if len(bs) < 2 || bs[0].key != "enter" || bs[1] != (binding{"Y", want}) {
			t.Fatalf("%s: bindings %v", act, bs)
		}
	}
}

func TestJumpKeepsOtherKeys(t *testing.T) {
	m, _ := linkModel(t)
	press(m, pk(pFiles))
	selFileRow(m, "d.txt")
	press(m, "Y")
	if m.focus != pFiles || m.agents.drill != nil || m.popup != nil || m.note.text != "" {
		t.Fatalf("file: focus %d drill %v popup %v note %q", m.focus, m.agents.drill, m.popup, m.note.text)
	}
	press(m, pk(pCommits))
	selectCommit(t, m, "init")
	press(m, "Y")
	if m.focus != pCommits || m.agents.drill != nil || m.popup != nil || m.note.text != "" {
		t.Fatalf("commit: focus %d drill %v popup %v note %q", m.focus, m.agents.drill, m.popup, m.note.text)
	}
}

func TestJumpFromStepsThatAreNotDoneEdits(t *testing.T) {
	m, src := linkModel(t)
	dir := m.repo.Dir
	editSnap(src, "live1", func(s *agent.Snapshot) {
		run := doneEdit("r6", dir+"/a.txt", linkT0)
		run.State = agent.StateRunning
		s.Activities = append(s.Activities, run,
			agent.Activity{ID: "n7", Kind: agent.KindEdit, State: agent.StateDone, Title: "Edit nothing", At: linkT0})
	})
	tick(m)
	for _, act := range []string{"r6", "e3", "n7"} {
		drillTo(m, "live1", rootID, act)
		m.note = notice{}
		press(m, "Y")
		wantStep(t, m, "live1", rootID, act)
		if m.note.text != "" {
			t.Errorf("%s: note %q", act, m.note.text)
		}
		if strings.Contains(" "+bindingKeys(m)+" ", " Y ") {
			t.Errorf("%s: keys %q", act, bindingKeys(m))
		}
	}
}

func TestJumpToAFileOfTheOpenWorktreeFromAnotherSession(t *testing.T) {
	m, src, main, wt := twoWorktrees(t)
	writeFile(t, main, "a.txt", lines(12))
	editSnap(src, "old1", func(s *agent.Snapshot) {
		s.Session.Cwd = wt
		s.Activities = []agent.Activity{doneEdit("w1", main+"/a.txt", linkT0)}
	})
	m.store.unfolded["old1"] = true
	press(m, "R")
	tick(m)
	drillTo(m, "old1", rootID, "w1")
	press(m, "Y")
	if m.focus != pFiles || m.files.list.key != "a.txt" {
		t.Fatalf("focus %d key %q note %q", m.focus, m.files.list.key, noteNow(m))
	}
}

func TestJumpToACommitOlderThanTheList(t *testing.T) {
	m, _ := linkModel(t)
	var kept []git.Commit
	for _, c := range m.commits.commits {
		if c.Subject != "K" {
			kept = append(kept, c)
		}
	}
	m.commits.commits = kept
	drillTo(m, "live1", rootID, "g1")
	press(m, "Y")
	if n := noteNow(m); !strings.Contains(n, "is older than the commits listed") {
		t.Fatalf("note %q", n)
	}
}

func TestJumpFromACommandWithTwoCommitLines(t *testing.T) {
	m, src := linkModel(t)
	in := "git commit -m K\n\n"
	editSnap(src, "live1", func(s *agent.Snapshot) {
		s.Activities = append(s.Activities, agent.Activity{ID: "g3", Kind: agent.KindCommand, State: agent.StateDone,
			Detail: in + "[main " + shortOf(m, "init") + "] init\n[main " + shortOf(m, "K") + "] K", OutAt: len(in)})
	})
	tick(m)
	drillTo(m, "live1", rootID, "g3")
	press(m, "Y")
	if m.focus != pCommits || m.commits.list.key != fullOf(m, "K") {
		t.Fatalf("focus %d key %q note %q", m.focus, m.commits.list.key, noteNow(m))
	}
}
