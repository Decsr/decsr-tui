package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/Decsr/decsr-tui/internal/ui"
)

const (
	panelTabsH  = 6 // a panel this tall shows its sub-view tab bar
	panelFilter = 5 // a panel this tall shows its filter line when not actively typing
)

// bodyH is the height between the top bar and the bottom bar.
func (m *Model) bodyH() int { return max(m.h-chromeRows, 1) }

func (m *Model) layout() layoutOut {
	return computeLayout(layoutIn{
		w:           m.w,
		h:           m.h,
		focus:       m.sidebarPanel(),
		mainFocus:   m.mainFocus || m.modal(),
		sidebarOpen: m.sidebarOpen,
		mode:        m.mode,
		wantLog:     m.showLog,
		dock:        m.opts.Dock,
	})
}

func (m *Model) mainRect() rect { return m.layout().main }

// modal reports whether the main pane is taken over by the staging view or the rebase todo.
func (m *Model) modal() bool { return m.main.stg != nil || m.todo != nil }

// panelTabs returns the sub-view tabs inside the focused left panel and the active index.
func (m *Model) panelTabs(id panelID, w, h int) (tabs []string, active int) {
	if h < panelTabsH {
		return nil, 0
	}
	innerW := w - 4
	switch id {
	case pFiles, pStash:
		filesLbl := "Files"
		if n := len(m.files.files); n > 0 {
			filesLbl = fmt.Sprintf("Files (%d)", n)
		}
		stashLbl := "Stash"
		if n := len(m.stashes.stashes); n > 0 {
			stashLbl = fmt.Sprintf("Stash (%d)", n)
		}
		tabs = []string{filesLbl, stashLbl}
		if tabsWidth(tabs) > innerW {
			tabs = []string{"Files", "Stash"}
		}
		if id == pStash {
			active = 1
		}
	case pAgent:
		if d := m.agents.drill; d != nil {
			tabs, active = drillTabs, d.tab
		}
	case pCommits, pBranches:
		if id == pBranches && m.branches.drill != nil {
			return nil, 0
		}
		if id == pCommits && m.commits.sub != nil {
			return nil, 0
		}
		full := []string{"Commits", "Branches", "Remotes", "Tags", "Worktrees"}
		compact := []string{"Commits", "Branch", "Remote", "Tag", "Tree"}
		tabs = full
		if tabsWidth(tabs) > innerW {
			tabs = compact
		}
		if id == pBranches {
			active = 1 + m.branches.tab
		}
	}
	if len(tabs) == 0 || tabsWidth(tabs) > innerW {
		return nil, 0
	}
	return tabs, active
}

func (m *Model) panelTitle(id panelID, tabsShown bool) string {
	switch id {
	case pFiles:
		t := "Files"
		if n := len(m.files.files); n > 0 {
			t += fmt.Sprintf(" · %d", n)
		}
		if !m.files.tree {
			t += " · flat"
		}
		return t
	case pStash:
		t := "Stash"
		if n := len(m.stashes.stashes); n > 0 {
			t += fmt.Sprintf(" · %d", n)
		}
		return t
	case pBranches:
		if m.branches.drill != nil {
			return "Branches" + m.branchDrillTitle()
		}
		if !tabsShown {
			return "History · " + tabNames[m.branches.tab]
		}
		return "History · " + tabNames[m.branches.tab]
	case pCommits:
		t := "Commits"
		if m.commits.sub != nil {
			t += " › files"
		} else if m.commits.listAll {
			t += " · all"
		}
		if n := len(m.clip); n > 0 {
			t += fmt.Sprintf(" · %d copied", n)
		}
		return t
	case pAgent:
		t := "Sessions"
		if d := m.agents.drill; d != nil {
			t = "Sessions › " + m.drillName()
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
		return t
	case pSCM:
		t := "SOURCE CONTROL"
		if n := len(m.files.files); n > 0 {
			t += fmt.Sprintf(" · %d", n)
		}
		if len(m.clip) > 0 {
			t += fmt.Sprintf(" · %d copied", len(m.clip))
		}
		return t
	case pExplorer:
		t := "EXPLORER · " + repoName(m.repo)
		if m.explorer.showHidden {
			t += " · .* shown"
		}
		return t
	case pSearch:
		if n := len(m.search.hits); n > 0 {
			return fmt.Sprintf("SEARCH · %d hits", n)
		}
		return "SEARCH"
	case pCompare:
		return fmt.Sprintf("COMPARE · %s ⇄ %s", truncateOneLine(m.compare.base, 12), truncateOneLine(m.compare.target, 12))
	case pPlugins:
		return "PLUGINS & TOOLS"
	}
	return panelNames[id]
}

func (m *Model) emptyText(id panelID) string {
	switch id {
	case pFiles:
		return "working tree clean"
	case pStash:
		return "no stashes"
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
		case tabRemotes:
			return "no remote branches"
		}
		return "no branches"
	case pCommits:
		return "no commits"
	case pAgent:
		if d := m.agents.drill; d != nil {
			if d.tab == drillFiles {
				return "no file edits in this node yet"
			}
			return "no activity yet"
		}
		if m.opts.SessionFile != "" {
			if m.dockSession == "" {
				return "waiting for the current " + m.deckSessionWord() + "session..."
			}
			return "loading current session..."
		}
		if m.src.Name() == "all" {
			return "no agent sessions for this repo yet"
		}
		return "no " + m.src.Name() + " sessions for this repo yet"
	case pPlugins:
		return "no plugins or skills configured"
	case pExplorer:
		return "empty workspace folder"
	case pSearch:
		return "type a query and press Enter to search"
	case pCompare:
		return "no changes between selected refs"
	case pSCM:
		return "working tree clean"
	}
	return "empty"
}

