package tui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Decsr/decsr-tui/internal/git"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/Decsr/decsr-tui/internal/agent"
	"github.com/Decsr/decsr-tui/internal/ui"
)

// twoSessions is a live session with two subagents and an idle one, each with
// its own snapshot.
func twoSessions() *fakeSource {
	now := time.Now()
	live := agent.Session{Runner: "claude", ID: "live1", Title: "Fix login", Live: true, Updated: now}
	old := agent.Session{Runner: "claude", ID: "old1", Title: "Add tests", Updated: now.Add(-time.Hour)}
	return &fakeSource{
		sessions: []agent.Session{live, old},
		snaps: map[string]agent.Snapshot{
			"live1": {
				Session: live,
				Usage:   agent.Usage{Input: 41000},
				Activities: []agent.Activity{
					{ID: "u1", Kind: agent.KindUser, State: agent.StateDone, Title: "do it", Detail: "do it"},
					{ID: "t1", Kind: agent.KindSubagent, State: agent.StateRunning, Title: "Explore: map", SubagentID: "sa1"},
					{ID: "t2", Kind: agent.KindSubagent, State: agent.StateDone, Title: "Plan: steps", SubagentID: "sa2"},
				},
				Subagents: []agent.Subagent{
					{ID: "sa1", Type: "Explore", Description: "map the auth code", Usage: agent.Usage{Output: 3100}, Activities: []agent.Activity{
						{ID: "c1", Kind: agent.KindSearch, State: agent.StateDone, Title: "Grep main"},
						{ID: "c2", Kind: agent.KindRead, State: agent.StateRunning, Title: "Read x.go"},
					}},
					{ID: "sa2", Type: "Plan", Finished: true, Activities: []agent.Activity{
						{ID: "p1", Kind: agent.KindMessage, State: agent.StateDone, Title: "The plan", Detail: "The plan"},
					}},
				},
			},
			"old1": {
				Session:    old,
				Activities: []agent.Activity{{ID: "o1", Kind: agent.KindMessage, State: agent.StateDone, Title: "All done", Detail: "All done"}},
			},
		},
	}
}

// agentsModel is a model over src with one tick done and a fast tick.
func agentsModel(t *testing.T, src *fakeSource) *Model {
	t.Helper()
	m := newTestModel(t, src)
	pump(m, agentTickMsg{})
	return m
}

func tick(m *Model) { pump(m, agentTickMsg{}) }

// subKey is the list key of a subagent row.
func subKey(sid, node string) string { return sid + "\x1f" + node }

func selKey(m *Model) string {
	r, _ := m.agentSel()
	return r.key
}

// cloneSnap copies the activity slices, so the store keeps the snapshot it holds.
func cloneSnap(s agent.Snapshot) agent.Snapshot {
	s.Activities = append([]agent.Activity(nil), s.Activities...)
	subs := make([]agent.Subagent, len(s.Subagents))
	for i, sb := range s.Subagents {
		sb.Activities = append([]agent.Activity(nil), sb.Activities...)
		subs[i] = sb
	}
	s.Subagents = subs
	return s
}

// editSnap changes the snapshot the source gives for session id.
func editSnap(src *fakeSource, id string, fn func(*agent.Snapshot)) {
	s := cloneSnap(src.snaps[id])
	fn(&s)
	src.snaps[id] = s
}

// addRunningSub adds a running subagent and the activity that started it.
func addRunningSub(src *fakeSource, id, sid string) {
	editSnap(src, id, func(s *agent.Snapshot) {
		s.Activities = append(s.Activities, agent.Activity{ID: "t-" + sid, Kind: agent.KindSubagent, State: agent.StateRunning, Title: "Review: " + sid, SubagentID: sid})
		s.Subagents = append(s.Subagents, agent.Subagent{ID: sid, Type: "Review", Activities: []agent.Activity{
			{ID: "r-" + sid, Kind: agent.KindRead, State: agent.StateRunning, Title: "Read y.go"},
		}})
	})
}

func TestAgentsTreeRows(t *testing.T) {
	m := agentsModel(t, twoSessions())
	var keys []string
	for _, r := range m.agentRows() {
		keys = append(keys, r.key)
	}
	if want := []string{"live1", subKey("live1", "sa1"), subKey("live1", "sa2"), "old1"}; !reflect.DeepEqual(keys, want) {
		t.Fatalf("rows = %q, want %q", keys, want)
	}
	resize(m, 200, 50) // at 120 columns the panel cuts the title of the node row
	press(m, pk(pAgent))
	v := plain(m)
	g := runnerGlyph("claude", iconsUnicode)
	for _, want := range []string{"▾ ● " + g + " Fix login", "├", "Explore · map the auth code", "└", "Plan", "▸ ○ " + g + " Add tests",
		"Sessions · follow", "44k", "3.1k"} {
		if !strings.Contains(v, want) {
			t.Errorf("view lacks %q:\n%s", want, v)
		}
	}
}

func TestAgentsFoldAndTrackers(t *testing.T) {
	m := agentsModel(t, twoSessions())
	press(m, pk(pAgent), "f") // follow off
	check := func(step string, want ...string) {
		t.Helper()
		if got := trackedIDs(m.store); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: tracked = %v, want %v", step, got, want)
		}
	}
	check("start", "live1")
	press(m, "G")
	check("G without a tick", "live1")
	tick(m)
	check("G, tick", "live1", "old1")
	press(m, "k")
	tick(m)
	check("k, tick", "live1")
	press(m, "G", " ")
	if !m.store.unfolded["old1"] {
		t.Fatal("space should unfold old1")
	}
	check("space, no tick", "live1", "old1")
	press(m, "k")
	tick(m)
	check("unfolded, k, tick", "live1", "old1")
	press(m, "G", " ", "k")
	tick(m)
	check("folded, k, tick", "live1")
}

