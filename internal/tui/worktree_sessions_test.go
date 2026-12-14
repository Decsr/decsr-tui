package tui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/Decsr/decsr-tui/internal/agent"
	"github.com/Decsr/decsr-tui/internal/git"
)

// twoWorktrees is a model over a repository with a second worktree on branch
// feat/tests: live1 runs in the open one, old1 in the other. It returns the
// model, its source and the two paths.
func twoWorktrees(t *testing.T) (m *Model, src *fakeSource, main, wt string) {
	t.Helper()
	return worktreesAt(t, false)
}

// nestedWorktrees is twoWorktrees with the second worktree under the first,
// at <main>/.worktrees/x.
func nestedWorktrees(t *testing.T) (m *Model, src *fakeSource, main, wt string) {
	t.Helper()
	return worktreesAt(t, true)
}

func worktreesAt(t *testing.T, nested bool) (m *Model, src *fakeSource, main, wt string) {
	t.Helper()
	src = twoSessions()
	live, old := src.sessions[0], src.sessions[1]
	src.sessions = nil
	m = newStartupModel(t, src, Options{})
	main = m.repo.Dir
	wt = filepath.Join(tempDir(t), "wt-tests")
	if nested {
		wt = filepath.Join(main, ".worktrees", "x")
	}
	gitIn(t, main, "worktree", "add", "-q", "-b", "feat/tests", wt)
	src.byDir = map[string][]agent.Session{main: {live}, wt: {old}}
	press(m, "R")
	tick(m)
	return m, src, main, wt
}

// lineWith is the stripped line of the view that holds s.
func lineWith(m *Model, s string) string {
	for _, l := range strings.Split(ansi.Strip(m.View()), "\n") {
		if strings.Contains(l, s) {
			return l
		}
	}
	return ""
}

func TestSessionsOfEveryWorktree(t *testing.T) {
	m, src, main, wt := twoWorktrees(t)
	var sawMain, sawWt bool
	for _, d := range src.called {
		sawMain = sawMain || agent.SameDir(d, main)
		sawWt = sawWt || agent.SameDir(d, wt)
	}
	if !sawMain || !sawWt {
		t.Fatalf("Sessions called with %v, want both %s and %s", src.called, main, wt)
	}
	if _, ok := m.store.session("live1"); !ok {
		t.Fatal("live1 not listed")
	}
	if _, ok := m.store.session("old1"); !ok {
		t.Fatal("old1 not listed")
	}
	if w, other := m.sessionHome("old1"); w.Branch != "feat/tests" || !other {
		t.Fatalf("old1 home = %+v other=%v", w, other)
	}
	if _, other := m.sessionHome("live1"); other {
		t.Fatal("live1 should be in the open worktree")
	}
	press(m, pk(pAgent))
	if l := lineWith(m, "Add tests"); !strings.Contains(l, "[feat/tests]") {
		t.Fatalf("tree row of Add tests = %q", l)
	}
	if l := lineWith(m, "Fix login"); l == "" || strings.Contains(l, "[") {
		t.Fatalf("tree row of Fix login = %q", l)
	}
	press(m, pk(pStatus))
	var oldRow, liveRow string
	for _, r := range m.dashSessionRows(80) {
		r = ansi.Strip(r)
		if strings.Contains(r, "Add tests") {
			oldRow = r
		}
		if strings.Contains(r, "Fix login") {
			liveRow = r
		}
	}
	if !strings.Contains(oldRow, "[feat/tests]") {
		t.Fatalf("dashboard row of Add tests = %q", oldRow)
	}
	if liveRow == "" || strings.Contains(liveRow, "[") {
		t.Fatalf("dashboard row of Fix login = %q", liveRow)
	}
}

func TestWorktreeChip(t *testing.T) {
	m := newTestModel(t, nil)
	other := func(w git.Worktree) string {
		w.Path = filepath.Join(m.repo.Dir, "..", "elsewhere")
		m.where = map[string]git.Worktree{"s": w}
		return ansi.Strip(m.homeChip("s"))
	}
	if got := other(git.Worktree{Branch: "b"}); got != "[b]" {
		t.Fatalf("branch chip = %q", got)
	}
	if got := other(git.Worktree{Detached: true, Head: "0123456789abcdef"}); got != "[0123456]" {
		t.Fatalf("detached chip = %q", got)
	}
	m.where = map[string]git.Worktree{"s": {Path: "/x/y/wt-name"}}
	if got := ansi.Strip(m.homeChip("s")); got != "[wt-name]" {
		t.Fatalf("path chip = %q", got)
	}
	got := other(git.Worktree{Branch: strings.Repeat("a", 40)})
	if !strings.HasSuffix(got, "…]") || ansi.StringWidth(got) > 22 {
		t.Fatalf("long chip = %q (%d cells)", got, ansi.StringWidth(got))
	}
	m.where = map[string]git.Worktree{"s": {Path: m.repo.Dir, Branch: "main"}}
	if got := m.homeChip("s"); got != "" {
		t.Fatalf("open worktree chip = %q", got)
	}
	if got := m.homeChip("unknown"); got != "" {
		t.Fatalf("unknown session chip = %q", got)
	}
}

