package tui

import (
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/Decsr/decsr-tui/internal/agent"
	"github.com/Decsr/decsr-tui/internal/git"
	"github.com/Decsr/decsr-tui/internal/ui"
)

// nodeKeySep joins a session id and a node id in the key of a subagent row.
const nodeKeySep = "\x1f"

// The tabs of the drill of the Agents panel.
const (
	drillSteps = iota
	drillFiles
)

// drillTabs are the names of the drill tabs.
var drillTabs = []string{"Steps", "Files"}

// agentDrill is level 1 of the panel: one node's steps and files.
type agentDrill struct {
	sid, node string // the session and the node
	tab       int    // drillSteps or drillFiles
	steps     list
	files     list
}

// agentsPanel is the state of the Agents panel: the cursor of its tree,
// whether the newest running node stays selected, and the drill into a node.
type agentsPanel struct {
	list   list        // the cursor of the tree
	follow bool        // keep the newest running node selected
	pin    string      // the session follow is limited to; "" for every live session
	drill  *agentDrill // the node the panel is drilled into, nil at the tree
}

// activeList is the list that shows: the tree, the steps or the files.
func (a *agentsPanel) activeList() *list {
	switch {
	case a.drill == nil:
		return &a.list
	case a.drill.tab == drillFiles:
		return &a.drill.files
	}
	return &a.drill.steps
}

// drillNode is the drilled node; false when there is no drill or the node is gone.
func (m *Model) drillNode() (wnode, bool) {
	d := m.agents.drill
	if d == nil {
		return wnode{}, false
	}
	n, _, ok := findNode(m.store.nodes(d.sid), d.node)
	return n, ok
}

// drillActs are the activities the Files tab covers: those of a subagent, or
// for a root node the root's followed by every subagent's, in subagent order.
func (m *Model) drillActs() []agent.Activity {
	n, ok := m.drillNode()
	if !ok {
		return nil
	}
	if n.id != rootID {
		return n.acts
	}
	acts := append([]agent.Activity(nil), n.acts...)
	for _, x := range m.store.nodes(m.agents.drill.sid) {
		if x.id != rootID {
			acts = append(acts, x.acts...)
		}
	}
	return acts
}

// drillName is the name of the drilled node: the title of a session for its
// root, the label of a subagent.
func (m *Model) drillName() string {
	n, ok := m.drillNode()
	if !ok {
		return ""
	}
	if n.id == rootID {
		return n.title
	}
	return n.label
}

// checkDrill closes the drill when its session is no longer listed or its node
// is no longer among the nodes of the session.
func (m *Model) checkDrill() {
	d := m.agents.drill
	if d == nil {
		return
	}
	if _, ok := m.store.session(d.sid); !ok {
		m.agents.drill = nil
		return
	}
	if _, ok := m.drillNode(); !ok {
		m.agents.drill = nil
	}
}

// rowKey is the tree key of the row of the drilled node.
func (d *agentDrill) rowKey() string {
	if d.node == rootID {
		return d.sid
	}
	return d.sid + nodeKeySep + d.node
}

// agentRow is one row of the Agents tree: a session or one of its subagents.
type agentRow struct {
	key  string // the list key: the session id, or id + "\x1f" + node id for a subagent
	sid  string // the session id
	node wnode  // the node of the row; the root for a session row
}

// spinFrame is the current frame of the decsr pixel spinner.
func (m *Model) spinFrame() string { return pixelSpinner.Frames[m.frame%len(pixelSpinner.Frames)] }

// snapRunning reports whether a snapshot has a running activity, in the main
// thread or in a subagent.
func snapRunning(s agent.Snapshot) bool {
	if anyRunning(s.Activities) {
		return true
	}
	for _, sb := range s.Subagents {
		if anyRunning(sb.Activities) {
			return true
		}
	}
	return false
}

