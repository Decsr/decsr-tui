package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

func samplePanel(w, sw, sh int) PanelOpts {
	var body []string
	for i := 0; i < 60; i++ {
		body = append(body, "row "+strings.Repeat("x", i))
	}
	return PanelOpts{Title: "Usage", Color: GroupUsage, Tabs: []string{"Session", "Budget", "History"}, Active: 1,
		Body: body, Keys: []Hint{{"Tab", "tab"}, {"↑↓", "scroll"}, {"Esc", "close"}}, ScreenW: sw, ScreenH: sh}
}

func TestPanelFitsTheScreen(t *testing.T) {
	for _, sz := range [][2]int{{80, 24}, {120, 40}, {40, 12}} {
		out := Panel(samplePanel(100, sz[0], sz[1]))
		lines := strings.Split(out, "\n")
		if len(lines) > sz[1]-2*Margin {
			t.Errorf("%v: %d rows exceed the screen minus the margins", sz, len(lines))
		}
		if w := maxWidth(out); w > sz[0]-2*Margin {
			t.Errorf("%v: width %d exceeds the screen minus the margins", sz, w)
		}
		for _, l := range lines {
			if ansi.StringWidth(l) != ansi.StringWidth(lines[0]) {
				t.Fatalf("%v: ragged panel: %q", sz, plain(l))
			}
		}
	}
}

func TestPanelFrameIsFixed(t *testing.T) {
	for _, sz := range [][2]int{{80, 24}, {120, 40}, {200, 60}} {
		w, h := FrameSize(sz[0], sz[1])
		for _, name := range []string{"empty", "short", "long"} {
			for _, tabs := range [][]string{nil, {"A", "B"}} {
				o := samplePanel(0, sz[0], sz[1])
				o.Tabs = tabs
				switch name {
				case "empty":
					o.Body = nil
				case "short":
					o.Body = o.Body[:3]
				}
				for _, nc := range []bool{false, true} {
					if nc {
						lipgloss.SetColorProfile(termenv.Ascii)
					}
					lines := strings.Split(Panel(o), "\n")
					lipgloss.SetColorProfile(termenv.TrueColor)
					if len(lines) != h {
						t.Errorf("%v %s tabs=%d nocolor=%v: %d rows, want %d", sz, name, len(tabs), nc, len(lines), h)
					}
					for _, l := range lines {
						if got := ansi.StringWidth(l); got != w {
							t.Fatalf("%v %s: width %d, want %d: %q", sz, name, got, w, plain(l))
						}
					}
				}
			}
		}
	}
}

func TestPanelPartsInTheBorder(t *testing.T) {
	p := plain(Panel(samplePanel(80, 120, 40)))
	lines := strings.Split(p, "\n")
	if !strings.HasPrefix(lines[0], "╭─ Usage ") || !strings.HasSuffix(lines[0], "╮") {
		t.Errorf("title not in the top border: %q", lines[0])
	}
	if !strings.Contains(lines[0], " of 60 ") {
		t.Errorf("an overflowing body shows its position: %q", lines[0])
	}
	if !strings.Contains(lines[1], "Session") || !strings.Contains(lines[1], "Budget") {
		t.Errorf("tab bar: %q", lines[1])
	}
	last := lines[len(lines)-1]
	if !strings.HasPrefix(last, "╰─ ") || !strings.Contains(last, "Esc close") {
		t.Errorf("keys not in the bottom border: %q", last)
	}
}

func TestPanelActiveTabIsAPill(t *testing.T) {
	out := Panel(samplePanel(80, 120, 40))
	if !strings.Contains(strings.Split(out, "\n")[1], "\x1b[") {
		t.Fatal("tab bar has no styling")
	}
	active := lipgloss.NewStyle().Background(GroupUsage).Foreground(PanelInk).Bold(true).Render(" Budget ")
	if !strings.Contains(out, active) {
		t.Error("the active tab is not a filled pill")
	}
	if strings.Contains(out, lipgloss.NewStyle().Background(GroupUsage).Foreground(PanelInk).Bold(true).Render(" Session ")) {
		t.Error("an inactive tab is filled")
	}
}

func TestPanelFilterLine(t *testing.T) {
	o := samplePanel(80, 120, 40)
	if got := plain(Panel(o)); strings.Contains(got, "/ ab") {
		t.Error("filter line without a filter")
	}
	o.Filter = "ab"
	lines := strings.Split(plain(Panel(o)), "\n")
	if !strings.Contains(lines[2], "/ ab") {
		t.Errorf("filter line missing: %q", lines[2])
	}
}

