package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/Decsr/decsr-tui/internal/agent"
	"github.com/Decsr/decsr-tui/internal/ui"
)

// The Status panel: one row about the repository, and a dashboard in the main
// pane while it has focus.

// branchName is the checked-out branch, or (detached).
func (m *Model) branchName() string {
	if m.head.Detached {
		return "(detached)"
	}
	return oneLine(sanitizeText(m.head.Branch))
}

// statusRow is the body of the Status panel in at most w cells:
// "decsr-tui → main ↑1 ↓2 · REBASING". The repository name and the branch are
// always kept (the branch cut with …, the name too when the branch is down to
// 6 cells), then the state, then ahead and behind, each whole.
func (m *Model) statusRow(w int) string {
	name, branch := repoName(m.repo), m.branchName()
	state := ""
	if m.state != 0 {
		state = " · " + strings.ToUpper(m.state.String())
		if w-lenW(state) < 12 { // no room for a core worth reading
			state = ""
		}
	}
	room := w - lenW(state)
	if lenW(name)+3+lenW(branch) > room {
		branch = ansiTrunc(branch, max(room-lenW(name)-3, 6))
		if lenW(name)+3+lenW(branch) > room {
			name = ansiTrunc(name, max(room-3-lenW(branch), 1))
		}
	}
	used := lenW(name) + 3 + lenW(branch) + lenW(state)
	row := sBold.Render(name) + sDim.Render(" → ") + sText.Render(branch)
	var ab []string
	if m.head.Ahead > 0 {
		ab = append(ab, fmt.Sprintf(" ↑%d", m.head.Ahead))
	}
	if m.head.Behind > 0 {
		ab = append(ab, fmt.Sprintf(" ↓%d", m.head.Behind))
	}
	for _, seg := range ab {
		if used+lenW(seg) > w {
			break
		}
		row += sYellow.Render(seg)
		used += lenW(seg)
	}
	if state != "" {
		row += sRed.Render(state)
	}
	return row
}

// statusBody is the dashboard of the Status panel in at most h rows of at most
// w cells: the logo, the repository, the sessions and the key tips, one blank
// row between the blocks. When it is too tall the tips go first, then the
// session rows from the bottom, then the logo.
func (m *Model) statusBody(w, h int) []string {
	if w < 1 || h < 1 {
		return nil
	}
	logo := renderLogo(w, h) // ends with its blank row
	repo := append([]string{ui.PaneLabel("Repo", false, w)}, indent(m.repoRows(max(w-2, 0)))...)
	live := 0
	for _, s := range m.store.sessions {
		if s.Live {
			live++
		}
	}
	sessions := []string{ui.PaneLabel(m.sessionsLabel(live, w-2), false, w)}
	sessRows := m.dashSessionRows(w)
	keys := []string{
		ui.PaneLabel("Keys", false, w),
		tipsRow(w, "1 changes", "2 agents", "3 history", "[ ] sub-views", "tab pane"),
		tipsRow(w, "ctrl+p commands", "/ filter", "+ _ zoom", "? help", "q quit"),
	}
	build := func(withKeys bool, nSess int, withLogo bool) []string {
		var out []string
		if withLogo {
			out = append(out, logo...)
		}
		out = append(out, repo...)
		out = append(out, "")
		out = append(out, sessions...)
		out = append(out, sessRows[:nSess]...)
		if withKeys {
			out = append(out, "")
			out = append(out, keys...)
		}
		return out
	}
	lines := build(true, len(sessRows), true)
	if len(lines) > h {
		lines = build(false, len(sessRows), true)
	}
	for n := len(sessRows) - 1; len(lines) > h && n >= 0; n-- {
		lines = build(false, n, true)
	}
	if len(lines) > h {
		lines = build(false, 0, false)
	}
	if len(lines) > h {
		lines = lines[:h]
	}
	for i, l := range lines {
		if lenW(l) > w {
			lines[i] = ansi.Truncate(l, w, "")
		}
	}
	return lines
}

// tipsRow is a row of key tips in w cells: the leading items that fit whole,
// two spaces apart.
func tipsRow(w int, items ...string) string {
	row := ""
	for i, it := range items {
		if i > 0 {
			it = "  " + it
		}
		if 2+lenW(row)+lenW(it) > w {
			break
		}
		row += it
	}
	return "  " + sDim.Render(row)
}

// sessionsLabel is the label of the Sessions block in w cells: the live and
// idle counts, per runner when the sessions come from more than one and the
// label fits, else the total.
func (m *Model) sessionsLabel(live, w int) string {
	total := fmt.Sprintf("Sessions · %d live · %d idle", live, len(m.store.sessions)-live)
	type count struct{ live, idle int }
	counts := map[string]*count{}
	var order []string
	for _, s := range m.store.sessions {
		r := s.Runner
		if r == "" {
			r = m.src.Name()
		}
		if counts[r] == nil {
			counts[r] = &count{}
			order = append(order, r)
		}
		if s.Live {
			counts[r].live++
		} else {
			counts[r].idle++
		}
	}
	if len(order) < 2 {
		return total
	}
	label := "Sessions"
	for _, r := range order {
		label += fmt.Sprintf(" · %s %d live %d idle", runnerBadge(r, iconsUnicode), counts[r].live, counts[r].idle)
	}
	if lenW(label) > w {
		return total
	}
	return label
}

// indent puts two cells before each row, where the rows under a pane label start.
func indent(rows []string) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = "  " + r
	}
	return out
}

// nodesOf is the number of nodes of a session whose snapshot is loaded, else 0.
func (m *Model) nodesOf(s agent.Session) int {
	if t := m.store.tracked[s.ID]; t != nil && t.loaded {
		return len(t.nodes)
	}
	return 0
}