// agentRows is the tree, top to bottom: every session, and under each
// unfolded session whose snapshot is loaded its subagent nodes in tree order.
func (m *Model) agentRows() []agentRow {
	var out []agentRow
	for _, s := range m.store.sessions {
		nodes := m.store.nodes(s.ID)
		if len(nodes) == 0 {
			continue
		}
		out = append(out, agentRow{key: s.ID, sid: s.ID, node: nodes[0]})
		if t := m.store.tracked[s.ID]; t != nil && t.loaded && m.store.unfolded[s.ID] {
			for _, n := range nodes[1:] {
				out = append(out, agentRow{key: s.ID + nodeKeySep + n.id, sid: s.ID, node: n})
			}
		}
	}
	return out
}

// agentSel is the selected row of the tree, looked up by the key of the
// cursor in the unfiltered rows.
func (m *Model) agentSel() (agentRow, bool) {
	for _, r := range m.agentRows() {
		if r.key == m.agents.list.key {
			return r, true
		}
	}
	return agentRow{}, false
}

// nodeTokens is the tokens a node used, prompt plus output.
func nodeTokens(n wnode) int { return promptTokens(n.usage) + int(n.usage.Output) }

// agentItems is what the panel shows as list items of w cells: the tree, or
// the steps or files of the drilled node.
func (m *Model) agentItems(w int) []item {
	if d := m.agents.drill; d != nil {
		if d.tab == drillFiles {
			return m.drillFileItems(w)
		}
		return m.drillStepItems(w)
	}
	rows := m.agentRows()
	out := make([]item, 0, len(rows))
	for i, r := range rows {
		if r.node.id == rootID {
			out = append(out, m.sessionItem(r, w))
		} else {
			out = append(out, m.nodeItem(rows, i, w))
		}
	}
	return out
}

// sessionHome is the worktree a session runs in; other: it is not the open one.
func (m *Model) sessionHome(sid string) (wt git.Worktree, other bool) {
	wt, ok := m.where[sid]
	return wt, ok && !agent.SameDir(wt.Path, m.repo.Dir)
}

// homeChip is "[feat/tests]" for a session of another worktree, else "". The
// name is the branch, the short head of a detached worktree, or the base name
// of its path, cut to 20 cells.
func (m *Model) homeChip(sid string) string {
	wt, other := m.sessionHome(sid)
	if !other {
		return ""
	}
	name := wt.Branch
	if name == "" && wt.Detached && len(wt.Head) > 0 {
		name = wt.Head[:min(7, len(wt.Head))]
	}
	if name == "" {
		name = filepath.Base(wt.Path)
	}
	name = truncateOneLine(oneLine(sanitizeText(name)), 20)
	return lipgloss.NewStyle().Foreground(ui.GroupProject).Render("[" + name + "]")
}

// sessionItem is the row of a session: fold mark, live dot, runner, title,
// and on the right its tokens and age.
func (m *Model) sessionItem(r agentRow, w int) item {
	s, _ := m.store.session(r.sid)
	title := oneLine(sanitizeText(s.Title))
	if title == "" {
		title = s.ID
	}
	fold := "▸"
	if m.store.unfolded[s.ID] {
		fold = "▾"
	}
	dot := sDim.Render("○")
	active := r.node.running()
	if s.Live || active {
		dot = lipgloss.NewStyle().Foreground(ui.OK).Render("●")
	}
	tokens := 0
	for _, n := range m.store.nodes(s.ID) {
		tokens += nodeTokens(n)
	}
	right := sDim.Render(ago(s.Updated))
	if tokens > 0 {
		right = sDim.Render(tokCompact(tokens)) + " " + right
	}
	if active {
		right = lipgloss.NewStyle().Foreground(ui.Accent).Render(m.spin.View()) + " " + right
	}
	prefix := sDim.Render(fold) + " " + dot + " " + runnerBadge(r.node.runner, m.icons()) + " "
	plain := r.node.runner + " " + title
	chip := m.homeChip(s.ID)
	bound := ""
	if m.opts.SessionFile != "" && s.ID == m.dockSession {
		bound = sDim.Render(" · bound")
	}
	if chip != "" {
		plain += " " + ansi.Strip(chip)
	}
	if chip != "" || bound != "" {
		title = fitTitle(title, prefix+bound, chip, right, max(w, 1))
	}
	titleStyle := sText
	if active {
		titleStyle = sText.Bold(true)
	}
	if m.opts.SessionFile != "" && s.ID != m.dockSession {
		titleStyle = sDim
	}
	left := prefix + titleStyle.Render(title)
	left += bound
	if chip != "" {
		left += " " + chip
	}
	return item{key: r.key, plain: plain, styled: splitRow(left, right, max(w, 1))}
}