func TestPanelScrollWindow(t *testing.T) {
	if got := PanelWindow(99, 60, 10); got != 50 {
		t.Errorf("PanelWindow clamps to the last page: %d", got)
	}
	if got := PanelWindow(-3, 60, 10); got != 0 {
		t.Errorf("PanelWindow below zero: %d", got)
	}
	if got := PanelWindow(5, 4, 10); got != 0 {
		t.Errorf("a short body does not scroll: %d", got)
	}
	o := samplePanel(80, 120, 40)
	o.Scroll = 7
	if !strings.Contains(plain(Panel(o)), "row xxxxxxx\n") && !strings.Contains(plain(Panel(o)), "row xxxxxxx ") {
		t.Error("scrolled panel does not start at row 7")
	}
}

func TestMeter(t *testing.T) {
	if got := plain(Meter(0.7, 10)); got != "███████░░░ 70%" {
		t.Errorf("Meter(0.7) = %q", got)
	}
	if got := plain(Meter(0, 10)); got != "░░░░░░░░░░ 0%" {
		t.Errorf("Meter(0) = %q", got)
	}
	if got := plain(Meter(1.2, 10)); got != "██████████ 120%" {
		t.Errorf("Meter(1.2) = %q", got)
	}
	if got := plain(Meter(-1, 4)); got != "░░░░ 0%" {
		t.Errorf("Meter(-1) = %q", got)
	}
	if Meter(0.5, 0) != "" {
		t.Error("a zero width meter is empty")
	}
	if Meter(0.1, 10) == Meter(0.9, 10) || !strings.Contains(Meter(0.9, 10), "255") {
		t.Error("the meter colour must change from green to red")
	}
}

func TestMeterColorGradient(t *testing.T) {
	if MeterColor(0).Dark != Muted.Dark || MeterColor(0.6).Dark != Accent.Dark || MeterColor(0.85).Dark != Warn.Dark || MeterColor(1).Dark != Fail.Dark {
		t.Errorf("gradient stops: 0=%v 0.6=%v 0.85=%v 1=%v", MeterColor(0), MeterColor(0.6), MeterColor(0.85), MeterColor(1))
	}
	if SparkColor(0).Dark != GroupProject.Dark || SparkColor(1).Dark != GroupUsage.Dark {
		t.Error("sparkline gradient runs teal to amber")
	}
}

func TestMeterNoColorASCII(t *testing.T) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.Ascii)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })
	if got := Meter(0.6, 7); got != "[###--] 60%" || strings.Contains(got, "\x1b") {
		t.Errorf("Meter(0.6, 7) = %q", got)
	}
	if got := Meter(0.6, 10); got != "[#####---] 60%" || strings.Contains(got, "\x1b") {
		t.Errorf("Meter(0.6, 10) = %q", got)
	}
	if got := Meter(0.67, 3); got != "##- 67%" || strings.Contains(got, "\x1b") {
		t.Errorf("Meter(0.67, 3) = %q", got)
	}
}

func TestPanelFocusedTopBorder(t *testing.T) {
	o := PanelOpts{Title: "SOURCE CONTROL · 1", Focused: true, Body: []string{"row 1"}}
	top := strings.Split(plain(PanelSized(o, 36, 5)), "\n")[0]
	if !strings.HasPrefix(top, "╭─ ▸ SOURCE CONTROL · 1 ") || ansi.StringWidth(top) != 36 {
		t.Errorf("focused top border = %q (w=%d)", top, ansi.StringWidth(top))
	}
}

func TestResultLine(t *testing.T) {
	for kind, glyph := range map[string]string{ResultOK: "✓", ResultError: "✗", ResultWarn: "⚠", ResultInfo: "›", "other": "›"} {
		if got := plain(ResultLine(kind, "text")); got != glyph+" text" {
			t.Errorf("%s: %q", kind, got)
		}
	}
	if ResultLine(ResultOK, "x") == ResultLine(ResultError, "x") {
		t.Error("ok and error must differ in colour")
	}
}