func TestFilterFindsASessionByItsWorktree(t *testing.T) {
	m, _, _, _ := twoWorktrees(t)
	press(m, pk(pAgent), "/")
	typeText(m, "feat/tests")
	press(m, "enter")
	if lineWith(m, "Add tests") == "" || lineWith(m, "Fix login") != "" {
		t.Fatalf("filtered view:\n%s", ansi.Strip(m.View()))
	}
}

func TestSessionListedTwiceBelongsToItsCwd(t *testing.T) {
	m, src, main, wt := twoWorktrees(t)
	old := src.byDir[wt][0]
	old.Cwd = wt
	src.byDir[main] = append(src.byDir[main], old)
	src.byDir[wt] = []agent.Session{old}
	press(m, "R")
	tick(m)
	if w, other := m.sessionHome("old1"); !other || !agent.SameDir(w.Path, wt) {
		t.Fatalf("old1 home = %+v other=%v", w, other)
	}
	n := 0
	for _, s := range m.store.sessions {
		if s.ID == "old1" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("old1 listed %d times", n)
	}
}

func TestListingSkipsABrokenWorktree(t *testing.T) {
	m, src, main, wt := twoWorktrees(t)
	src.dirErr = map[string]error{wt: errors.New("gone")}
	press(m, "R")
	tick(m)
	if _, ok := m.store.session("live1"); !ok {
		t.Fatal("live1 dropped")
	}
	if _, ok := m.store.session("old1"); !ok {
		t.Fatal("old1 dropped at once")
	}
	if w, other := m.sessionHome("old1"); !other || w.Branch != "feat/tests" {
		t.Fatalf("old1 lost its chip: %+v %v", w, other)
	}
	if m.popup != nil {
		t.Fatal("a popup is open")
	}
	src.dirErr = map[string]error{main: errors.New("gone")}
	before := append([]agent.Session(nil), m.store.sessions...)
	press(m, "R")
	tick(m)
	if len(m.store.sessions) != len(before) {
		t.Fatalf("store changed: %v -> %v", before, m.store.sessions)
	}
	for i := range before {
		if before[i].ID != m.store.sessions[i].ID {
			t.Fatalf("store changed: %v -> %v", before, m.store.sessions)
		}
	}
}

func TestListingsDoNotOverlap(t *testing.T) {
	m, src, _, _ := twoWorktrees(t)
	src.gate = make(chan struct{})
	first := m.sessionsCmd(true)
	if first == nil {
		t.Fatal("no first command")
	}
	if m.sessionsCmd(true) != nil {
		t.Fatal("a second listing started while one is in flight")
	}
	done := make(chan interface{}, 1)
	go func() { done <- first() }()
	close(src.gate)
	msg := <-done
	pump(m, msg)
	if m.listing {
		t.Fatal("listing still set after the message")
	}
	if m.sessionsCmd(true) == nil {
		t.Fatal("no command after the listing ended")
	}
	n := len(m.store.sessions)
	pump(m, sessionsMsg{dir: "/elsewhere"})
	if len(m.store.sessions) != n || !m.listing {
		t.Fatalf("stale message changed state: %d sessions, listing=%v", len(m.store.sessions), m.listing)
	}
}

func TestStartupOnAgentsForALiveSessionElsewhere(t *testing.T) {
	src := twoSessions()
	live := src.sessions[0]
	dir := tempDir(t)
	gitIn(t, dir, "init", "-q", "-b", "main")
	gitIn(t, dir, "config", "user.name", "Test")
	gitIn(t, dir, "config", "user.email", "t@example.com")
	gitIn(t, dir, "config", "commit.gpgsign", "false")
	writeFile(t, dir, "a.txt", "x\n")
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", "init")
	wt := filepath.Join(tempDir(t), "wt-tests")
	gitIn(t, dir, "worktree", "add", "-q", "-b", "feat/tests", wt)
	src.sessions = nil
	src.byDir = map[string][]agent.Session{wt: {live}}
	m, err := New(dir, src, Options{})
	if err != nil {
		t.Fatal(err)
	}
	pump(m, tea.WindowSizeMsg{Width: 120, Height: 40})
	drain(m, m.startup())
	if m.focus != pAgent {
		t.Fatalf("focus = %v, want Agents", m.focus)
	}
}

