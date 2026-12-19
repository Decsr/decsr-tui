package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/Decsr/decsr-tui/internal/ui"
)

type activityView int

const (
	actExplorer activityView = iota // 1: Workfolder tree
	actSearch                       // 2: Live git grep
	actSCM                          // 3: Source Control (collapsible accordions)
	actCompare                      // 4: Ref-to-ref Compare
	actAgents                       // 5: Live AI Agents
	actPlugins                      // 6: Skills, Antigravity Plugins, MCP, Watchers, Custom Commands
	numActivities
)

type activityMeta struct {
	short string
	title string
	glyph string // unicode
	nerd  string // Codicons, needs a Nerd Font
	ascii string
}

var activitySpecs = [numActivities]activityMeta{
	actExplorer: {"Explorer", "EXPLORER", "≡", "\ueaf0", "E"},             // nf-cod-files
	actSearch:   {"Search", "SEARCH", "◉", "\uea6d", "S"},                 // nf-cod-search
	actSCM:      {"Source Control", "SOURCE CONTROL", "±", "\uea68", "G"}, // nf-cod-source_control
	actCompare:  {"Compare", "COMPARE", "⇄", "\ueafd", "C"},               // nf-cod-git_compare
	actAgents:   {"Agents", "AGENTS", "⊚", "\uec20", "A"},                 // nf-cod-robot
	actPlugins:  {"Plugins", "PLUGINS & TOOLS", "⊞", "\ueae6", "P"},       // nf-cod-extensions
}

// activityIcon is the icon of a view in an icon set; NO_COLOR forces ascii.
func activityIcon(a activityView, icons string) string {
	if a < 0 || a >= numActivities {
		return "?"
	}
	if ui.NoColor() || icons == iconsASCII {
		return activitySpecs[a].ascii
	}
	if icons == iconsNerd {
		return activitySpecs[a].nerd
	}
	return activitySpecs[a].glyph
}

func activitySlotRows(h int) int {
	if h >= int(numActivities)*2+1 {
		return 2
	}
	return 1
}

// renderActivityBar draws the 3-column far-right vertical VS Code Activity Bar.
func (m *Model) renderActivityBar(r rect) string {
	if r.w < 3 || r.h < 1 {
		return ""
	}
	step := activitySlotRows(r.h)
	lines := make([]string, r.h)
	railDim := lipgloss.NewStyle().Foreground(ui.Border).Render("│")
	railFocus := lipgloss.NewStyle().Foreground(ui.BrandCyan).Bold(true).Render("▐")

	scmBadge := len(m.files.files)
	agentLive := m.store.liveCount()

	for row := 0; row < r.h; row++ {
		lines[row] = railDim + "  "
	}

	for a := activityView(0); a < numActivities; a++ {
		y := int(a) * step
		if y >= r.h {
			break
		}
		active := m.activity == a
		icon := activityIcon(a, m.icons())
		if ui.NoColor() {
			if active {
				lines[y] = "[" + icon + "]"
			} else {
				lines[y] = " " + icon + " "
			}
		} else if active {
			lines[y] = railFocus + lipgloss.NewStyle().Foreground(ui.BrandCyan).Background(ui.Sel).Bold(true).Render(icon+" ")
		} else {
			lines[y] = railDim + lipgloss.NewStyle().Foreground(ui.IconDim).Render(icon) + " "
		}

		// Optional second line under the icon: compact badge (changed count / live dot).
		if step == 2 && y+1 < r.h {
			rail := railDim
			if active {
				rail = railFocus
			}
			badge := "  "
			switch a {
			case actSCM:
				if scmBadge > 0 {
					lbl := fmt.Sprintf("%d", min(scmBadge, 99))
					if len(lbl) == 1 {
						lbl = lbl + " "
					}
					badge = lipgloss.NewStyle().Foreground(ui.Accent).Render(lbl)
				}
			case actAgents:
				if agentLive > 0 {
					lbl := fmt.Sprintf("%d", min(agentLive, 99))
					if len(lbl) == 1 {
						lbl = lbl + " "
					}
					switch {
					case ui.NoColor():
						badge = lbl
					case m.agentsNew:
						badge = lipgloss.NewStyle().Foreground(ui.Warn).Bold(true).Render(lbl)
					default:
						badge = lipgloss.NewStyle().Foreground(ui.BrandCyan).Render(lbl)
					}
				}
			}
			lines[y+1] = rail + badge
		}
	}
	return strings.Join(lines, "\n")
}

// activityBarHit returns the Activity Bar view clicked at relative row relY.
func activityBarHit(r rect, relY int) (activityView, bool) {
	if r.w <= 0 || r.h <= 0 || relY < 0 || relY >= r.h {
		return 0, false
	}
	step := activitySlotRows(r.h)
	idx := activityView(relY / step)
	if idx < 0 || idx >= numActivities {
		return 0, false
	}
	return idx, true
}