// dashSessions is the most sessions the dashboard lists; a last row counts the rest.
const dashSessions = 5

// dashSessionRows are the session rows of the dashboard at w cells, in store
// order: live dot, runner badge, title, and at the right the node count and age.
func (m *Model) dashSessionRows(w int) []string {
	ss := m.store.sessions
	if len(ss) == 0 {
		return []string{"  " + sDim.Render(m.emptyText(pAgent))}
	}
	var out []string
	for i, s := range ss {
		if i == dashSessions {
			out = append(out, "  "+sDim.Render(fmt.Sprintf("+ %d more", len(ss)-dashSessions)))
			break
		}
		runner := s.Runner
		if runner == "" {
			runner = m.src.Name()
		}
		title := oneLine(sanitizeText(s.Title))
		if title == "" {
			title = s.ID
		}
		dot := sDim.Render("○")
		if s.Live {
			dot = lipgloss.NewStyle().Foreground(ui.OK).Render("●")
		}
		meta := ago(s.Updated)
		if n := m.nodesOf(s); n > 0 {
			meta = plural(n, "node", "nodes") + " · " + meta
		}
		prefix := dot + " " + runnerBadge(runner, iconsUnicode) + " "
		right := sDim.Render(meta)
		chip := m.homeChip(s.ID)
		if chip != "" {
			title = fitTitle(title, prefix, chip, right, max(w-2, 1))
		}
		left := prefix + sText.Render(title)
		if chip != "" {
			left += " " + chip
		}
		out = append(out, "  "+splitRow(left, right, max(w-2, 1)))
	}
	return out
}

// Starfield around the logo (46 cells wide, the logo in the middle 24): ✦ is
// bright, G a gold star, the rest dim.
var (
	logoStarsTop    = "  ·       ✦        +      ⋆       G           "
	logoStarsBottom = "    ⋆       ·          ✦              G       "
	logoStarsLeft   = [3]string{"   ·       ", "  ⋆        ", "     ·     "}
	logoStarsRight  = [3]string{"  ·        ", "    G      ", "   ✦       "}
)

func renderStars(s string) string {
	dm := lipgloss.NewStyle().Foreground(ui.Muted)
	bright := lipgloss.NewStyle().Foreground(ui.Text)
	gold := lipgloss.NewStyle().Foreground(ui.Warn)
	var sb strings.Builder
	for _, r := range s {
		switch r {
		case ' ':
			sb.WriteRune(r)
		case '✦':
			sb.WriteString(bright.Render(string(r)))
		case 'G':
			sb.WriteString(gold.Render("✦"))
		default:
			sb.WriteString(dm.Render(string(r)))
		}
	}
	return sb.String()
}

// renderLogo is the logo block with its stars and the tagline, centred in w
// cells; a short or narrow pane gets the one-line mark.
func renderLogo(w, h int) []string {
	if w >= 62 && h >= 24 {
		lines := []string{renderStars(logoStarsTop)}
		for i, bl := range ui.Logo(false) {
			lines = append(lines, renderStars(logoStarsLeft[i])+bl+renderStars(logoStarsRight[i]))
		}
		lines = append(lines, renderStars(logoStarsBottom), sDim.Render("       "+ui.Tagline))
		for i := range lines {
			lines[i] = centerLine(lines[i], w)
		}
		return append(lines, "")
	}
	if h >= 12 {
		line := ui.Wordmark("DECSR") + sDim.Render("  "+ui.Tagline)
		if lenW(line) > w {
			line = ui.Wordmark("DECSR")
		}
		return []string{centerLine(truncateOneLine(line, w), w), ""}
	}
	return nil
}

// repoRows are the rows of the Repo block in at most w cells; the FILES row
// keeps the leading counts that fit whole.
func (m *Model) repoRows(w int) []string {
	branch := oneLine(sanitizeText(m.head.Branch))
	if m.head.Detached {
		branch = "(detached)"
	}
	if branch == "" {
		branch = "-"
	}
	line := chip(ansiTrunc(branch, max(w-8-2, 1)), ui.GroupProject)
	used := 8 + lenW(line)
	for _, seg := range []struct {
		n   int
		fmt string
	}{{m.head.Ahead, " ↑%d"}, {m.head.Behind, " ↓%d"}} {
		if s := fmt.Sprintf(seg.fmt, seg.n); seg.n > 0 && used+lenW(s) <= w {
			line += sYellow.Render(s)
			used += lenW(s)
		}
	}
	staged, unstaged, untracked := 0, 0, 0
	for _, f := range m.files.files {
		switch {
		case f.Untracked:
			untracked++
		default:
			if f.Staged != ' ' {
				staged++
			}
			if f.Unstaged != ' ' {
				unstaged++
			}
		}
	}
	state := sGreen.Render("✓ clean")
	if m.state != 0 {
		state = chip(strings.ToUpper(m.state.String()), ui.Fail)
	}
	segs := []string{sGreen.Render(fmt.Sprintf("● %d staged", staged)), sRed.Render(fmt.Sprintf("◐ %d unstaged", unstaged)),
		sDim.Render(fmt.Sprintf("? %d untracked", untracked))}
	files, used := "", 8
	for i, s := range segs {
		if i > 0 {
			s = "  " + s
		}
		if used+lenW(s) > w {
			break
		}
		files += s
		used += lenW(s)
	}
	return []string{
		sDim.Render(fmt.Sprintf("%-8s", "BRANCH")) + line,
		sDim.Render(fmt.Sprintf("%-8s", "STATE")) + state,
		sDim.Render(fmt.Sprintf("%-8s", "FILES")) + files,
	}
}
