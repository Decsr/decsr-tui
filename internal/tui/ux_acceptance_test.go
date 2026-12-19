package tui

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"github.com/Decsr/decsr-tui/internal/plugins"
	"github.com/Decsr/decsr-tui/internal/ui"
)

func noColorProfile(t *testing.T) {
	t.Helper()
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.Ascii)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })
}

func newNamedTestModel(t *testing.T, repoSlug string, src *fakeSource) *Model {
	t.Helper()
	dir := filepath.Join(tempDir(t), repoSlug)
	gitIn(t, filepath.Dir(dir), "init", "-q", "-b", "main", repoSlug)
	gitIn(t, dir, "config", "user.name", "Test")
	gitIn(t, dir, "config", "user.email", "t@example.com")
	gitIn(t, dir, "config", "core.autocrlf", "false")
	gitIn(t, dir, "config", "commit.gpgsign", "false")
	writeFile(t, dir, "a.txt", lines(10))
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", "init")
	if src == nil {
		src = &fakeSource{}
	}
	m, err := New(dir, src, Options{PluginSources: &plugins.Sources{}})
	if err != nil {
		t.Fatal(err)
	}
	m.cfg.Refresh.AgentMillis = 1
	resize(m, 120, 40)
	drain(m, m.startup())
	m.activity, m.sidebarOpen = actSCM, true
	m.focus, m.mainFocus = pFiles, false
	m.selectSCMChild(pFiles, m.files.list.key)
	return m
}

// 1. Wide header bar (w=120) displays repo name once and leaves room for branch & agent chips.
func TestUXAcceptanceHeaderSingleRepoAndChips(t *testing.T) {
	m := newNamedTestModel(t, "acme-widget", fakeAgent())
	pump(m, agentTickMsg{})
	resize(m, 120, 32)

	hdr := ansi.Strip(m.headerLine())
	if got := ansi.StringWidth(hdr); got > 120 {
		t.Fatalf("header width = %d, want <= 120: %q", got, hdr)
	}
	if count := strings.Count(hdr, "acme-widget"); count != 1 {
		t.Fatalf("repo name appeared %d times in wide header (want 1): %q", count, hdr)
	}
	for _, want := range []string{"DECSR", "SOURCE CONTROL", "main", "claude"} {
		if !strings.Contains(hdr, want) {
			t.Fatalf("wide header missing %q: %q", want, hdr)
		}
	}
}

// 2. Workspace Summary and empty-state hints reference 1-6 views with zero stale hints.
func TestUXAcceptanceViewsAndEmptyStateHints(t *testing.T) {
	m := newTestModel(t, fakeAgent())
	pump(m, agentTickMsg{})
	resize(m, 160, 48)

	v := plain(m)
	for _, want := range []string{"Workspace Summary", "1-6 views", "ctrl+b sidebar"} {
		if !strings.Contains(v, want) {
			t.Fatalf("clean workspace view missing %q:\n%s", want, v)
		}
	}

	filesEmpty := ansi.Strip(strings.Join(m.emptyLines(pFiles), "\n"))
	scmEmpty := ansi.Strip(strings.Join(m.emptyLines(pSCM), "\n"))
	for _, pair := range []struct {
		name, text, want string
	}{
		{"pFiles empty", filesEmpty, "5 Agents"},
		{"pFiles empty", filesEmpty, "1 Explorer"},
		{"pSCM empty", scmEmpty, "5 Agents"},
		{"pSCM empty", scmEmpty, "1 Explorer"},
	} {
		if !strings.Contains(pair.text, pair.want) {
			t.Fatalf("%s missing %q: %q", pair.name, pair.want, pair.text)
		}
	}

	allHints := v + "\n" + filesEmpty + "\n" + scmEmpty
	for _, stale := range []string{"1 changes", "2 agents", "3 history", "2 Agents", "3 History"} {
		if strings.Contains(allHints, stale) {
			t.Fatalf("stale hint %q still present:\n%s", stale, allHints)
		}
	}
}

