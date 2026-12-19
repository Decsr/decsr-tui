package ui

import (
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

var widths = []int{20, 40, 80, 120}

func TestMain(m *testing.M) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	lipgloss.SetHasDarkBackground(true)
	os.Exit(m.Run())
}

func maxWidth(s string) int {
	w := 0
	for _, l := range strings.Split(s, "\n") {
		w = max(w, ansi.StringWidth(l))
	}
	return w
}

func plain(s string) string { return ansi.Strip(s) }

func TestTokensDarkValues(t *testing.T) {
	want := map[string]string{
		Text.Dark: "#d5e0f7", Muted.Dark: "#8a9bc2", Border.Dark: "#22335a",
		Accent.Dark: "#4a86ff", OK.Dark: "#6ff2b4", Warn.Dark: "#ffd166",
		Fail.Dark: "#ff5c7a", Sel.Dark: "#1c2b4d", Claude.Dark: "#D97757", DeepSeek.Dark: "#4D6BFE",
		DiffAdd.Dark: "#203d43", DiffDel.Dark: "#3c273c",
		string(GalaxyBg): "#0b1426", string(GalaxyPanelBg): "#101c36",
	}
	for got, w := range want {
		if got != w {
			t.Errorf("dark token = %s, want %s", got, w)
		}
	}
}

func TestApplyGalaxyMode(t *testing.T) {
	t.Cleanup(func() { Apply(ThemeAuto, nil) })
	Apply(ThemeGalaxy, nil)
	if !IsDark() || !IsGalaxy() {
		t.Fatalf("galaxy: IsDark=%v IsGalaxy=%v, want true true", IsDark(), IsGalaxy())
	}
	Apply(ThemeDark, nil)
	if !IsDark() || IsGalaxy() {
		t.Fatalf("dark: IsDark=%v IsGalaxy=%v, want true false", IsDark(), IsGalaxy())
	}
	Apply(ThemeLight, nil)
	if IsDark() || IsGalaxy() {
		t.Fatalf("light: IsDark=%v IsGalaxy=%v, want false false", IsDark(), IsGalaxy())
	}
	Apply(ThemeAuto, func() (bool, bool) { return false, false })
	if !IsDark() || IsGalaxy() {
		t.Fatalf("auto fallback: IsDark=%v IsGalaxy=%v, want true false", IsDark(), IsGalaxy())
	}
}

func TestApply(t *testing.T) {
	t.Cleanup(func() { Apply("dark", nil) })
	cases := []struct {
		name   string
		mode   string
		detect func() (bool, bool)
		want   bool
	}{
		{"dark", "dark", nil, true},
		{"light", "light", nil, false},
		{"auto light", "auto", func() (bool, bool) { return false, true }, false},
		{"empty uses detector", "", func() (bool, bool) { return false, true }, false},
		{"invalid is auto", "blue", func() (bool, bool) { return false, true }, false},
		{"not ok", "auto", func() (bool, bool) { return false, false }, true},
		{"auto dark", "auto", func() (bool, bool) { return true, true }, true},
	}
	for _, c := range cases {
		Apply("light", nil)
		Apply(c.mode, c.detect)
		if IsDark() != c.want {
			t.Errorf("%s: IsDark = %v, want %v", c.name, IsDark(), c.want)
		}
	}
}

func TestApplyRunsDetectorSynchronously(t *testing.T) {
	t.Cleanup(func() { Apply("dark", nil) })
	before := runtime.NumGoroutine()
	var callerCalls int
	Apply("auto", func() (bool, bool) { callerCalls++; return false, true })
	if callerCalls != 1 || IsDark() {
		t.Fatalf("detector calls = %d, dark = %v", callerCalls, IsDark())
	}
	if after := runtime.NumGoroutine(); after > before {
		t.Errorf("Apply left goroutines behind: %d -> %d", before, after)
	}
}