// fitTitle cuts title to the room a row of w cells leaves for it after its
// prefix, the chip with its space and the right side, never below 4 cells, so
// the chip is never cut away.
func fitTitle(title, prefix, chip, right string, w int) string {
	room := w - lenW(right) - lenW(prefix) - lenW(chip) - 1
	if lenW(right) > 0 {
		room--
	}
	return ansi.Truncate(title, max(room, 4), "…")
}

// nodeItem is the row rows[i] of a subagent: tree branch, status glyph, label
// and title, and on the right its tokens.
func (m *Model) nodeItem(rows []agentRow, i, w int) item {
	r := rows[i]
	n := r.node
	branch := "└ "
	for _, x := range rows[i+1:] {
		if x.sid != r.sid {
			break
		}
		if x.node.parent == n.parent {
			branch = "├ "
			break
		}
	}
	var glyph string
	if n.running() {
		glyph = lipgloss.NewStyle().Foreground(ui.Accent).Render(m.spinFrame())
	} else {
		g, _, col := nodeStatus(n)
		glyph = lipgloss.NewStyle().Foreground(col).Render(g)
	}
	label := oneLine(sanitizeText(n.label))
	title := oneLine(sanitizeText(n.title))
	left := sDim.Render(strings.Repeat("  ", n.depth)+branch) + glyph + " " + sText.Render(label)
	if title != "" && title != label {
		left += sDim.Render(" · " + title)
	}
	right := ""
	if t := nodeTokens(n); t > 0 {
		right = sDim.Render(tokCompact(t))
	}
	return item{key: r.key, plain: label + " " + title, styled: splitRow(left, right, max(w, 1))}
}

// toggleFollow switches follow and says so.
func (m *Model) toggleFollow() {
	m.agents.follow = !m.agents.follow
	m.agents.pin = ""
	if m.agents.follow {
		switch {
		case m.agentPanes && m.focusListed():
			m.agents.pin = m.focusSID
		case m.opts.SessionFile != "":
			m.agents.pin = m.dockSession
		}
	}
	if m.agents.follow {
		m.say(ui.ResultInfo, "follow on: the newest running node stays selected")
		m.followAgents()
	} else {
		m.say(ui.ResultInfo, "follow off")
	}
}

// openDrill drills into a node on its Steps tab, the cursor on the newest
// step, and selects the row of the node in the tree.
func (m *Model) openDrill(sid, node string) {
	d := &agentDrill{sid: sid, node: node}
	m.agents.drill = d
	m.agents.list.key = d.rowKey()
	if n, ok := m.drillNode(); ok && len(n.acts) > 0 {
		d.steps.key = n.acts[len(n.acts)-1].ID
	}
}

// homeSid is the session the w key acts on: the drilled one, else the selected
// row's; empty without one.
func (m *Model) homeSid() string {
	if d := m.agents.drill; d != nil {
		return d.sid
	}
	if r, ok := m.agentSel(); ok {
		return r.sid
	}
	return ""
}

