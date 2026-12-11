package tui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Decsr/decsr-tui/internal/git"
	"github.com/Decsr/decsr-tui/internal/ui"
)

type searchPanel struct {
	input      textinput.Model
	typing     bool
	ignoreCase bool
	regex      bool
	hits       []git.SearchHit
	query      string
	errText    string
	seq        int
	list       list
}

type searchMsg struct {
	dir   string
	seq   int
	query string
	hits  []git.SearchHit
	err   error
}

func newSearchPanel() searchPanel {
	in := textinput.New()
	in.Prompt = ""
	in.Placeholder = "Search files (git grep)..."
	in.Cursor.SetMode(cursor.CursorStatic)
	return searchPanel{input: in, typing: false}
}

func (m *Model) runSearchCmd(query string) tea.Cmd {
	p := &m.search
	q := strings.TrimSpace(query)
	p.query = q
	p.seq++
	seq := p.seq
	if q == "" {
		p.hits = nil
		p.errText = ""
		return nil
	}
	repo := m.repo
	opts := git.GrepOpts{IgnoreCase: p.ignoreCase, Regex: p.regex}
	return func() tea.Msg {
		hits, err := repo.GrepWithOpts(q, 200, opts)
		return searchMsg{dir: repo.Dir, seq: seq, query: q, hits: hits, err: err}
	}
}

func (m *Model) applySearch(msg searchMsg) {
	if (msg.dir != "" && msg.dir != m.repo.Dir) || msg.seq != m.search.seq {
		return
	}
	if msg.err != nil {
		m.search.errText = msg.err.Error()
		m.search.hits = nil
		return
	}
	m.search.errText = ""
	m.search.hits = msg.hits
}

func searchHitKey(h git.SearchHit) string {
	return fmt.Sprintf("%s:%d", h.Path, h.Line)
}

func (m *Model) searchItems(w int) []item {
	p := &m.search
	out := make([]item, 0, len(p.hits))
	for _, h := range p.hits {
		loc := fmt.Sprintf("%s:%d", tailPath(h.Path, max(w/2, 10)), h.Line)
		snip := strings.TrimSpace(oneLine(sanitizeText(h.Text)))
		styled := lipgloss.NewStyle().Foreground(ui.Accent).Render(loc) + " " + sDim.Render(snip)
		out = append(out, item{
			key:    searchHitKey(h),
			plain:  fmt.Sprintf("%s:%d %s", h.Path, h.Line, snip),
			styled: styled,
		})
	}
	return out
}

func (m *Model) selSearchHit() (git.SearchHit, bool) {
	k := m.search.list.key
	for _, h := range m.search.hits {
		if searchHitKey(h) == k {
			return h, true
		}
	}
	return git.SearchHit{}, false
}

func (m *Model) searchMsgKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	p := &m.search
	k := keyStr(msg)
	if p.typing {
		switch k {
		case "esc":
			p.typing = false
			p.input.Blur()
			return nil, true
		case "enter":
			p.typing = false
			p.input.Blur()
			return m.runSearchCmd(p.input.Value()), true
		case "down", "ctrl+j":
			p.typing = false
			p.input.Blur()
			p.list.navKey("down", m.items(pSearch, 40), 10)
			return nil, true
		}
		p.input, _ = p.input.Update(msg)
		val := strings.TrimSpace(p.input.Value())
		if val == "" || len([]rune(val)) >= 2 {
			return m.runSearchCmd(val), true
		}
		p.seq++
		p.query = val
		p.hits = nil
		p.errText = ""
		return nil, true
	}

	if p.list.navKey(k, m.items(pSearch, 40), 10) {
		return nil, true
	}
	switch k {
	case "/", "i":
		p.typing = true
		p.input.Focus()
		return nil, true
	case "enter":
		if _, ok := m.selSearchHit(); ok {
			m.mainFocus = true
		} else {
			p.typing = true
			p.input.Focus()
		}
		return nil, true
	case "c":
		p.ignoreCase = !p.ignoreCase
		mode := "case-sensitive"
		if p.ignoreCase {
			mode = "case-insensitive"
		}
		m.say(ui.ResultInfo, "Search: "+mode)
		return m.runSearchCmd(p.input.Value()), true
	case "r":
		p.regex = !p.regex
		mode := "literal"
		if p.regex {
			mode = "regex"
		}
		m.say(ui.ResultInfo, "Search: "+mode)
		return m.runSearchCmd(p.input.Value()), true
	case "e":
		if h, ok := m.selSearchHit(); ok {
			return m.editorCmdAtLine(h.Path, h.Line), true
		}
		return nil, true
	}
	return nil, false
}

func (m *Model) wantSearch() want {
	h, ok := m.selSearchHit()
	if !ok {
		msg := "Press / to search files (git grep), then Enter."
		if m.search.errText != "" {
			msg = m.search.errText
		}
		return want{ident: "search:empty", title: "Search", secs: []section{{quiet: true, text: msg}}}
	}
	abs := filepath.Join(m.repo.Dir, filepath.FromSlash(h.Path))
	ident := fmt.Sprintf("search:%s:%d", h.Path, h.Line)
	return want{
		ident: ident,
		ver:   statSig(abs),
		title: fmt.Sprintf("%s:%d", h.Path, h.Line),
		load: func() []section {
			return filePreviewSections(abs, h.Path, h.Line)
		},
	}
}
