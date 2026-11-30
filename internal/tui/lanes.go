package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/Decsr/decsr-tui/internal/git"
	"github.com/Decsr/decsr-tui/internal/ui"
)

// laneColors are the colours of the lanes, by column modulo their count.
var laneColors = []lipgloss.AdaptiveColor{
	ui.GroupSession, ui.GroupRun, ui.GroupAgents, ui.GroupUsage, ui.GroupProject,
}

// laneCell is one cell of the graph of a commit row: a glyph and the column of
// the lane that owns it, which gives its colour (-1 for a blank).
type laneCell struct {
	glyph string
	lane  int
}

// laneRow is the graph of one commit row; col is the column of the commit.
type laneRow struct {
	col   int
	cells []laneCell
}

// text is the row's glyphs as one string.
func (r laneRow) text() string {
	var b strings.Builder
	for _, c := range r.cells {
		b.WriteString(c.glyph)
	}
	return b.String()
}

// trimLanes drops the free columns at the end of cols.
func trimLanes(cols []string) []string {
	for len(cols) > 0 && cols[len(cols)-1] == "" {
		cols = cols[:len(cols)-1]
	}
	return cols
}

// buildLanes is the graph of commits, one row each. The commits must be in
// topological order: no parent before its children.
func buildLanes(commits []git.Commit) []laneRow {
	var cols []string // per column, the hash it waits for; "" when free
	rows := make([]laneRow, 0, len(commits))
	for _, c := range commits {
		before := append([]string(nil), cols...)

		col := -1
		var joins []int
		for x, h := range cols {
			if h != c.Hash {
				continue
			}
			if col < 0 {
				col = x
			} else {
				joins = append(joins, x)
			}
		}
		if col < 0 {
			for x, h := range cols {
				if h == "" {
					col = x
					break
				}
			}
		}
		if col < 0 {
			cols = append(cols, "")
			col = len(cols) - 1
		}

		if len(c.Parents) > 0 {
			cols[col] = c.Parents[0]
		} else {
			cols[col] = ""
		}

		var ext []int // links and forks
		for i := 1; i < len(c.Parents); i++ {
			p := c.Parents[i]
			if repeatsParent(c.Parents[:i], p) {
				continue
			}
			link := -1
			for x, h := range cols {
				if x != col && h == p {
					link = x
					break
				}
			}
			if link >= 0 {
				ext = append(ext, link)
				continue
			}
			fork := -1
			for x := col + 1; x < len(cols); x++ {
				if cols[x] == "" && !hasInt(joins, x) {
					fork = x
					break
				}
			}
			if fork < 0 {
				cols = append(cols, "")
				fork = len(cols) - 1
			}
			cols[fork] = p
			ext = append(ext, fork)
		}

		for _, x := range joins {
			cols[x] = ""
		}
		cols = trimLanes(cols)
		rows = append(rows, drawRow(col, before, cols, append(joins, ext...)))
	}
	return rows
}

// repeatsParent reports whether p is one of the earlier parents.
func repeatsParent(earlier []string, p string) bool {
	for _, e := range earlier {
		if e == p {
			return true
		}
	}
	return false
}

// hasInt reports whether v is in xs.
func hasInt(xs []int, v int) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

// drawRow lays out the row of the commit in column col: the glyph and the
// owner of every cell. e holds the joins, links and forks.
func drawRow(col int, before, after []string, e []int) laneRow {
	n := col + 1
	if len(before) > n {
		n = len(before)
	}
	if len(after) > n {
		n = len(after)
	}
	taken := func(cols []string, x int) bool { return x < len(cols) && cols[x] != "" }
	isE := make([]bool, n)
	lo, hi := col, col
	for _, x := range e {
		isE[x] = true
		if x < lo {
			lo = x
		}
		if x > hi {
			hi = x
		}
	}
	// ownerRight is the nearest column of e right of x; ownerLeft the nearest
	// at or left of x.
	ownerRight := func(x int) int {
		for y := x + 1; y < n; y++ {
			if isE[y] {
				return y
			}
		}
		return -1
	}
	ownerLeft := func(x int) int {
		for y := x; y >= 0; y-- {
			if isE[y] {
				return y
			}
		}
		return -1
	}
	dash := func(x int, filler bool) laneCell {
		if x > col || (x == col && filler) {
			return laneCell{"─", ownerRight(x)}
		}
		return laneCell{"─", ownerLeft(x)}
	}

	var cells []laneCell
	for x := 0; x < n; x++ {
		switch {
		case x == col:
			cells = append(cells, laneCell{"◯", x})
		case isE[x]:
			up, down := taken(before, x), taken(after, x)
			left, right := x > col || x > lo, x < col || x < hi
			cells = append(cells, laneCell{joinGlyph(up, down, left, right), x})
		case taken(before, x) && taken(after, x):
			cells = append(cells, laneCell{"│", x})
		case lo < x && x < hi:
			cells = append(cells, dash(x, false))
		default:
			cells = append(cells, laneCell{" ", -1})
		}
		if x < n-1 {
			if lo <= x && x < hi {
				cells = append(cells, dash(x, true))
			} else {
				cells = append(cells, laneCell{" ", -1})
			}
		}
	}
	for len(cells) > 0 && cells[len(cells)-1].glyph == " " {
		cells = cells[:len(cells)-1]
	}
	return laneRow{col: col, cells: cells}
}

// joinGlyph is the glyph of a join, link or fork column by the directions its
// lines take.
func joinGlyph(up, down, left, right bool) string {
	switch {
	case up && down && left && right:
		return "┼"
	case up && down && left:
		return "┤"
	case up && down && right:
		return "├"
	case up && left && right:
		return "┴"
	case up && left:
		return "╯"
	case down && left && right:
		return "┬"
	case down && left:
		return "╮"
	}
	return "│"
}

// lanesWidth is the width of the graph column of a list w cells wide: the
// widest row, at most max(3, (w-8)/3) cells; 0 without rows.
func lanesWidth(rows []laneRow, w int) int {
	if len(rows) == 0 {
		return 0
	}
	widest := 0
	for _, r := range rows {
		if len(r.cells) > widest {
			widest = len(r.cells)
		}
	}
	limit := (w - 8) / 3
	if limit < 3 {
		limit = 3
	}
	if widest > limit {
		return limit
	}
	return widest
}

// drawLanes draws r in exactly w cells, each cell in the colour of its lane:
// padded with spaces, or cut with a dim … in the last cell.
func drawLanes(r laneRow, w int) string {
	if w <= 0 {
		return ""
	}
	cells, cut := r.cells, false
	if len(cells) > w {
		cells, cut = cells[:w-1], true
	}
	var b strings.Builder
	for i := 0; i < len(cells); {
		j := i
		var run strings.Builder
		for j < len(cells) && cells[j].lane == cells[i].lane {
			run.WriteString(cells[j].glyph)
			j++
		}
		if cells[i].lane < 0 {
			b.WriteString(run.String())
		} else {
			b.WriteString(lipgloss.NewStyle().Foreground(laneColors[cells[i].lane%len(laneColors)]).Render(run.String()))
		}
		i = j
	}
	if cut {
		b.WriteString(sDim.Render("…"))
	} else {
		b.WriteString(strings.Repeat(" ", w-len(cells)))
	}
	return b.String()
}