// switchToSession switches to the worktree of session sid and opens the session
// there; it does nothing for a session of the open worktree.
func (m *Model) switchToSession(sid string) tea.Cmd {
	wt, other := m.sessionHome(sid)
	if !other {
		return nil
	}
	before := m.repo
	cmd := m.switchRepo(wt.Path)
	if m.repo != before {
		m.reopen = sid
	}
	return cmd
}

// agentsKey handles the keys of the Agents panel.
func (m *Model) agentsKey(k string) (tea.Cmd, bool) {
	a := &m.agents
	if a.drill != nil {
		return m.drillKey(k)
	}
	switch k {
	case "j", "k", "up", "down", "home", "end", "G", "J", "K":
		a.list.navKey(k, m.items(pAgent, 40), 10)
		a.follow = false
		return nil, true
	case " ":
		r, ok := m.agentSel()
		if !ok {
			return nil, true
		}
		m.store.unfolded[r.sid] = !m.store.unfolded[r.sid]
		a.list.key = r.sid
		a.follow = false
		return m.syncAgents(), true
	case "f":
		m.toggleFollow()
		return nil, true
	case "w":
		return m.switchToSession(m.homeSid()), true
	case "enter":
		r, ok := m.agentSel()
		if !ok {
			return nil, true
		}
		m.openDrill(r.sid, r.node.id)
		return m.syncAgents(), true
	}
	return nil, false
}

// drillKey handles the keys of the panel while it is drilled into a node.
func (m *Model) drillKey(k string) (tea.Cmd, bool) {
	a := &m.agents
	d := a.drill
	switch k {
	case "j", "k", "up", "down", "home", "end", "G", "J", "K":
		a.activeList().navKey(k, m.items(pAgent, 40), 10)
		a.follow = false
		return nil, true
	case "[", "]":
		t := d.tab - 1
		if k == "]" {
			t = d.tab + 1
		}
		if t >= 0 && t < len(drillTabs) && t != d.tab {
			d.tab = t
		}
		return nil, true
	case "f":
		m.toggleFollow()
		return nil, true
	case "w":
		return m.switchToSession(m.homeSid()), true
	case "Y":
		return m.jumpFromStep(), true
	case "esc":
		a.list.key = d.rowKey()
		a.drill = nil
		return nil, true
	case "enter":
		key := a.activeList().key
		if key == "" {
			return nil, true
		}
		if d.tab == drillSteps {
			if n, ok := m.drillNode(); ok {
				for _, act := range n.acts {
					if act.ID != key || act.Kind != agent.KindSubagent {
						continue
					}
					if _, _, found := findNode(m.store.nodes(d.sid), act.SubagentID); found {
						m.store.unfolded[d.sid] = true
						m.openDrill(d.sid, act.SubagentID)
						return m.syncAgents(), true
					}
				}
			}
		}
		a.follow = false
		m.mainFocus = true
		return nil, true
	}
	return nil, false
}

// drillStepItems are the steps of the drilled node, oldest first, as rows of w
// cells; a running step shows the spinner in place of its glyph.
func (m *Model) drillStepItems(w int) []item {
	n, ok := m.drillNode()
	if !ok {
		return nil
	}
	now := m.now()
	out := make([]item, 0, len(n.acts))
	for _, act := range n.acts {
		line := activityLine(act, now, w)
		if act.State == agent.StateRunning {
			spin := lipgloss.NewStyle().Foreground(ui.Accent).Render(m.spinFrame())
			line = strings.Replace(line, actGlyph(act.Kind), spin, 1)
		}
		out = append(out, item{key: act.ID, plain: oneLine(sanitizeText(act.Title)), styled: line})
	}
	return out
}

// drillFileItems are the files the drilled node edited, newest first, as rows
// of w cells: the path left, the counts right.
func (m *Model) drillFileItems(w int) []item {
	files := liveFiles(m.drillActs())
	out := make([]item, 0, len(files))
	for _, f := range files {
		right := diffCounts(f.added, f.removed)
		left := sText.Render(tailPath(f.path, max(w-lenW(right)-1, 1)))
		out = append(out, item{key: f.path, plain: f.path, styled: splitRow(left, right, max(w, 1))})
	}
	return out
}