// 3. Non-color focus indicator ("▸") and NO_COLOR list selection markers (">" / "*").
func TestUXAcceptanceFocusAndNoColorMarkers(t *testing.T) {
	noColorProfile(t)
	m := newTestModel(t, nil)
	writeFile(t, m.repo.Dir, "dirty.txt", "changed\n")
	press(m, "R", "3")
	resize(m, 120, 32)

	// Sidebar focused by default.
	raw := m.View()
	if strings.Contains(raw, "\x1b") {
		t.Fatalf("NO_COLOR View() emitted ANSI escape sequences: %q", raw)
	}
	if !strings.Contains(raw, "▸ SOURCE CONTROL") {
		t.Fatalf("focused sidebar pane missing ▸ indicator:\n%s", raw)
	}
	if strings.Contains(raw, "▸ Diff dirty.txt") {
		t.Fatalf("unfocused preview pane should not have ▸ indicator:\n%s", raw)
	}
	if !hasLinePrefix(raw, "│ >") {
		t.Fatalf("NO_COLOR focused list missing '>' selected row marker:\n%s", raw)
	}

	// Tab moves focus to Left Preview.
	press(m, "tab")
	raw = m.View()
	if strings.Contains(raw, "\x1b") {
		t.Fatalf("NO_COLOR View() after tab emitted ANSI escape sequences: %q", raw)
	}
	if !strings.Contains(raw, "▸ Diff dirty.txt") {
		t.Fatalf("focused preview pane missing ▸ indicator after tab:\n%s", raw)
	}
	if strings.Contains(raw, "▸ SOURCE CONTROL") {
		t.Fatalf("unfocused sidebar pane should drop ▸ indicator after tab:\n%s", raw)
	}
	if !hasLinePrefix(raw, "│ *") {
		t.Fatalf("NO_COLOR unfocused list missing '*' selected row marker:\n%s", raw)
	}
}

func hasLinePrefix(view, substr string) bool {
	for _, ln := range strings.Split(view, "\n") {
		if strings.Contains(ln, substr) {
			return true
		}
	}
	return false
}

// 4. ui.Meter NO_COLOR exact-width ASCII bars and TrueColor MeterColor progression.
func TestUXAcceptanceMeterNoColorAndCalmToAlertColors(t *testing.T) {
	t.Run("NO_COLOR_ASCII", func(t *testing.T) {
		noColorProfile(t)
		cases := []struct {
			frac  float64
			width int
			want  string
		}{
			{0.6, 10, "[#####---] 60%"},
			{0.6, 7, "[###--] 60%"},
			{0.0, 4, "[--] 0%"},
			{1.0, 6, "[####] 100%"},
			{0.67, 3, "##- 67%"},
		}
		for _, tc := range cases {
			got := ui.Meter(tc.frac, tc.width)
			if strings.Contains(got, "\x1b") {
				t.Fatalf("ui.Meter(%v, %d) emitted escapes under NO_COLOR: %q", tc.frac, tc.width, got)
			}
			if got != tc.want {
				t.Fatalf("ui.Meter(%v, %d) = %q, want %q", tc.frac, tc.width, got, tc.want)
			}
			bar, _, ok := strings.Cut(got, " ")
			if !ok || ansi.StringWidth(bar) != tc.width {
				t.Fatalf("ui.Meter(%v, %d) bar %q width = %d, want %d", tc.frac, tc.width, bar, ansi.StringWidth(bar), tc.width)
			}
		}
	})

	t.Run("TrueColor_MeterColor", func(t *testing.T) {
		trueColor(t)
		t.Cleanup(func() { ui.Apply(ui.ThemeAuto, nil) })
		ui.Apply(ui.ThemeGalaxy, nil)

		stops := []struct {
			frac float64
			want lipgloss.AdaptiveColor
		}{
			{0.0, ui.Muted},
			{0.6, ui.Accent},
			{0.85, ui.Warn},
			{1.0, ui.Fail},
		}
		for _, st := range stops {
			got := ui.MeterColor(st.frac)
			if got.Dark != st.want.Dark || got.Light != st.want.Light {
				t.Fatalf("MeterColor(%v) = %+v, want %+v", st.frac, got, st.want)
			}
		}

		calm := ui.Meter(0.05, 10)
		accent := ui.Meter(0.60, 10)
		warn := ui.Meter(0.85, 10)
		fail := ui.Meter(1.0, 10)
		for _, m := range []string{calm, accent, warn, fail} {
			if !strings.Contains(m, "\x1b") {
				t.Fatalf("expected ANSI color in TrueColor Meter: %q", m)
			}
		}
		if calm == accent || accent == warn || warn == fail {
			t.Fatalf("expected distinct color progressions across stops: %q | %q | %q | %q", calm, accent, warn, fail)
		}
	})
}

