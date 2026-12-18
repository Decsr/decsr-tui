package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestSearchEscClearsWhileTyping(t *testing.T) {
	m := newTestModel(t, nil)
	writeFile(t, m.repo.Dir, "notes.txt", "alpha\nneedle_one\nneedle_two\n")
	gitIn(t, m.repo.Dir, "add", "notes.txt")
	gitIn(t, m.repo.Dir, "commit", "-q", "-m", "add notes")
	resize(m, 120, 32)

	press(m, "2", "/")
	typeText(m, "needle")
	if len(m.search.hits) != 2 {
		t.Fatalf("expected 2 hits while typing, got %d", len(m.search.hits))
	}

	press(m, "esc")
	if m.search.typing {
		t.Fatal("esc while typing should exit typing mode")
	}
	if m.search.input.Value() != "" || m.search.query != "" || len(m.search.hits) != 0 || m.search.list.key != "" {
		t.Fatalf("esc while typing should clear search state: val=%q query=%q hits=%d key=%q",
			m.search.input.Value(), m.search.query, len(m.search.hits), m.search.list.key)
	}
	if m.main.ident != "search:empty" {
		t.Fatalf("expected empty search preview, got %q", m.main.ident)
	}
}

func TestSearchEscClearsAfterEnter(t *testing.T) {
	m := newTestModel(t, nil)
	writeFile(t, m.repo.Dir, "notes.txt", "alpha\nneedle_match\nomega\n")
	gitIn(t, m.repo.Dir, "add", "notes.txt")
	gitIn(t, m.repo.Dir, "commit", "-q", "-m", "add notes")
	resize(m, 120, 32)

	press(m, "2", "/")
	typeText(m, "needle_match")
	press(m, "enter")
	if m.search.typing {
		t.Fatal("enter should finish typing mode")
	}
	if len(m.search.hits) != 1 {
		t.Fatalf("expected 1 hit after enter, got %d", len(m.search.hits))
	}
	if !strings.Contains(plain(m), "(esc clears)") {
		t.Fatalf("expected (esc clears) hint in search panel:\n%s", plain(m))
	}

	press(m, "esc")
	if m.search.input.Value() != "" || m.search.query != "" || len(m.search.hits) != 0 || m.search.list.key != "" {
		t.Fatalf("esc after enter should clear search state: val=%q query=%q hits=%d key=%q",
			m.search.input.Value(), m.search.query, len(m.search.hits), m.search.list.key)
	}
	if strings.Contains(plain(m), "(esc clears)") {
		t.Fatalf("(esc clears) should disappear after esc:\n%s", plain(m))
	}
}

func TestSearchAgainReplacesOldQueryAndIEditPreserves(t *testing.T) {
	m := newTestModel(t, nil)
	writeFile(t, m.repo.Dir, "notes.txt", "first_token a\nfirst_token b\nsecond_token\nsecond_token_extra\n")
	gitIn(t, m.repo.Dir, "add", "notes.txt")
	gitIn(t, m.repo.Dir, "commit", "-q", "-m", "add notes")
	resize(m, 120, 32)

	press(m, "2", "/")
	typeText(m, "first_token")
	press(m, "enter")
	if len(m.search.hits) != 2 {
		t.Fatalf("expected 2 hits for first_token, got %d", len(m.search.hits))
	}
	press(m, "j")
	if m.search.list.cur != 1 {
		t.Fatalf("expected cursor on second hit (cur=1), got %d", m.search.list.cur)
	}

	// Pressing / starts a fresh search, replacing the old query and resetting cursor.
	press(m, "/")
	if m.search.input.Value() != "" || len(m.search.hits) != 0 {
		t.Fatalf("/ should start fresh search: val=%q hits=%d", m.search.input.Value(), len(m.search.hits))
	}
	typeText(m, "second_token")
	press(m, "enter")
	if m.search.input.Value() != "second_token" {
		t.Fatalf("expected input %q, got %q", "second_token", m.search.input.Value())
	}
	if len(m.search.hits) != 2 || m.search.list.cur != 0 {
		t.Fatalf("expected 2 hits with cursor at 0, got hits=%d cur=%d", len(m.search.hits), m.search.list.cur)
	}
	for _, h := range m.search.hits {
		if !strings.Contains(h.Text, "second_token") {
			t.Fatalf("unexpected hit from old query: %+v", h)
		}
	}

	// Pressing i edits the existing query in place.
	press(m, "i")
	if !m.search.typing || m.search.input.Value() != "second_token" {
		t.Fatalf("i should keep query for editing: typing=%v val=%q", m.search.typing, m.search.input.Value())
	}
	typeText(m, "_extra")
	press(m, "enter")
	if m.search.input.Value() != "second_token_extra" || len(m.search.hits) != 1 {
		t.Fatalf("expected 1 hit for edited query second_token_extra, got val=%q hits=%d", m.search.input.Value(), len(m.search.hits))
	}
}

