package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/Decsr/decsr-tui/internal/agent"
)

// idleSource lists one session that is not live.
func idleSource() *fakeSource {
	s := agent.Session{Runner: "claude", ID: "idle1", Title: "Old work", Updated: time.Now().Add(-time.Hour)}
	return &fakeSource{sessions: []agent.Session{s}, snap: agent.Snapshot{Session: s}}
}

func TestStartupOnChangesWhenNothingRuns(t *testing.T) {
	for name, src := range map[string]*fakeSource{"idle": idleSource(), "none": {}} {
		m := newStartupModel(t, src, Options{})
		if m.focus != pFiles {
			t.Fatalf("%s: focus %d, want Files", name, m.focus)
		}
		if v := plain(m); !strings.Contains(v, "git + live agent watcher") {
			t.Fatalf("%s: no workspace summary in\n%s", name, v)
		}
	}
}

func TestStartupOnAgentsWhenASessionIsLive(t *testing.T) {
	m := newStartupModel(t, fakeAgent(), Options{})
	if m.focus != pAgent || !m.agents.follow {
		t.Fatalf("focus %d follow %v, want Agents with follow", m.focus, m.agents.follow)
	}
	tick(m)
	if got := selKey(m); got != subKey("sess1", "sa1") {
		t.Fatalf("selected %q, want the running subagent", got)
	}
}

// secondLive adds a live session b whose subagent started after live1's.
func secondLive(src *fakeSource) {
	b := agent.Session{Runner: "claude", ID: "b", Title: "Newer", Live: true, Updated: time.Now()}
	src.sessions = append(src.sessions, b)
	src.snaps["b"] = agent.Snapshot{
		Session: b,
		Activities: []agent.Activity{
			{ID: "bt1", Kind: agent.KindSubagent, State: agent.StateRunning, Title: "Explore: b", SubagentID: "sb1"},
		},
		Subagents: []agent.Subagent{{ID: "sb1", Type: "Explore", Activities: []agent.Activity{
			{ID: "bc1", Kind: agent.KindRead, State: agent.StateRunning, Title: "Read b.go", At: time.Now()},
		}}},
	}
}

func TestStartupWithSessionFlag(t *testing.T) {
	m := newStartupModel(t, twoSessions(), Options{Session: "old"})
	if r, ok := m.agentSel(); m.focus != pAgent || !ok || r.key != "old1" || m.agents.follow {
		t.Fatalf("focus %d row %q follow %v", m.focus, r.key, m.agents.follow)
	}

	src := twoSessions()
	secondLive(src)
	m = newStartupModel(t, src, Options{Session: "live"})
	tick(m)
	tick(m)
	if r, _ := m.agentSel(); r.sid != "live1" || m.agents.pin != "live1" {
		t.Fatalf("row of %q, pin %q; want live1 twice", r.sid, m.agents.pin)
	}
	press(m, "f", "f")
	if r, _ := m.agentSel(); m.agents.pin != "" || r.sid != "b" {
		t.Fatalf("after f f: row of %q, pin %q; want b and no pin", r.sid, m.agents.pin)
	}
}

func TestStartupDoesNotStealFocusLater(t *testing.T) {
	src := idleSource()
	m := newStartupModel(t, src, Options{})
	live := agent.Session{Runner: "claude", ID: "late1", Title: "Late", Live: true, Updated: time.Now()}
	src.sessions = append(src.sessions, live)
	src.snaps = map[string]agent.Snapshot{"late1": {Session: live}}
	press(m, "R")
	tick(m)
	tick(m)
	if m.focus != pFiles {
		t.Fatalf("a later list moved the focus from Files to %d", m.focus)
	}
	press(m, pk(pCommits), "R")
	tick(m)
	if m.focus != pCommits {
		t.Fatalf("a later list moved the focus from Commits to %d", m.focus)
	}

	dir := newTestModel(t, nil).repo.Dir
	m2, err := New(dir, fakeAgent(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	pump(m2, tea.WindowSizeMsg{Width: 120, Height: 40})
	press(m2, pk(pCommits))
	drain(m2, m2.startup())
	if m2.focus != pCommits {
		t.Fatalf("the first list moved the focus away from Commits to %d", m2.focus)
	}
}

func TestOldScreenKeysDoNothing(t *testing.T) {
	m := workspaceModel(t)
	for _, p := range []panelID{pFiles, pStash, pAgent, pCommits, pBranches} {
		press(m, pk(p))
		cur := m.listOf(p).key
		for _, k := range []string{"H", "W"} {
			press(m, k)
			if m.focus != p || m.mainFocus || m.popup != nil || m.listOf(p).key != cur {
				t.Fatalf("%s %q: focus %d main focus %v popup %v cursor %q (was %q)",
					pn(p), k, m.focus, m.mainFocus, m.popup != nil, m.listOf(p).key, cur)
			}
			if n := len(strings.Split(m.View(), "\n")); n != m.h {
				t.Fatalf("%s %q: %d lines, want %d", pn(p), k, n, m.h)
			}
		}
	}
	press(m, pk(pCommits), "G")
	its := m.items(pSCM, 40)
	if m.focus != pStash && m.listOf(pSCM).key != its[len(its)-1].key {
		t.Fatalf("G: focus %d cursor %q", m.focus, m.listOf(pSCM).key)
	}
}

func TestHeaderShowsActivityAndRepo(t *testing.T) {
	trueColor(t)
	m := workspaceModel(t)
	resize(m, 120, 24)
	h := ansi.Strip(m.headerLine())
	if !strings.Contains(h, "SOURCE CONTROL") || !strings.Contains(h, "DECSR") {
		t.Fatalf("wide header lacks view/brand: %q", h)
	}
	resize(m, 60, 24)
	h = ansi.Strip(m.headerLine())
	for _, want := range []string{"1 ≡", "2 ◉", "3 ±", "4 ⇄", "5 ⊚", "6 ⊞"} {
		if !strings.Contains(h, want) {
			t.Fatalf("narrow header lacks %q: %q", want, h)
		}
	}
}

func TestStartupWithAPopupOpen(t *testing.T) {
	dir := newTestModel(t, nil).repo.Dir
	m, err := New(dir, fakeAgent(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	m.cfg.Refresh.AgentMillis = 1
	pump(m, tea.WindowSizeMsg{Width: 120, Height: 40})
	press(m, "?")
	drain(m, m.startup())
	if m.focus != pFiles || m.popup == nil {
		t.Fatalf("focus %d popup %v; the first list must leave both alone", m.focus, m.popup != nil)
	}
}

func TestStartupWhenTheFirstListFails(t *testing.T) {
	src := fakeAgent()
	src.sessErr = errTest("boom")
	m := newStartupModel(t, src, Options{})
	if m.focus != pFiles {
		t.Fatalf("focus %d after a failed list", m.focus)
	}
	src.sessErr = nil
	press(m, "R")
	if m.focus != pAgent || !m.agents.follow {
		t.Fatalf("focus %d follow %v after the first good list", m.focus, m.agents.follow)
	}
}
