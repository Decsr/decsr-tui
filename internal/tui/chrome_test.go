package tui

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/Decsr/decsr-tui/internal/git"
	"github.com/Decsr/decsr-tui/internal/ui"
)

func TestCutWords(t *testing.T) {
	s := "alpha beta gamma"
	for _, c := range []struct {
		w    int
		want string
	}{{16, s}, {15, "alpha beta…"}, {6, "alpha…"}, {5, "alph…"}, {1, "…"}, {0, ""}} {
		if got := cutWords(s, c.w); got != c.want {
			t.Errorf("cutWords(%d) = %q, want %q", c.w, got, c.want)
		}
	}
}

func TestFitHints(t *testing.T) {
	hs := []ui.Hint{{Key: "a", Label: "one"}, {Key: "b", Label: "two"}, {Key: "c", Label: "three"}, {Key: "?", Label: "help"}}
	for _, c := range []struct {
		w    int
		want string
	}{{38, "a b c ?"}, {37, "a b ?"}, {26, "a ?"}, {17, "?"}, {5, "?"}} {
		var keys []string
		for _, h := range fitHints(c.w, hs) {
			keys = append(keys, h.Key)
		}
		if got := strings.Join(keys, " "); got != c.want {
			t.Errorf("fitHints(%d) = %q, want %q", c.w, got, c.want)
		}
	}
}

func TestFooterEndsWithItsAnchor(t *testing.T) {
	m := workspaceModel(t)
	check := func(name, anchor string) {
		t.Helper()
		for w := 30; w <= 200; w++ {
			s := strings.TrimRight(ansi.Strip(m.hints(w)), " ")
			if ansi.StringWidth(s) > w || !strings.HasSuffix(s, anchor) {
				t.Fatalf("%s at %d: %q, want it to end with %q", name, w, s, anchor)
			}
		}
	}
	for _, f := range []string{"1", "2", "3", "4", "5"} {
		press(m, f)
		check("git panel "+f, "help")
	}
	press(m, "1", "enter")
	if m.main.stg == nil {
		t.Fatal("the staging view did not open")
	}
	check("staging", "back")
	press(m, "esc")
	m.mainFocus = true
	check("scroll mode", "back")
	m.mainFocus = false
	press(m, "3", "i")
	if m.todo == nil {
		t.Fatal("the rebase todo did not open")
	}
	check("rebase todo", "cancel")
	press(m, "esc")
	m.screen = scHome
	check("home", "help")
	m.screen = scWatch
	check("watch", "help")
	press(m, "enter")
	if m.watch.overlay == nil {
		t.Fatal("the watch overlay did not open")
	}
	check("watch overlay", "close")
}

func TestHeaderDropsWholeItems(t *testing.T) {
	m := workspaceModel(t)
	m.head.Ahead = 2
	m.state = git.Rebasing
	m.net = &netOp{name: "fetch", cancel: func() {}}
	items := []string{"decsr", "W", "main", "REBASING", "fetch", "↑2", "decsr · " + filepath.Base(m.repo.Dir), "claude"}
	present := func(w int) []bool {
		resize(m, w, 24)
		h := ansi.Strip(m.headerLine())
		if ansi.StringWidth(h) > w || strings.Contains(h, "…") {
			t.Fatalf("w=%d: %q", w, h)
		}
		out := make([]bool, len(items))
		for i, it := range items {
			out[i] = strings.Contains(h, it)
		}
		return out
	}
	// the wordmark and the repo name share "decsr", so the repo item is the
	// full "decsr · name" form and the wordmark is checked at 30
	var prev []bool
	for w := 200; w >= 30; w-- {
		cur := present(w)
		missing := false
		for i, ok := range cur {
			if !ok {
				missing = true
			} else if missing {
				t.Fatalf("w=%d: item %q present after a missing one: %v", w, items[i], cur)
			}
			// below 80 columns the tabs shrink to their keys, which frees room
			// for items dropped at 80; that step is the one allowed return
			if prev != nil && !prev[i] && ok && w != 79 {
				t.Fatalf("w=%d: item %q came back", w, items[i])
			}
		}
		if w == 200 && missing {
			t.Fatalf("w=200: not every item present: %v", cur)
		}
		if w == 30 && !cur[0] {
			t.Fatalf("w=30: no wordmark")
		}
		prev = cur
	}
}

func TestAgentStripWholeChips(t *testing.T) {
	m := workspaceModel(t)
	resize(m, 120, 24)
	for w := 0; w <= 120; w++ {
		s := ansi.Strip(m.agentStrip(w))
		if ansi.StringWidth(s) > w || strings.Contains(s, "…") {
			t.Fatalf("w=%d: %q", w, s)
		}
		chips, sep := m.stripChips()
		ok := false
		for k := 0; k <= len(chips); k++ {
			var parts []string
			for _, c := range chips[:k] {
				parts = append(parts, ansi.Strip(c))
			}
			if s == strings.Join(parts, sep) {
				ok = true
			}
		}
		if !ok {
			t.Fatalf("w=%d: %q is not a run of whole chips", w, s)
		}
	}
	e := newTestModel(t, nil)
	for w := 0; w <= 40; w++ {
		if s := ansi.Strip(e.agentStrip(w)); s != "" && s != "no agent session" {
			t.Fatalf("no session, w=%d: %q", w, s)
		}
	}
}

func TestHeaderWithLongBranch(t *testing.T) {
	m := workspaceModel(t)
	m.head.Branch = strings.Repeat("feature-", 8)[:60]
	m.state = git.Rebasing
	resize(m, 100, 24)
	h := ansi.Strip(m.headerLine())
	if ansi.StringWidth(h) > 100 || !strings.Contains(h, "REBASING") {
		t.Fatalf("%q", h)
	}
	i := strings.Index(h, "…")
	if strings.Count(h, "…") != 1 || !strings.Contains(h[:i], "feature-") || !strings.HasPrefix(h[i:], "… ") || !strings.Contains(h[i:], "REBASING") {
		t.Fatalf("the only … must end the branch chip: %q", h)
	}
}

func TestStatusLineCutsAtAWord(t *testing.T) {
	m := workspaceModel(t)
	line := "git fetch origin --prune --tags --force extra words to fill the line"
	m.log.add(line)
	resize(m, 50, 24)
	s := strings.TrimRight(ansi.Strip(m.statusLine()), " ")
	if ansi.StringWidth(s) > 50 || !strings.HasSuffix(s, "…") {
		t.Fatalf("%q", s)
	}
	cut := strings.TrimSuffix(s[strings.Index(s, "▸ ")+len("▸ "):], "…")
	if !strings.HasPrefix(line, cut+" ") {
		t.Fatalf("%q is not a word prefix of %q", cut, line)
	}
	resize(m, 200, 24)
	if s := ansi.Strip(m.statusLine()); !strings.Contains(s, line) || strings.Contains(s, "…") {
		t.Fatalf("%q", s)
	}
}
