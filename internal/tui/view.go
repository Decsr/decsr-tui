package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/Decsr/decsr-tui/internal/ui"
)

const (
	panelTabsH  = 6 // a panel this tall shows its tab bar
	panelFilter = 5 // a panel this tall shows its filter line
)

// panelKinds is how each side panel takes its height.
var panelKinds = [numPanels]panelKind{pStatus: kindFixed, pStash: kindSmall}

// groupColor is the colour of a panel when it has focus: the command-group
// colours of the decsr palette.
var groupColor = [numPanels]lipgloss.TerminalColor{
	pStatus:   ui.Accent,
	pFiles:    ui.GroupProject,
	pBranches: ui.GroupRun,
	pCommits:  ui.GroupSession,
	pStash:    ui.GroupUsage,
	pAgent:    ui.GroupAgents,
}

// bodyH is the height between the notice line and the status and hint lines.
func (m *Model) bodyH() int { return max(m.h-4, 1) }

// layout is the screen rectangles for the size, the focus and the screen mode.
func (m *Model) layout() layoutOut {
	return computeLayout(layoutIn{w: m.w, h: m.h, kinds: panelKinds[:], focus: m.focus,
		mainFocus: m.mainFocus || m.modal(), mode: m.mode, wantLog: m.showLog, dock: m.opts.Dock})
}

func (m *Model) mainRect() rect { return m.layout().main }

// modal reports whether the main pane is taken over by the staging view or the rebase todo.
func (m *Model) modal() bool { return m.main.stg != nil || m.todo != nil }

// panelTabs is the tab bar of a panel of size w x h: the Branches tabs, or the
// drill tabs of Agents. A short panel has none, and neither has one whose bar
// does not fit whole.
func (m *Model) panelTabs(id panelID, w, h int) (tabs []string, active int) {
	if h < panelTabsH {
		return nil, 0
	}
	switch d := m.agents.drill; {
	case id == pBranches && m.branches.drill == nil:
		tabs, active = tabNames[:], m.branches.tab
	case id == pAgent && d != nil:
		tabs, active = drillTabs, d.tab
	}
	if tabsWidth(tabs) > w-4 {
		return nil, 0
	}
	return tabs, active
}

// panelTitle is the title of a panel; the active tab is named in it while the
// panel is too short to show its tab bar.
func (m *Model) panelTitle(id panelID, tabsShown bool) string {
	t := fmt.Sprintf("%d %s", int(id)+1, panelNames[id])
	switch id {
	case pFiles:
		if n := len(m.files.files); n > 0 {
			t += fmt.Sprintf(" · %d", n)
		}
	case pBranches:
		if m.branches.drill != nil {
			t += m.branchDrillTitle()
		} else if !tabsShown {
			t += " · " + tabNames[m.branches.tab]
		}
	case pCommits:
		if m.commits.sub != nil {
			t += " › files"
		} else if m.commits.listAll {
			t += " · all"
		}
		if n := len(m.clip); n > 0 {
			t += fmt.Sprintf(" · %d copied", n)
		}
	case pAgent:
		if d := m.agents.drill; d != nil {
			t += " › " + m.drillName()
			if !tabsShown {
				t += " · " + drillTabs[d.tab]
			}
		}
		if m.agents.follow {
			t += " · follow"
			if m.agents.pin != "" {
				t += " · pinned"
			}
		}
	}
	return t
}

func (m *Model) emptyText(id panelID) string {
	switch id {
	case pStatus:
		return ""
	case pFiles:
		return "working tree clean"
	case pBranches:
		if d := m.branches.drill; d != nil {
			if d.sub != nil {
				return "no files"
			}
			return "no commits"
		}
		switch m.branches.tab {
		case tabTags:
			return "no tags"
		case tabWorktrees:
			return "no worktrees"
		}
		return "no branches"
	case pCommits:
		return "no commits"
	case pStash:
		return "no stashes"
	}
	if d := m.agents.drill; d != nil {
		if d.tab == drillFiles {
			return "no file changes"
		}
		return "no activity yet"
	}
	if m.opts.SessionFile != "" {
		if m.dockSession == "" {
			return "waiting for current agy session..."
		}
		return "loading current session..."
	}
	if m.src.Name() == "all" {
		return "no agent sessions for this repo yet"
	}
	return "no " + m.src.Name() + " sessions for this repo yet"
}