func TestDetectTerminalSkipsUnsafeQueries(t *testing.T) {
	asked := false
	query := func() bool { asked = true; return false }
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	skips := map[string]struct {
		env map[string]string
		tty bool
	}{
		"not a tty": {map[string]string{"TERM": "xterm-256color"}, false},
		"no TERM":   {map[string]string{}, true},
		"dumb":      {map[string]string{"TERM": "dumb"}, true},
		"tmux":      {map[string]string{"TERM": "xterm-256color", "TMUX": "/tmp/tmux-1/default,1,0"}, true},
		"tmux TERM": {map[string]string{"TERM": "tmux-256color"}, true},
		"screen":    {map[string]string{"TERM": "screen", "STY": "123.pts"}, true},
	}
	for name, c := range skips {
		dark, ok := detectTerminal(env(c.env), c.tty, query)
		if ok || !dark || asked {
			t.Errorf("%s: dark=%v ok=%v asked=%v, want a skipped query", name, dark, ok, asked)
		}
	}
	dark, ok := detectTerminal(env(map[string]string{"TERM": "xterm-256color"}), true, query)
	if !ok || dark || !asked {
		t.Errorf("plain terminal: dark=%v ok=%v asked=%v, want the query's answer", dark, ok, asked)
	}
}

func TestApplyLightWinsInsideTmux(t *testing.T) {
	t.Cleanup(func() { Apply("dark", nil) })
	t.Setenv("TMUX", "/tmp/tmux-1/default,1,0")
	Apply("light", nil)
	if IsDark() {
		t.Error("ui.theme light must apply inside tmux")
	}
	Apply("auto", nil)
	if !IsDark() {
		t.Error("auto inside tmux must be dark")
	}
}

func TestValidTheme(t *testing.T) {
	for _, ok := range []string{"", "auto", "galaxy", "dark", "light", " Dark ", " GALAXY "} {
		if !ValidTheme(ok) {
			t.Errorf("%q should be valid", ok)
		}
	}
	if ValidTheme("neon") {
		t.Error("neon should be invalid")
	}
}

func TestTruncate(t *testing.T) {
	if got := Truncate("hello world", 8); got != "hello w…" {
		t.Errorf("Truncate = %q", got)
	}
	if got := Truncate("hi", 8); got != "hi" {
		t.Errorf("Truncate short = %q", got)
	}
	if Truncate("hi", 0) != "" {
		t.Error("zero width must be empty")
	}
}

func TestHeader(t *testing.T) {
	for _, w := range widths {
		h := plain(Header("decsr · "+strings.Repeat("project", 30), "0/3 done", w))
		if ansi.StringWidth(h) > w {
			t.Errorf("w=%d: header %d wide", w, ansi.StringWidth(h))
		}
		if !strings.HasPrefix(h, "◆ decsr") || !strings.HasSuffix(h, "0/3 done") {
			t.Errorf("w=%d: %q", w, h)
		}
	}
	if got := plain(Header("decsr", "meta", 30)); ansi.StringWidth(got) != 30 {
		t.Errorf("short header should fill the width: %q", got)
	}
	if ansi.StringWidth(plain(Header("a", strings.Repeat("r", 90), 20))) > 20 {
		t.Error("oversized right side")
	}
}

func TestPaneLabel(t *testing.T) {
	if got := plain(PaneLabel("Graph", false, 0)); got != "  Graph" {
		t.Errorf("got %q", got)
	}
	if PaneLabel("Graph", true, 0) == PaneLabel("Graph", false, 0) {
		t.Error("focused label must differ in style")
	}
	for _, w := range widths {
		if ansi.StringWidth(PaneLabel(strings.Repeat("x", 200), true, w)) > w {
			t.Errorf("w=%d exceeded", w)
		}
	}
}

