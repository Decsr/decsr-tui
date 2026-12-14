package tui

import (
	"sort"
	"sync/atomic"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Decsr/decsr-tui/internal/agent"
)

// trackedSession is one open tracker with the last snapshot it produced.
type trackedSession struct {
	tracker agent.Tracker
	gen     int // the number of this open; a poll result carries it
	snap    agent.Snapshot
	nodes   []wnode // buildNodes(snap), kept with it
	loaded  bool    // the first snapshot has arrived
	polling bool    // a poll is in flight
	err     string  // the last poll error on one line, "" after a good poll
}

// agentStore holds the listed sessions, the open trackers and the fold state.
type agentStore struct {
	src      agent.Source
	sessions []agent.Session            // newest first, as the source lists them
	top      string                     // the session listed first, live or not
	tracked  map[string]*trackedSession // by session id
	unfolded map[string]bool            // by session id
	seen     map[string]bool            // sessions that already got their first fold state
	missed   map[string]bool            // sessions absent from the last list, kept for one more
}

// opens counts the opens of every store, for gen: a poll still in flight from
// a store that was replaced must never match an open of the new one.
var opens atomic.Int64

// newAgentStore returns an empty store over src.
func newAgentStore(src agent.Source) *agentStore {
	return &agentStore{
		src:      src,
		tracked:  map[string]*trackedSession{},
		unfolded: map[string]bool{},
		seen:     map[string]bool{},
		missed:   map[string]bool{},
	}
}

// setSessions replaces the list: the top session first, then live sessions, the one that started
// last on top, then the others in the order listed. A session seen for the
// first time starts unfolded when it is live. A session that was listed and is
// absent stays, with its state, for one more list; absent twice in a row it is
// dropped with its state.
func (s *agentStore) setSessions(ss []agent.Session) {
	listed := make(map[string]bool, len(ss))
	for _, x := range ss {
		listed[x.ID] = true
		delete(s.missed, x.ID)
		if !s.seen[x.ID] {
			s.seen[x.ID] = true
			s.unfolded[x.ID] = x.Live
		}
	}
	all := append([]agent.Session(nil), ss...)
	sort.SliceStable(all, func(i, j int) bool {
		a, b := all[i], all[j]
		if s.top != "" && (a.ID == s.top) != (b.ID == s.top) {
			return a.ID == s.top
		}
		if a.Live != b.Live {
			return a.Live
		}
		if !a.Live {
			return false
		}
		if !a.Started.Equal(b.Started) {
			return a.Started.After(b.Started)
		}
		return a.ID > b.ID
	})
	for _, x := range s.sessions {
		switch {
		case listed[x.ID]:
		case s.missed[x.ID]:
			delete(s.missed, x.ID)
			delete(s.tracked, x.ID)
			delete(s.unfolded, x.ID)
			delete(s.seen, x.ID)
		default:
			s.missed[x.ID] = true
			all = append(all, x)
		}
	}
	s.sessions = all
}

// session returns the freshest known state of a session: the snapshot's when
// it is tracked and loaded, else the listed one.
func (s *agentStore) session(id string) (agent.Session, bool) {
	if t := s.tracked[id]; t != nil && t.loaded {
		return t.snap.Session, true
	}
	for _, x := range s.sessions {
		if x.ID == id {
			return x, true
		}
	}
	return agent.Session{}, false
}

// sync opens a tracker for every listed session that is live, unfolded or in
// keep, and closes the trackers of the others.
func (s *agentStore) sync(keep ...string) {
	want := map[string]bool{}
	for _, x := range s.sessions {
		if cur, _ := s.session(x.ID); cur.Live || s.unfolded[x.ID] {
			want[x.ID] = true
		}
	}
	for _, id := range keep {
		if _, ok := s.session(id); ok {
			want[id] = true
		}
	}
	for _, x := range s.sessions {
		if want[x.ID] && s.tracked[x.ID] == nil {
			s.tracked[x.ID] = &trackedSession{tracker: s.src.Open(x), gen: int(opens.Add(1))}
		}
	}
	for id := range s.tracked {
		if !want[id] {
			delete(s.tracked, id)
		}
	}
}

// pollCmds returns, in list order, a poll command for every tracked session
// that has none in flight.
func (s *agentStore) pollCmds() []tea.Cmd {
	var cmds []tea.Cmd
	for _, x := range s.sessions {
		t := s.tracked[x.ID]
		if t == nil || t.polling {
			continue
		}
		t.polling = true
		tr, id, gen := t.tracker, x.ID, t.gen
		cmds = append(cmds, func() tea.Msg {
			changed, err := tr.Poll()
			return agentMsg{id: id, gen: gen, changed: changed, snap: tr.Snapshot(), err: err}
		})
	}
	return cmds
}

// apply stores a poll result. A result of a closed or reopened tracker is
// ignored (ok false). It returns the snapshot and loaded flag from before.
func (s *agentStore) apply(msg agentMsg) (prev agent.Snapshot, wasLoaded, ok bool) {
	t := s.tracked[msg.id]
	if t == nil || t.gen != msg.gen {
		return agent.Snapshot{}, false, false
	}
	prev, wasLoaded = t.snap, t.loaded
	t.snap = msg.snap
	t.nodes = buildNodes(msg.snap, s.src.Name())
	t.loaded = true
	t.polling = false
	t.err = ""
	if msg.err != nil {
		t.err = oneLine(msg.err.Error())
	}
	return prev, wasLoaded, true
}

// nodes returns the nodes of a session: the tracked ones once loaded, else
// the root alone; nil for an unknown id.
func (s *agentStore) nodes(id string) []wnode {
	if t := s.tracked[id]; t != nil && t.loaded {
		return t.nodes
	}
	for _, x := range s.sessions {
		if x.ID == id {
			return buildNodes(agent.Snapshot{Session: x}, s.src.Name())
		}
	}
	return nil
}

// liveCount is the number of listed sessions that are live.
func (s *agentStore) liveCount() int {
	n := 0
	for _, x := range s.sessions {
		if live, ok := s.session(x.ID); ok && live.Live {
			n++
		}
	}
	return n
}

// running reports whether any tracked snapshot has a running activity, in the
// main thread or in a subagent.
func (s *agentStore) running() bool {
	for _, t := range s.tracked {
		if anyRunning(t.snap.Activities) {
			return true
		}
		for _, sb := range t.snap.Subagents {
			if anyRunning(sb.Activities) {
				return true
			}
		}
	}
	return false
}
