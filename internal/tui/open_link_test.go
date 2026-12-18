package tui

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/Decsr/decsr-tui/internal/agent"
)

func TestLinkAtBareAndMarkdown(t *testing.T) {
	lines := []string{
		"Visit https://example.com/docs?q=1, or http://localhost:8080/health.",
		"See [the wiki](https://en.wikipedia.org/wiki/Foo_(bar)) for details.",
		"Open file:///tmp/demo/file.go#L42) or [bad](javascript:alert(1)).",
	}

	// Click bare https URL (ignoring trailing comma).
	colHTTPS := strings.Index(lines[0], "https://")
	got, ok := linkAt(lines, 0, colHTTPS+4, 80)
	if !ok || got != "https://example.com/docs?q=1" {
		t.Fatalf("bare https hit = (%q, %v)", got, ok)
	}
	if _, ok := linkAt(lines, 0, colHTTPS+len("https://example.com/docs?q=1"), 80); ok {
		t.Fatal("trailing comma should not be part of URL")
	}

	// Click bare http URL (ignoring trailing period).
	colHTTP := strings.Index(lines[0], "http://")
	got, ok = linkAt(lines, 0, colHTTP+2, 80)
	if !ok || got != "http://localhost:8080/health" {
		t.Fatalf("bare http hit = (%q, %v)", got, ok)
	}

	// Click markdown label and balanced-paren URL.
	colLabel := strings.Index(lines[1], "the wiki")
	got, ok = linkAt(lines, 1, colLabel+2, 80)
	if !ok || got != "https://en.wikipedia.org/wiki/Foo_(bar)" {
		t.Fatalf("markdown label hit = (%q, %v)", got, ok)
	}
	colParen := strings.Index(lines[1], "Foo_(bar)")
	got, ok = linkAt(lines, 1, colParen+5, 80)
	if !ok || got != "https://en.wikipedia.org/wiki/Foo_(bar)" {
		t.Fatalf("markdown URL hit = (%q, %v)", got, ok)
	}

	// Click file:// URL with unmatched trailing ')'.
	colFile := strings.Index(lines[2], "file://")
	got, ok = linkAt(lines, 2, colFile+10, 80)
	if !ok || got != "file:///tmp/demo/file.go#L42" {
		t.Fatalf("file URL hit = (%q, %v)", got, ok)
	}

	// Unsupported scheme and plain text must not match.
	colJS := strings.Index(lines[2], "javascript:")
	if got, ok := linkAt(lines, 2, colJS+2, 80); ok {
		t.Fatalf("javascript: link must be ignored, got %q", got)
	}
	if got, ok := linkAt(lines, 0, 1, 80); ok {
		t.Fatalf("plain word must not match, got %q", got)
	}
}

func TestLinkAtWrappedURL(t *testing.T) {
	// Hard-wrapped bare URL across two lines at iw=30.
	part1 := "  https://example.com/very/lon" // width 30
	part2 := "  g/path/to/resource"
	lines := []string{part1, part2}
	for _, tc := range []struct {
		line int
		col  int
	}{
		{0, 6},
		{1, 5},
	} {
		got, ok := linkAt(lines, tc.line, tc.col, 30)
		if !ok || got != "https://example.com/very/long/path/to/resource" {
			t.Fatalf("line=%d col=%d got=(%q, %v)", tc.line, tc.col, got, ok)
		}
	}

	// Wrapped markdown link across space break.
	mdLines := []string{
		"  [open notes",
		"  file](file:///tmp/notes.md#L7)",
	}
	got, ok := linkAt(mdLines, 0, 5, 40)
	if !ok || got != "file:///tmp/notes.md#L7" {
		t.Fatalf("wrapped markdown link line 0 got=(%q, %v)", got, ok)
	}

	// Unwrapped URL at end of short line must NOT merge with next line's word.
	sepLines := []string{
		"  https://example.com/one",
		"  extra_word",
	}
	got, ok = linkAt(sepLines, 0, 6, 60)
	if !ok || got != "https://example.com/one" {
		t.Fatalf("unwrapped URL merged across lines: (%q, %v)", got, ok)
	}
	if bad, ok := linkAt(sepLines, 1, 4, 60); ok {
		t.Fatalf("word on next line should not match URL, got %q", bad)
	}
}

