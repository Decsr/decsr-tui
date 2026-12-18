package tui

import (
	"bytes"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/Decsr/decsr-tui/internal/ui"
)

type linkOpenMsg struct {
	target string
	err    error
}

var (
	openWebURL       = defaultOpenWebURL
	openPathExternal = defaultOpenPathExternal
)

var preferredBrowsers = []string{
	"opera",
	"vivaldi",
	"brave-browser",
	"brave",
	"google-chrome",
	"firefox",
	"chromium",
	"chromium-browser",
	"microsoft-edge",
}

type runeCell struct {
	line     int
	startCol int
	endCol   int
}

type linkSpan struct {
	start int
	end   int
	url   string
}

var bareURLPrefixRe = regexp.MustCompile(`(?:https?|file)://`)

// mainLinkAt returns the URL or file URI at terminal screen coordinates (x, y)
// inside the main preview pane r (where y is body-relative, i.e., mouse.Y - 1).
func (m *Model) mainLinkAt(r rect, x, y int) (string, bool) {
	if m.modal() {
		return "", false
	}
	iw := max(r.w-4, 1)
	ih := max(r.h-2, 1)
	bodyY := y - r.y - 1
	col := x - r.x - 2
	if bodyY < 0 || bodyY >= ih || col < 0 || col >= iw {
		return "", false
	}
	lines, scrolls := m.mainLines(iw, ih)
	lineIdx := bodyY
	if scrolls {
		lineIdx += ui.PanelWindow(m.main.scroll, len(lines), ih)
	}
	return linkAt(lines, lineIdx, col, iw)
}

func isParaBreak(plain string) bool {
	trimmed := strings.TrimSpace(plain)
	if trimmed == "" {
		return true
	}
	return strings.Trim(trimmed, "─━═┌┐└┘├┤┬┴┼│") == ""
}

func firstWordWidth(s string) int {
	for i, r := range s {
		if unicode.IsSpace(r) {
			return ansi.StringWidth(s[:i])
		}
	}
	return ansi.StringWidth(s)
}

func linkAt(lines []string, lineIdx, col, iw int) (string, bool) {
	if lineIdx < 0 || lineIdx >= len(lines) || col < 0 {
		return "", false
	}
	startLine := lineIdx
	for startLine > 0 && lineIdx-startLine < 8 {
		if isParaBreak(ansi.Strip(lines[startLine-1])) {
			break
		}
		startLine--
	}
	endLine := lineIdx
	for endLine+1 < len(lines) && endLine-lineIdx < 8 {
		if isParaBreak(ansi.Strip(lines[endLine+1])) {
			break
		}
		endLine++
	}
	if isParaBreak(ansi.Strip(lines[lineIdx])) {
		return "", false
	}

	plainLines := make([]string, endLine-startLine+1)
	for i := range plainLines {
		plainLines[i] = ansi.Strip(lines[startLine+i])
	}

	var joined strings.Builder
	var cells []runeCell
	appendStr := func(ln int, s string, colOffset int) {
		c := colOffset
		for _, r := range s {
			w := ansi.StringWidth(string(r))
			joined.WriteRune(r)
			cells = append(cells, runeCell{line: ln, startCol: c, endCol: c + max(w, 1)})
			c += w
		}
	}

	for i, pl := range plainLines {
		ln := startLine + i
		if i == 0 {
			appendStr(ln, pl, 0)
			continue
		}
		prev := strings.TrimRight(plainLines[i-1], " ")
		leadSpaces := len(pl) - len(strings.TrimLeft(pl, " "))
		trimmedNext := pl[leadSpaces:]
		prevW := ansi.StringWidth(prev)
		hardWrap := iw > 1 && prevW >= iw-1
		hyphenWrap := iw > 1 && strings.HasSuffix(prev, "-") && prevW+firstWordWidth(trimmedNext) > iw
		if hardWrap || hyphenWrap {
			appendStr(ln, trimmedNext, leadSpaces)
		} else {
			joined.WriteByte(' ')
			cells = append(cells, runeCell{line: ln, startCol: -1, endCol: -1})
			appendStr(ln, pl, 0)
		}
	}

	text := joined.String()
	spans := findLinkSpans(text)
	if len(spans) == 0 {
		return "", false
	}

	// Map byte offsets in text to rune indices in cells.
	runeOfByte := make([]int, len(text)+1)
	ri := 0
	for bi := range text {
		runeOfByte[bi] = ri
		ri++
	}
	runeOfByte[len(text)] = ri

	for _, sp := range spans {
		rStart := runeOfByte[sp.start]
		rEnd := runeOfByte[sp.end]
		for i := rStart; i < rEnd && i < len(cells); i++ {
			c := cells[i]
			if c.line == lineIdx && col >= c.startCol && col < c.endCol {
				return sp.url, true
			}
		}
	}
	return "", false
}