// panelOpts is the ui.Panel look of a list panel: its group colour when it
// has focus, the dim border colour otherwise.
func (m *Model) panelOpts(pr panelRect) (ui.PanelOpts, bool) {
	focused := pr.id == m.focus && !m.mainFocus
	o := ui.PanelOpts{Color: ui.Border, TitleColor: ui.Muted}
	if focused {
		o.Color, o.TitleColor = groupColor[pr.id], groupColor[pr.id]
	}
	o.Tabs, o.Active = m.panelTabs(pr.id, pr.w, pr.h)
	o.Title = m.panelTitle(pr.id, len(o.Tabs) > 0)
	if f := m.listOf(pr.id).filter; f != "" {
		if pr.h >= panelFilter {
			o.Filter = f
		} else {
			o.Title += " /" + f
		}
	}
	return o, focused
}

func (m *Model) panelBox(pr panelRect) string {
	o, focused := m.panelOpts(pr)
	inner := pr.w - 4
	if pr.id == pStatus {
		o.Body = []string{" " + fit(m.statusRow(max(inner-1, 0)), max(inner-1, 0))}
		return ui.PanelSized(o, pr.w, pr.h)
	}
	rows := ui.PanelBodyRows(o, pr.h)
	its := m.items(pr.id, inner-1)
	if len(its) == 0 {
		o.Body = []string{"  " + sDim.Render(m.emptyText(pr.id))}
	} else {
		l := m.listOf(pr.id)
		o.Scroll = l.window(len(its), rows)
		o.Body = l.rows(its, inner, focused)
	}
	return ui.PanelSized(o, pr.w, pr.h)
}

func (m *Model) logBox(r rect) string {
	o := ui.PanelOpts{Title: "Command log", Color: ui.Border, TitleColor: ui.Muted}
	for _, l := range m.log.last(ui.PanelBodyRows(o, r.h)) {
		o.Body = append(o.Body, sDim.Render(ansiTrunc(l, r.w-4)))
	}
	return ui.PanelSized(o, r.w, r.h)
}

func (m *Model) mainBox(r rect) string {
	o := ui.PanelOpts{Title: m.main.title, Color: ui.Border, TitleColor: ui.Muted}
	if m.mainFocus {
		o.Color, o.TitleColor = groupColor[m.focus], groupColor[m.focus]
	}
	switch {
	case m.main.stg != nil:
		s := m.main.stg
		mode := "hunk"
		if s.lineMode {
			mode = "line"
		}
		o.Title = "Staging " + s.path + " · " + mode + " mode"
		if r.h >= 4 { // the tab bar needs one row more than a three-row box has
			o.Tabs = []string{"Unstaged", "Staged"}
			if s.staged {
				o.Active = 1
			}
		}
	case m.todo != nil:
		o.Title = "Interactive rebase " + shortHash(m.todo.base)
	}
	if o.Title == "" {
		o.Title = "decsr"
	}
	o.Title = oneLine(sanitizeText(o.Title))
	ih := ui.PanelBodyRows(o, r.h)
	lines, scrolls := m.mainLines(max(r.w-4, 1), ih)
	if scrolls {
		m.main.scroll = max(0, min(m.main.scroll, len(lines)-ih))
		o.Scroll = m.main.scroll
	}
	o.Body = lines
	return ui.PanelSized(o, r.w, r.h)
}