// hasKey is true when a binding of the focused panel has the key k.
func hasKey(m *Model, k string) bool {
	for _, b := range m.bindings() {
		if b.key == k {
			return true
		}
	}
	return false
}

// selectSession puts the tree cursor on the session sid.
func selectSession(m *Model, sid string) {
	press(m, pk(pAgent))
	m.agents.list.key = sid
	m.agents.follow = false
	tick(m)
}

func TestSwitchToTheWorktreeOfASession(t *testing.T) {
	m, _, _, wt := twoWorktrees(t)
	selectSession(m, "old1")
	press(m, "w")
	tick(m)
	if !agent.SameDir(m.repo.Dir, wt) {
		t.Fatalf("repo = %s, want %s", m.repo.Dir, wt)
	}
	if m.focus != pAgent {
		t.Fatalf("focus = %v, want Agents", m.focus)
	}
	if r, ok := m.agentSel(); !ok || r.sid != "old1" {
		t.Fatalf("selected row = %+v", r)
	}
	if c := m.homeChip("old1"); c != "" {
		t.Fatalf("old1 chip = %q", c)
	}
	if c := ansi.Strip(m.homeChip("live1")); !strings.Contains(c, "main") {
		t.Fatalf("live1 chip = %q", c)
	}
	if m.reopen != "" {
		t.Fatalf("reopen = %q", m.reopen)
	}
	if !strings.Contains(strings.Join(m.log.last(200), "\n"), "switched to worktree") {
		t.Fatal("no switch in the command log")
	}
}

func TestSwitchKeyOnlyForAnotherWorktree(t *testing.T) {
	m, _, main, _ := twoWorktrees(t)
	selectSession(m, "live1")
	press(m, "w")
	if m.repo.Dir != main || m.popup != nil || m.reopen != "" {
		t.Fatalf("w acted on a session of the open worktree: %s %v", m.repo.Dir, m.popup)
	}
	if hasKey(m, "w") {
		t.Fatal("w is bound for a session of the open worktree")
	}
	selectSession(m, "old1")
	if !hasKey(m, "w") {
		t.Fatal("w is not bound for a session of another worktree")
	}
}

func TestSwitchFromADrill(t *testing.T) {
	m, _, main, wt := twoWorktrees(t)
	selectSession(m, "live1")
	m.openDrill("live1", "live1")
	press(m, "w")
	if m.repo.Dir != main || m.agents.drill == nil {
		t.Fatal("w acted inside a drill of the open worktree")
	}
	m.agents.drill = nil
	selectSession(m, "old1")
	m.openDrill("old1", "old1")
	if !hasKey(m, "w") {
		t.Fatal("w is not bound inside the drill of old1")
	}
	press(m, "w")
	tick(m)
	if !agent.SameDir(m.repo.Dir, wt) || m.agents.drill != nil {
		t.Fatalf("repo = %s, drill = %v", m.repo.Dir, m.agents.drill)
	}
	if r, ok := m.agentSel(); !ok || r.sid != "old1" {
		t.Fatalf("selected row = %+v", r)
	}
}

func TestSwitchToAnUnopenableWorktree(t *testing.T) {
	m, _, main, _ := twoWorktrees(t)
	m.where["old1"] = git.Worktree{Path: filepath.Join(tempDir(t), "nope"), Branch: "x"}
	selectSession(m, "old1")
	press(m, "w")
	if m.popup == nil || m.popup.kind != pkError {
		t.Fatalf("popup = %+v, want an error", m.popup)
	}
	if m.repo.Dir != main || m.reopen != "" {
		t.Fatalf("repo = %s, reopen = %q", m.repo.Dir, m.reopen)
	}
}

func TestMissingWorktreeIsNotListed(t *testing.T) {
	m, src, _, wt := twoWorktrees(t)
	if err := os.RemoveAll(wt); err != nil {
		t.Fatal(err)
	}
	src.called = nil
	press(m, "R")
	press(m, "R")
	if _, ok := m.store.session("old1"); ok {
		t.Fatal("old1 of a missing worktree is still listed")
	}
	for _, d := range src.called {
		if agent.SameDir(d, wt) {
			t.Fatalf("Sessions asked for the missing worktree: %v", src.called)
		}
	}
	if _, ok := m.store.session("live1"); !ok {
		t.Fatal("live1 dropped")
	}
}

func TestOpenDirectoryListedWithoutGit(t *testing.T) {
	m, src, main, _ := twoWorktrees(t)
	if err := os.RemoveAll(filepath.Join(main, ".git")); err != nil {
		t.Fatal(err)
	}
	src.byDir[main] = append(src.byDir[main], agent.Session{Runner: "claude", ID: "new1", Title: "New", Updated: time.Now()})
	press(m, "R")
	if _, ok := m.store.session("new1"); !ok {
		t.Fatal("a session of the open directory is not listed")
	}
}