func findLinkSpans(text string) []linkSpan {
	var spans []linkSpan
	// 1. Markdown links [label](url) with supported schemes and balanced parens.
	for i := 0; i < len(text); {
		if text[i] != '[' {
			i++
			continue
		}
		closeBracket := strings.IndexByte(text[i+1:], ']')
		if closeBracket < 0 {
			break
		}
		rbIdx := i + 1 + closeBracket
		if rbIdx+1 >= len(text) || text[rbIdx+1] != '(' {
			i++
			continue
		}
		// Reject nested '[' inside label that starts another bracketed link.
		if lastOpen := strings.LastIndexByte(text[i+1:rbIdx], '['); lastOpen >= 0 {
			i = i + 1 + lastOpen
			continue
		}
		urlStart := rbIdx + 2
		depth := 1
		j := urlStart
		valid := true
		for j < len(text) && depth > 0 {
			ch := text[j]
			if ch == '\n' || ch == '\r' || ch == ' ' || ch == '\t' {
				valid = false
				break
			}
			switch ch {
			case '(':
				depth++
			case ')':
				depth--
				if depth == 0 {
					j--
					goto doneParen
				}
			}
			j++
		}
	doneParen:
		if valid && depth == 0 {
			urlEnd := j + 1
			rawURL := text[urlStart:urlEnd]
			if hasSupportedScheme(rawURL) {
				spans = append(spans, linkSpan{start: i, end: urlEnd + 1, url: rawURL})
				i = urlEnd + 1
				continue
			}
		}
		i++
	}

	// 2. Bare URLs outside existing markdown spans.
	locs := bareURLPrefixRe.FindAllStringIndex(text, -1)
	for _, loc := range locs {
		start := loc[0]
		if insideSpan(spans, start) {
			continue
		}
		end := start
		for end < len(text) {
			r, size := utf8.DecodeRuneInString(text[end:])
			if unicode.IsSpace(r) || strings.ContainsRune("`<>'\"", r) {
				break
			}
			end += size
		}
		raw := trimTrailingURLPunct(text[start:end])
		if len(raw) <= len("http://") {
			continue
		}
		spans = append(spans, linkSpan{start: start, end: start + len(raw), url: raw})
	}
	return spans
}

func insideSpan(spans []linkSpan, pos int) bool {
	for _, sp := range spans {
		if pos >= sp.start && pos < sp.end {
			return true
		}
	}
	return false
}

func hasSupportedScheme(raw string) bool {
	return strings.HasPrefix(raw, "https://") || strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "file://")
}

func trimTrailingURLPunct(s string) string {
	for len(s) > 0 {
		last := s[len(s)-1]
		switch last {
		case '.', ',', ';', ':', '!', '?', ']', '}':
			s = s[:len(s)-1]
		case ')':
			if strings.Count(s, "(") < strings.Count(s, ")") {
				s = s[:len(s)-1]
			} else {
				return s
			}
		default:
			return s
		}
	}
	return s
}

// parseFileLink parses a file:// URI and optional #L123 / #L123-L145 fragment or :123 suffix.
func parseFileLink(raw string) (absPath string, line int, ok bool) {
	if !strings.HasPrefix(raw, "file://") {
		return "", 0, false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "file" {
		return "", 0, false
	}
	p := u.Path
	// file://C:/dir puts the drive letter in Host.
	if len(u.Host) == 2 && u.Host[1] == ':' {
		p = u.Host + p
	} else if u.Host != "" && !strings.EqualFold(u.Host, "localhost") {
		return "", 0, false
	}
	if len(p) >= 3 && p[0] == '/' && p[2] == ':' {
		p = p[1:]
	}
	if p == "" {
		return "", 0, false
	}

	line = parseFragLine(u.Fragment)
	if line == 0 {
		if idx := strings.LastIndexByte(p, ':'); idx > 1 {
			if n, err := strconv.Atoi(p[idx+1:]); err == nil && n > 0 {
				line = n
				p = p[:idx]
			}
		}
	}
	return filepath.FromSlash(p), line, true
}

func parseFragLine(frag string) int {
	frag = strings.TrimSpace(frag)
	if frag == "" {
		return 0
	}
	if strings.HasPrefix(frag, "L") || strings.HasPrefix(frag, "l") {
		frag = frag[1:]
	}
	if dash := strings.IndexByte(frag, '-'); dash >= 0 {
		frag = frag[:dash]
	}
	n, err := strconv.Atoi(frag)
	if err != nil || n <= 0 {
		return 0
	}
	return n
}

func isExternalFileExt(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".html", ".htm", ".pdf", ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".mp4", ".mov", ".zip":
		return true
	}
	return false
}

