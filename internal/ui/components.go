package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func fg(c lipgloss.TerminalColor) lipgloss.Style { return lipgloss.NewStyle().Foreground(c) }

// Header is the top line of a screen: the brand glyph in Accent, left in Text
// and right in Muted at the right edge. The left side is truncated first.
func Header(left, right string, width int) string {
	if width <= 0 {
		return ""
	}
	rw := ansi.StringWidth(right)
	if rw >= width {
		return fg(Muted).Render(Truncate(right, width))
	}
	room := width - rw - 1
	brand := "◆ "
	if room < ansi.StringWidth(brand) {
		return pad("", width-rw) + fg(Muted).Render(right)
	}
	l := Truncate(left, room-2)
	used := 2 + ansi.StringWidth(l)
	out := fg(BrandColor).Bold(true).Render("◆") + " " + fg(Text).Render(l)
	return out + strings.Repeat(" ", max(width-used-rw, 0)) + fg(Muted).Render(right)
}

// PaneLabel names a pane: dim, or normal weight bold when the pane has focus.
func PaneLabel(text string, focused bool, width int) string {
	st := fg(Muted)
	if focused {
		st = fg(Text).Bold(true)
	}
	if width > 0 {
		text = Truncate(text, max(width-2, 0))
	}
	return "  " + st.Render(text)
}

// Hint is one "key label" pair of a HintBar.
type Hint struct{ Key, Label string }

// HintBar renders "key label · key label" in at most width cells: the key in
// Text, the label in Muted. Trailing hints are dropped until the bar fits.
func HintBar(hints []Hint, width int) string {
	if width <= 0 {
		return ""
	}
	dim := fg(Muted)
	build := func(hs []Hint) string {
		parts := make([]string, len(hs))
		for i, h := range hs {
			parts[i] = fg(Text).Render(h.Key) + dim.Render(" "+h.Label)
		}
		return "  " + strings.Join(parts, dim.Render(" · "))
	}
	for n := len(hints); n > 1; n-- {
		if s := build(hints[:n]); ansi.StringWidth(s) <= width {
			return s
		}
	}
	if len(hints) == 0 {
		return ""
	}
	return ansi.Truncate(build(hints[:1]), width, "")
}

// Overlay draws a compact titled box of width cells around body lines: a
// rounded border in color (nil = Accent) with the title in its top edge and,
// when hints are given, a hint bar as the last row. Lines are cut to fit. Lists
// and long text use the fixed Panel frame instead.
func Overlay(title string, body []string, hints []Hint, width int, color lipgloss.TerminalColor) string {
	if color == nil {
		color = Accent
	}
	if width < 6 {
		return ""
	}
	inner := width - 4
	lines := make([]string, 0, len(body)+2)
	for _, l := range body {
		lines = append(lines, fit(l, inner))
	}
	if len(hints) > 0 {
		lines = append(lines, "", fit(strings.TrimPrefix(HintBar(hints, inner+2), "  "), inner))
	}
	st := lipgloss.NewStyle().Padding(0, 1).Width(width - 2)
	box := st.Border(lipgloss.RoundedBorder(), false, true, true, true).BorderForeground(color).Render(strings.Join(lines, "\n"))
	bs := fg(color)
	label := " " + Truncate(title, max(width-6, 1)) + " "
	fill := max(width-3-ansi.StringWidth(label), 0)
	top := bs.Render("╭─") + fg(Text).Bold(true).Render(label) + bs.Render(strings.Repeat("─", fill)+"╮")
	return top + "\n" + box
}

// PlaceOverlay draws overlay (multi-line) centred over base in a w x h
// screen, leaving the first and last line of base alone when it fits between
// them. The rows it covers are blanked on both sides.
func PlaceOverlay(base, overlay string, w, h int) string {
	bl := strings.Split(overlay, "\n")
	bw := 0
	for _, l := range bl {
		bw = max(bw, ansi.StringWidth(l))
	}
	x := max((w-bw)/2, 0)
	y := max((h-len(bl))/2, 1)
	if y+len(bl) > h-1 {
		y = max(h-1-len(bl), 0)
	}
	return PlaceAt(base, overlay, x, y, w, h)
}

// PlaceAt draws overlay over base with its top-left corner at (x, y) in a
// w x h screen.
func PlaceAt(base, overlay string, x, y, w, h int) string {
	lines := strings.Split(base, "\n")
	for len(lines) < h {
		lines = append(lines, "")
	}
	bl := strings.Split(overlay, "\n")
	bw := 0
	for _, l := range bl {
		bw = max(bw, ansi.StringWidth(l))
	}
	for i, l := range bl {
		if y+i >= len(lines) {
			break
		}
		lines[y+i] = strings.Repeat(" ", x) + pad(l, bw) + "\x1b[0m" + strings.Repeat(" ", max(w-x-bw, 0))
	}
	return strings.Join(lines, "\n")
}

// Status gives the glyph, word and colour of a status kind: todo, ready,
// blocked, running, done, failed, waiting, limited, unassigned or stalled. An
// unknown kind is a dim dot with the kind as its word. Status is always shown
// as glyph and word, never by colour alone.
func Status(kind string) (glyph, word string, color lipgloss.TerminalColor) {
	switch kind {
	case "done":
		return "✓", "done", OK
	case "failed":
		return "!", "failed", Fail
	case "waiting":
		return "◇", "waiting", Warn
	case "limited":
		return "◷", "waiting", Warn
	case "running":
		return "▖", "running", Accent
	case "unassigned":
		return "?", "unassigned", Warn
	case "approval":
		return "◇", "approval", Warn
	case "blocked":
		return "⏸", "blocked", Muted
	case "ready":
		return "○", "ready", Text
	case "todo":
		return "○", "todo", Muted
	case "stalled":
		return "◌", "stalled", Warn
	}
	return "·", kind, Muted
}
