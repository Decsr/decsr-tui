package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/Decsr/decsr-tui/internal/git"
	"github.com/Decsr/decsr-tui/internal/ui"
)

// commitLimit is how many commits a list reads.
const commitLimit = 300

// maxChipName is the most cells of a branch or tag name in a chip.
const maxChipName = 20

var (
	sChipBranch  = lipgloss.NewStyle().Foreground(ui.GroupProject)
	sChipCurrent = lipgloss.NewStyle().Foreground(ui.GroupProject).Bold(true)
)

// chipOf is the chip of one decoration and the cells it takes.
func chipOf(r git.Ref) (string, int) { return chipWith(r, maxChipName) }

// chipWith is the chip of r with its name cut to at most nameW cells.
func chipWith(r git.Ref, nameW int) (string, int) {
	name := truncateOneLine(oneLine(sanitizeText(r.Name)), nameW)
	var txt string
	var st lipgloss.Style
	switch {
	case r.Current:
		txt, st = "[*"+name+"]", sChipCurrent
	case r.Kind == git.RefTag:
		txt, st = "("+name+")", sYellow
	case r.Kind == git.RefRemote:
		txt, st = "["+name+"]", sDim
	default:
		txt, st = "["+name+"]", sChipBranch
	}
	return st.Render(txt), lenW(txt)
}

// chipsOf is the chips of refs in at most room cells, with the cells they
// take: the first is taken when it fits in the room (cut to the room when the
// room is at least 6 cells), each further one while
// the chips together stay within half of the room, the first that does not
// fit ends them, and the count of the others follows when it fits in the room.
func chipsOf(refs string, room int) (string, int) {
	if refs == "" || room <= 0 {
		return "", 0
	}
	ds := git.Decorations(refs)
	var b strings.Builder
	used, taken := 0, 0
	for _, d := range ds {
		chip, n := chipOf(d)
		if taken == 0 && n > room && room >= 6 {
			// the first chip does not fit: cut its name so it takes the room
			nw := lenW(truncateOneLine(oneLine(sanitizeText(d.Name)), maxChipName))
			chip, n = chipWith(d, room-(n-nw))
		}
		add := n
		if taken > 0 {
			add++
		}
		if used+add > room || (taken > 0 && used+add > room/2) {
			break
		}
		if taken > 0 {
			b.WriteString(" ")
		}
		b.WriteString(chip)
		used += add
		taken++
	}
	if left := len(ds) - taken; left > 0 {
		more := "+" + itoa(left)
		if taken > 0 {
			more = " " + more
		}
		if used+lenW(more) <= room {
			b.WriteString(sDim.Render(more))
			used += lenW(more)
		}
	}
	return b.String(), used
}

// commitRows are the list rows of commits at w cells: graph, clipboard mark,
// short hash, ref chips, subject. lanes is buildLanes(commits); without one
// row per commit the rows have no graph.
func (m *Model) commitRows(commits []git.Commit, lanes []laneRow, w int) []item {
	gw := 0
	if len(lanes) == len(commits) {
		gw = lanesWidth(lanes, w)
	}
	out := make([]item, 0, len(commits))
	for i, c := range commits {
		ref, marked := m.links.commits[c.Hash]
		rw := w // the cells of the row without the mark
		if marked && w >= 3 {
			rw = w - 2
		} else {
			marked = false
		}
		var b strings.Builder
		taken := 0
		if gw > 0 {
			b.WriteString(drawLanes(lanes[i], gw) + " ")
			taken += gw + 1
		}
		mark := ""
		if len(m.clip) > 0 {
			mark = "  "
			if m.inClip(c.Hash) >= 0 {
				mark = "+ "
				b.WriteString(sGreen.Render(mark))
			} else {
				b.WriteString(mark)
			}
			taken += 2
		}
		b.WriteString(sYellow.Render(c.Short) + " ")
		taken += lenW(c.Short) + 1
		plain := mark + c.Short + " " + c.Subject
		if c.Refs != "" {
			chips, n := chipsOf(c.Refs, rw-taken)
			if n > 0 {
				b.WriteString(chips)
				taken += n
				if taken < rw {
					b.WriteString(" ")
					taken++
				}
			}
			for _, d := range git.Decorations(c.Refs) {
				plain += " " + d.Name
			}
		}
		if left := rw - taken; left > 0 {
			b.WriteString(truncateOneLine(oneLine(sanitizeText(c.Subject)), left))
		}
		styled := b.String()
		if marked {
			styled = splitRow(styled, markOf(ref, m.icons()), w)
		}
		out = append(out, item{key: c.Hash, plain: plain, styled: styled})
	}
	return out
}

// commitFileItems are the rows of the files of one commit.
func commitFileItems(sub *commitSub) []item {
	var out []item
	for _, f := range sub.files {
		s := string(f.Status)
		out = append(out, item{key: f.Path, plain: s + " " + f.Path, styled: sYellow.Render(s) + " " + oneLine(sanitizeText(f.Path))})
	}
	return out
}

// historyOf is the set of listed commits in the history of head: head, and
// every listed commit reached from it through parents.
func historyOf(commits []git.Commit, head string) map[string]bool {
	by := make(map[string]git.Commit, len(commits))
	for _, c := range commits {
		by[c.Hash] = c
	}
	in := map[string]bool{}
	stack := []string{head}
	for len(stack) > 0 {
		h := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		c, ok := by[h]
		if !ok || in[h] {
			continue
		}
		in[h] = true
		stack = append(stack, c.Parents...)
	}
	return in
}