func TestAgentsFoldFromSubagentRow(t *testing.T) {
	m := agentsModel(t, twoSessions())
	m.agents.list.key = subKey("live1", "sa1")
	press(m, pk(pAgent), " ")
	if m.store.unfolded["live1"] || selKey(m) != "live1" || m.agents.follow {
		t.Fatalf("unfolded %v, row %q, follow %v", m.store.unfolded["live1"], selKey(m), m.agents.follow)
	}
	if n := len(m.agentRows()); n != 2 {
		t.Fatalf("rows after the fold = %d, want 2", n)
	}
}

func TestAgentsFollow(t *testing.T) {
	src := twoSessions()
	m := agentsModel(t, src)
	if !m.agents.follow || selKey(m) != subKey("live1", "sa1") || m.focus != pFiles {
		t.Fatalf("start: follow %v row %q focus %d", m.agents.follow, selKey(m), m.focus)
	}
	addRunningSub(src, "live1", "sa3")
	tick(m)
	if selKey(m) != subKey("live1", "sa3") || m.focus != pFiles {
		t.Fatalf("sa3: row %q focus %d", selKey(m), m.focus)
	}
	press(m, pk(pAgent), "k")
	if m.agents.follow {
		t.Fatal("k should turn follow off")
	}
	at := selKey(m)
	addRunningSub(src, "live1", "sa4")
	tick(m)
	if selKey(m) != at {
		t.Fatalf("selection moved to %q with follow off", selKey(m))
	}
	press(m, "f")
	if !m.agents.follow || selKey(m) != subKey("live1", "sa4") {
		t.Fatalf("f: follow %v row %q", m.agents.follow, selKey(m))
	}
	if !strings.Contains(m.noticeLine(), "follow on: the newest running node stays selected") {
		t.Fatalf("notice %q", m.noticeLine())
	}
	press(m, "f")
	if !strings.Contains(m.noticeLine(), "follow off") {
		t.Fatalf("notice %q", m.noticeLine())
	}
}

func TestAgentsFollowAcrossSessions(t *testing.T) {
	now := time.Now()
	a := agent.Session{Runner: "claude", ID: "a", Title: "A", Live: true, Updated: now, Started: now.Add(-10 * time.Minute)}
	b := agent.Session{Runner: "claude", ID: "b", Title: "B", Live: true, Updated: now, Started: now.Add(-9 * time.Minute)}
	src := &fakeSource{sessions: []agent.Session{a, b}, snaps: map[string]agent.Snapshot{"a": {Session: a}, "b": {Session: b}}}
	m := agentsModel(t, src)
	if selKey(m) != "b" {
		t.Fatalf("row %q, want b", selKey(m))
	}
	press(m, pk(pAgent), "f", " ", "G") // the session that started last is first
	if m.store.unfolded["b"] || selKey(m) != "a" {
		t.Fatalf("unfolded %v row %q", m.store.unfolded["b"], selKey(m))
	}
	press(m, "f")
	if selKey(m) != "b" || !m.store.unfolded["b"] {
		t.Fatalf("row %q unfolded %v", selKey(m), m.store.unfolded["b"])
	}
}

func TestFollowKeepsFocusAndPopup(t *testing.T) {
	src := twoSessions()
	m := agentsModel(t, src)
	press(m, "?")
	if m.popup == nil {
		t.Fatal("the help popup should be open")
	}
	addRunningSub(src, "live1", "sa3")
	tick(m)
	if m.popup == nil || m.focus != pFiles || selKey(m) != subKey("live1", "sa3") {
		t.Fatalf("popup %v focus %d row %q", m.popup != nil, m.focus, selKey(m))
	}
	press(m, "esc", "/")
	if !m.filtering {
		t.Fatal("inline filter should be active")
	}
	addRunningSub(src, "live1", "sa4")
	tick(m)
	if !m.filtering || m.focus != pFiles || selKey(m) != subKey("live1", "sa4") {
		t.Fatalf("filtering %v focus %d row %q", m.filtering, m.focus, selKey(m))
	}
}

func TestAgentsMainPane(t *testing.T) {
	m := agentsModel(t, twoSessions())
	press(m, pk(pAgent)) // the main pane shows what the focused panel selects
	if m.main.title != "Fix login › Explore · follow" {
		t.Fatalf("title %q", m.main.title)
	}
	press(m, "f", "home")
	if m.main.title != "Fix login" || !strings.Contains(plain(m), "Explore: map") {
		t.Fatalf("title %q:\n%s", m.main.title, plain(m))
	}
	press(m, "G")
	if v := plain(m); !strings.Contains(v, "old1") || !strings.Contains(v, "updated") {
		t.Fatalf("session facts missing:\n%s", v)
	}
	tick(m)
	if !strings.Contains(plain(m), "All done") {
		t.Fatalf("the loaded session is not shown:\n%s", plain(m))
	}
}

func TestAgentsHeaderStrip(t *testing.T) {
	m := agentsModel(t, twoSessions())
	head := func() string { return ansi.Strip(strings.Split(m.View(), "\n")[0]) }
	if h := head(); !strings.Contains(h, "claude") || !strings.Contains(h, "Explore") {
		t.Fatalf("header %q", h)
	}
	press(m, pk(pAgent), "G")
	tick(m)
	if h := head(); !strings.Contains(h, "claude") || strings.Contains(h, "Explore") {
		t.Fatalf("header %q", h)
	}
	e := newTestModel(t, nil)
	if h := ansi.Strip(strings.Split(e.View(), "\n")[0]); strings.Contains(h, "claude") {
		t.Fatalf("header %q", h)
	}
}