func (m *Model) emptyLines(id panelID) []string {
	if f := m.listOf(id).filter; f != "" {
		return []string{
			"  " + sText.Render("No matches for /"+f),
			"",
			"  " + sDim.Render("Press Esc to clear filter"),
		}
	}
	switch id {
	case pFiles:
		return []string{
			"  " + sText.Render("Working tree clean"),
			"",
			"  " + sDim.Render("Press 5 Agents · 1 Explorer · ] Stash"),
		}
	case pStash:
		return []string{
			"  " + sText.Render("No stashes saved"),
			"",
			"  " + sDim.Render("Press [ for Files · s in Files to stash"),
		}
	case pBranches:
		if d := m.branches.drill; d != nil {
			if d.sub != nil {
				return []string{"  " + sDim.Render("No changed files")}
			}
			return []string{"  " + sDim.Render("No commits on branch")}
		}
		label := "branches"
		switch m.branches.tab {
		case tabTags:
			label = "tags"
		case tabWorktrees:
			label = "worktrees"
		case tabRemotes:
			label = "remote branches"
		}
		return []string{
			"  " + sText.Render("No "+label),
			"",
			"  " + sDim.Render("Press [ / ] to switch History views"),
		}
	case pCommits:
		return []string{
			"  " + sText.Render("No commits yet"),
			"",
			"  " + sDim.Render("Press Ctrl+G for all branches · ] for Branches"),
		}
	case pAgent:
		if d := m.agents.drill; d != nil {
			if d.tab == drillFiles {
				return []string{"  " + sDim.Render("No file edits in this node yet")}
			}
			return []string{"  " + sDim.Render("No steps recorded yet")}
		}
		if m.opts.SessionFile != "" {
			if m.dockSession == "" {
				return []string{"  " + sDim.Render("Waiting for the current "+m.deckSessionWord()+"session...")}
			}
			return []string{"  " + sDim.Render("Loading current session...")}
		}
		msg := "No agent sessions yet"
		if m.src.Name() != "all" {
			msg = "No " + m.src.Name() + " sessions yet"
		}
		return []string{
			"  " + sText.Render(msg),
			"",
			"  " + sDim.Render("Start Claude, Codex, OpenCode or Agy"),
		}
	case pSCM:
		return []string{
			"  " + sText.Render("Working tree clean"),
			"",
			"  " + sDim.Render("Press Enter on headers to fold · 5 Agents · 1 Explorer"),
		}
	case pExplorer:
		return []string{
			"  " + sText.Render("No visible files"),
			"",
			"  " + sDim.Render("Press . to toggle hidden dotfiles"),
		}
	case pSearch:
		if strings.TrimSpace(m.search.input.Value()) == "" {
			return []string{
				"  " + sText.Render("Find in workspace files"),
				"",
				"  " + sDim.Render("Press / to search (git grep)"),
			}
		}
		return []string{
			"  " + sText.Render("No matches found"),
			"",
			"  " + sDim.Render("Press / for new search · i to edit · Esc to clear"),
		}
	case pCompare:
		return []string{
			"  " + sText.Render("No differences between refs"),
			"",
			"  " + sDim.Render("Press b Base · t Target · s Swap"),
		}
	case pPlugins:
		return []string{
			"  " + sText.Render("No extensions discovered"),
			"",
			"  " + sDim.Render("Add skills in .claude/skills or ~/.gemini/config/skills"),
		}
	}
	return []string{"  " + sDim.Render("Empty")}
}

