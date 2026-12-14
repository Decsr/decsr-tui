package tui

import (
	"github.com/charmbracelet/lipgloss"

	"github.com/Decsr/decsr-tui/internal/ui"
)

// Icon sets for ui.icons.
const (
	iconsUnicode = "unicode"
	iconsASCII   = "ascii"
	iconsNerd    = "nerd"
)

// runnerGlyphSet is one runner's glyph in each icon set.
type runnerGlyphSet struct{ unicode, ascii, nerd string }

// runnerGlyphs maps a runner name to its glyphs. Local runners share one
// glyph. A runner that is not listed gets runnerGlyphUnknown.
var runnerGlyphs = map[string]runnerGlyphSet{
	"claude":   {"✳", "[C]", ""},
	"codex":    {"◎", "[X]", ""},
	"opencode": {"⬡", "[O]", ""},
	"agy":      {"✦", "[Y]", ""},
	"copilot":  {"◈", "[G]", ""},
	"dsh":      {"◇", "[S]", ""},
	"deepseek": {"◆", "[D]", ""},
	"openai":   {"○", "[A]", ""},
	"ollama":   {"●", "[L]", ""},
	"lmstudio": {"●", "[L]", ""},
	"mlx":      {"●", "[L]", ""},
}

var runnerGlyphUnknown = runnerGlyphSet{"·", "[?]", ""}

// icons is the icon set of the config or --icons: unicode, nerd or ascii;
// empty or unknown is unicode.
func (m *Model) icons() string {
	switch m.cfg.Icons {
	case iconsNerd, iconsASCII:
		return m.cfg.Icons
	}
	return iconsUnicode
}

// runnerKey normalises a runner name; the empty runner is the default, opencode.
func runnerKey(runner string) string {
	if runner == "" {
		return "opencode"
	}
	return runner
}

// runnerGlyph returns the glyph of a runner in the given icon set
// ("unicode", "ascii", "nerd"; anything else is unicode). An empty nerd glyph
// falls back to the unicode one.
func runnerGlyph(runner, icons string) string {
	set, ok := runnerGlyphs[runnerKey(runner)]
	if !ok {
		set = runnerGlyphUnknown
	}
	switch icons {
	case iconsASCII:
		return set.ascii
	case iconsNerd:
		if set.nerd != "" {
			return set.nerd
		}
	}
	return set.unicode
}

// runnerColor is the colour of a runner's glyph and name (ui.RunnerColor).
func runnerColor(runner string) lipgloss.TerminalColor { return ui.RunnerColor(runner) }

// runnerBadge is the coloured glyph of a runner.
func runnerBadge(runner, icons string) string {
	return lipgloss.NewStyle().Foreground(runnerColor(runner)).Render(runnerGlyph(runner, icons))
}
