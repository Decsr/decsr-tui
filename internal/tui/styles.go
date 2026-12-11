package tui

import (
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/Decsr/decsr-tui/internal/ui"
)

// pixelSpinner is a quadrant-block spinner (the braille spinner.Dot frames are
// missing from Monaspace Krypton).
var pixelSpinner = spinner.Spinner{
	Frames: []string{"▘", "▝", "▗", "▖"},
	FPS:    time.Second / 8,
}

// keycap renders a key on a slightly raised (Sel) background: a pill.
func keycap(k string) string {
	return lipgloss.NewStyle().Background(ui.Sel).Foreground(ui.Text).Bold(true).Render(" " + k + " ")
}

// chip renders a small coloured chip: ink on an accent block.
func chip(label string, color lipgloss.TerminalColor) string {
	return lipgloss.NewStyle().Background(color).Foreground(ui.PanelInk).Bold(true).Render(" " + label + " ")
}

// paintBackground fills the whole width x height screen with ui.GalaxyBg (#0b1426)
// when Galaxy mode is active, matching Decsr Code. Returns view unchanged when
// Galaxy mode is off, NO_COLOR is set, the size is invalid, or the colour
// profile produces no background ANSI sequence.
func paintBackground(view string, width, height int) string {
	if !ui.IsGalaxy() || ui.NoColor() || width <= 0 || height <= 0 {
		return view
	}
	seq, _, ok := strings.Cut(lipgloss.NewStyle().Background(ui.GalaxyBg).Render("x"), "x")
	if !ok || seq == "" {
		return view
	}
	const reset = "\x1b[0m"
	lines := strings.Split(view, "\n")
	var b strings.Builder
	for i := 0; i < height || i < len(lines); i++ {
		line := ""
		if i < len(lines) {
			line = lines[i]
		}
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(seq)
		for _, r := range []string{"\x1b[0m", "\x1b[m", "\x1b[49m"} {
			line = strings.ReplaceAll(line, r, r+seq)
		}
		b.WriteString(line)
		if pad := width - ansi.StringWidth(line); pad > 0 {
			b.WriteString(strings.Repeat(" ", pad))
		}
		b.WriteString(reset)
	}
	return b.String()
}

// paintBar paints a full-width 1-row chrome bar with bg when Galaxy mode is active.
func paintBar(line string, width int, bg lipgloss.Color) string {
	if !ui.IsGalaxy() || ui.NoColor() || width <= 0 {
		return line
	}
	return withBg(line, bg, width)
}
