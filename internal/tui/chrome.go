package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/Decsr/decsr-tui/internal/ui"
)

// The chrome is 2 rows total:
//   1. headerLine: unified top bar (brand + clickable tabs on the left; repo/branch/agent telemetry on the right)
//   2. bottomBar:  contextual key hints on the bottom, or a transient toast/filter bar when active.

// ---- transient toast / notice ----

type notice struct {
	kind, text string // a ui.Result* kind
	at         time.Time
}

const (
	noticeFade = 4 * time.Second // after this the notice turns dim
	noticeLife = 7 * time.Second // after this it is gone
)

func (m *Model) now() time.Time {
	if m.clock != nil {
		return m.clock()
	}
	return time.Now()
}

// say shows a transient notice for a few seconds in the bottom bar.
func (m *Model) say(kind, text string) {
	if text = oneLine(sanitizeText(text)); text != "" {
		m.note = notice{kind, text, m.now()}
	}
}

func (m *Model) activeNotice() (notice, bool) {
	n := m.note
	age := m.now().Sub(n.at)
	if n.text == "" || age < 0 || age >= noticeLife {
		return notice{}, false
	}
	return n, true
}

// noticeLine renders the current transient notice at full width, or "" when expired.
func (m *Model) noticeLine() string {
	n, ok := m.activeNotice()
	if !ok {
		return ""
	}
	text := truncateOneLine(n.text, max(m.w-6, 4))
	if m.now().Sub(n.at) >= noticeFade {
		g, _ := ui.ResultGlyph(n.kind)
		return "  " + sDim.Render(g+" "+text)
	}
	return "  " + ui.ResultLine(n.kind, text)
}

// ---- top bar ----

type tabBound struct{ start, end int }

func narrowActivityLabel(a activityView) string {
	return fmt.Sprintf("%d%s", int(a)+1, activityIcon(a))
}

// narrowActivityBounds returns the [start, end) screen X columns of the compact
// top-bar activity icons when m.w < stackBelowW.
func narrowActivityBounds(w int) [numActivities]tabBound {
	var bs [numActivities]tabBound
	if w >= stackBelowW {
		return bs
	}
	x := 2 // ui.Header draws "◆ "
	compact := w < 42
	for a := activityView(0); a < numActivities; a++ {
		if a > 0 {
			x++
		}
		tw := lenW(narrowActivityLabel(a))
		if !compact {
			tw += 2
		}
		bs[a] = tabBound{start: x, end: x + tw}
		x += tw
	}
	return bs
}

func renderNarrowActivities(active activityView, w int) string {
	parts := make([]string, numActivities)
	compact := w < 42
	for a := activityView(0); a < numActivities; a++ {
		lbl := narrowActivityLabel(a)
		switch {
		case compact && a == active && ui.NoColor():
			parts[a] = ">" + lbl
		case compact && a == active:
			parts[a] = lipgloss.NewStyle().Background(ui.BrandGreen).Foreground(ui.PanelInk).Bold(true).Render(lbl)
		case compact:
			parts[a] = sDim.Render(lbl)
		case a == active && ui.NoColor():
			parts[a] = "[" + lbl + "]"
		case a == active:
			parts[a] = chip(lbl, ui.BrandGreen)
		default:
			parts[a] = sDim.Render(" " + lbl + " ")
		}
	}
	return strings.Join(parts, " ")
}