func TestMouseSelectionStopsFollow(t *testing.T) {
	m := agentsModel(t, twoSessions())
	press(m, pk(pAgent))
	if !m.agents.follow || selKey(m) == "live1" {
		t.Fatalf("start: follow %v row %q", m.agents.follow, selKey(m))
	}
	var pr panelRect
	for _, p := range m.layout().panels {
		if p.id == pAgent {
			pr = p
		}
	}
	pump(m, tea.MouseMsg{X: pr.x + 3, Y: pr.y + 1 + 1, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	if selKey(m) != "live1" || m.agents.follow {
		t.Fatalf("row %q follow %v", selKey(m), m.agents.follow)
	}
}

func TestAgentsPollErrorNotice(t *testing.T) {
	src := twoSessions()
	m := agentsModel(t, src)
	now := time.Now()
	m.clock = func() time.Time { return now }
	src.pollErr = map[string]error{"live1": errors.New("disk\ngone")}
	tick(m)
	if !strings.Contains(m.noticeLine(), "cannot read the session") {
		t.Fatalf("notice %q", m.noticeLine())
	}
	at := m.note.at
	now = now.Add(time.Second)
	tick(m)
	if !m.note.at.Equal(at) {
		t.Fatal("the same error was announced twice")
	}
	if n := len(strings.Split(m.View(), "\n")); n != m.h {
		t.Fatalf("view has %d lines, want %d", n, m.h)
	}
}

func TestAgentsManyIdleSessions(t *testing.T) {
	src := &fakeSource{snaps: map[string]agent.Snapshot{}}
	for i := 0; i < 60; i++ {
		s := agent.Session{Runner: "claude", ID: fmt.Sprintf("s%02d", i), Title: fmt.Sprintf("Task %d", i), Updated: time.Now().Add(-time.Duration(i+1) * time.Minute)}
		src.sessions = append(src.sessions, s)
		src.snaps[s.ID] = agent.Snapshot{Session: s}
	}
	m := agentsModel(t, src)
	press(m, pk(pAgent), "f")
	for i := 0; i < 59; i++ {
		press(m, "j")
		tick(m)
		if n := len(m.store.tracked); n > 1 {
			t.Fatalf("step %d: %d trackers open", i, n)
		}
	}
	if len(src.opened) != 60 || selKey(m) != "s59" {
		t.Fatalf("opened %d, row %q", len(src.opened), selKey(m))
	}
	resize(m, 80, 24)
	checkView(t, m, 80, 24)
}

func TestAgentsHostileTitles(t *testing.T) {
	useTheme(t, ui.ThemeDark)
	hostile := "\x1b[31mred\x1b[0m\x1b]0;pwned\x07\nline two " + strings.Repeat("x", 300)
	s := agent.Session{Runner: "claude", ID: "h1", Title: hostile, Live: true, Updated: time.Now()}
	src := &fakeSource{sessions: []agent.Session{s}, snaps: map[string]agent.Snapshot{"h1": {
		Session: s,
		Activities: []agent.Activity{
			{ID: "t1", Kind: agent.KindSubagent, State: agent.StateRunning, Title: "Explore: map", SubagentID: "sa1"},
		},
		Subagents: []agent.Subagent{{ID: "sa1", Type: hostile, Description: hostile, Activities: []agent.Activity{
			{ID: "c1", Kind: agent.KindRead, State: agent.StateRunning, Title: "Read x.go"},
		}}},
	}}}
	m := agentsModel(t, src)
	for _, sz := range matrix {
		resize(m, sz[0], sz[1])
		press(m, pk(pAgent))
		checkView(t, m, sz[0], sz[1])
		raw := m.View()
		for _, bad := range []string{"\x1b[31m", "\x1b]0;", "\x07"} {
			if strings.Contains(raw, bad) {
				t.Fatalf("%v: the view holds %q", sz, bad)
			}
		}
	}
}

func TestFinishedNotice(t *testing.T) {
	src := twoSessions()
	m := agentsModel(t, src)
	editSnap(src, "live1", func(s *agent.Snapshot) {
		for i := range s.Activities {
			s.Activities[i].State = agent.StateDone
		}
		for _, sb := range s.Subagents {
			for i := range sb.Activities {
				sb.Activities[i].State = agent.StateDone
			}
		}
	})
	tick(m)
	if !strings.Contains(m.noticeLine(), "claude finished") || !strings.Contains(m.noticeLine(), "Fix login") {
		t.Fatalf("notice %q", m.noticeLine())
	}
}

// withEdit gives sa1 of twoSessions() usage, a model and a finished edit.
func withEdit(src *fakeSource) {
	editSnap(src, "live1", func(s *agent.Snapshot) {
		sb := &s.Subagents[0]
		sb.Model = "claude-opus-4"
		sb.Usage = agent.Usage{Input: 1200, Output: 300, CacheRead: 20000, Context: 21000}
		sb.Activities = append(sb.Activities, agent.Activity{ID: "e1", Kind: agent.KindEdit, State: agent.StateDone,
			Title: "Edit x.go", File: "x.go", OldText: "a\nb", NewText: "a\nc", Added: 1, Removed: 1})
	})
}

func TestNodeLive(t *testing.T) {
	src := twoSessions()
	withEdit(src)
	m := agentsModel(t, src)
	resize(m, 120, 40)
	press(m, pk(pAgent))
	if selKey(m) != subKey("live1", "sa1") {
		t.Fatalf("selected %q", selKey(m))
	}
	v := plain(m)
	at := 0
	for _, want := range []string{"claude-opus-4", "ctx 21k / 200k", "Grep main", "x.go", "- b", "+ c"} {
		i := strings.Index(v[at:], want)
		if i < 0 {
			t.Fatalf("%q is missing or out of order after offset %d:\n%s", want, at, v)
		}
		at += i + len(want)
	}
	if !strings.Contains(v, "Fix login › Explore") {
		t.Errorf("pane title lacks the node:\n%s", v)
	}
	r, _ := m.agentSel()
	for h := 1; h <= 40; h++ {
		for _, w := range []int{20, 50, 100} {
			lines := m.nodeLive(r.node, w, h)
			if len(lines) > h {
				t.Fatalf("h=%d w=%d: %d rows", h, w, len(lines))
			}
			for _, l := range lines {
				if lenW(l) > w {
					t.Fatalf("h=%d w=%d: wide row %q", h, w, ansi.Strip(l))
				}
			}
		}
	}
}

func TestNodeLiveStall(t *testing.T) {
	src := twoSessions()
	last := time.Now().Add(-time.Hour)
	editSnap(src, "live1", func(s *agent.Snapshot) {
		for i := range s.Subagents[0].Activities {
			s.Subagents[0].Activities[i].At = last
		}
	})
	m := agentsModel(t, src)
	press(m, pk(pAgent))
	r, _ := m.agentSel()
	if !r.node.running() {
		t.Fatal("the node is not running")
	}
	m.clock = func() time.Time { return last.Add(2 * time.Minute) }
	got := ansi.Strip(strings.Join(m.nodeLive(r.node, 100, 20), "\n"))
	if !strings.Contains(got, "no activity for 2m") {
		t.Fatalf("no stall text:\n%s", got)
	}
}

func TestNodeLiveEmpty(t *testing.T) {
	live := agent.Session{Runner: "claude", ID: "e1", Title: "Empty", Live: true, Updated: time.Now()}
	src := &fakeSource{sessions: []agent.Session{live}, snaps: map[string]agent.Snapshot{"e1": {
		Session:   live,
		Subagents: []agent.Subagent{{ID: "sa1", Type: "Explore"}},
	}}}
	m := agentsModel(t, src)
	press(m, pk(pAgent))
	for _, key := range []string{"e1", subKey("e1", "sa1")} {
		m.agents.list.key = key
		m.syncMain()
		if v := plain(m); !strings.Contains(v, "waiting for the first output…") {
			t.Fatalf("%q: no waiting text:\n%s", key, v)
		}
		checkView(t, m, m.w, m.h)
	}
}

func TestAgentEventNamesAreSanitized(t *testing.T) {
	useTheme(t, ui.ThemeDark)
	src := twoSessions()
	m := agentsModel(t, src)
	resize(m, 200, 50)
	hostile := "\x1b[31mred\x1b[0m\x1b]0;pwned\x07\nline two"
	editSnap(src, "live1", func(s *agent.Snapshot) {
		s.Subagents = append(s.Subagents, agent.Subagent{ID: "sx", Type: hostile, Activities: []agent.Activity{
			{ID: "x1", Kind: agent.KindRead, State: agent.StateRunning, Title: "Read z.go"},
		}})
	})
	tick(m)
	for _, l := range m.log.last(10) {
		if strings.ContainsAny(l, "\x1b\x07") {
			t.Fatalf("log line holds an escape: %q", l)
		}
	}
	raw := m.View()
	for _, bad := range []string{"\x1b[31m", "\x1b]0;", "\x07"} {
		if strings.Contains(raw, bad) {
			t.Fatalf("the view holds %q", bad)
		}
	}
}

func TestSessionMetaNoStart(t *testing.T) {
	m := agentsModel(t, twoSessions())
	press(m, pk(pAgent))
	m.agents.list.key = "old1"
	m.syncMain()
	if v := plain(m); strings.Contains(v, "0001-01-01") {
		t.Fatalf("a zero start time is shown:\n%s", v)
	}
}

// drillSrc is twoSessions() with the edit e1 in sa1 and an edit e0 of root.go
// in the main thread of live1.
func drillSrc() *fakeSource {
	src := twoSessions()
	withEdit(src)
	editSnap(src, "live1", func(s *agent.Snapshot) {
		s.Activities = append(s.Activities, agent.Activity{ID: "e0", Kind: agent.KindEdit, State: agent.StateDone,
			Title: "Edit root.go", File: "root.go", OldText: "x", NewText: "y", Added: 1, Removed: 1})
	})
	return src
}

// drillRows are the keys of the rows the Agents panel shows.
func drillRows(m *Model) []string {
	var keys []string
	for _, it := range m.items(pAgent, 80) {
		keys = append(keys, it.key)
	}
	return keys
}

// drillInto opens the drill on a row of the tree, with follow off.
func drillInto(m *Model, key string) {
	press(m, pk(pAgent), "f")
	m.agents.list.key = key
	press(m, "enter")
}

func TestDrillIntoSteps(t *testing.T) {
	m := agentsModel(t, drillSrc())
	resize(m, 120, 40)
	press(m, pk(pAgent), "enter")
	d := m.agents.drill
	if d == nil || d.sid != "live1" || d.node != "sa1" || d.tab != drillSteps {
		t.Fatalf("drill %+v", d)
	}
	if got, want := drillRows(m), []string{"c1", "c2", "e1"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("rows %q, want %q", got, want)
	}
	v := plain(m)
	for _, want := range []string{"Sessions › Explore", "Steps", "Files"} {
		if !strings.Contains(v, want) {
			t.Errorf("view lacks %q:\n%s", want, v)
		}
	}
}

func TestDrillFollow(t *testing.T) {
	src := drillSrc()
	m := agentsModel(t, src)
	press(m, pk(pAgent), "enter")
	if m.agents.drill.steps.key != "e1" || m.main.kind != mkNode {
		t.Fatalf("cursor %q kind %d", m.agents.drill.steps.key, m.main.kind)
	}
	editSnap(src, "live1", func(s *agent.Snapshot) {
		s.Subagents[0].Activities = append(s.Subagents[0].Activities, agent.Activity{ID: "c9", Kind: agent.KindRead, State: agent.StateRunning, Title: "Read z.go"})
	})
	tick(m)
	if m.agents.drill.steps.key != "c9" {
		t.Fatalf("cursor %q, want c9", m.agents.drill.steps.key)
	}
	press(m, "k")
	if m.agents.follow || m.main.kind != mkSections {
		t.Fatalf("follow %v kind %d", m.agents.follow, m.main.kind)
	}
	at := m.agents.drill.steps.key
	editSnap(src, "live1", func(s *agent.Snapshot) {
		s.Subagents[0].Activities = append(s.Subagents[0].Activities, agent.Activity{ID: "c10", Kind: agent.KindRead, State: agent.StateRunning, Title: "Read w.go"})
	})
	tick(m)
	if m.agents.drill.steps.key != at {
		t.Fatalf("cursor moved to %q", m.agents.drill.steps.key)
	}
	press(m, "f")
	addRunningSub(src, "live1", "sa3")
	tick(m)
	if m.agents.drill.node != "sa1" {
		t.Fatalf("the drill moved to %q", m.agents.drill.node)
	}
}

func TestDrillStepDetail(t *testing.T) {
	m := agentsModel(t, drillSrc())
	resize(m, 120, 40)
	drillInto(m, subKey("live1", "sa1"))
	m.agents.drill.steps.key = "e1"
	m.syncLists()
	m.syncMain()
	if len(m.main.secs) != 1 || !m.main.secs[0].diff || !strings.Contains(m.main.secs[0].text, "-b\n+c") {
		t.Fatalf("sections %+v", m.main.secs)
	}
	v := plain(m)
	for _, want := range []string{"x.go", "+ c"} {
		if !strings.Contains(v, want) {
			t.Errorf("view lacks %q:\n%s", want, v)
		}
	}
	if m.main.title != "edit" {
		t.Errorf("title %q", m.main.title)
	}
	press(m, "esc")
	m.agents.list.key = subKey("live1", "sa2")
	press(m, "enter")
	m.agents.drill.steps.key = "p1"
	m.syncLists()
	m.syncMain()
	if v := plain(m); !strings.Contains(v, "The plan") {
		t.Fatalf("view lacks the message:\n%s", v)
	}
}

func TestDrillSubagentStepOpensItsNode(t *testing.T) {
	m := agentsModel(t, drillSrc())
	drillInto(m, "live1")
	if m.agents.drill.node != rootID {
		t.Fatalf("node %q", m.agents.drill.node)
	}
	m.agents.drill.steps.key = "t1"
	m.syncLists()
	press(m, "enter")
	d := m.agents.drill
	if d == nil || d.node != "sa1" || d.tab != drillSteps || !m.store.unfolded["live1"] || m.mainFocus {
		t.Fatalf("drill %+v mainFocus %v", d, m.mainFocus)
	}
	press(m, "esc")
	if m.agents.drill != nil || selKey(m) != subKey("live1", "sa1") {
		t.Fatalf("drill %v row %q", m.agents.drill, selKey(m))
	}
}

func TestDrillFilesTab(t *testing.T) {
	m := agentsModel(t, drillSrc())
	resize(m, 120, 40)
	drillInto(m, subKey("live1", "sa1"))
	press(m, "]")
	if got, want := drillRows(m), []string{"x.go"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("rows %q, want %q", got, want)
	}
	v := plain(m)
	for _, want := range []string{"x.go", "- b", "+ c"} {
		if !strings.Contains(v, want) {
			t.Errorf("view lacks %q:\n%s", want, v)
		}
	}
	press(m, "esc")
	press(m, pk(pAgent))
	m.agents.list.key = "live1"
	press(m, "enter", "]")
	rows := drillRows(m)
	if len(rows) != 2 || (rows[0] != "x.go" && rows[1] != "x.go") || (rows[0] != "root.go" && rows[1] != "root.go") {
		t.Fatalf("rows %q", rows)
	}
	press(m, "[")
	if m.agents.drill.tab != drillSteps {
		t.Fatal("[ did not go back to Steps")
	}
}

func TestDrillEnterAndEsc(t *testing.T) {
	m := agentsModel(t, drillSrc())
	drillInto(m, subKey("live1", "sa1"))
	m.agents.drill.steps.key = "c1"
	m.syncLists()
	press(m, "enter")
	if !m.mainFocus || m.agents.follow {
		t.Fatalf("mainFocus %v follow %v", m.mainFocus, m.agents.follow)
	}
	press(m, "esc")
	if m.mainFocus || m.agents.drill == nil {
		t.Fatalf("mainFocus %v drill %v", m.mainFocus, m.agents.drill)
	}
	press(m, "esc")
	if m.agents.drill != nil || selKey(m) != subKey("live1", "sa1") {
		t.Fatalf("drill %v row %q", m.agents.drill, selKey(m))
	}
}

func TestDrillKeepsItsTracker(t *testing.T) {
	m := agentsModel(t, drillSrc())
	drillInto(m, "old1")
	tick(m)
	tick(m)
	if _, ok := m.store.tracked["old1"]; !ok {
		t.Fatal("old1 is not tracked while drilled")
	}
	press(m, "esc", "k")
	tick(m)
	if _, ok := m.store.tracked["old1"]; ok {
		t.Fatal("old1 is still tracked after the drill closed")
	}
}

func TestDrillLeavesWhenSessionVanishes(t *testing.T) {
	src := drillSrc()
	m := agentsModel(t, src)
	drillInto(m, "old1")
	src.sessions = src.sessions[:1]
	press(m, "R")
	if m.agents.drill == nil {
		t.Fatal("the drill closed after one missed list")
	}
	press(m, "R")
	if m.agents.drill != nil {
		t.Fatal("the drill is still open")
	}
	if n := len(strings.Split(m.View(), "\n")); n != m.h {
		t.Fatalf("view has %d lines, want %d", n, m.h)
	}
}

func TestDrillEmptyNode(t *testing.T) {
	live := agent.Session{Runner: "claude", ID: "e1", Title: "Empty", Live: true, Updated: time.Now()}
	src := &fakeSource{sessions: []agent.Session{live}, snaps: map[string]agent.Snapshot{"e1": {
		Session:   live,
		Subagents: []agent.Subagent{{ID: "sa1", Type: "Explore"}},
	}}}
	m := agentsModel(t, src)
	press(m, pk(pAgent), "f")
	m.agents.list.key = subKey("e1", "sa1")
	press(m, "enter")
	d := m.agents.drill
	if d == nil || !strings.Contains(strings.ToLower(plain(m)), "no steps recorded") {
		t.Fatalf("drill %v:\n%s", d, plain(m))
	}
	press(m, "enter")
	if m.mainFocus || m.agents.drill != d {
		t.Fatal("enter on an empty list changed something")
	}
	press(m, "]")
	if !strings.Contains(strings.ToLower(plain(m)), "no file edits") {
		t.Fatalf("no empty text:\n%s", plain(m))
	}
}

func TestDrillHostileStep(t *testing.T) {
	useTheme(t, ui.ThemeDark)
	hostile := "\x1b[31mred\x1b[0m\x1b]0;pwned\x07\nline two " + strings.Repeat("x", 300)
	s := agent.Session{Runner: "claude", ID: "h1", Title: "Hostile", Live: true, Updated: time.Now()}
	src := &fakeSource{sessions: []agent.Session{s}, snaps: map[string]agent.Snapshot{"h1": {
		Session: s,
		Activities: []agent.Activity{
			{ID: "k1", Kind: agent.KindCommand, State: agent.StateDone, Title: hostile, Detail: hostile},
			{ID: "s1", Kind: agent.KindSubagent, State: agent.StateDone, Title: hostile, SubagentID: "sx"},
			{ID: "ed", Kind: agent.KindEdit, State: agent.StateDone, Title: hostile, File: hostile, OldText: "a", NewText: "b"},
		},
		Subagents: []agent.Subagent{{ID: "sx", Type: hostile, Description: hostile, Finished: true}},
	}}}
	m := agentsModel(t, src)
	press(m, pk(pAgent), "f")
	m.agents.list.key = "h1"
	press(m, "enter")
	for _, step := range []string{"k1", "s1", "ed"} {
		m.agents.drill.steps.key = step
		m.syncLists()
		for _, sz := range matrix {
			resize(m, sz[0], sz[1])
			press(m, pk(pAgent))
			checkView(t, m, sz[0], sz[1])
			raw := m.View()
			for _, bad := range []string{"\x1b[31m", "\x1b]0;", "\x07"} {
				if strings.Contains(raw, bad) {
					t.Fatalf("%s %v: the view holds %q", step, sz, bad)
				}
			}
		}
	}
}

func TestTextLinesSanitize(t *testing.T) {
	got := strings.Join(textLines("\x1b[31mred\x1b[0m plain", 40), "\n")
	if !strings.Contains(ansi.Strip(got), "red plain") || strings.Contains(got, "\x1b[31m") {
		t.Fatalf("textLines = %q", got)
	}
}

func TestMouseInDrillStopsFollow(t *testing.T) {
	m := agentsModel(t, drillSrc())
	press(m, pk(pAgent), "enter")
	if !m.agents.follow {
		t.Fatal("follow should be on")
	}
	var pr panelRect
	for _, p := range m.layout().panels {
		if p.id == pAgent {
			pr = p
		}
	}
	o, _ := m.panelOpts(pr)
	row := 2 // below the 1-row top bar and top panel border
	if len(o.Tabs) > 0 {
		row++
	}
	pump(m, tea.MouseMsg{X: pr.x + 3, Y: pr.y + row, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	if m.agents.follow || m.agents.drill.steps.key != "c1" {
		t.Fatalf("follow %v cursor %q", m.agents.follow, m.agents.drill.steps.key)
	}
}

func TestPinnedTitle(t *testing.T) {
	src := twoSessions()
	m := newStartupModel(t, src, Options{Session: "live"})
	if got := m.panelTitle(pAgent, false); !strings.Contains(got, "follow · pinned") {
		t.Fatalf("title %q", got)
	}
	press(m, "f", "f")
	if got := m.panelTitle(pAgent, false); !strings.Contains(got, "follow") || strings.Contains(got, "pinned") {
		t.Fatalf("title %q", got)
	}
}

func TestOpenAgentsClosesTheDrill(t *testing.T) {
	m := agentsModel(t, drillSrc())
	press(m, pk(pAgent), "enter")
	if m.agents.drill == nil {
		t.Fatal("no drill")
	}
	m.openAgents(m.store.sessions[1])
	if m.agents.drill != nil || selKey(m) != "old1" {
		t.Fatalf("drill %v row %q", m.agents.drill, selKey(m))
	}
}

func TestNodeLiveCostIsBounded(t *testing.T) {
	m := agentsModel(t, twoSessions())
	var acts []agent.Activity
	for i := 0; i < 20000; i++ {
		a := agent.Activity{ID: fmt.Sprintf("a%d", i), Kind: agent.KindCommand, State: agent.StateDone, Title: fmt.Sprintf("step %d", i)}
		if i%10 == 0 {
			a = agent.Activity{ID: a.ID, Kind: agent.KindMessage, State: agent.StateDone, Title: fmt.Sprintf("msg %d", i), Detail: strings.Repeat("word ", 200)}
		}
		acts = append(acts, a)
	}
	n := wnode{id: "sa1", label: "x", acts: acts, state: "done"}
	start := time.Now()
	var out []string
	for i := 0; i < 20; i++ {
		out = m.nodeLive(n, 100, 30)
	}
	if d := time.Since(start); d > 500*time.Millisecond {
		t.Fatalf("20 calls took %v", d)
	}
	last := ""
	for _, l := range out {
		if s := strings.TrimSpace(ansi.Strip(l)); s != "" {
			last = s
		}
	}
	if !strings.Contains(last, "step 19999") {
		t.Fatalf("last row %q", last)
	}
}

func TestSessionListErrorKeepsTheList(t *testing.T) {
	src := drillSrc()
	m := agentsModel(t, src)
	press(m, pk(pAgent), "enter")
	src.sessErr = errors.New("boom")
	src.sessions = nil
	press(m, "R")
	if len(m.store.sessions) != 2 || m.agents.drill == nil {
		t.Fatalf("sessions %d drill %v", len(m.store.sessions), m.agents.drill)
	}
}

func TestDrillEnterOpensTheTracker(t *testing.T) {
	m := agentsModel(t, drillSrc())
	press(m, pk(pAgent), "f")
	m.agents.list.key = "old1"
	press(m, "enter")
	if m.store.tracked["old1"] == nil {
		t.Fatal("old1 is not tracked right after enter")
	}
}

func TestSessionFlagWithoutAMatch(t *testing.T) {
	src := twoSessions()
	m := newTestModelOpts(t, src, Options{Session: "zzz"})
	if !strings.Contains(m.noticeLine(), "no session starts with zzz") || m.opts.Session != "" {
		t.Fatalf("notice %q session %q", m.noticeLine(), m.opts.Session)
	}
	focus, sel := m.focus, m.agents.list.key
	src.sessions = append(src.sessions, agent.Session{Runner: "claude", ID: "zzz1", Title: "Late", Updated: time.Now()})
	src.snaps["zzz1"] = agent.Snapshot{Session: src.sessions[2]}
	press(m, "R")
	if m.focus != focus || m.agents.list.key != sel {
		t.Fatalf("focus %d row %q", m.focus, m.agents.list.key)
	}
}

func TestAgentsFollowStartTimeBeatsTreeOrder(t *testing.T) {
	now := time.Now()
	s := agent.Session{Runner: "claude", ID: "f1", Title: "F", Live: true, Updated: now, Started: now.Add(-time.Hour)}
	src := &fakeSource{sessions: []agent.Session{s}, snaps: map[string]agent.Snapshot{"f1": {
		Session: s,
		Activities: []agent.Activity{
			{ID: "t1", Kind: agent.KindSubagent, State: agent.StateRunning, Title: "a", SubagentID: "sa1"},
			{ID: "t2", Kind: agent.KindSubagent, State: agent.StateRunning, Title: "b", SubagentID: "sa2"},
		},
		Subagents: []agent.Subagent{
			{ID: "sa1", Type: "Early", Activities: []agent.Activity{{ID: "x1", Kind: agent.KindRead, State: agent.StateRunning, Title: "Read a", At: now.Add(-time.Minute)}}},
			{ID: "sa2", Type: "Late", Activities: []agent.Activity{{ID: "x2", Kind: agent.KindRead, State: agent.StateRunning, Title: "Read b", At: now.Add(-time.Hour)}}},
		},
	}}}
	m := agentsModel(t, src)
	if selKey(m) != subKey("f1", "sa1") {
		t.Fatalf("selected %q, want the node that started last", selKey(m))
	}
}

func TestDrillStepsCursorStartsOnNewest(t *testing.T) {
	m := agentsModel(t, drillSrc())
	press(m, pk(pAgent), "f")
	m.agents.list.key = "live1"
	press(m, "enter")
	if m.agents.drill.steps.key != "e0" {
		t.Fatalf("cursor %q, want e0", m.agents.drill.steps.key)
	}
	m.agents.drill.steps.key = "t1"
	m.syncLists()
	press(m, "enter")
	if m.agents.drill.node != "sa1" || m.agents.drill.steps.key != "e1" {
		t.Fatalf("node %q cursor %q", m.agents.drill.node, m.agents.drill.steps.key)
	}
}

func TestDrillTabsKeepTheirCursor(t *testing.T) {
	m := agentsModel(t, drillSrc())
	drillInto(m, subKey("live1", "sa1"))
	m.agents.drill.steps.key = "c2"
	m.syncLists()
	press(m, "]", "[")
	if m.agents.drill.steps.key != "c2" {
		t.Fatalf("cursor %q", m.agents.drill.steps.key)
	}
}

func TestSessionFileListsEverySessionAndSwitchesPin(t *testing.T) {
	now := time.Now()
	s1 := agent.Session{Runner: "agy", ID: "sess-a", Title: "Session A", Live: true, Updated: now}
	s2 := agent.Session{Runner: "agy", ID: "sess-b", Title: "Session B", Live: true, Updated: now.Add(time.Second)}
	src := &fakeSource{
		sessions: []agent.Session{s1, s2},
		snaps: map[string]agent.Snapshot{
			"sess-a": {Session: s1},
			"sess-b": {Session: s2},
		},
	}
	sf := filepath.Join(t.TempDir(), "active.session")
	if err := os.WriteFile(sf, []byte("sess-a\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	m := newTestModel(t, src)
	m.opts.Dock = true
	m.opts.SessionFile = sf
	m.w, m.h = 45, 40
	pump(m, agentTickMsg{})
	if len(m.store.sessions) != 2 || m.store.sessions[0].ID != "sess-a" || m.agents.pin != "sess-a" {
		t.Fatalf("sessions = %+v pin %q, want both, sess-a first and pinned", m.store.sessions, m.agents.pin)
	}
	// Switch active session in the session file (like /new or /resume in agy).
	if err := os.WriteFile(sf, []byte("sess-b\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	pump(m, agentTickMsg{})
	if len(m.store.sessions) != 2 || m.store.sessions[0].ID != "sess-b" || m.agents.pin != "sess-b" {
		t.Fatalf("after switch sessions = %+v pin %q, want both, sess-b first and pinned", m.store.sessions, m.agents.pin)
	}
}

func TestBoundDockListsEverySession(t *testing.T) {
	now := time.Now()
	a := agent.Session{Runner: "claude", ID: "sess-a", Title: "Alpha", Live: true, Started: now, Updated: now}
	b := agent.Session{Runner: "claude", ID: "sess-b", Title: "Bravo", Started: now.Add(-time.Hour), Updated: now.Add(-time.Hour)}
	c := agent.Session{Runner: "claude", ID: "sess-c", Title: "Charlie", Started: now.Add(-2 * time.Hour), Updated: now.Add(-2 * time.Hour)}
	src := &fakeSource{
		sessions: []agent.Session{a, b, c},
		snaps:    map[string]agent.Snapshot{"sess-a": {Session: a}, "sess-b": {Session: b}, "sess-c": {Session: c}},
	}
	sf := filepath.Join(t.TempDir(), "claude-deck-5.session")
	if err := os.WriteFile(sf, []byte("sess-b\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	m := newTestModel(t, src)
	m.opts.Dock = true
	m.opts.SessionFile = sf
	m.w, m.h = 60, 40
	pump(m, agentTickMsg{})
	var ids []string
	for _, s := range m.store.sessions {
		ids = append(ids, s.ID)
	}
	if got := strings.Join(ids, ","); got != "sess-b,sess-a,sess-c" {
		t.Fatalf("order %s, want sess-b,sess-a,sess-c", got)
	}
	press(m, "5")
	out := ansi.Strip(m.View())
	for _, want := range []string{"Alpha", "Bravo", "Charlie"} {
		if !strings.Contains(out, want) {
			t.Fatalf("tree lacks %s:\n%s", want, out)
		}
	}
	if n := strings.Count(out, "· bound"); n != 1 {
		t.Fatalf("%d bound marks:\n%s", n, out)
	}
}

func TestDeckRunner(t *testing.T) {
	for in, want := range map[string]string{
		"/tmp/claude-deck-5.session": "claude",
		"/tmp/agy-deck-5.session":    "agy",
		"/x/f":                       "",
	} {
		if got := deckRunner(in); got != want {
			t.Errorf("deckRunner(%q) = %q, want %q", in, got, want)
		}
	}
}

// boundDock is a dock over a bound live session "sess-b" titled title and a
// second live session "sess-a", both with a running subagent.
func boundDock(t *testing.T, title string, w int) (*Model, *fakeSource) {
	t.Helper()
	now := time.Now()
	a := agent.Session{Runner: "claude", ID: "sess-a", Title: "Alpha", Live: true, Started: now, Updated: now}
	b := agent.Session{Runner: "claude", ID: "sess-b", Title: title, Live: true, Started: now.Add(-time.Hour), Updated: now}
	src := &fakeSource{
		sessions: []agent.Session{a, b},
		snaps:    map[string]agent.Snapshot{"sess-a": {Session: a}, "sess-b": {Session: b}},
	}
	addRunningSub(src, "sess-a", "sa1")
	addRunningSub(src, "sess-b", "sb1")
	sf := filepath.Join(t.TempDir(), "claude-deck-5.session")
	if err := os.WriteFile(sf, []byte("sess-b\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	m := newTestModel(t, src)
	m.opts.Dock = true
	m.opts.SessionFile = sf
	m.w, m.h = w, 40
	pump(m, agentTickMsg{})
	return m, src
}

func TestBoundMarkSurvivesLongTitle(t *testing.T) {
	m, _ := boundDock(t, "Refactor the agent store so the dock lists every session", 45)
	press(m, "5")
	if out := ansi.Strip(m.View()); !strings.Contains(out, "· bound") {
		t.Fatalf("bound mark cut away:\n%s", out)
	}
}

func TestBoundMarkAndChipSurviveLongTitle(t *testing.T) {
	m, _ := boundDock(t, "Refactor the agent store so the dock lists every session", 45)
	m.where = map[string]git.Worktree{"sess-b": {Branch: "feat", Path: filepath.Join(m.repo.Dir, "..", "elsewhere")}}
	press(m, "5")
	out := ansi.Strip(m.View())
	if !strings.Contains(out, "· bound") || !strings.Contains(out, "[feat]") {
		t.Fatalf("bound mark or chip cut away:\n%s", out)
	}
}

func TestDockFollowToggleKeepsBoundPin(t *testing.T) {
	m, _ := boundDock(t, "Bravo", 60)
	press(m, "5", "f", "f")
	if m.agents.pin != "sess-b" || !strings.HasPrefix(selKey(m), "sess-b") {
		t.Fatalf("pin %q selection %q, want the bound session", m.agents.pin, selKey(m))
	}
}