func TestParseFileLink(t *testing.T) {
	cases := []struct {
		raw      string
		wantPath string
		wantLine int
		wantOK   bool
	}{
		{"file:///a/b/c.go#L42", filepath.FromSlash("/a/b/c.go"), 42, true},
		{"file:///a/b/c.go#L10-L20", filepath.FromSlash("/a/b/c.go"), 10, true},
		{"file:///tmp/My%20Docs/note.md", filepath.FromSlash("/tmp/My Docs/note.md"), 0, true},
		{"file://localhost/tmp/x.txt", filepath.FromSlash("/tmp/x.txt"), 0, true},
		{"file:///tmp/x.txt:15", filepath.FromSlash("/tmp/x.txt"), 15, true},
		{"https://example.com/x", "", 0, false},
	}
	for _, tc := range cases {
		p, l, ok := parseFileLink(tc.raw)
		if ok != tc.wantOK || p != tc.wantPath || l != tc.wantLine {
			t.Errorf("parseFileLink(%q) = (%q, %d, %v), want (%q, %d, %v)",
				tc.raw, p, l, ok, tc.wantPath, tc.wantLine, tc.wantOK)
		}
	}
}

func findPreviewNeedle(m *Model, needle string) (x, y int, ok bool) {
	r := m.layout().main
	iw := max(r.w-4, 1)
	ih := max(r.h-2, 1)
	lines, scrolls := m.mainLines(iw, ih)
	first := 0
	if scrolls {
		first = uiPanelWindow(m.main.scroll, len(lines), ih)
	}
	for bodyY := 0; bodyY < ih && first+bodyY < len(lines); bodyY++ {
		pl := ansi.Strip(lines[first+bodyY])
		if idx := strings.Index(pl, needle); idx >= 0 {
			col := ansi.StringWidth(pl[:idx])
			return r.x + 2 + col + 1, 1 + r.y + 1 + bodyY, true
		}
	}
	return 0, 0, false
}

func uiPanelWindow(scroll, total, rows int) int {
	return min(max(scroll, 0), max(total-rows, 0))
}

func TestClickWebLinkInAgyLiveViewOpensBrowser(t *testing.T) {
	var openedURL string
	origWeb := openWebURL
	openWebURL = func(raw string) error {
		openedURL = raw
		return nil
	}
	t.Cleanup(func() { openWebURL = origWeb })

	now := time.Now()
	sess := agent.Session{Runner: "agy", ID: "agy-web", Title: "Web link task", Live: true, Updated: now}
	src := &fakeSource{
		sessions: []agent.Session{sess},
		snaps: map[string]agent.Snapshot{
			"agy-web": {
				Session: sess,
				Activities: []agent.Activity{
					{ID: "m1", Kind: agent.KindMessage, State: agent.StateDone, Detail: "See https://example.com/docs for info.", At: now},
				},
			},
		},
	}
	m := newTestModel(t, src)
	resize(m, 120, 32)
	press(m, "5")
	pump(m, agentTickMsg{})
	drain(m, m.syncMain())

	x, y, ok := findPreviewNeedle(m, "https://example.com/docs")
	if !ok {
		t.Fatalf("could not find URL in agy live preview:\n%s", plain(m))
	}
	pump(m, tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})

	if openedURL != "https://example.com/docs" {
		t.Fatalf("openWebURL = %q, want %q", openedURL, "https://example.com/docs")
	}
	if !strings.Contains(m.noticeLine(), "Opened https://example.com/docs") {
		t.Fatalf("unexpected notice: %q", m.noticeLine())
	}
}