func TestNoColorOutputIsPlain(t *testing.T) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.Ascii)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })
	outs := []string{Panel(samplePanel(80, 120, 40)), Meter(0.5, 10), ResultLine(ResultError, "x")}
	for _, o := range outs {
		if strings.Contains(o, "\x1b") {
			t.Errorf("NO_COLOR output has escapes: %q", o)
		}
	}
	if !strings.Contains(strings.Split(outs[0], "\n")[1], "[Budget]") {
		t.Errorf("without colour the active tab is bracketed: %q", strings.Split(outs[0], "\n")[1])
	}
}

func TestRoleColor(t *testing.T) {
	seen := map[string]bool{}
	for _, r := range []string{"pm", "coder", "coder_fixer", "reviewer", "qa", "security", "ux_reviewer"} {
		c := RoleColor(r).(lipgloss.AdaptiveColor)
		if seen[c.Dark] {
			t.Errorf("%s repeats a colour", r)
		}
		seen[c.Dark] = true
	}
	if RoleColor("docs") != RoleColor("docs") {
		t.Error("the hash colour must be stable")
	}
	if RoleColor("sec:audit") == nil || RoleColor("") != Muted {
		t.Error("unknown and empty roles")
	}
	hashed := map[lipgloss.TerminalColor]bool{}
	for _, n := range []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l"} {
		hashed[RoleColor(n)] = true
	}
	if len(hashed) < 3 {
		t.Errorf("the hash spreads over %d hues only", len(hashed))
	}
}

func TestRunnerColor(t *testing.T) {
	want := map[string]lipgloss.AdaptiveColor{"claude": Claude, "dsh": DeepSeek, "deepseek": DeepSeek, "codex": Codex, "openai": Codex,
		"opencode": OpenCode, "": OpenCode, "ollama": Local, "mlx": Local, "lmstudio": Local, "CLAUDE": Claude}
	for r, c := range want {
		if RunnerColor(r) != c {
			t.Errorf("RunnerColor(%q) = %v, want %v", r, RunnerColor(r), c)
		}
	}
	if RunnerColor("copilot") != Muted {
		t.Error("a runner without a colour is muted")
	}
	if Claude.Dark != "#D97757" || DeepSeek.Dark != "#4D6BFE" || Codex.Dark != "#10a37f" || OpenCode.Dark != "#f5c542" || Local.Dark != "#a8a2d0" {
		t.Error("runner colours changed")
	}
}

func TestLogoGradientRunsAcrossColumns(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	rows := Logo(true)
	if len(rows) != 3 {
		t.Fatalf("%d rows", len(rows))
	}
	for _, r := range rows {
		if ansi.StringWidth(r) != LogoWidth {
			t.Errorf("row width %d, want %d", ansi.StringWidth(r), LogoWidth)
		}
		if strings.ContainsAny(plain(r), "\x1b") || strings.Contains(r, "\x1b[48;") || strings.Contains(r, ";48;") {
			t.Errorf("logo uses a background colour: %q", r)
		}
	}
	if !strings.Contains(rows[0], "38;2;74;134;255") && !strings.Contains(rows[0], "38;2;73;134;255") {
		t.Errorf("the logo does not start in Galaxy blue: %q", rows[0])
	}
	if !strings.Contains(rows[0], "38;2;92;225;230") && !strings.Contains(rows[0], "38;2;91;225;230") {
		t.Errorf("the logo does not end in cyan: %q", rows[0])
	}
}

func TestPanelSizedExactSize(t *testing.T) {
	body := []string{"one", "two", "three", "four", "five", "six"}
	for _, sz := range [][2]int{{12, 3}, {30, 3}, {30, 6}, {60, 12}} {
		for _, tabs := range [][]string{nil, {"A", "B"}} {
			o := PanelOpts{Title: "Files", Tabs: tabs, Body: body, Scroll: 2, TitleColor: Muted}
			out := strings.Split(PanelSized(o, sz[0], sz[1]), "\n")
			if len(out) != sz[1] && (len(tabs) == 0 || sz[1] >= 4) {
				t.Errorf("%v tabs=%v: %d rows", sz, tabs, len(out))
			}
			for i, l := range out {
				if w := lipgloss.Width(l); w != sz[0] {
					t.Errorf("%v row %d: width %d", sz, i, w)
				}
			}
		}
	}
	if PanelSized(PanelOpts{}, 11, 5) != "" || PanelSized(PanelOpts{}, 20, 2) != "" {
		t.Error("a frame below 12x3 should be empty")
	}
}
