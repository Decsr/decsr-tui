package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

// Margin is the empty space a Panel keeps from every screen edge.
const Margin = 2

// NoColor reports whether colour output is off (NO_COLOR, or a terminal
// without colour). Glyphs and brackets then carry what colour would.
func NoColor() bool { return lipgloss.ColorProfile() == termenv.Ascii }

// PanelOpts describes a Panel.
type PanelOpts struct {
	Title            string
	Color            lipgloss.TerminalColor // border, title and header colour: the group colour
	TitleColor       lipgloss.TerminalColor // title and active tab pill; nil = Color (a dimmed panel keeps a readable title)
	Focused          bool                   // draws a non-color focus indicator ("▸ ") before the title
	Tabs             []string
	Active           int      // index of the active tab
	Filter           string   // the filter line shows when this is not empty
	FilterActive     bool     // live inline filter input is focused (shows even if empty)
	Body             []string // content rows, already styled
	Scroll           int      // first visible body row
	Foot             []string // rows pinned under the body, always visible
	Keys             []Hint   // footer, drawn in the bottom border
	ScreenW, ScreenH int
}

// Frame limits: a Panel is never larger than this, border included.
const (
	FrameMaxW = 112
	FrameMaxH = 32
)

// FrameSize is the outer size of every Panel on a screenW x screenH screen:
// the screen minus Margin on each side, capped at FrameMaxW x FrameMaxH. It
// does not depend on what the panel shows.
func FrameSize(screenW, screenH int) (w, h int) {
	return min(max(screenW-2*Margin, 0), FrameMaxW), min(max(screenH-2*Margin, 0), FrameMaxH)
}

// Panel draws a centred overlay of a fixed size (see FrameSize): a rounded
// border in the group colour, the title in the top border, a tab bar whose
// active tab is a filled pill, a filter line when Filter is set, the body
// window and the keys in the bottom border. The frame has the same size
// whatever the body holds: short bodies are padded with blank rows and long
// ones scroll (Foot rows stay under them); Scroll picks the first visible row (PanelWindow clamps it).
// Without a screen size (zero) the width is FrameMaxW and the height fits the
// body. Place the result with PlaceOverlay.
func Panel(o PanelOpts) string {
	if o.Color == nil {
		o.Color = Accent
	}
	pw := FrameMaxW
	if o.ScreenW > 0 {
		pw, _ = FrameSize(o.ScreenW, o.ScreenH)
	}
	if pw < 12 {
		return ""
	}
	return drawPanel(o, pw, PanelRows(o), o.ScreenH > 0)
}

// PanelSized draws the Panel look at an explicit outer size w x h, for a
// screen that splits itself into several framed panes. Short bodies are padded
// with blank rows and long ones scroll like in Panel (o.Scroll is the first
// visible row; PanelBodyRows says how many rows the body gets). It returns ""
// below 12 x 3 cells.
func PanelSized(o PanelOpts, w, h int) string {
	if o.Color == nil {
		o.Color = Accent
	}
	if w < 12 || h < 3 {
		return ""
	}
	return drawPanel(o, w, PanelBodyRows(o, h), true)
}

// PanelBodyRows is the number of body rows a PanelSized of outer height h
// shows: h minus the border, the tab bar, the filter line and the Foot rows
// (at least one).
func PanelBodyRows(o PanelOpts, h int) int {
	head := 0
	if len(o.Tabs) > 0 {
		head++
	}
	if o.Filter != "" || o.FilterActive {
		head++
	}
	return max(h-2-head-len(o.Foot), 1)
}

func drawPanel(o PanelOpts, pw, rows int, padRows bool) string {
	tc := o.TitleColor
	if tc == nil {
		tc = o.Color
	}
	inner := pw - 4
	var head []string
	if len(o.Tabs) > 0 {
		head = append(head, tabBar(o.Tabs, o.Active, tc))
	}
	if o.FilterActive {
		head = append(head, fg(Accent).Bold(true).Render("/ ")+fg(Text).Render(o.Filter)+fg(Accent).Render("▏"))
	} else if o.Filter != "" {
		head = append(head, fg(Muted).Render("/ ")+fg(Text).Render(o.Filter)+fg(Muted).Render("  (esc clears)"))
	}
	first := PanelWindow(o.Scroll, len(o.Body), rows)
	body := o.Body[first:min(first+rows, len(o.Body))]

	bs := fg(o.Color)
	var out []string
	out = append(out, panelTop(o, tc, pw, first, rows, len(o.Body)))
	row := func(s string) string { return bs.Render("│") + " " + fit(s, inner) + " " + bs.Render("│") }
	for _, l := range head {
		out = append(out, row(l))
	}
	for _, l := range body {
		out = append(out, row(l))
	}
	if padRows {
		for i := len(body); i < rows; i++ {
			out = append(out, row(""))
		}
	}
	for _, l := range o.Foot {
		out = append(out, row(l))
	}
	out = append(out, panelBottom(o, pw))
	return strings.Join(out, "\n")
}

// PanelRows is the number of body rows a Panel shows: the frame height minus
// the border, the tab bar and the filter line (at least one). Without a
// screen height it is the body length.
func PanelRows(o PanelOpts) int {
	if o.ScreenH <= 0 {
		return len(o.Body)
	}
	head := 0
	if len(o.Tabs) > 0 {
		head++
	}
	if o.Filter != "" || o.FilterActive {
		head++
	}
	_, h := FrameSize(o.ScreenW, o.ScreenH)
	return max(h-2-head-len(o.Foot), 1)
}

