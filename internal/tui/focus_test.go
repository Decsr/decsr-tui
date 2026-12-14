package tui

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Decsr/decsr-tui/internal/agent"
	"github.com/Decsr/decsr-tui/internal/git"
	"github.com/Decsr/decsr-tui/internal/panes"
	tea "github.com/charmbracelet/bubbletea"
)

func newSess(runner, id, cwd string, started time.Time, live bool) agent.Session {
	return agent.Session{Runner: runner, ID: id, Cwd: cwd, Started: started, Live: live}
}

func TestPaneRunner(t *testing.T) {
	for _, r := range []string{"claude", "codex", "opencode", "agy"} {
		if got := paneRunner(r); got != r {
			t.Errorf("paneRunner(%q) = %q", r, got)
		}
	}
	for _, c := range []string{"2.1.0", "2.1.346"} {
		if got := paneRunner(c); got != "claude" {
			t.Errorf("paneRunner(%q) = %q, want claude", c, got)
		}
	}
	for _, c := range []string{"zsh", "2.1", "", "Claude"} {
		if got := paneRunner(c); got != "" {
			t.Errorf("paneRunner(%q) = %q, want empty", c, got)
		}
	}
}

func TestHookSessionIgnoresFileOlderThanServer(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "claude-deck-5.session")
	if err := os.WriteFile(f, []byte("old\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	since := time.Now()
	if err := os.Chtimes(f, since.Add(-time.Hour), since.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	if got := hookSession(dir, "%5", "claude", since); got != "" {
		t.Errorf("stale file = %q, want empty", got)
	}
	if got := hookSession(dir, "%5", "claude", time.Time{}); got != "old" {
		t.Errorf("zero since = %q, want old", got)
	}
	if err := os.Chtimes(f, since.Add(time.Minute), since.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if got := hookSession(dir, "%5", "claude", since); got != "old" {
		t.Errorf("fresh file = %q, want old", got)
	}
}

func TestHookSession(t *testing.T) {
	dir := t.TempDir()
	w := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	w("claude-deck-12.session", "abc\n")
	w("agy-deck-12.session", "  xyz \n")
	w("codex-deck-12.session", "nope\n")
	w("claude-deck-13.session", " \n")
	if got := hookSession(dir, "%12", "claude", time.Time{}); got != "abc" {
		t.Errorf("claude = %q", got)
	}
	if got := hookSession(dir, "%12", "agy", time.Time{}); got != "xyz" {
		t.Errorf("agy = %q", got)
	}
	if got := hookSession(dir, "%12", "codex", time.Time{}); got != "" {
		t.Errorf("codex = %q", got)
	}
	if got := hookSession(dir, "%13", "claude", time.Time{}); got != "" {
		t.Errorf("blank = %q", got)
	}
	if got := hookSession(dir, "%99", "claude", time.Time{}); got != "" {
		t.Errorf("missing = %q", got)
	}
	for _, id := range []string{"%/../x", "%", "", "%1x", "%-1"} {
		if got := hookSession(dir, id, "claude", time.Time{}); got != "" {
			t.Errorf("hookSession(%q) = %q, want empty", id, got)
		}
	}
}

func TestPaneSessionHookWins(t *testing.T) {
	p := panes.Pane{ID: "%1", Command: "claude", Path: "/r"}
	ss := []agent.Session{newSess("claude", "X", "/r", time.Now(), true)}
	if id, ok := paneSession(p, "H", ss, nil); !ok || id != "H" {
		t.Errorf("got %q %v", id, ok)
	}
}

func TestPaneSessionStaleHookOnShellPane(t *testing.T) {
	p := panes.Pane{ID: "%1", Command: "zsh", Path: "/r"}
	if id, ok := paneSession(p, "H", nil, nil); ok {
		t.Errorf("got %q %v", id, ok)
	}
}

func TestPaneSessionGuessByRunnerAndFolder(t *testing.T) {
	t1 := time.Now()
	t2 := t1.Add(time.Minute)
	ss := []agent.Session{
		newSess("codex", "old", "/r", t1, true),
		newSess("codex", "new", "/r", t2, true),
		newSess("codex", "other", "/other", t2.Add(time.Hour), true),
		newSess("claude", "cl", "/r", t2.Add(time.Hour), true),
		newSess("codex", "idle", "/r", t2.Add(time.Hour), false),
	}
	p := panes.Pane{ID: "%1", Command: "codex", Path: "/r"}
	if id, ok := paneSession(p, "", ss, nil); !ok || id != "new" {
		t.Errorf("got %q %v", id, ok)
	}
}

func TestPaneSessionGuessStable(t *testing.T) {
	now := time.Now()
	ss := []agent.Session{
		newSess("codex", "a", "/r", now, true),
		newSess("codex", "b", "/r", now, true),
	}
	p1 := panes.Pane{ID: "%1", Command: "codex", Path: "/r"}
	p2 := panes.Pane{ID: "%2", Command: "codex", Path: "/r"}
	want, _ := paneSession(p1, "", ss, nil)
	rev := []agent.Session{ss[1], ss[0]}
	if id, ok := paneSession(p1, "", rev, nil); !ok || id != want {
		t.Fatalf("reversed: got %q %v, want %q", id, ok, want)
	}
	for i := 0; i < 5; i++ {
		for _, p := range []panes.Pane{p1, p2} {
			if id, ok := paneSession(p, "", ss, nil); !ok || id != want {
				t.Fatalf("got %q %v, want %q", id, ok, want)
			}
		}
	}
	if want != "b" {
		t.Errorf("tie-break = %q, want b", want)
	}
}

func TestPaneSessionSkipsGone(t *testing.T) {
	now := time.Now()
	ss := []agent.Session{
		newSess("codex", "a", "/r", now, true),
		newSess("codex", "b", "/r", now.Add(time.Minute), true),
	}
	p := panes.Pane{ID: "%1", Command: "codex", Path: "/r"}
	if id, ok := paneSession(p, "", ss, map[string]bool{"b": true}); !ok || id != "a" {
		t.Errorf("got %q %v", id, ok)
	}
}

func TestPaneSessionNoAgent(t *testing.T) {
	p := panes.Pane{ID: "%1", Command: "zsh", Path: "/r"}
	ss := []agent.Session{newSess("codex", "a", "/r", time.Now(), true)}
	if id, ok := paneSession(p, "", ss, nil); ok {
		t.Errorf("got %q %v", id, ok)
	}
}

// ---- focus following in the model ----

type fakePanes struct {
	ps  []panes.Pane
	err error
}

func (f *fakePanes) Panes(string) ([]panes.Pane, error) { return f.ps, f.err }

// setActive makes pane id the active one.
func (f *fakePanes) setActive(id string) {
	for i := range f.ps {
		f.ps[i].Active = f.ps[i].ID == id
	}
}

// focusSource lists the live claude sessions of ids, each started a minute after the previous.
func focusSource(ids ...string) *fakeSource {
	now := time.Now()
	src := &fakeSource{snaps: map[string]agent.Snapshot{}}
	for i, id := range ids {
		s := newSess("claude", id, "/r", now.Add(time.Duration(i)*time.Minute), true)
		s.Updated = now
		src.sessions = append(src.sessions, s)
		src.snaps[id] = agent.Snapshot{Session: s}
	}
	return src
}

// focusModel is a model in pane %3 over src with the agents panel focused.
func focusModel(t *testing.T, src *fakeSource, fp *fakePanes) *Model {
	t.Helper()
	m := newTestModelOpts(t, src, Options{Pane: "%3", Panes: fp})
	m.hookDir = t.TempDir()
	m.worktrees = []git.Worktree{{Path: "/r"}} // the fake panes sit in /r
	m.activity, m.focus = actAgents, pAgent
	return m
}

func hookFile(t *testing.T, m *Model, pane, id string) {
	t.Helper()
	f := filepath.Join(m.hookDir, "claude-deck-"+pane+".session")
	if id == "" {
		if err := os.Remove(f); err != nil {
			t.Fatal(err)
		}
		return
	}
	if err := os.WriteFile(f, []byte(id+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func threePanes() *fakePanes {
	return &fakePanes{ps: []panes.Pane{
		{ID: "%1", Command: "claude", Path: "/r"},
		{ID: "%2", Command: "claude", Path: "/r", Active: true},
		{ID: "%3", Command: "decsr-tui", Path: "/r"},
	}}
}

func TestFocusFollowsFocusedPane(t *testing.T) {
	fp := threePanes()
	m := focusModel(t, focusSource("A", "B"), fp)
	hookFile(t, m, "1", "A")
	hookFile(t, m, "2", "B")
	act := m.activity
	tick(m)
	if m.agents.pin != "B" || !m.agents.follow || m.agents.list.key != "B" || m.activity != act {
		t.Fatalf("pin %q follow %v key %q activity %v", m.agents.pin, m.agents.follow, m.agents.list.key, m.activity)
	}
	if !m.agentPanes {
		t.Error("agentPanes false with agent panes around")
	}
	fp.setActive("%1")
	tick(m)
	if m.agents.pin != "A" || m.agents.list.key != "A" {
		t.Fatalf("pin %q key %q, want A", m.agents.pin, m.agents.list.key)
	}
}

func TestFocusBackToSamePaneKeepsSelection(t *testing.T) {
	fp := threePanes()
	m := focusModel(t, focusSource("A", "B"), fp)
	hookFile(t, m, "2", "B")
	tick(m)
	press(m, "j")
	if m.agents.follow {
		t.Fatal("j left follow on")
	}
	key := m.agents.list.key
	fp.setActive("%3")
	tick(m)
	fp.setActive("%2")
	tick(m)
	if m.agents.follow || m.agents.list.key != key {
		t.Fatalf("follow %v key %q, want off and %q", m.agents.follow, m.agents.list.key, key)
	}
}

func TestFocusFollowsNewIDInSamePane(t *testing.T) {
	fp := threePanes()
	m := focusModel(t, focusSource("A", "B"), fp)
	hookFile(t, m, "2", "B")
	tick(m)
	hookFile(t, m, "2", "C")
	tick(m)
	if m.agents.pin != "C" {
		t.Fatalf("pin %q, want C", m.agents.pin)
	}
}

func TestFocusListerErrorFallsBack(t *testing.T) {
	fp := threePanes()
	m := focusModel(t, focusSource("A"), fp)
	hookFile(t, m, "2", "A")
	tick(m)
	if !m.agentPanes {
		t.Fatal("agentPanes false")
	}
	fp.err = errors.New("no tmux")
	tick(m)
	if m.popup != nil || m.agentPanes {
		t.Fatalf("popup %v agentPanes %v", m.popup != nil, m.agentPanes)
	}
	now := time.Now()
	n := newSess("claude", "N", "/r", now.Add(time.Hour), true)
	n.Updated = now
	m.src.(*fakeSource).sessions = append(m.src.(*fakeSource).sessions, n)
	m.src.(*fakeSource).snaps["N"] = agent.Snapshot{Session: n}
	press(m, "R")
	tick(m)
	if m.agents.pin != "N" || !m.agents.follow {
		t.Fatalf("pin %q follow %v, want N", m.agents.pin, m.agents.follow)
	}
}

func TestFocusVanishedHookExcluded(t *testing.T) {
	fp := threePanes()
	m := focusModel(t, focusSource("O", "A"), fp)
	hookFile(t, m, "2", "A")
	tick(m)
	hookFile(t, m, "2", "")
	tick(m)
	if !m.gone["A"] {
		t.Error("A not marked gone")
	}
	if m.agents.pin != "O" {
		t.Fatalf("pin %q, want the older O", m.agents.pin)
	}
}

func TestAgentPanesBlockNewestFallback(t *testing.T) {
	fp := threePanes()
	src := focusSource("A", "B")
	m := focusModel(t, src, fp)
	hookFile(t, m, "1", "A")
	hookFile(t, m, "2", "B")
	tick(m)
	if m.agents.pin != "B" {
		t.Fatalf("pin %q, want B", m.agents.pin)
	}
	now := time.Now()
	n := newSess("claude", "N", "/r", now.Add(time.Hour), true)
	n.Updated = now
	src.sessions = append(src.sessions, n)
	src.snaps["N"] = agent.Snapshot{Session: n}
	press(m, "R")
	tick(m)
	if m.agents.pin != "B" {
		t.Fatalf("pin %q, want B kept while agent panes exist", m.agents.pin)
	}
}

func TestNewestSessionWithoutPanes(t *testing.T) {
	src := focusSource("A")
	m := newTestModelOpts(t, src, Options{})
	m.activity, m.focus = actAgents, pAgent
	if m.agents.pin == "N" {
		t.Fatal("pinned too early")
	}
	now := time.Now()
	n := newSess("claude", "N", "/r", now.Add(time.Hour), true)
	n.Updated = now
	src.sessions = append(src.sessions, n)
	src.snaps["N"] = agent.Snapshot{Session: n}
	press(m, "R")
	tick(m)
	if m.agents.pin != "N" || !m.agents.follow {
		t.Fatalf("pin %q follow %v, want N", m.agents.pin, m.agents.follow)
	}
}

func TestFollowToggleResumesFocusedPane(t *testing.T) {
	fp := threePanes()
	m := focusModel(t, focusSource("A", "B"), fp)
	hookFile(t, m, "2", "B")
	tick(m)
	press(m, "f")
	if m.agents.follow || m.agents.pin != "" {
		t.Fatalf("follow %v pin %q after f, want off", m.agents.follow, m.agents.pin)
	}
	press(m, "f")
	if !m.agents.follow || m.agents.pin != "B" {
		t.Fatalf("follow %v pin %q after f f, want on and B", m.agents.follow, m.agents.pin)
	}
}

var _ tea.Msg = focusMsg{}

func TestFocusPinSurvivesUntilListed(t *testing.T) {
	fp := threePanes()
	src := focusSource("A", "B")
	m := focusModel(t, src, fp)
	hookFile(t, m, "2", "B")
	tick(m)
	hookFile(t, m, "2", "C")
	tick(m)
	press(m, "R")
	if m.agents.pin != "C" {
		t.Fatalf("pin %q after a listing without C, want C", m.agents.pin)
	}
	now := time.Now()
	c := newSess("claude", "C", "/r", now.Add(time.Hour), true)
	c.Updated = now
	src.sessions = append(src.sessions, c)
	src.snaps["C"] = agent.Snapshot{Session: c, Activities: []agent.Activity{
		{ID: "ct1", Kind: agent.KindSubagent, State: agent.StateRunning, Title: "Explore: c", SubagentID: "sc1"},
	}, Subagents: []agent.Subagent{{ID: "sc1", Type: "Explore", Activities: []agent.Activity{
		{ID: "cc1", Kind: agent.KindRead, State: agent.StateRunning, Title: "Read c.go", At: now},
	}}}}
	press(m, "R")
	tick(m)
	tick(m)
	if m.agents.pin != "C" || m.agents.list.key != "C" && m.agents.list.key != subKey("C", "sc1") {
		t.Fatalf("pin %q key %q, want C", m.agents.pin, m.agents.list.key)
	}
}

func TestDockPinSurvivesUnlistedSessionFile(t *testing.T) {
	f := filepath.Join(t.TempDir(), "claude-deck-9.session")
	if err := os.WriteFile(f, []byte("D\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	m := newTestModelOpts(t, focusSource("A"), Options{SessionFile: f})
	press(m, "R")
	m.agents.pin = "D"
	press(m, "R")
	if m.dockSession != "D" || m.agents.pin != "D" {
		t.Fatalf("dock %q pin %q, want D kept", m.dockSession, m.agents.pin)
	}
}

func TestWorktreeSwitchDoesNotFollowKnownSessions(t *testing.T) {
	m := newTestModelOpts(t, focusSource("A", "B"), Options{})
	drain(m, m.switchRepo(newTestModel(t, nil).repo.Dir))
	if m.agents.pin != "" {
		t.Fatalf("pin %q after a switch, want none", m.agents.pin)
	}
	now := time.Now()
	n := newSess("claude", "N", "/r", now.Add(time.Hour), true)
	n.Updated = now
	src := m.src.(*fakeSource)
	src.sessions = append(src.sessions, n)
	src.snaps["N"] = agent.Snapshot{Session: n}
	press(m, "R")
	if m.agents.pin != "N" {
		t.Fatalf("pin %q, want N: a later new session is followed", m.agents.pin)
	}
}

func TestFocusRepinsAfterWorktreeSwitch(t *testing.T) {
	fp := threePanes()
	m := focusModel(t, focusSource("A", "B"), fp)
	hookFile(t, m, "2", "B")
	tick(m)
	drain(m, m.switchRepo(newTestModel(t, nil).repo.Dir))
	if m.agents.pin != "" {
		t.Fatalf("pin %q after the switch", m.agents.pin)
	}
	tick(m)
	if m.agents.pin != "B" {
		t.Fatalf("pin %q, want B re-pinned", m.agents.pin)
	}
}

func TestFollowToggleIgnoresUnlistedFocusSession(t *testing.T) {
	fp := threePanes()
	m := focusModel(t, focusSource("A"), fp)
	hookFile(t, m, "2", "Z")
	tick(m)
	if m.agents.pin != "Z" {
		t.Fatalf("pin %q, want Z", m.agents.pin)
	}
	press(m, "f", "f")
	if !m.agents.follow || m.agents.pin != "" {
		t.Fatalf("follow %v pin %q, want on and no pin", m.agents.follow, m.agents.pin)
	}
}

func TestFocusIgnoresUnlistedHookOutsideRepo(t *testing.T) {
	fp := threePanes()
	m := focusModel(t, focusSource("A", "B"), fp)
	hookFile(t, m, "2", "B")
	tick(m)
	if m.agents.pin != "B" {
		t.Fatalf("pin %q, want B", m.agents.pin)
	}
	fp.ps[1].Path = "/other"
	hookFile(t, m, "2", "Z")
	tick(m)
	if m.agents.pin != "B" {
		t.Fatalf("pin %q after a foreign unlisted hook, want B", m.agents.pin)
	}
	fp.ps[1].Path = "/r/sub"
	hookFile(t, m, "2", "C")
	tick(m)
	if m.agents.pin != "C" {
		t.Fatalf("pin %q after an unlisted hook inside the repo, want C", m.agents.pin)
	}
}