// headerLine is the unified top bar:
// - Wide (>=80): brand · repo · active view badge on the left; branch/state/agents on the right.
// - Narrow (<80): clickable activity icon strip on the left; branch/agents on the right.
func (m *Model) headerLine() string {
	var left string
	if m.w < stackBelowW {
		left = renderNarrowActivities(m.activity, m.w)
	} else {
		left = ui.Wordmark("DECSR")
		if m.activity < numActivities {
			lbl := strings.ToUpper(activitySpecs[m.activity].short)
			if !m.sidebarOpen {
				lbl += " (HIDDEN)"
			}
			left += sBorder.Render("  ▌ ") + lipgloss.NewStyle().Foreground(ui.BrandGreenBright).Bold(true).Render(lbl)
		}
		left += sDim.Render(" · " + repoName(m.repo))
	}
	leftUsed := 2 + lenW(left)
	rightBudget := max(m.w-leftUsed-2, 0)
	right := m.headerRight(rightBudget)
	return paintBar(ui.Header(left, right, m.w), m.w, ui.GalaxyPanelBg)
}

func (m *Model) headerRight(budget int) string {
	if budget <= 0 {
		return ""
	}
	branch := oneLine(sanitizeText(m.head.Branch))
	if m.head.Detached {
		branch = "(detached)"
	}
	var branchChip, ahead, state, net, name string
	if branch != "" {
		branchChip = chip(ansiTrunc(branch, max(8, min(22, m.w/5))), ui.GroupProject)
	}
	if m.head.Ahead > 0 {
		ahead += sYellow.Render(fmt.Sprintf("↑%d", m.head.Ahead))
	}
	if m.head.Behind > 0 {
		if ahead != "" {
			ahead += " "
		}
		ahead += sYellow.Render(fmt.Sprintf("↓%d", m.head.Behind))
	}
	if m.state != 0 {
		state = chip(strings.ToUpper(m.state.String()), ui.Fail)
	}
	if m.net != nil {
		net = sYellow.Render(m.spin.View() + m.net.name + " · esc")
	}
	name = sDim.Render(repoName(m.repo))

	// Ordered by display position (left to right on the right edge) and priority.
	// Priority ensures essential state stays visible while optional pieces drop whole.
	const (
		rName = iota
		rBranch
		rAhead
		rState
		rNet
		rAgent
		nRight
	)
	var slots [nRight]string
	slots[rName] = name
	slots[rState] = state
	slots[rNet] = net
	slots[rBranch] = branchChip
	slots[rAhead] = ahead

	prio := []int{rBranch, rState, rNet, rAhead, rAgent, rName}
	var keep [nRight]bool
	used := 0
	for _, i := range prio {
		if i == rAgent {
			rem := budget - used
			if used > 0 {
				rem -= 2
			}
			if rem >= 12 {
				ag := m.agentStrip(rem)
				if ag != "" && ag != sDim.Render("no agent session") {
					slots[rAgent] = ag
					if used > 0 {
						used += 2
					}
					used += lenW(ag)
					keep[rAgent] = true
				}
			}
			continue
		}
		s := slots[i]
		if s == "" {
			continue
		}
		add := lenW(s)
		if used > 0 {
			add += 2
		}
		if used+add > budget {
			break
		}
		used += add
		keep[i] = true
	}
	var out []string
	for i := 0; i < nRight; i++ {
		if keep[i] && slots[i] != "" {
			out = append(out, slots[i])
		}
	}
	return strings.Join(out, "  ")
}

// ---- agent strip ----

func (m *Model) stripGlyph(n wnode) string {
	if n.running() {
		return m.spinFrame()
	}
	g, _, _ := nodeStatus(n)
	return g
}

func (m *Model) stripChips() ([]string, string) {
	wide := m.w >= 125
	var parts []string
	for _, n := range m.stripNodes() {
		tokens := "—"
		if t := promptTokens(n.usage) + int(n.usage.Output); t > 0 {
			tokens = tokCompact(t)
		}
		label := truncateOneLine(n.label, 10)
		var col lipgloss.TerminalColor = ui.RoleColor(n.label)
		if n.id == rootID {
			label = runnerGlyph(n.runner, iconsUnicode) + " " + truncateOneLine(n.runner, 10)
			col = runnerColor(n.runner)
		}
		calls, _ := activityCounts(n)
		text := m.stripGlyph(n) + " " + label + " " + tokens
		if wide {
			text = fmt.Sprintf("[%s ×%d]", text, calls)
		}
		st := lipgloss.NewStyle().Foreground(col)
		if n.running() {
			st = st.Bold(true)
		}
		parts = append(parts, st.Render(text))
	}
	if wide {
		return parts, "  "
	}
	return parts, " "
}