// 5. Activity Bar scmBadge uses ui.Accent while m.agentsNew uses ui.Warn.
func TestUXAcceptanceActivityBarBadgeColors(t *testing.T) {
	trueColor(t)
	t.Cleanup(func() { ui.Apply(ui.ThemeAuto, nil) })
	ui.Apply(ui.ThemeGalaxy, nil)

	m := newTestModel(t, fakeAgent())
	writeFile(t, m.repo.Dir, "dirty.txt", "changed\n")
	press(m, "R")
	pump(m, agentTickMsg{})
	m.agentsNew = true

	bar := m.renderActivityBar(rect{w: 3, h: 20})
	rows := strings.Split(bar, "\n")
	scmRow := rows[int(actSCM)*2+1]
	agentsRow := rows[int(actAgents)*2+1]

	accentSGR := sgrFG(ui.Accent)
	warnSGR := sgrFG(ui.Warn)
	cyanSGR := sgrFG(ui.BrandCyan)

	if !strings.Contains(scmRow, accentSGR) || strings.Contains(scmRow, warnSGR) {
		t.Fatalf("scmBadge row should use Accent (%s), not Warn (%s): %q", accentSGR, warnSGR, scmRow)
	}
	if !strings.Contains(agentsRow, warnSGR) {
		t.Fatalf("agentsNew badge row should use Warn (%s): %q", warnSGR, agentsRow)
	}

	m.agentsNew = false
	barSteady := m.renderActivityBar(rect{w: 3, h: 20})
	agentsSteadyRow := strings.Split(barSteady, "\n")[int(actAgents)*2+1]
	if !strings.Contains(agentsSteadyRow, cyanSGR) || strings.Contains(agentsSteadyRow, warnSGR) {
		t.Fatalf("steady live agent badge should use BrandCyan (%s), not Warn: %q", cyanSGR, agentsSteadyRow)
	}
}

func sgrFG(c lipgloss.TerminalColor) string {
	rendered := lipgloss.NewStyle().Foreground(c).Render("X")
	idx := strings.Index(rendered, "X")
	if idx <= 0 {
		return ""
	}
	s := strings.TrimPrefix(rendered[:idx], "\x1b[")
	return strings.TrimSuffix(s, "m")
}

// 6. Command Palette (ctrl+p) aligns categories into a fixed 10-cell column when "Source Control" is present.
func TestUXAcceptanceCommandPaletteCategoryAlignment(t *testing.T) {
	m := newTestModel(t, nil)
	resize(m, 140, 44)
	press(m, "3")
	m.scm.list.key = scmHeaderKey(secChanges)
	m.syncLists()
	m.focus = pSCM

	press(m, "ctrl+p")
	if m.popup == nil || m.popup.kind != pkPalette {
		t.Fatalf("ctrl+p did not open Command Palette: %+v", m.popup)
	}

	view := plain(m)
	var scmCols, otherCols []int
	for _, ln := range strings.Split(view, "\n") {
		if strings.Contains(ln, "Source Co… ") {
			idx := strings.Index(ln, "Source Co… ")
			scmCols = append(scmCols, ansi.StringWidth(ln[:idx])+11)
		}
		for _, cat := range []string{"View       ", "Navigate   ", "Branch     ", "Global     "} {
			if idx := strings.Index(ln, cat); idx >= 0 {
				otherCols = append(otherCols, ansi.StringWidth(ln[:idx])+11)
			}
		}
	}
	if len(scmCols) == 0 || len(otherCols) == 0 {
		t.Fatalf("expected both truncated Source Control and padded View/Navigate categories in palette:\n%s", view)
	}
	wantCol := scmCols[0]
	for _, col := range append(scmCols, otherCols...) {
		if col != wantCol {
			t.Fatalf("palette label column misaligned: got %d, want %d (scm=%v other=%v)\n%s", col, wantCol, scmCols, otherCols, view)
		}
	}
}