// panelOpts builds the unified-focus ui.PanelOpts for the active right sidebar pane.
func (m *Model) panelOpts(pr panelRect) (ui.PanelOpts, bool) {
	focused := pr.id == m.sidebarPanel() && !m.mainFocus
	o := ui.PanelOpts{Color: ui.Border, TitleColor: ui.Muted, Focused: focused}
	if focused {
		o.Color, o.TitleColor = ui.Accent, ui.Text
	}
	o.Tabs, o.Active = m.panelTabs(pr.id, pr.w, pr.h)
	o.Title = m.panelTitle(pr.id, len(o.Tabs) > 0)
	if pr.id == pSearch {
		o.Filter = m.search.input.Value()
		o.FilterActive = focused && m.search.typing
		return o, focused
	}
	f := m.listOf(pr.id).filter
	if focused && m.filtering {
		o.Filter = m.filterIn.Value()
		o.FilterActive = true
	} else if f != "" {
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
	inner := max(pr.w-4, 1)
	rows := ui.PanelBodyRows(o, pr.h)
	its := m.items(pr.id, inner-1)
	if len(its) == 0 {
		o.Body = m.emptyLines(pr.id)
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
	o := ui.PanelOpts{Title: m.main.title, Color: ui.Border, TitleColor: ui.Muted, Focused: m.mainFocus || m.modal()}
	if m.mainFocus || m.modal() {
		o.Color, o.TitleColor = ui.Accent, ui.Text
	}
	switch {
	case m.main.stg != nil:
		s := m.main.stg
		mode := "hunk"
		if s.lineMode {
			mode = "line"
		}
		o.Title = "Staging " + s.path + " · " + mode + " mode"
		if r.h >= 4 {
			o.Tabs = []string{"Unstaged", "Staged"}
			if s.staged {
				o.Active = 1
			}
		}
	case m.todo != nil:
		o.Title = "Interactive rebase " + shortHash(m.todo.base)
	}
	if o.Title == "" {
		o.Title = "Preview"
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

// View renders the whole screen: top bar, 2-pane body (+ optional command log),
// bottom bar, and any centered overlay popup.
func (m *Model) View() string {
	if m.w < 1 || m.h < 2 {
		return ""
	}
	if m.w < minTermW || m.h < minTermH {
		return tooSmallView(m.w, m.h)
	}
	rows := append([]string{m.headerLine()}, m.gitBody()...)
	rows = append(rows, m.bottomBar(m.w))
	v := strings.Join(rows, "\n")
	if m.popup != nil {
		v = ui.PlaceOverlay(v, m.popupBox(m.w, m.h), m.w, m.h)
	}
	return paintBackground(fitView(v, m.w, m.h), m.w, m.h)
}

// gitBody renders each layout rectangle into bodyH rows of m.w cells,
// appending horizontal segments in strict left-to-right order per row.
func (m *Model) gitBody() []string {
	lay := m.layout()
	h := m.bodyH()
	segs := make([][]string, h)
	put := func(r rect, s string) {
		ls := strings.Split(s, "\n")
		for i := 0; i < r.h; i++ {
			if y := r.y + i; y >= 0 && y < h {
				segs[y] = append(segs[y], fit(pick(ls, i), r.w))
			}
		}
	}
	if lay.arr == arrSide {
		if lay.main.w > 0 {
			put(lay.main, m.mainBox(lay.main))
		}
		for _, pr := range lay.panels {
			put(pr.rect, m.panelBox(pr))
		}
		if lay.actBar.w > 0 {
			put(lay.actBar, m.renderActivityBar(lay.actBar))
		}
	} else {
		for _, pr := range lay.panels {
			put(pr.rect, m.panelBox(pr))
		}
		if lay.main.w > 0 {
			put(lay.main, m.mainBox(lay.main))
		}
	}
	if lay.log.h > 0 {
		put(lay.log, m.logBox(lay.log))
	}
	rows := make([]string, h)
	for i := range rows {
		rows[i] = fit(strings.Join(segs[i], ""), m.w)
	}
	return rows
}

func tooSmallView(w, h int) string {
	var ls []string
	for _, l := range wrapText(fmt.Sprintf("Terminal too small: %d x %d (need %d x %d)", w, h, minTermW, minTermH), w) {
		ls = append(ls, centerLine(sText.Render(l), w))
	}
	ls = append(make([]string, max((h-len(ls))/2, 0)), ls...)
	return paintBackground(strings.Join(exact(ls, w, h), "\n"), w, h)
}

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
	// Narrow top bar hosts clickable Activity Bar icons on row 0.
	if msg.Y == 0 && msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
		if m.w < stackBelowW {
			bounds := narrowActivityBounds(m.w, m.icons(), m.store.liveCount())
			for a := activityView(0); a < numActivities; a++ {
				if msg.X >= bounds[a].start && msg.X < bounds[a].end {
					return m.switchActivity(a)
				}
			}
		}
		return nil
	}
	lay := m.layout()
	y := msg.Y - 1 // 1-row top bar
	in := func(r rect) bool {
		return r.w > 0 && msg.X >= r.x && msg.X < r.x+r.w && y >= r.y && y < r.y+r.h
	}
	// Far-right vertical Activity Bar clicks switch the active view.
	if in(lay.actBar) {
		if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
			if a, ok := activityBarHit(lay.actBar, y-lay.actBar.y); ok {
				return m.switchActivity(a)
			}
		}
		return nil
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
			return nil
		}
		if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft && !m.modal() {
			m.mainFocus = true
			m.stopInlineFilter(false)
			m.blurSearch()
			if target, ok := m.mainLinkAt(lay.main, msg.X, y); ok {
				return m.openLink(target)
			}
		}
		return nil
	}
	for _, pr := range lay.panels {
		if !in(pr.rect) {
			continue
		}
		l := m.listOf(pr.id)
		before := l.key
		moved := func() {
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
		m.mainFocus = false
		if pr.id != pSCM && pr.id != pExplorer && pr.id != pSearch && pr.id != pCompare && pr.id != pPlugins {
			m.focus = pr.id
		}
		o, _ := m.panelOpts(pr)
		if len(o.Tabs) > 0 && y == pr.y+1 {
			if idx := ui.TabHit(o.Tabs, msg.X-pr.x-2); idx >= 0 {
				if pr.id == pAgent && m.agents.drill != nil && idx < len(drillTabs) {
					m.agents.drill.tab = idx
				} else if pr.id == pBranches && m.branches.drill == nil {
					m.branches.setTab(idx)
				}
				return nil
			}
		}
		row := y - pr.y - 1
		if len(o.Tabs) > 0 {
			row--
		}
		if o.Filter != "" || o.FilterActive {
			row--
		}
		if pr.id == pSearch && (o.Filter != "" || o.FilterActive) && row == -1 {
			if !m.search.typing {
				m.startSearch(true)
			}
			return nil
		}
		if row >= 0 && row < ui.PanelBodyRows(o, pr.h) {
			its := m.items(pr.id, pr.w-5)
			if i := l.off + row; i < len(its) {
				l.moveTo(its, i)
				moved()
				switch pr.id {
				case pSCM:
					m.syncSCMActiveChild()
					if m.scmToggleIfHeader(its[i].key) {
						m.syncLists()
					}
				case pPlugins:
					m.pluginsToggleIfHeader(its[i].key)
					m.syncLists()
				case pSearch:
					m.blurSearch()
				}
			} else if pr.id == pSearch && len(its) == 0 && !m.search.typing {
				m.startSearch(true)
			}
		}
		return nil
	}
	return nil
}
