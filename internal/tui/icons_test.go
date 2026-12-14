package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

var activityIconWant = map[string][numActivities]string{
	iconsUnicode: {"≡", "◉", "±", "⇄", "⊚", "⊞"},
	iconsNerd:    {"\ueaf0", "\uea6d", "\uea68", "\ueafd", "\uec20", "\ueae6"},
	iconsASCII:   {"E", "S", "G", "C", "A", "P"},
}

func TestActivityIconPerSet(t *testing.T) {
	trueColor(t)
	for set, want := range activityIconWant {
		for a := activityView(0); a < numActivities; a++ {
			if got := activityIcon(a, set); got != want[a] {
				t.Errorf("activityIcon(%d, %q) = %q, want %q", a, set, got, want[a])
			}
		}
	}
	for _, set := range []string{"", "bogus"} {
		if got := activityIcon(actExplorer, set); got != "≡" {
			t.Errorf("activityIcon(explorer, %q) = %q, want the unicode glyph", set, got)
		}
	}
}

func TestActivityIconNoColorIsASCII(t *testing.T) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.Ascii)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })
	for set := range activityIconWant {
		for a := activityView(0); a < numActivities; a++ {
			if got := activityIcon(a, set); got != activityIconWant[iconsASCII][a] {
				t.Errorf("NO_COLOR activityIcon(%d, %q) = %q, want ascii", a, set, got)
			}
		}
	}
}

func TestModelIconSet(t *testing.T) {
	for in, want := range map[string]string{
		"": iconsUnicode, "bogus": iconsUnicode, "unicode": iconsUnicode, "nerd": iconsNerd, "ascii": iconsASCII,
	} {
		m := newTestModel(t, fakeAgent())
		m.cfg.Icons = in
		if got := m.icons(); got != want {
			t.Errorf("icons %q -> %q, want %q", in, got, want)
		}
	}
}

func TestIconSetDrivesBarsAndRunnerGlyphs(t *testing.T) {
	trueColor(t)
	for _, set := range []string{iconsUnicode, iconsNerd, iconsASCII} {
		m := workspaceModel(t)
		m.cfg.Icons = set
		resize(m, 60, 24)
		h := ansi.Strip(m.headerLine())
		for a := activityView(0); a < numActivities; a++ {
			if want := string(rune('1'+a)) + " " + activityIconWant[set][a]; !strings.Contains(h, want) {
				t.Errorf("%s: narrow header lacks %q: %q", set, want, h)
			}
		}
		resize(m, 200, 50)
		press(m, "5")
		v := plain(m)
		if g := runnerGlyph("claude", set); !strings.Contains(v, g+" ") {
			t.Errorf("%s: agents view lacks the runner glyph %q:\n%s", set, g, v)
		}
		if set != iconsUnicode && strings.Contains(v, runnerGlyph("claude", iconsUnicode)+" ") {
			t.Errorf("%s: agents view still has the unicode runner glyph", set)
		}
	}
}

// A row keeps its width and its right edge whatever the icon set: ascii
// runner glyphs are three cells, nerd ones one.
func TestSessionRowWidthPerIconSet(t *testing.T) {
	for _, set := range []string{iconsUnicode, iconsNerd, iconsASCII} {
		m := agentsModel(t, twoSessions())
		m.cfg.Icons = set
		resize(m, 200, 50)
		for _, r := range m.agentRows() {
			if r.node.id != rootID {
				continue
			}
			it := m.sessionItem(r, 60)
			if w := lenW(it.styled); w != 60 {
				t.Errorf("%s: session row is %d cells, want 60: %q", set, w, ansi.Strip(it.styled))
			}
		}
	}
}

func TestNarrowActivityBoundsFollowIconSet(t *testing.T) {
	trueColor(t)
	for _, set := range []string{iconsUnicode, iconsNerd, iconsASCII} {
		bs := narrowActivityBounds(70, set, 0)
		for a := activityView(0); a < numActivities; a++ {
			if w := bs[a].end - bs[a].start; w != lenW(narrowActivityLabel(a, set, 0))+2 {
				t.Errorf("%s: bound %d is %d wide", set, a, w)
			}
		}
	}
}