// PanelWindow clamps scroll so that rows body rows starting there stay inside
// total rows.
func PanelWindow(scroll, total, rows int) int {
	return min(max(scroll, 0), max(total-rows, 0))
}

func tabBar(tabs []string, active int, color lipgloss.TerminalColor) string {
	var parts []string
	for i, t := range tabs {
		switch {
		case i == active && NoColor():
			parts = append(parts, "["+t+"]")
		case i == active:
			parts = append(parts, lipgloss.NewStyle().Background(color).Foreground(PanelInk).Bold(true).Render(" "+t+" "))
		default:
			parts = append(parts, fg(Muted).Render(" "+t+" "))
		}
	}
	return strings.Join(parts, " ")
}

// TabSpan is the [Start, End) cell range of one tab pill inside tabBar.
type TabSpan struct{ Start, End int }

// TabSpans returns the cell ranges of each tab in tabs as drawn by tabBar.
func TabSpans(tabs []string) []TabSpan {
	spans := make([]TabSpan, len(tabs))
	pos := 0
	for i, t := range tabs {
		if i > 0 {
			pos++
		}
		w := ansi.StringWidth(t) + 2
		spans[i] = TabSpan{Start: pos, End: pos + w}
		pos += w
	}
	return spans
}

// TabHit returns the index of the tab at inner cell column x, or -1 if none.
func TabHit(tabs []string, x int) int {
	for i, sp := range TabSpans(tabs) {
		if x >= sp.Start && x < sp.End {
			return i
		}
	}
	return -1
}

func panelTop(o PanelOpts, tc lipgloss.TerminalColor, pw, first, rows, total int) string {
	bs := fg(o.Color)
	prefix := ""
	titleBudget := max(pw-8, 1)
	if o.Focused {
		prefix = "▸ "
		titleBudget = max(pw-10, 1)
	}
	label := " " + prefix + Truncate(o.Title, titleBudget) + " "
	right := ""
	if total > rows {
		right = fmt.Sprintf(" %d-%d of %d ", first+1, min(first+rows, total), total)
	}
	fill := pw - 3 - ansi.StringWidth(label) - ansi.StringWidth(right)
	if fill < 0 {
		right, fill = "", max(pw-3-ansi.StringWidth(label), 0)
	}
	return bs.Render("╭─") + lipgloss.NewStyle().Foreground(tc).Bold(true).Render(label) +
		bs.Render(strings.Repeat("─", fill)) + fg(Muted).Render(right) + bs.Render("╮")
}

func panelBottom(o PanelOpts, pw int) string {
	bs := fg(o.Color)
	if len(o.Keys) == 0 {
		return bs.Render("╰" + strings.Repeat("─", pw-2) + "╯")
	}
	bar := strings.TrimPrefix(HintBar(o.Keys, pw-6), "  ")
	label := " " + bar + " "
	fill := max(pw-3-ansi.StringWidth(label), 0)
	return bs.Render("╰─") + label + bs.Render(strings.Repeat("─", fill)+"╯")
}

// ── Meter & result lines ─────────────────────────────────────────────────────

// Meter draws a bar of width cells filled to frac and the percentage after it:
// "███████░░░ 70%". The colour goes from green through amber to red as frac
// grows; a fraction over 1 shows a full red bar and its real percentage.
func Meter(frac float64, width int) string {
	if width < 1 {
		return ""
	}
	pct := max(int(frac*100+0.5), 0)
	f := min(max(frac, 0), 1)
	if NoColor() {
		var bar string
		if width >= 4 {
			inner := width - 2
			fill := min(int(f*float64(inner)+0.5), inner)
			bar = "[" + strings.Repeat("#", fill) + strings.Repeat("-", inner-fill) + "]"
		} else {
			fill := min(int(f*float64(width)+0.5), width)
			bar = strings.Repeat("#", fill) + strings.Repeat("-", width-fill)
		}
		return bar + fmt.Sprintf(" %d%%", pct)
	}
	full := min(int(f*float64(width)+0.5), width)
	bar := lipgloss.NewStyle().Foreground(MeterColor(f)).Render(strings.Repeat("█", full)) +
		fg(Border).Render(strings.Repeat("░", width-full))
	return bar + fg(Muted).Render(fmt.Sprintf(" %d%%", pct))
}

// Result kinds of ResultLine.
const (
	ResultOK    = "ok"
	ResultError = "error"
	ResultWarn  = "warn"
	ResultInfo  = "info"
)

// ResultGlyph is the glyph and colour of a result kind: ✓ done, ✗ error, ⚠
// warning, › info (any other kind).
func ResultGlyph(kind string) (string, lipgloss.TerminalColor) {
	switch kind {
	case ResultOK:
		return "✓", OK
	case ResultError:
		return "✗", Fail
	case ResultWarn:
		return "⚠", Warn
	}
	return "›", Muted
}

// ResultLine is one line of a command result: the glyph of kind, then text.
// The text is Text for ok, Fail for an error, Warn for a warning and Muted
// for info.
func ResultLine(kind, text string) string {
	g, c := ResultGlyph(kind)
	tc := c
	if kind == ResultOK {
		tc = Text
	}
	return fg(c).Bold(true).Render(g) + " " + fg(tc).Render(text)
}