// agentStrip fits whole node chips in at most w cells.
func (m *Model) agentStrip(w int) string {
	chips, sep := m.stripChips()
	if len(chips) == 0 {
		if note := "no agent session"; lenW(note) <= w {
			return sDim.Render(note)
		}
		return ""
	}
	out, used := "", 0
	for i, c := range chips {
		add := lenW(c)
		if i > 0 {
			add += len(sep)
		}
		if used+add > w {
			break
		}
		if i > 0 {
			out += sep
		}
		out += c
		used += add
	}
	return out
}

// ---- bottom bar (hints / transient notice / filter bar) ----

func hintWidth(h ui.Hint) int { return lenW(h.Key) + 2 + 1 + lenW(h.Label) }

func pillBar(hs []ui.Hint, w int) string {
	var parts []string
	for _, h := range hs {
		parts = append(parts, keycap(h.Key)+sDim.Render(" "+h.Label))
	}
	return ansi.Truncate(" "+strings.Join(parts, "  "), w, "")
}

func fitHints(width int, hints []ui.Hint) []ui.Hint {
	if len(hints) == 0 {
		return nil
	}
	anchor := hints[len(hints)-1]
	total := 1 + hintWidth(anchor)
	n := 0
	for _, h := range hints[:len(hints)-1] {
		total += 2 + hintWidth(h)
		if total > width {
			break
		}
		n++
	}
	return append(append([]ui.Hint(nil), hints[:n]...), anchor)
}

func (m *Model) hintList() []ui.Hint {
	if m.filtering {
		return []ui.Hint{
			{Key: "type", Label: "filter"},
			{Key: "enter", Label: "keep"},
			{Key: "↑/↓", Label: "pick"},
			{Key: "esc", Label: "clear"},
		}
	}
	var hs []ui.Hint
	for _, b := range m.bindings() {
		hs = append(hs, ui.Hint{Key: showKey(b.key), Label: b.desc})
	}
	if !m.modal() && !m.mainFocus {
		if m.w >= stackBelowW {
			hs = append(hs, ui.Hint{Key: "ctrl+b", Label: "sidebar"})
		}
		hs = append(hs,
			ui.Hint{Key: "tab", Label: "pane"},
			ui.Hint{Key: "ctrl+p", Label: "cmd"},
			ui.Hint{Key: "q", Label: "quit"},
			ui.Hint{Key: "?", Label: "help"},
		)
	}
	return hs
}

func (m *Model) hints(w int) string {
	return pillBar(fitHints(w, m.hintList()), w)
}

// bottomBar renders the single bottom chrome row: active toast if any,
// otherwise the contextual keycap hints.
func (m *Model) bottomBar(w int) string {
	if w <= 0 {
		return ""
	}
	var out string
	if n, ok := m.activeNotice(); ok {
		anchor := keycap("?") + sDim.Render(" help")
		aw := lenW(anchor)
		msgBudget := max(w-aw-4, 4)
		text := truncateOneLine(n.text, msgBudget)
		var msg string
		if m.now().Sub(n.at) >= noticeFade {
			g, _ := ui.ResultGlyph(n.kind)
			msg = " " + sDim.Render(g+" "+text)
		} else {
			msg = " " + ui.ResultLine(n.kind, text)
		}
		if w <= aw+4 {
			out = ansi.Truncate(msg, w, "")
		} else {
			gap := max(w-lenW(msg)-aw, 1)
			out = ansi.Truncate(msg+strings.Repeat(" ", gap)+anchor, w, "")
		}
	} else {
		out = m.hints(w)
	}
	return paintBar(out, w, ui.GalaxyPanelBg)
}