// View renders the whole screen: header, notice line, the panels and the main
// pane, status line and footer, then the popup over it.
func (m *Model) View() string {
	if m.w < 1 || m.h < 2 {
		return ""
	}
	if m.w < minTermW || m.h < minTermH {
		return tooSmallView(m.w, m.h)
	}
	rows := append([]string{m.headerLine(), m.noticeLine()}, m.gitBody()...)
	rows = append(rows, m.statusLine(), m.hints(m.w))
	v := strings.Join(rows, "\n")
	if m.popup != nil {
		v = ui.PlaceOverlay(v, m.popupBox(m.w, m.h), m.w, m.h)
	}
	return fitView(v, m.w, m.h)
}

// gitBody is the body: every rectangle of the layout drawn at its place,
// in exactly bodyH rows of m.w cells.
func (m *Model) gitBody() []string {
	lay := m.layout()
	h := m.bodyH()
	segs := make([][]string, h)
	// put appends at the end of a row, so the side rectangles are put before the main pane.
	put := func(r rect, s string) {
		ls := strings.Split(s, "\n")
		for i := 0; i < r.h; i++ {
			if y := r.y + i; y >= 0 && y < h {
				segs[y] = append(segs[y], fit(pick(ls, i), r.w))
			}
		}
	}
	for _, pr := range lay.panels {
		if pr.h == 1 {
			put(pr.rect, m.titleRow(pr.id, pr.w))
		} else {
			put(pr.rect, m.panelBox(pr))
		}
	}
	if lay.strip.h > 0 {
		put(lay.strip, m.panelStrip(lay.strip.w))
	}
	if lay.log.h > 0 {
		put(lay.log, m.logBox(lay.log))
	}
	if lay.main.w > 0 {
		put(lay.main, m.mainBox(lay.main))
	}
	rows := make([]string, h)
	for i := range rows {
		rows[i] = fit(strings.Join(segs[i], ""), m.w)
	}
	return rows
}

// panelSummary is what the title row of a collapsed panel says about it.
func (m *Model) panelSummary(id panelID) string {
	switch id {
	case pStatus:
		return repoName(m.repo) + " → " + m.branchName()
	case pFiles:
		if n := len(m.files.files); n > 0 {
			return itoa(n)
		}
		return "clean"
	case pBranches:
		if m.head.Detached {
			return "(detached)"
		}
		return oneLine(sanitizeText(m.head.Branch))
	case pCommits:
		for _, c := range m.commits.commits {
			if c.Hash == m.headHash {
				return c.Short
			}
		}
		if m.headHash != "" {
			return shortHash(m.headHash)
		}
	case pStash:
		return itoa(len(m.stashes.stashes))
	case pAgent:
		for _, s := range m.store.sessions {
			if s.Live {
				return "● live"
			}
		}
		if n := len(m.store.sessions); n > 0 {
			return itoa(n)
		}
	}
	return ""
}

// titleRow is the one-line form of a collapsed panel, exactly w cells:
// "─ 2 Branches · main ─────". A summary that does not fit is cut with …; with
// less than 6 cells of room it is dropped with its separator.
func (m *Model) titleRow(id panelID, w int) string {
	rule := lipgloss.NewStyle().Foreground(ui.Border)
	txt := lipgloss.NewStyle().Foreground(ui.Muted)
	name := fmt.Sprintf("%d %s", int(id)+1, panelNames[id])
	if sum := m.panelSummary(id); sum != "" {
		if room := w - lenW(name) - 7; room >= 6 {
			name += " · " + ansiTrunc(sum, room)
		}
	}
	fill := max(w-lenW(name)-3, 0)
	return fit(rule.Render("─ ")+txt.Render(name)+rule.Render(" "+strings.Repeat("─", fill)), w)
}