func TestHintBar(t *testing.T) {
	hints := []Hint{{"Enter", "send"}, {"Esc", "close"}, {"Tab", "focus"}, {"?", "help"}}
	full := plain(HintBar(hints, 200))
	if full != "  Enter send · Esc close · Tab focus · ? help" {
		t.Errorf("full = %q", full)
	}
	for _, w := range []int{50, 30, 20, 8} {
		got := plain(HintBar(hints, w))
		if ansi.StringWidth(got) > w {
			t.Errorf("w=%d: %q is %d wide", w, got, ansi.StringWidth(got))
		}
	}
	if got := plain(HintBar(hints, 35)); got != "  Enter send · Esc close" {
		t.Errorf("trailing hints should drop: %q", got)
	}
	if HintBar(nil, 20) != "" {
		t.Error("no hints")
	}
}

func TestOverlayAndPlacement(t *testing.T) {
	for _, w := range []int{20, 40, 80} {
		o := Overlay("A rather long title for the box", []string{strings.Repeat("x", 300), "two"}, []Hint{{"y", "yes"}, {"n", "no"}}, w, nil)
		if maxWidth(o) != w {
			t.Errorf("w=%d: overlay %d wide", w, maxWidth(o))
		}
		if !strings.Contains(plain(o), "yes") && w >= 40 {
			t.Errorf("w=%d: hints missing", w)
		}
	}
	const sw, sh = 40, 12
	base := strings.TrimSuffix(strings.Repeat(strings.Repeat(".", sw)+"\n", sh), "\n")
	ov := Overlay("T", []string{"one", "two"}, nil, 20, nil)
	out := PlaceOverlay(base, ov, sw, sh)
	ls := strings.Split(plain(out), "\n")
	if len(ls) != sh {
		t.Fatalf("height %d", len(ls))
	}
	if ls[0] != strings.Repeat(".", sw) || ls[sh-1] != strings.Repeat(".", sw) {
		t.Error("first and last base line must stay")
	}
	found := false
	for _, l := range ls {
		if strings.Contains(l, "│ one") {
			found = true
			if ansi.StringWidth(l) != sw || !strings.HasPrefix(l, strings.Repeat(" ", 10)) {
				t.Errorf("not centred / not blanked: %q", l)
			}
		}
	}
	if !found {
		t.Errorf("overlay body missing:\n%s", plain(out))
	}
	at := strings.Split(plain(PlaceAt(base, "ab\ncd", 3, 1, sw, sh)), "\n")
	if !strings.HasPrefix(at[1], "   ab") || !strings.HasPrefix(at[2], "   cd") {
		t.Errorf("PlaceAt: %q", at[1:3])
	}
}

func TestStatus(t *testing.T) {
	kinds := []string{"todo", "ready", "blocked", "running", "done", "failed", "waiting", "limited", "unassigned", "stalled"}
	seen := map[string]bool{}
	for _, k := range kinds {
		g, w, c := Status(k)
		if g == "" || w == "" || c == nil {
			t.Errorf("%s: incomplete (%q %q %v)", k, g, w, c)
		}
		seen[k+g] = true
	}
	for k, want := range map[string][2]string{
		"done": {"✓", "done"}, "failed": {"!", "failed"}, "waiting": {"◇", "waiting"},
		"limited": {"◷", "waiting"}, "running": {"▖", "running"}, "unassigned": {"?", "unassigned"},
		"blocked": {"⏸", "blocked"}, "ready": {"○", "ready"},
	} {
		if g, w, _ := Status(k); g != want[0] || w != want[1] {
			t.Errorf("%s = %q %q", k, g, w)
		}
	}
	if g, w, _ := Status("mystery"); g == "" || w != "mystery" {
		t.Errorf("unknown kind: %q %q", g, w)
	}
}

func TestIconDimTokens(t *testing.T) {
	if IconDim.Dark != "#7b8db5" || IconDim.Light != "#454e5c" {
		t.Fatalf("IconDim = %+v, want dark #7b8db5 and light #454e5c", IconDim)
	}
}
