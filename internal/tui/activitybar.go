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
	glyph string
	ascii string
}

var activitySpecs = [numActivities]activityMeta{
	actExplorer: {"Explorer", "EXPLORER", "▤", "E"},
	actSearch:   {"Search", "SEARCH", "◉", "S"},
	actSCM:      {"Source Control", "SOURCE CONTROL", "±", "G"},
	actCompare:  {"Compare", "COMPARE", "◧", "C"},
	actAgents:   {"Agents", "AGENTS", "◆", "A"},
	actPlugins:  {"Plugins", "PLUGINS & TOOLS", "❖", "P"},
}

func activityIcon(a activityView) string {
	if a < 0 || a >= numActivities {
		return "?"
	}
	if ui.NoColor() {
		return activitySpecs[a].ascii
	}
	return activitySpecs[a].glyph
}

// panelForActivity maps the 6 Activity views onto panelIDs so focus, list, and
// preview primitives treat every Activity view uniformly.
func panelForActivity(a activityView) panelID {
	switch a {
	case actExplorer:
		return pExplorer
	case actSearch:
		return pSearch
	case actCompare:
		return pCompare
	case actAgents:
		return pAgent
	case actPlugins:
		return pPlugins
	default:
		return pSCM
	}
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
	railFocus := lipgloss.NewStyle().Foreground(ui.BrandGreenBright).Bold(true).Render("▐")

	scmBadge := len(m.files.files)
	agentLive := m.store.running()

	for row := 0; row < r.h; row++ {
		lines[row] = railDim + "  "
	}

	for a := activityView(0); a < numActivities; a++ {
		y := int(a) * step
		if y >= r.h {
			break
		}
		active := m.activity == a
		icon := activityIcon(a)
		if ui.NoColor() {
			if active {
				lines[y] = "[" + icon + "]"
			} else {
				lines[y] = " " + icon + " "
			}
		} else if active {
			lines[y] = railFocus + lipgloss.NewStyle().Foreground(ui.BrandGreenBright).Background(ui.Sel).Bold(true).Render(icon+" ")
		} else {
			lines[y] = railDim + lipgloss.NewStyle().Foreground(ui.Muted).Render(icon) + " "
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
					badge = lipgloss.NewStyle().Foreground(ui.Warn).Render(lbl)
				}
			case actAgents:
				if agentLive {
					badge = lipgloss.NewStyle().Foreground(ui.BrandGreenBright).Render("● ")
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
