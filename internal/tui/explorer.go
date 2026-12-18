package tui

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/alecthomas/chroma/v2/lexers"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Decsr/decsr-tui/internal/ui"
)

type expNode struct {
	name, path string
	isDir      bool
	kids       []*expNode
}

type explorerPanel struct {
	dir        string
	root       *expNode
	loaded     bool
	loading    bool
	showHidden bool
	collapsed  map[string]bool
	list       list
	jumpPath   string
	jumpLine   int
}

type explorerMsg struct {
	dir  string
	root *expNode
}

func newExplorerPanel() explorerPanel {
	return explorerPanel{collapsed: map[string]bool{}}
}

func (m *Model) ensureExplorer() tea.Cmd {
	p := &m.explorer
	if (p.loaded && p.dir == m.repo.Dir) || p.loading {
		return nil
	}
	p.loading = true
	dir, showHidden := m.repo.Dir, p.showHidden
	return func() tea.Msg {
		return explorerMsg{dir: dir, root: scanWorkfolder(dir, showHidden, 4000)}
	}
}

func (m *Model) applyExplorer(msg explorerMsg) {
	if msg.dir != m.repo.Dir {
		return
	}
	m.explorer.loading = false
	m.explorer.loaded = true
	m.explorer.dir = msg.dir
	m.explorer.root = msg.root
	if m.explorer.jumpPath != "" {
		m.explorer.list.key = m.explorer.jumpPath
	}
}

func scanWorkfolder(rootDir string, showHidden bool, maxEntries int) *expNode {
	root := &expNode{isDir: true}
	count := 0
	var walk func(parent *expNode, absDir, relDir string)
	walk = func(parent *expNode, absDir, relDir string) {
		if count >= maxEntries {
			return
		}
		ents, err := os.ReadDir(absDir)
		if err != nil {
			return
		}
		sort.Slice(ents, func(i, j int) bool {
			di, dj := ents[i].IsDir(), ents[j].IsDir()
			if di != dj {
				return di
			}
			return ents[i].Name() < ents[j].Name()
		})
		for _, ent := range ents {
			if count >= maxEntries {
				break
			}
			name := ent.Name()
			if name == ".git" {
				continue
			}
			if !showHidden && strings.HasPrefix(name, ".") {
				continue
			}
			rel := name
			if relDir != "" {
				rel = relDir + "/" + name
			}
			node := &expNode{name: name, path: rel, isDir: ent.IsDir()}
			parent.kids = append(parent.kids, node)
			count++
			if ent.IsDir() {
				walk(node, filepath.Join(absDir, name), rel)
			}
		}
	}
	walk(root, rootDir, "")
	return root
}

func (m *Model) explorerStatusMap() map[string]byte {
	badges := map[string]byte{}
	for _, f := range m.files.files {
		switch {
		case f.Untracked:
			badges[f.Path] = '?'
		case f.Conflicted:
			badges[f.Path] = '!'
		case f.Unstaged != ' ':
			badges[f.Path] = f.Unstaged
		case f.Staged != ' ':
			badges[f.Path] = f.Staged
		}
	}
	return badges
}

func (m *Model) explorerItems(w int) []item {
	p := &m.explorer
	if p.root == nil {
		return nil
	}
	if p.collapsed == nil {
		p.collapsed = map[string]bool{}
	}
	badges := m.explorerStatusMap()
	filtering := p.list.filter != ""
	var out []item
	var walk func(n *expNode, depth int)
	walk = func(n *expNode, depth int) {
		for _, k := range n.kids {
			ind := strings.Repeat("  ", depth)
			name := oneLine(sanitizeText(k.name))
			if k.isDir {
				if filtering {
					walk(k, 0)
					continue
				}
				mark := "▾ "
				if p.collapsed[k.path] {
					mark = "▸ "
				}
				styled := ind + sBlue.Render(mark+name+"/")
				out = append(out, item{key: "/" + k.path, plain: ind + mark + name + "/", styled: styled})
				if !p.collapsed[k.path] {
					walk(k, depth+1)
				}
				continue
			}
			displayName := name
			if filtering {
				displayName = oneLine(sanitizeText(k.path))
			}
			right := ""
			nameStyled := sText.Render(displayName)
			if b, ok := badges[k.path]; ok {
				switch b {
				case 'M', 'A':
					right = sGreen.Render(string(b))
					nameStyled = sYellow.Render(name)
				case '?', '!':
					right = sRed.Render(string(b))
					nameStyled = sRed.Render(name)
				default:
					right = sYellow.Render(string(b))
				}
			}
			left := ind + "  " + nameStyled
			styled := left
			if right != "" && w > 4 {
				styled = splitRow(left, right, w)
			}
			out = append(out, item{key: k.path, plain: k.path, styled: styled})
		}
	}
	walk(p.root, 0)
	return out
}

func (m *Model) selExplorer() (path string, isDir, ok bool) {
	k := m.explorer.list.key
	if k == "" {
		return "", false, false
	}
	if strings.HasPrefix(k, "/") {
		return k[1:], true, true
	}
	return k, false, true
}