// syncAgents opens a tracker for every session that is live, unfolded or
// selected, closes the others, and returns the commands that poll them.
func (m *Model) syncAgents() tea.Cmd {
	var keep []string
	if r, ok := m.agentSel(); ok {
		keep = append(keep, r.sid)
	}
	before := len(m.store.tracked)
	had := make(map[string]bool, before)
	for id := range m.store.tracked {
		had[id] = true
	}
	m.store.sync(keep...)
	cmds := m.store.pollCmds()
	changed := len(m.store.tracked) != before
	for id := range m.store.tracked {
		changed = changed || !had[id]
	}
	if changed {
		cmds = append(cmds, m.relink())
	}
	return tea.Batch(cmds...)
}

// followAgents selects, with follow on, the newest running node of the live
// sessions whose snapshot is loaded (only the pinned session while a pin is
// set), and unfolds its session. Of nodes that
// started at the same time the later one in row order wins. While a drill is
// open it only puts the Steps cursor on the newest step of the drilled node.
func (m *Model) followAgents() {
	if !m.agents.follow {
		return
	}
	if d := m.agents.drill; d != nil { // a drill stays on its node; the cursor goes to the newest step
		if n, ok := m.drillNode(); ok && len(n.acts) > 0 {
			d.steps.key = n.acts[len(n.acts)-1].ID
		}
		return
	}
	var best wnode
	var sid string
	found := false
	for _, s := range m.store.sessions {
		t := m.store.tracked[s.ID]
		if t == nil || !t.loaded || (m.agents.pin != "" && s.ID != m.agents.pin) {
			continue
		}
		if cur, _ := m.store.session(s.ID); !cur.Live {
			continue
		}
		for _, n := range t.nodes {
			if n.running() && (!found || !n.started.Before(best.started)) {
				best, sid, found = n, s.ID, true
			}
		}
	}
	if !found {
		return
	}
	m.store.unfolded[sid] = true
	m.agents.list.key = sid
	if best.id != rootID {
		m.agents.list.key = sid + nodeKeySep + best.id
	}
}

// openAgents shows session s: Agents focused, s unfolded and selected. Follow
// starts when s is live, limited to s.
func (m *Model) openAgents(s agent.Session) tea.Cmd {
	m.agents.pin = s.ID
	m.activity, m.sidebarOpen = actAgents, true
	m.agentsNew = false
	m.focus, m.mainFocus = pAgent, false
	m.agents.drill = nil
	m.store.unfolded[s.ID] = true
	m.agents.list.key = s.ID
	m.agents.follow = s.Live
	return m.syncAgents()
}

// stripNodes are the nodes of the selected session, none without one.
func (m *Model) stripNodes() []wnode {
	r, ok := m.agentSel()
	if !ok {
		return nil
	}
	return m.store.nodes(r.sid)
}

// deckRunner names the agent a dock session file belongs to, from its base
// name: "claude" for claude-deck-*, "agy" for agy-deck-*, else "".
func deckRunner(sessionFile string) string {
	base := filepath.Base(sessionFile)
	switch {
	case strings.HasPrefix(base, "claude-deck-"):
		return "claude"
	case strings.HasPrefix(base, "agy-deck-"):
		return "agy"
	}
	return ""
}

// deckSessionWord is the runner of the dock session file with a trailing
// space, or "" when the file name does not say.
func (m *Model) deckSessionWord() string {
	if r := deckRunner(m.opts.SessionFile); r != "" {
		return r + " "
	}
	return ""
}

// focusListed is true when the session of the focused pane is listed.
func (m *Model) focusListed() bool {
	if m.focusSID == "" {
		return false
	}
	_, ok := m.store.session(m.focusSID)
	return ok
}
