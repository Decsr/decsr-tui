package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/Decsr/decsr-tui/internal/git"
	"github.com/Decsr/decsr-tui/internal/ui"
)

type comparePanel struct {
	base    string
	target  string // "WORKING" compares against working tree
	files   []git.ChangedFile
	loaded  bool
	loading bool
	seq     int
	errText string
	list    list
}

type compareFilesMsg struct {
	dir          string
	seq          int
	base, target string
	files        []git.ChangedFile
	err          error
}

func newComparePanel() comparePanel {
	return comparePanel{base: "HEAD", target: "WORKING"}
}

func (m *Model) defaultCompareBase() string {
	cur := m.head.Branch
	for _, b := range m.branches.all {
		if !b.Remote && (b.Name == "main" || b.Name == "master") && b.Name != cur {
			return b.Name
		}
	}
	if len(m.commits.commits) > 1 {
		return "HEAD~1"
	}
	return "HEAD"
}

func (m *Model) ensureCompare() tea.Cmd {
	p := &m.compare
	if p.loaded || p.loading {
		return nil
	}
	if p.base == "" || p.base == "HEAD" {
		p.base = m.defaultCompareBase()
	}
	if p.target == "" {
		p.target = "WORKING"
	}
	return m.reloadCompare()
}

func (m *Model) reloadCompare() tea.Cmd {
	p := &m.compare
	p.loading = true
	p.seq++
	seq := p.seq
	base, target, repo := p.base, p.target, m.repo
	return func() tea.Msg {
		files, err := repo.DiffRangeFiles(base, target)
		return compareFilesMsg{dir: repo.Dir, seq: seq, base: base, target: target, files: files, err: err}
	}
}

func (m *Model) applyCompareFiles(msg compareFilesMsg) {
	if (msg.dir != "" && msg.dir != m.repo.Dir) || msg.seq != m.compare.seq {
		return
	}
	m.compare.loading = false
	m.compare.loaded = true
	if msg.err != nil {
		m.compare.errText = msg.err.Error()
		m.compare.files = nil
		return
	}
	m.compare.errText = ""
	m.compare.files = msg.files
}

func (m *Model) compareItems(w int) []item {
	p := &m.compare
	out := make([]item, 0, len(p.files))
	for _, f := range p.files {
		st := string(f.Status)
		stStyled := sYellow.Render(st)
		switch f.Status {
		case 'A':
			stStyled = sGreen.Render(st)
		case 'D':
			stStyled = sRed.Render(st)
		}
		name := oneLine(sanitizeText(f.Path))
		out = append(out, item{
			key:    f.Path,
			plain:  st + " " + name,
			styled: stStyled + " " + sText.Render(name),
		})
	}
	return out
}

func (m *Model) selCompareFile() (git.ChangedFile, bool) {
	for _, f := range m.compare.files {
		if f.Path == m.compare.list.key {
			return f, true
		}
	}
	return git.ChangedFile{}, false
}

func (m *Model) applyCompareRef(isTarget bool, ref string) tea.Cmd {
	if ref == "" {
		return nil
	}
	if isTarget {
		m.compare.target = ref
	} else {
		m.compare.base = ref
	}
	m.compare.loaded = false
	return m.reloadCompare()
}

func (m *Model) pickCompareRef(isTarget bool) {
	var entries []paletteEntry
	seen := map[string]bool{}
	add := func(cat, ref string) {
		if ref == "" || seen[ref] {
			return
		}
		seen[ref] = true
		entries = append(entries, paletteEntry{
			category: cat,
			label:    oneLine(sanitizeText(ref)),
			fn:       func() tea.Cmd { return m.applyCompareRef(isTarget, ref) },
		})
	}
	if isTarget {
		add("Special", "WORKING")
	}
	add("Special", "HEAD")
	if len(m.commits.commits) > 1 {
		add("Special", "HEAD~1")
	}
	for _, b := range m.branches.all {
		if strings.HasSuffix(b.Name, "/HEAD") {
			continue
		}
		cat := "Local"
		if b.Remote {
			cat = "Remote"
		}
		add(cat, b.Name)
	}
	for _, t := range m.tags {
		add("Tag", t.Name)
	}
	title := "Compare: Pick Base Ref"
	cur := m.compare.base
	if isTarget {
		title = "Compare: Pick Target Ref"
		cur = m.compare.target
	}
	entries = append(entries, paletteEntry{
		category: "Custom",
		label:    "+ Enter custom ref/commit...",
		key:      "e",
		fn: func() tea.Cmd {
			m.popup = newInput(title, cur, func(ref string) tea.Cmd {
				return m.applyCompareRef(isTarget, ref)
			})
			return nil
		},
	})
	in := textinput.New()
	in.Prompt = ""
	in.Placeholder = "Filter refs or enter commit..."
	in.Cursor.SetMode(cursor.CursorStatic)
	in.Focus()
	m.popup = &popup{
		kind:     pkPalette,
		title:    title,
		in:       in,
		palette:  entries,
		filtered: entries,
	}
}

func (m *Model) compareKey(k string) (tea.Cmd, bool) {
	p := &m.compare
	if p.list.navKey(k, m.items(pCompare, 40), 10) {
		return nil, true
	}
	switch k {
	case "b":
		m.pickCompareRef(false)
		return nil, true
	case "t":
		m.pickCompareRef(true)
		return nil, true
	case "s":
		if p.target == "WORKING" {
			p.target = p.base
			p.base = "HEAD"
		} else {
			p.base, p.target = p.target, p.base
		}
		p.loaded = false
		return m.reloadCompare(), true
	case "enter":
		if _, ok := m.selCompareFile(); ok {
			m.mainFocus = true
		}
		return nil, true
	case "R":
		p.loaded = false
		return m.reloadCompare(), true
	}
	return nil, false
}

func (m *Model) wantCompare() want {
	p := &m.compare
	cf, ok := m.selCompareFile()
	if !ok {
		msg := fmt.Sprintf("Comparing %s -> %s\nNo modified files.", p.base, p.target)
		if p.errText != "" {
			msg = p.errText
		}
		return want{ident: fmt.Sprintf("cmp:%s:%s:empty", p.base, p.target), title: "Compare", secs: []section{{quiet: true, text: msg}}}
	}
	base, target, path, repo := p.base, p.target, cf.Path, m.repo
	ident := fmt.Sprintf("cmp:%s:%s:%s", base, target, path)
	ver := fmt.Sprintf("%d:%v", m.gen, ui.NoColor())
	return want{
		ident: ident,
		ver:   ver,
		title: fmt.Sprintf("%s (%s ⇄ %s)", path, base, target),
		load: func() []section {
			d, err := repo.DiffRangeFile(base, target, path)
			if err != nil {
				return []section{{text: err.Error()}}
			}
			if strings.TrimSpace(d) == "" {
				return []section{{quiet: true, text: "No diff content (binary or mode change)."}}
			}
			return []section{{diff: true, path: path, text: d}}
		},
	}
}