func (m *Model) explorerKey(k string) (tea.Cmd, bool) {
	p := &m.explorer
	its := m.items(pExplorer, 40)
	if p.list.navKey(k, its, 10) {
		p.jumpPath, p.jumpLine = "", 0
		return nil, true
	}
	path, isDir, ok := m.selExplorer()
	switch k {
	case ".":
		p.showHidden = !p.showHidden
		p.loaded = false
		return m.ensureExplorer(), true
	case "enter", " ":
		if !ok {
			return nil, true
		}
		if isDir {
			p.collapsed[path] = !p.collapsed[path]
			return nil, true
		}
		m.mainFocus = true
		return nil, true
	case "right", "l":
		if ok && isDir && p.collapsed[path] {
			delete(p.collapsed, path)
			return nil, true
		}
		m.mainFocus = true
		return nil, true
	case "left", "h":
		if ok && isDir && !p.collapsed[path] {
			p.collapsed[path] = true
			return nil, true
		}
		m.mainFocus = true
		return nil, true
	case "e":
		if ok && !isDir {
			return m.editorCmd(path), true
		}
		return nil, true
	case "R":
		p.loaded = false
		return m.ensureExplorer(), true
	}
	return nil, false
}

func (m *Model) wantExplorer() want {
	path, isDir, ok := m.selExplorer()
	if !ok {
		return want{ident: "exp:empty", title: "Explorer", secs: []section{{quiet: true, text: "Select a file from the Explorer sidebar to preview it."}}}
	}
	if isDir {
		return want{ident: "exp:dir:" + path, title: "Folder · " + path, secs: []section{{quiet: true, text: "Directory: " + path + "\nPress Enter or Space to expand/collapse."}}}
	}
	abs := filepath.Join(m.repo.Dir, filepath.FromSlash(path))
	ver := statSig(abs)
	line := 0
	ident := "exp:" + path
	if m.explorer.jumpPath == path && m.explorer.jumpLine > 0 {
		line = m.explorer.jumpLine
		ident = fmt.Sprintf("exp:%s:%d", path, line)
	}
	return want{
		ident: ident,
		ver:   ver,
		title: path,
		load: func() []section {
			return filePreviewSections(abs, path, line)
		},
	}
}

const maxPreviewBytes = 256 * 1024

func filePreviewSections(absPath, relPath string, highlightLine int) []section {
	b, err := os.ReadFile(absPath)
	if err != nil {
		return []section{{quiet: true, text: err.Error()}}
	}
	truncated := false
	if len(b) > maxPreviewBytes {
		b = b[:maxPreviewBytes]
		truncated = true
	}
	if bytes.IndexByte(b, 0) >= 0 {
		return []section{{quiet: true, text: fmt.Sprintf("Binary file (%d bytes)", len(b))}}
	}
	text := strings.ReplaceAll(string(b), "\r\n", "\n")
	rawLines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	if len(rawLines) > 1500 {
		rawLines = rawLines[:1500]
		truncated = true
	}

	hlLines := highlightSourceLines(relPath, rawLines)
	numW := len(fmt.Sprintf("%d", len(rawLines)))
	var sb strings.Builder
	for i, l := range hlLines {
		ln := i + 1
		if ln > 1 {
			sb.WriteByte('\n')
		}
		prefix := "  "
		numStyle := sDim
		if highlightLine > 0 && ln == highlightLine {
			prefix = lipgloss.NewStyle().Foreground(ui.Accent).Bold(true).Render("▶ ")
			numStyle = lipgloss.NewStyle().Foreground(ui.Accent).Bold(true)
		}
		sb.WriteString(prefix)
		sb.WriteString(numStyle.Render(fmt.Sprintf("%*d │ ", numW, ln)))
		sb.WriteString(l)
	}
	if truncated {
		sb.WriteString("\n" + sDim.Render("  … preview truncated (press e to open in $EDITOR)"))
	}
	return []section{{text: sb.String()}}
}

func highlightSourceLines(relPath string, rawLines []string) []string {
	lexer := lexers.Match(relPath)
	if lexer == nil {
		return rawLines
	}
	lexer = chroma.Coalesce(lexer)
	style := chromaStyle()
	formatter := formatters.Get("terminal16m")
	if formatter == nil {
		formatter = formatters.Fallback
	}
	out := make([]string, len(rawLines))
	for i, line := range rawLines {
		it, err := lexer.Tokenise(nil, line)
		if err != nil {
			out[i] = line
			continue
		}
		var buf strings.Builder
		if err := formatter.Format(&buf, style, it); err != nil {
			out[i] = line
			continue
		}
		out[i] = strings.TrimRight(buf.String(), "\r\n")
	}
	return out
}

// editorCmdAbs opens an arbitrary absolute path in $EDITOR cleanly.
func (m *Model) editorCmdAbs(absPath string) tea.Cmd {
	ed := defaultEditor()
	c := exec.Command(ed[0], append(ed[1:], absPath)...)
	c.Dir = m.repo.Dir
	return tea.ExecProcess(c, func(err error) tea.Msg { return editorDoneMsg{err} })
}
