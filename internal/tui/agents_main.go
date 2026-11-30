package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/Decsr/decsr-tui/internal/agent"
	"github.com/Decsr/decsr-tui/internal/linediff"
	"github.com/Decsr/decsr-tui/internal/ui"
)

// wantAgent shows the selected row of the Agents tree: the live view of its
// node once the snapshot is loaded, else the facts of the session. A drilled
// panel shows the selected step or file, except with follow on on the Steps
// tab, where the live view stays.
func (m *Model) wantAgent() want {
	r, ok := m.agentSel()
	if !ok {
		return want{}
	}
	t := m.store.tracked[r.sid]
	if t == nil || !t.loaded {
		return want{ident: "session:" + r.sid, title: "Session", kind: mkSession}
	}
	title := oneLine(sanitizeText(t.snap.Session.Title))
	if title == "" {
		title = r.sid
	}
	if r.node.id != rootID {
		title += " › " + r.node.label
	}
	if d := m.agents.drill; d != nil && !(d.tab == drillSteps && m.agents.follow) {
		return m.wantDrill(t.snap)
	}
	if m.agents.follow {
		title += " · follow"
	}
	return want{ident: "node:" + r.key, title: title, kind: mkNode}
}

// editPath is the file an edit or write activity names, the way liveFiles
// names it, on one line.
func editPath(a agent.Activity) string {
	p := a.File
	if p == "" {
		p = a.Title
	}
	return oneLine(sanitizeText(p))
}

// wantDrill shows the selected step or file of the drilled node: the step in
// full, or the edits of the file as one diff.
func (m *Model) wantDrill(snap agent.Snapshot) want {
	d := m.agents.drill
	key := m.agents.activeList().key
	if key == "" {
		return want{}
	}
	if d.tab == drillSteps {
		n, ok := m.drillNode()
		if !ok {
			return want{}
		}
		for _, act := range n.acts {
			if act.ID == key {
				return want{ident: "step:" + d.sid + ":" + act.ID, title: string(act.Kind), secs: activitySections(act, snap)}
			}
		}
		return want{}
	}
	acts := m.drillActs()
	var diffs []string
	for _, a := range acts {
		if (a.Kind == agent.KindEdit || a.Kind == agent.KindWrite) && a.State != agent.StateFailed && editPath(a) == key {
			if u := linediff.Unified(a.OldText, a.NewText, 3); u != "" {
				diffs = append(diffs, u)
			}
		}
	}
	return want{ident: "nfile:" + d.sid + ":" + d.node + ":" + key, ver: itoa(len(acts)), title: "Diff " + key,
		secs: []section{{diff: true, path: key, text: strings.Join(diffs, "\n")}}}
}

// newestEdit is the newest successful edit or write of a node.
func newestEdit(n wnode) (agent.Activity, bool) {
	for i := len(n.acts) - 1; i >= 0; i-- {
		a := n.acts[i]
		if (a.Kind == agent.KindEdit || a.Kind == agent.KindWrite) && a.State != agent.StateFailed {
			return a, true
		}
	}
	return agent.Activity{}, false
}

// nodeLive is the live view of a node in at most h rows of at most w cells:
// the running line, the context meter, a stall warning, the newest steps and,
// on a tall pane, the diff of the newest edit.
func (m *Model) nodeLive(n wnode, w, h int) []string {
	head := []string{m.runLine(n, w)}
	if c := m.ctxRow(n, w); c != "" {
		head = append(head, c)
	}
	if s := stallText(n, m.now()); s != "" {
		head = append(head, lipgloss.NewStyle().Foreground(ui.Warn).Render(s))
	}
	head = append(head, "")
	var diff []string
	if h >= 14 {
		if a, ok := newestEdit(n); ok {
			path := a.File
			if path == "" {
				path = a.Title
			}
			path = oneLine(sanitizeText(path))
			if d := linediff.Unified(a.OldText, a.NewText, 3); d != "" {
				diff = diffLines(d, path, w, false)
				diff = diff[:min(len(diff), h/2)]
			}
		}
	}
	extra := 0
	if len(diff) > 0 {
		extra = 1 + len(diff)
	}
	rows := h - len(head) - extra
	if rows < 1 && extra > 0 {
		diff, extra = nil, 0
		rows = h - len(head)
	}
	if rows < 1 {
		return exact(head, w, min(len(head), h))
	}
	out := append(head, m.nodeSteps(n, w, rows)...)
	if len(diff) > 0 {
		out = append(out, "")
		out = append(out, diff...)
	}
	for i := range out {
		out[i] = ansi.Truncate(out[i], w, "")
	}
	return out
}