// panelStrip is the one-line list of the six panels, exactly w cells. The
// focused panel is bold in its group colour, or in brackets without colour;
// when the line is too wide the others show their number only.
func (m *Model) panelStrip(w int) string {
	muted := lipgloss.NewStyle().Foreground(ui.Muted)
	build := func(short bool, sep string) string {
		parts := make([]string, numPanels)
		for i := panelID(0); i < numPanels; i++ {
			label := fmt.Sprintf("%d %s", int(i)+1, panelNames[i])
			switch {
			case i == m.focus && ui.NoColor():
				parts[i] = "[" + label + "]"
			case i == m.focus:
				parts[i] = lipgloss.NewStyle().Foreground(groupColor[i]).Bold(true).Render(label)
			case short:
				parts[i] = muted.Render(itoa(int(i) + 1))
			default:
				parts[i] = muted.Render(label)
			}
		}
		return " " + strings.Join(parts, muted.Render(sep))
	}
	s := build(false, " · ")
	if lenW(s) > w {
		s = build(true, " · ")
	}
	if lenW(s) > w {
		s = build(true, " ")
	}
	return fit(s, w)
}

// tooSmallView is the whole screen when the terminal is under 30 x 8: the
// message, wrapped and centred, in exactly h lines of at most w cells.
func tooSmallView(w, h int) string {
	var ls []string
	for _, l := range wrapText(fmt.Sprintf("Terminal too small: %d x %d (need %d x %d)", w, h, minTermW, minTermH), w) {
		ls = append(ls, centerLine(sText.Render(l), w))
	}
	ls = append(make([]string, max((h-len(ls))/2, 0)), ls...)
	return strings.Join(exact(ls, w, h), "\n")
}

// fitView guarantees at most h lines of at most w cells.
func fitView(s string, w, h int) string {
	lines := strings.Split(s, "\n")
	if len(lines) > h {
		lines = lines[:h]
	}
	for i, l := range lines {
		if ansi.StringWidth(l) > w {
			lines[i] = ansi.Truncate(l, w, "")
		}
	}
	return strings.Join(lines, "\n")
}

func pick(lines []string, i int) string {
	if i < len(lines) {
		return lines[i]
	}
	return ""
}

// ---- mouse ----

func (m *Model) mouse(msg tea.MouseMsg) tea.Cmd {
	if m.popup != nil {
		return nil
	}
	lay := m.layout()
	y := msg.Y - 2 // the header and the notice line
	in := func(r rect) bool {
		return r.w > 0 && msg.X >= r.x && msg.X < r.x+r.w && y >= r.y && y < r.y+r.h
	}
	wheel := 0
	switch msg.Button {
	case tea.MouseButtonWheelUp:
		wheel = -3
	case tea.MouseButtonWheelDown:
		wheel = 3
	}
	if in(lay.main) {
		if wheel != 0 && !m.modal() {
			m.main.scroll += wheel
			m.clampScroll()
		}
		return nil
	}
	for _, pr := range lay.panels {
		if !in(pr.rect) {
			continue
		}
		if pr.h == 1 || pr.id == pStatus { // a title row or the Status panel: a click focuses it
			if wheel == 0 && msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
				m.focus, m.mainFocus = pr.id, false
			}
			return nil
		}
		l := m.listOf(pr.id)
		before := l.key
		moved := func() { // a move of the Agents selection ends follow
			if pr.id == pAgent && l.key != before {
				m.agents.follow = false
			}
		}
		if wheel != 0 {
			l.moveTo(m.items(pr.id, pr.w-5), l.cur+wheel)
			moved()
			return nil
		}
		if msg.Action != tea.MouseActionPress || msg.Button != tea.MouseButtonLeft {
			return nil
		}
		m.focus, m.mainFocus = pr.id, false
		o, _ := m.panelOpts(pr)
		row := y - pr.y - 1
		if len(o.Tabs) > 0 {
			row--
		}
		if o.Filter != "" {
			row--
		}
		if row >= 0 && row < ui.PanelBodyRows(o, pr.h) {
			its := m.items(pr.id, pr.w-5)
			if i := l.off + row; i < len(its) {
				l.moveTo(its, i)
				moved()
			}
		}
		return nil
	}
	return nil
}