// ---- help ----

type helpSection struct {
	title string
	color lipgloss.TerminalColor
	keys  []binding
}

func (m *Model) helpSections() []helpSection {
	var secs []helpSection
	f := m.effectiveFocus()
	if keys := m.bindings(); len(keys) > 0 {
		secs = append(secs, helpSection{panelNames[f], ui.Accent, keys})
	}
	secs = append(secs, helpSection{"Global & Navigation", ui.GroupUsage, globalBindings})
	if cs := m.customHere(); len(cs) > 0 {
		var ks []binding
		for _, cc := range cs {
			ks = append(ks, binding{cc.Key, cc.Description})
		}
		secs = append(secs, helpSection{"Custom", ui.GroupSession, ks})
	}
	return secs
}

func (m *Model) helpPopup() {
	var b strings.Builder
	for i, s := range m.helpSections() {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(lipgloss.NewStyle().Foreground(s.color).Bold(true).Render(s.title) + "\n")
		for _, bd := range s.keys {
			fmt.Fprintf(&b, "%s %s\n", lipgloss.NewStyle().Foreground(ui.Accent).Bold(true).Render(fmt.Sprintf("%-12s", showKey(bd.key))), sText.Render(bd.desc))
		}
	}
	f := m.effectiveFocus()
	title := activitySpecs[m.activity].short
	if f != pSCM && int(f) < len(panelNames) {
		title += " (" + panelNames[f] + ")"
	}
	m.popup = &popup{kind: pkHelp, title: "Keybindings · " + title, body: strings.TrimRight(b.String(), "\n")}
}

func (m *Model) statusLine() string {
	if m.effectiveFocus() == pAgent {
		if _, ok := m.agentSel(); ok {
			return m.agentsStatusLine()
		}
	}
	state := "idle"
	switch {
	case m.net != nil:
		state = m.net.name + "…"
	case m.state != 0:
		state = strings.ToLower(m.state.String())
	}
	info := ""
	if last := m.log.last(1); len(last) > 0 {
		info = oneLine(last[0])
	}
	info = cutWords(info, m.w-(4+lenW(state))-6)
	return ansi.Truncate(NewStatusBar(m.w).WithState(state).WithStageInfo(info).View(), m.w, "")
}

func (m *Model) agentsStatusLine() string {
	nodes := m.stripNodes()
	if len(nodes) == 0 {
		return ""
	}
	var tok int
	for _, n := range nodes {
		tok += promptTokens(n.usage) + int(n.usage.Output)
	}
	root := nodes[0]
	runner := lipgloss.NewStyle().Foreground(runnerColor(root.runner)).Render(runnerGlyph(root.runner, iconsUnicode) + " " + root.runner)
	run := 0
	for _, n := range nodes {
		if n.running() {
			run++
		}
	}
	segs := []string{runner + sDim.Render(" "+tokCompact(tok)+" tok")}
	segs = append(segs, sDim.Render(plural(len(nodes), "node", "nodes")))
	if run > 0 {
		segs = append(segs, lipgloss.NewStyle().Foreground(ui.Accent).Render(m.spinFrame()+" "+plural(run, "running", "running")))
	}
	usd, priced, unknown := sessionCost(m.cfg, nodes)
	switch {
	case priced && unknown:
		segs = append(segs, sDim.Render("~≥ "+usdLabel(usd)+" est."))
	case priced:
		segs = append(segs, sDim.Render("~"+usdLabel(usd)+" est."))
	case tok > 0:
		segs = append(segs, sDim.Render("tokens only"))
	}
	line := "  " + segs[0]
	for _, s := range segs[1:] {
		next := line + sDim.Render("  ·  ") + s
		if lenW(next) > m.w {
			break
		}
		line = next
	}
	return ansi.Truncate(line, m.w, "")
}
