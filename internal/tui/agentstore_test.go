package tui

import (
	"errors"
	"reflect"
	"sort"
	"testing"
	"time"

	"github.com/Decsr/decsr-tui/internal/agent"
)

// storeSessions builds a store over a fake source that lists the sessions.
func storeSessions(ss ...agent.Session) (*agentStore, *fakeSource) {
	src := &fakeSource{sessions: ss}
	s := newAgentStore(src)
	s.setSessions(ss)
	return s, src
}

// trackedIDs lists the tracked ids in order.
func trackedIDs(s *agentStore) []string {
	ids := []string{}
	for id := range s.tracked {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func TestStoreFoldStateOnFirstSight(t *testing.T) {
	a, b := agent.Session{ID: "A", Live: true}, agent.Session{ID: "B"}
	s, _ := storeSessions(a, b)
	if !s.unfolded["A"] || s.unfolded["B"] {
		t.Fatalf("unfolded = %v", s.unfolded)
	}
	s.unfolded["A"] = false
	s.setSessions([]agent.Session{a, b})
	if s.unfolded["A"] {
		t.Fatal("a later setSessions changed the fold state")
	}
	s.setSessions([]agent.Session{a, b, {ID: "C", Live: true}})
	if !s.unfolded["C"] {
		t.Fatal("C should start unfolded")
	}
}

func TestStoreTracksLiveUnfoldedAndKept(t *testing.T) {
	s, src := storeSessions(agent.Session{ID: "A", Live: true}, agent.Session{ID: "B"},
		agent.Session{ID: "C"}, agent.Session{ID: "D"})
	steps := []struct {
		name string
		do   func()
		want []string
	}{
		{"live only", func() { s.sync() }, []string{"A"}},
		{"unfolded and kept", func() { s.unfolded["B"] = true; s.sync("C") }, []string{"A", "B", "C"}},
		{"kept moves", func() { s.sync("D") }, []string{"A", "B", "D"}},
		{"folded", func() { s.unfolded["B"] = false; s.sync() }, []string{"A"}},
		{"unknown kept", func() { s.sync("zzz") }, []string{"A"}},
	}
	for _, st := range steps {
		st.do()
		if got := trackedIDs(s); !reflect.DeepEqual(got, st.want) {
			t.Errorf("%s: tracked = %v, want %v", st.name, got, st.want)
		}
	}
	if want := []string{"A", "B", "C", "D"}; !reflect.DeepEqual(src.opened, want) {
		t.Errorf("opened = %v, want %v", src.opened, want)
	}
}

func TestStoreDropsVanishedSessions(t *testing.T) {
	a, b := agent.Session{ID: "A", Live: true}, agent.Session{ID: "B"}
	s, _ := storeSessions(a, b)
	s.unfolded["B"] = true
	s.sync()
	if len(s.tracked) != 2 {
		t.Fatalf("tracked = %v", trackedIDs(s))
	}
	s.setSessions([]agent.Session{a})
	s.setSessions([]agent.Session{a})
	if s.tracked["B"] != nil || s.unfolded["B"] || s.seen["B"] {
		t.Fatalf("B survived: tracked=%v unfolded=%v seen=%v", s.tracked, s.unfolded, s.seen)
	}
	if s.tracked["A"] == nil || !s.seen["A"] {
		t.Fatal("A should stay")
	}
}

func TestStoreKeepsASessionOverOneMissedList(t *testing.T) {
	a, b := agent.Session{ID: "A", Live: true}, agent.Session{ID: "B"}
	s, _ := storeSessions(a, b)
	s.unfolded["A"] = true
	s.sync()
	ids := func() []string {
		var out []string
		for _, x := range s.sessions {
			out = append(out, x.ID)
		}
		return out
	}
	s.setSessions([]agent.Session{b})
	if !reflect.DeepEqual(ids(), []string{"B", "A"}) || s.tracked["A"] == nil || !s.unfolded["A"] {
		t.Fatalf("after one miss: %v tracked %v unfolded %v", ids(), s.tracked["A"] != nil, s.unfolded["A"])
	}
	s.setSessions([]agent.Session{a, b})
	s.setSessions([]agent.Session{b})
	if s.tracked["A"] == nil || !s.unfolded["A"] || len(s.sessions) != 2 {
		t.Fatal("a listed session must forget its miss")
	}
	s.setSessions([]agent.Session{b})
	if s.tracked["A"] != nil || s.unfolded["A"] || s.seen["A"] || !reflect.DeepEqual(ids(), []string{"B"}) {
		t.Fatalf("A survived two misses: %v", ids())
	}
}

func TestStoreOpensNeverRepeatANumber(t *testing.T) {
	a := agent.Session{ID: "A", Live: true}
	s1, _ := storeSessions(a)
	s2, _ := storeSessions(a)
	s1.sync()
	s2.sync()
	if s1.tracked["A"].gen == s2.tracked["A"].gen {
		t.Fatalf("both opens carry gen %d", s1.tracked["A"].gen)
	}
}

func TestStoreOrderIsStable(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	a := agent.Session{ID: "A", Live: true, Started: t0}
	b := agent.Session{ID: "B", Live: true, Started: t0.Add(5 * time.Minute)}
	c := agent.Session{ID: "C"}
	s, _ := storeSessions(a, b, c)
	for _, in := range [][]agent.Session{{a, b, c}, {b, a, c}, {c, a, b}} {
		s.setSessions(in)
		var got []string
		for _, x := range s.sessions {
			got = append(got, x.ID)
		}
		if !reflect.DeepEqual(got, []string{"B", "A", "C"}) {
			t.Fatalf("order %v", got)
		}
	}
}

func TestStorePollAndApply(t *testing.T) {
	s, src := storeSessions(agent.Session{ID: "A", Live: true}, agent.Session{ID: "B", Live: true})
	src.snap = agent.Snapshot{
		Session:    agent.Session{ID: "A", Title: "root"},
		Activities: []agent.Activity{{ID: "t1", Kind: agent.KindSubagent, SubagentID: "s1", State: agent.StateDone}},
		Subagents:  []agent.Subagent{{ID: "s1", Type: "x", Finished: true}},
	}
	s.sync()
	cmds := s.pollCmds()
	if len(cmds) != 2 {
		t.Fatalf("cmds = %d, want 2", len(cmds))
	}
	if again := s.pollCmds(); len(again) != 0 {
		t.Fatalf("second pollCmds = %d, want 0", len(again))
	}
	msg, ok := cmds[0]().(agentMsg)
	if !ok {
		t.Fatal("command did not return an agentMsg")
	}
	_, wasLoaded, ok := s.apply(msg)
	if !ok || wasLoaded {
		t.Fatalf("apply ok=%v wasLoaded=%v", ok, wasLoaded)
	}
	if n := s.nodes(msg.id); len(n) != 2 {
		t.Fatalf("nodes = %d, want root and subagent", len(n))
	}
	if cmds := s.pollCmds(); len(cmds) != 1 {
		t.Fatalf("pollCmds after apply = %d, want 1", len(cmds))
	}
	if _, _, ok := s.apply(agentMsg{id: "zzz"}); ok {
		t.Fatal("apply of an unknown id returned ok")
	}
}

func TestStoreIgnoresAStalePoll(t *testing.T) {
	s, _ := storeSessions(agent.Session{ID: "A"})
	s.sync("A")
	msg := s.pollCmds()[0]()
	s.sync()
	s.sync("A")
	if len(s.pollCmds()) != 1 {
		t.Fatal("the new entry should start its poll")
	}
	if _, _, ok := s.apply(msg.(agentMsg)); ok {
		t.Fatal("a stale poll was applied")
	}
	if e := s.tracked["A"]; !e.polling || e.loaded {
		t.Fatalf("new entry polling=%v loaded=%v", e.polling, e.loaded)
	}
}

func TestStoreNodesWithoutTracker(t *testing.T) {
	s, _ := storeSessions(agent.Session{ID: "A", Live: true}, agent.Session{ID: "B", Title: "second"})
	s.sync()
	n := s.nodes("B")
	if len(n) != 1 || n[0].title != "second" {
		t.Fatalf("nodes(B) = %+v", n)
	}
	if s.nodes("zzz") != nil {
		t.Fatal("nodes of an unknown id should be nil")
	}
}

func TestStoreRunning(t *testing.T) {
	s, src := storeSessions(agent.Session{ID: "A", Live: true})
	if s.running() {
		t.Fatal("running with nothing tracked")
	}
	src.snap = agent.Snapshot{Session: agent.Session{ID: "A"},
		Subagents: []agent.Subagent{{ID: "s1", Activities: []agent.Activity{{State: agent.StateRunning}}}}}
	s.sync()
	msg := s.pollCmds()[0]()
	s.apply(msg.(agentMsg))
	if !s.running() {
		t.Fatal("a running subagent activity should count")
	}
}

func TestStorePollError(t *testing.T) {
	s, src := storeSessions(agent.Session{ID: "A", Live: true})
	src.pollErr = map[string]error{"A": errors.New("bad\nline")}
	s.sync()
	s.apply(s.pollCmds()[0]().(agentMsg))
	if got := s.tracked["A"].err; got != "bad line" {
		t.Fatalf("err = %q", got)
	}
	delete(src.pollErr, "A")
	s.apply(s.pollCmds()[0]().(agentMsg))
	if got := s.tracked["A"].err; got != "" {
		t.Fatalf("err = %q after a good poll", got)
	}
}