func TestClickFileLinkInAgySessionOpensExplorerAtLine(t *testing.T) {
	now := time.Now()
	sess := agent.Session{Runner: "agy", ID: "agy-file", Title: "File link task", Live: true, Updated: now}
	src := &fakeSource{
		sessions: []agent.Session{sess},
		snaps: map[string]agent.Snapshot{
			"agy-file": {
				Session: sess,
				Activities: []agent.Activity{
					{ID: "m1", Kind: agent.KindMessage, State: agent.StateDone, Title: "msg", At: now},
				},
			},
		},
	}
	m := newTestModel(t, src)
	writeFile(t, m.repo.Dir, "notes.txt", "line1\ntarget_line_2\nline3\n")
	link := "[notes.txt](file://" + filepath.ToSlash(m.repo.Dir) + "/notes.txt#L2)"
	src.snaps["agy-file"].Activities[0].Detail = "Check " + link + " now."

	resize(m, 120, 32)
	press(m, "5")
	pump(m, agentTickMsg{})
	drain(m, m.syncMain())

	x, y, ok := findPreviewNeedle(m, "notes.txt")
	if !ok {
		t.Fatalf("could not find file link in agy live preview:\n%s", plain(m))
	}
	pump(m, tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	drain(m, m.syncMain())

	if m.activity != actExplorer {
		t.Fatalf("expected activity actExplorer, got %v", m.activity)
	}
	if m.explorer.list.key != "notes.txt" || m.explorer.jumpLine != 2 {
		t.Fatalf("expected explorer on notes.txt:2, got key=%q line=%d", m.explorer.list.key, m.explorer.jumpLine)
	}
	if v := plain(m); !strings.Contains(v, "▶") || !strings.Contains(v, "target_line_2") {
		t.Fatalf("expected Explorer preview jumped to line 2 with ▶:\n%s", v)
	}
}

func TestClickOutsideRepoAndHTMLFileLinks(t *testing.T) {
	var webTarget, extTarget string
	origWeb, origExt := openWebURL, openPathExternal
	openWebURL = func(raw string) error { webTarget = raw; return nil }
	openPathExternal = func(p string) error { extTarget = p; return nil }
	t.Cleanup(func() { openWebURL, openPathExternal = origWeb, origExt })

	m := newTestModel(t, nil)
	extDir := t.TempDir()
	htmlFile := filepath.Join(extDir, "report.html")
	txtFile := filepath.Join(extDir, "outside.txt")
	writeFile(t, extDir, "report.html", "<h1>ok</h1>\n")
	writeFile(t, extDir, "outside.txt", "outside\n")

	htmlURI := "file://" + filepath.ToSlash(htmlFile)
	txtURI := "file://" + filepath.ToSlash(txtFile)

	drain(m, m.openLink(htmlURI))
	if webTarget != htmlURI {
		t.Fatalf("HTML file link should open via openWebURL, got %q", webTarget)
	}

	drain(m, m.openLink(txtURI))
	if extTarget != txtFile {
		t.Fatalf("outside-repo file link should open via openPathExternal, got %q", extTarget)
	}
}

func TestMatchBrowserCmdline(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"/snap/opera/528/usr/lib/x86_64-linux-gnu/opera/opera"}, "opera"},
		{[]string{"/snap/opera/528/usr/lib/x86_64-linux-gnu/opera/opera", "--type=renderer"}, ""},
		{[]string{"/usr/bin/firefox", "--headless"}, ""},
		{[]string{"/usr/bin/firefox"}, "firefox"},
		{[]string{"/usr/bin/google-chrome", "--profile-directory=Default"}, "google-chrome"},
		{[]string{"/usr/bin/bash", "-l"}, ""},
	}
	for _, tc := range cases {
		if got := matchBrowserCmdline(tc.args); got != tc.want {
			t.Errorf("matchBrowserCmdline(%v) = %q, want %q", tc.args, got, tc.want)
		}
	}
}