func (m *Model) openLink(target string) tea.Cmd {
	if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") {
		u, err := url.Parse(target)
		if err != nil || u.Host == "" {
			m.say(ui.ResultError, "Invalid URL")
			return nil
		}
		return func() tea.Msg {
			return linkOpenMsg{target: target, err: openWebURL(target)}
		}
	}

	if strings.HasPrefix(target, "file://") {
		abs, line, ok := parseFileLink(target)
		if !ok {
			m.say(ui.ResultError, "Invalid file link")
			return nil
		}
		st, err := os.Stat(abs)
		if err != nil {
			m.say(ui.ResultError, "File not found: "+tailPath(filepath.ToSlash(abs), 40))
			return nil
		}
		ext := strings.ToLower(filepath.Ext(abs))
		if ext == ".html" || ext == ".htm" {
			return func() tea.Msg {
				return linkOpenMsg{target: target, err: openWebURL(target)}
			}
		}
		if !st.IsDir() && !isExternalFileExt(abs) {
			if rel, inRepo := repoPath(abs, "", m.repo.Dir); inRepo {
				m.activity = actExplorer
				m.sidebarOpen = true
				m.mainFocus = true
				m.userMoved = true
				if m.explorer.collapsed == nil {
					m.explorer.collapsed = map[string]bool{}
				}
				parts := strings.Split(rel, "/")
				for i := 1; i < len(parts); i++ {
					delete(m.explorer.collapsed, strings.Join(parts[:i], "/"))
				}
				m.explorer.list.key = rel
				m.explorer.jumpPath = rel
				m.explorer.jumpLine = line
				if m.explorer.loaded {
					found := false
					for _, it := range m.explorerItems(40) {
						if it.key == rel {
							found = true
							break
						}
					}
					if !found {
						m.explorer.loaded = false
					}
				}
				msg := "Opened " + rel
				if line > 0 {
					msg = fmt.Sprintf("Opened %s:%d", rel, line)
				}
				m.say(ui.ResultInfo, msg)
				return m.ensureExplorer()
			}
		}
		return func() tea.Msg {
			return linkOpenMsg{target: abs, err: openPathExternal(abs)}
		}
	}

	return nil
}

// matchBrowserCmdline returns a preferred browser binary name from /proc/<pid>/cmdline args,
// ignoring headless or helper subprocesses.
func matchBrowserCmdline(args []string) string {
	if len(args) == 0 || args[0] == "" {
		return ""
	}
	for _, a := range args[1:] {
		if a == "--headless" || strings.HasPrefix(a, "--type=") {
			return ""
		}
	}
	joined := strings.ToLower(strings.Join(args, " "))
	base := strings.ToLower(filepath.Base(args[0]))
	for _, b := range preferredBrowsers {
		if base == b || strings.HasPrefix(base, b+"-") || strings.Contains(joined, "/"+b+"/") || strings.Contains(joined, "/"+b) {
			return b
		}
	}
	return ""
}

func runningBrowser() string {
	if runtime.GOOS != "linux" {
		return ""
	}
	ents, err := os.ReadDir("/proc")
	if err != nil {
		return ""
	}
	running := map[string]bool{}
	for _, ent := range ents {
		name := ent.Name()
		if !ent.IsDir() || name == "" || name[0] < '0' || name[0] > '9' {
			continue
		}
		raw, err := os.ReadFile(filepath.Join("/proc", name, "cmdline"))
		if err != nil || len(raw) == 0 {
			continue
		}
		parts := bytes.Split(raw, []byte{0})
		args := make([]string, 0, len(parts))
		for _, p := range parts {
			if len(p) > 0 {
				args = append(args, string(p))
			}
		}
		if b := matchBrowserCmdline(args); b != "" {
			running[b] = true
		}
	}
	for _, b := range preferredBrowsers {
		if running[b] {
			if _, err := exec.LookPath(b); err == nil {
				return b
			}
		}
	}
	return ""
}

func defaultOpenWebURL(rawURL string) error {
	switch runtime.GOOS {
	case "darwin":
		return startDetached("open", rawURL)
	case "windows":
		return startDetached("rundll32", "url.dll,FileProtocolHandler", rawURL)
	default:
		if b := strings.Fields(os.Getenv("BROWSER")); len(b) > 0 {
			return startDetached(b[0], append(b[1:], rawURL)...)
		}
		if b := runningBrowser(); b != "" {
			return startDetached(b, rawURL)
		}
		return startDetached("xdg-open", rawURL)
	}
}

func defaultOpenPathExternal(path string) error {
	switch runtime.GOOS {
	case "darwin":
		return startDetached("open", path)
	case "windows":
		return startDetached("rundll32", "url.dll,FileProtocolHandler", path)
	default:
		return startDetached("xdg-open", path)
	}
}

func startDetached(bin string, args ...string) error {
	cmd := exec.Command(bin, args...)
	cmd.Stdin = nil
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