func TestSearchMouseClickStartsFreshAndClicksHit(t *testing.T) {
	m := newTestModel(t, nil)
	writeFile(t, m.repo.Dir, "notes.txt", "first_token\nsecond_token a\nsecond_token b\n")
	gitIn(t, m.repo.Dir, "add", "notes.txt")
	gitIn(t, m.repo.Dir, "commit", "-q", "-m", "add notes")
	press(m, "2")
	resize(m, 120, 32)

	pr := m.layout().panels[0]
	// Click inside empty search panel body to start typing.
	pump(m, tea.MouseMsg{X: pr.x + 2, Y: 1 + pr.y + 2, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	if !m.search.typing {
		t.Fatal("clicking empty search panel body should start typing")
	}

	typeText(m, "first_token")
	press(m, "enter")
	if m.search.typing || len(m.search.hits) != 1 {
		t.Fatalf("expected 1 hit after enter, typing=%v hits=%d", m.search.typing, len(m.search.hits))
	}

	// Click the search bar row (pr.y + 1) to start a fresh search.
	pump(m, tea.MouseMsg{X: pr.x + 2, Y: 1 + pr.y + 1, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	if !m.search.typing || m.search.input.Value() != "" || len(m.search.hits) != 0 {
		t.Fatalf("clicking search bar should start fresh search: typing=%v val=%q hits=%d",
			m.search.typing, m.search.input.Value(), len(m.search.hits))
	}

	typeText(m, "second_token")
	if len(m.search.hits) != 2 {
		t.Fatalf("expected 2 hits for second_token, got %d", len(m.search.hits))
	}

	// Click the second hit row (first row is at 1 + pr.y + 2, second is at 1 + pr.y + 3).
	pump(m, tea.MouseMsg{X: pr.x + 2, Y: 1 + pr.y + 3, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	if m.search.typing {
		t.Fatal("clicking a search hit should blur typing mode")
	}
	if m.search.list.cur != 1 {
		t.Fatalf("expected second hit selected (cur=1), got %d", m.search.list.cur)
	}
}

func TestSearchStaleAsyncResultDroppedAfterEsc(t *testing.T) {
	m := newTestModel(t, nil)
	writeFile(t, m.repo.Dir, "notes.txt", "needle_async\n")
	gitIn(t, m.repo.Dir, "add", "notes.txt")
	gitIn(t, m.repo.Dir, "commit", "-q", "-m", "add notes")
	resize(m, 120, 32)

	press(m, "2", "/")
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("needle_async")})
	if cmd == nil {
		t.Fatal("expected async search command")
	}

	press(m, "esc")
	msg := cmd()
	pump(m, msg)

	if len(m.search.hits) != 0 || m.search.query != "" || m.search.input.Value() != "" {
		t.Fatalf("stale async search result should be dropped after esc: hits=%d query=%q val=%q",
			len(m.search.hits), m.search.query, m.search.input.Value())
	}
}
