package tui

import (
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/lipgloss"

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
