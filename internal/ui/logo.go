package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Tagline is the line under the logo.
const Tagline = "git + live agent watcher"

// LogoWidth is the width of Logo in cells.
const LogoWidth = 24

// Green pixel brand stops matching the terminal & Decsr green identity.
var (
	BrandGreen       = lipgloss.AdaptiveColor{Dark: "#2fd651", Light: "#2b8a3e"}
	BrandGreenBright = lipgloss.AdaptiveColor{Dark: "#50fa7b", Light: "#2f9e44"}
	BrandGreenMint   = lipgloss.AdaptiveColor{Dark: "#6ff2b4", Light: "#1e7e34"}
)

// brandStops are the colours of the logo gradient, left to right: green pixel stops.
var brandStops = []lipgloss.AdaptiveColor{BrandGreen, BrandGreenBright, BrandGreenMint}

// BrandColor is the colour of the brand glyph: the first stop of the logo
// gradient.
var BrandColor = BrandGreen

// Dark pins an adaptive colour to its dark variant, for screens that paint
// their own dark background whatever the theme is. Other colours are returned
// unchanged.
func Dark(c lipgloss.TerminalColor) lipgloss.TerminalColor {
	if ac, ok := c.(lipgloss.AdaptiveColor); ok {
		return lipgloss.Color(ac.Dark)
	}
	return c
}

// logoGlyphs are the letters of DECSR, 4 pixels wide and 5 tall ('#' filled).
var logoGlyphs = map[rune][5]string{
	'D': {"###.", "#..#", "#..#", "#..#", "###."},
	'E': {"####", "#...", "###.", "#...", "####"},
	'C': {".###", "#...", "#...", "#...", ".###"},
	'S': {"####", "#...", ".##.", "...#", "####"},
	'R': {"###.", "#..#", "###.", "#.#.", "#..#"},
}

// Logo draws DECSR in three rows of █ ▀ ▄ with a horizontal green pixel
// gradient over the columns. With pinDark the dark variants are used whatever
// the theme.
func Logo(pinDark bool) []string {
	var px [5]string
	for i, ch := range "DECSR" {
		for r := range px {
			if i > 0 {
				px[r] += "."
			}
			px[r] += logoGlyphs[ch][r][:]
		}
	}
	rows := make([]strings.Builder, 3)
	for x := 0; x < len(px[0]); x++ {
		t := float64(x) / float64(len(px[0])-1) * float64(len(brandStops)-1)
		i := min(int(t), len(brandStops)-2)
		var c lipgloss.TerminalColor = lerpColor(brandStops[i], brandStops[i+1], t-float64(i))
		if pinDark {
			c = Dark(c)
		}
		st := lipgloss.NewStyle().Foreground(c)
		for r, pair := range [3][2]int{{0, 1}, {2, 3}, {4, -1}} {
			top := px[pair[0]][x] == '#'
			bot := pair[1] >= 0 && px[pair[1]][x] == '#'
			ch := " "
			switch {
			case top && bot:
				ch = "█"
			case top:
				ch = "▀"
			case bot:
				ch = "▄"
			}
			if ch == " " {
				rows[r].WriteString(ch)
			} else {
				rows[r].WriteString(st.Render(ch))
			}
		}
	}
	out := make([]string, 3)
	for i := range rows {
		out[i] = rows[i].String()
	}
	return out
}

// Wordmark colours text with the logo gradient, one colour per letter, for
// one-line headers where the three-row Logo does not fit.
func Wordmark(text string) string {
	rs := []rune(text)
	var b strings.Builder
	for i, r := range rs {
		t := 0.0
		if len(rs) > 1 {
			t = float64(i) / float64(len(rs)-1) * float64(len(brandStops)-1)
		}
		j := min(int(t), len(brandStops)-2)
		b.WriteString(lipgloss.NewStyle().Foreground(lerpColor(brandStops[j], brandStops[j+1], t-float64(j))).Bold(true).Render(string(r)))
	}
	return b.String()
}