func TestLongTitleKeepsItsChip(t *testing.T) {
	m, src, _, wt := twoWorktrees(t)
	src.byDir[wt][0].Title = "Write the tests for the login redirect"
	press(m, "R")
	tick(m)
	press(m, pk(pAgent))
	resize(m, 140, 40)
	l := lineWith(m, "Write the")
	if !strings.Contains(l, "[feat/tests]") || !strings.Contains(l, "…") {
		t.Fatalf("tree row = %q", l)
	}
	var row string
	for _, r := range m.dashSessionRows(60) {
		if r = ansi.Strip(r); strings.Contains(r, "Write the tests") {
			row = r
		}
	}
	if !strings.Contains(row, "[feat/tests]") {
		t.Fatalf("dashboard row = %q", row)
	}
}

// refresh runs one periodic listing, the way the status tick asks for it.
func refresh(m *Model) {
	for {
		if cmd := m.sessionsEvery(); cmd != nil {
			drain(m, cmd)
			return
		}
	}
}

// callsOf counts how often Sessions was asked for dir.
func callsOf(src *fakeSource, dir string) int {
	n := 0
	for _, d := range src.called {
		if agent.SameDir(d, dir) {
			n++
		}
	}
	return n
}

func TestPeriodicListingsAreMostlyPartial(t *testing.T) {
	m, src, main, wt := twoWorktrees(t)
	src.called = nil
	for i := 0; i < 10; i++ {
		if i == 2 {
			src.byDir[main] = append(src.byDir[main], agent.Session{Runner: "claude", ID: "new1", Title: "New", Updated: time.Now()})
		}
		refresh(m)
		if w, other := m.sessionHome("old1"); !other || w.Branch != "feat/tests" {
			t.Fatalf("refresh %d: old1 home = %+v other=%v", i, w, other)
		}
		if i >= 2 {
			if _, ok := m.store.session("new1"); !ok {
				t.Fatalf("refresh %d: new1 not listed", i)
			}
		}
	}
	if n := callsOf(src, main); n != 10 {
		t.Fatalf("open directory asked %d times, want 10", n)
	}
	if n := callsOf(src, wt); n != 2 {
		t.Fatalf("second worktree asked %d times, want 2", n)
	}
	src.called = nil
	press(m, "R")
	if callsOf(src, wt) != 1 {
		t.Fatalf("R did not list the second worktree: %v", src.called)
	}
}

func TestPartialListingKeepsTheCwdHome(t *testing.T) {
	m, src, main, wt := twoWorktrees(t)
	old := src.byDir[wt][0]
	old.Cwd = wt
	src.byDir[main] = append(src.byDir[main], old)
	press(m, "R")
	refresh(m)
	if w, other := m.sessionHome("old1"); !other || !agent.SameDir(w.Path, wt) {
		t.Fatalf("old1 home = %+v other=%v", w, other)
	}
}

func TestSecondSwitchDropsTheReopen(t *testing.T) {
	m, _, main, _ := twoWorktrees(t)
	selectSession(m, "old1")
	m.Update(keyMsgFromString("w")) // its commands never run
	drain(m, m.switchRepo(main))
	if m.reopen != "" || m.focus == pAgent {
		t.Fatalf("reopen = %q, focus = %v", m.reopen, m.focus)
	}
}

func TestWhereDeepestWorktree(t *testing.T) {
	m, src, main, wt := nestedWorktrees(t)
	old := src.byDir[wt][0]
	old.Cwd = filepath.Join(wt, "sub")
	src.byDir[main] = append(src.byDir[main], old)
	src.byDir[wt] = []agent.Session{old}
	press(m, "R")
	tick(m)
	if w, other := m.sessionHome("old1"); !other || !agent.SameDir(w.Path, wt) {
		t.Fatalf("old1 home = %+v other=%v, want %s", w, other, wt)
	}
}

func TestPartialListingDeepestWorktree(t *testing.T) {
	m, src, main, wt := nestedWorktrees(t)
	old := src.byDir[wt][0]
	old.Cwd = filepath.Join(wt, "sub")
	src.byDir[main] = append(src.byDir[main], old)
	msg := m.sessionsCmd(false)()
	sm, ok := msg.(sessionsMsg)
	if !ok || !sm.partial {
		t.Fatalf("msg = %#v", msg)
	}
	if w := sm.where["old1"]; !agent.SameDir(w.Path, wt) {
		t.Fatalf("where = %+v, want %s", w, wt)
	}
}
