package agy

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Decsr/decsr-tui/internal/agent"
)

const detailCap = 64 << 10

type transcriptRecord struct {
	StepIndex       int        `json:"step_index"`
	Source          string     `json:"source"`
	Type            string     `json:"type"`
	Status          string     `json:"status"`
	CreatedAt       string     `json:"created_at"`
	Model           string     `json:"model"`
	InputTokens     int64      `json:"input_tokens"`
	CacheReadTokens int64      `json:"cache_read_tokens"`
	OutputTokens    int64      `json:"output_tokens"`
	Thinking        string     `json:"thinking"`
	Content         string     `json:"content"`
	ToolCalls       []toolCall `json:"tool_calls"`
}

type toolCall struct {
	Name string                     `json:"name"`
	Args map[string]json.RawMessage `json:"args"`
}

// stream incrementally parses one agy transcript.jsonl file.
type stream struct {
	path   string
	offset int64
	cwd    string

	acts    []agent.Activity
	pending []int // indices in acts waiting for a GENERIC tool result
	usage   agent.Usage

	firstPrompt string
	model       string
	started     time.Time
	mtime       time.Time
}

func newStream(path, cwd string) *stream {
	return &stream{path: path, cwd: cwd}
}

// poll reads new complete lines; reports whether anything changed.
func (s *stream) poll() (bool, error) {
	f, err := os.Open(s.path)
	if err != nil {
		return false, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return false, err
	}
	changed := !st.ModTime().Equal(s.mtime)
	if st.Size() < s.offset { // truncated: start over
		*s = *newStream(s.path, s.cwd)
		changed = true
	}
	s.mtime = st.ModTime()
	if st.Size() == s.offset {
		return changed, nil
	}
	if _, err := f.Seek(s.offset, io.SeekStart); err != nil {
		return changed, err
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return changed, err
	}
	text := string(data)
	end := strings.LastIndexByte(text, '\n')
	if end < 0 {
		return changed, nil
	}
	s.offset += int64(end + 1)
	for _, line := range strings.Split(text[:end], "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			s.handle(line)
		}
	}
	return true, nil
}

func (s *stream) handle(line string) {
	var r transcriptRecord
	if json.Unmarshal([]byte(line), &r) != nil {
		return
	}
	at := parseTime(r.CreatedAt)
	if s.started.IsZero() && !at.IsZero() {
		s.started = at
	}
	if r.Model != "" {
		s.model = r.Model
	}

	switch r.Type {
	case "USER_INPUT":
		s.finalizeRunning()
		text := extractUserRequest(r.Content)
		if text == "" {
			return
		}
		if s.firstPrompt == "" {
			s.firstPrompt = text
		}
		s.acts = append(s.acts, agent.Activity{
			ID:     fmt.Sprintf("step-%d-user", r.StepIndex),
			Kind:   agent.KindUser,
			State:  agent.StateDone,
			Title:  truncate(firstLine(text), 80),
			Detail: capStr(text, detailCap),
			At:     at,
		})

	case "PLANNER_RESPONSE":
		if r.InputTokens > 0 || r.OutputTokens > 0 || r.CacheReadTokens > 0 {
			s.usage.Input += r.InputTokens
			s.usage.Output += r.OutputTokens
			s.usage.CacheRead += r.CacheReadTokens
			if ctx := r.InputTokens + r.CacheReadTokens; ctx > 0 {
				s.usage.Context = ctx
			}
		}
		if th := strings.TrimSpace(r.Thinking); th != "" {
			s.acts = append(s.acts, agent.Activity{
				ID:     fmt.Sprintf("step-%d-think", r.StepIndex),
				Kind:   agent.KindThinking,
				State:  agent.StateDone,
				Title:  truncate(firstLine(th), 80),
				Detail: capStr(th, detailCap),
				At:     at,
			})
		}
		if msg := strings.TrimSpace(r.Content); msg != "" {
			s.acts = append(s.acts, agent.Activity{
				ID:     fmt.Sprintf("step-%d-msg", r.StepIndex),
				Kind:   agent.KindMessage,
				State:  agent.StateDone,
				Title:  truncate(firstLine(msg), 80),
				Detail: capStr(msg, detailCap),
				At:     at,
			})
		}
		if len(r.ToolCalls) == 0 && strings.TrimSpace(r.Content) != "" {
			s.finalizeRunning()
		}
		for i, tc := range r.ToolCalls {
			act := s.toolActivity(r.StepIndex, i, tc, at)
			s.acts = append(s.acts, act)
			s.pending = append(s.pending, len(s.acts)-1)
		}

	case "SYSTEM_MESSAGE":
		if strings.Contains(r.Content, "was canceled") || strings.Contains(r.Content, "have been stopped") {
			s.finishOldestRunning(agent.StateFailed)
		} else if strings.Contains(r.Content, "finished with result") {
			s.finishOldestRunning(agent.StateDone)
		}

	case "GENERIC":
		if len(s.pending) > 0 {
			idx := s.pending[0]
			s.pending = s.pending[1:]
			a := &s.acts[idx]
			switch r.Status {
			case "ERROR", "CANCELED":
				a.State = agent.StateFailed
			case "RUNNING":
				// Background commands emit a single GENERIC RUNNING step; completion arrives
				// later as a SYSTEM_MESSAGE, so do not re-queue onto s.pending.
				a.State = agent.StateRunning
			default:
				a.State = agent.StateDone
			}
			if !at.IsZero() && !a.At.IsZero() && at.After(a.At) {
				a.Duration = at.Sub(a.At)
			}
			if out := cleanToolOutput(r.Content); out != "" {
				if a.Detail != "" {
					a.Detail += "\n\n"
				}
				a.OutAt = len(a.Detail)
				a.Detail = capStr(a.Detail+out, detailCap)
			}
		} else if r.Status == "ERROR" && strings.TrimSpace(r.Content) != "" {
			s.acts = append(s.acts, agent.Activity{
				ID:     fmt.Sprintf("step-%d-err", r.StepIndex),
				Kind:   agent.KindError,
				State:  agent.StateFailed,
				Title:  truncate(firstLine(r.Content), 80),
				Detail: capStr(r.Content, detailCap),
				At:     at,
			})
		}
	}
}

func (s *stream) finalizeRunning() bool {
	changed := false
	for i := range s.acts {
		if s.acts[i].State == agent.StateRunning {
			s.acts[i].State = agent.StateDone
			changed = true
		}
	}
	s.pending = nil
	return changed
}

func (s *stream) finishOldestRunning(state agent.State) {
	for i := range s.acts {
		if s.acts[i].State == agent.StateRunning {
			s.acts[i].State = state
			return
		}
	}
}

func (s *stream) toolActivity(step, idx int, tc toolCall, at time.Time) agent.Activity {
	a := agent.Activity{
		ID:    fmt.Sprintf("step-%d-tool-%d", step, idx),
		Kind:  agent.KindTool,
		State: agent.StateRunning,
		Tool:  tc.Name,
		Dir:   s.cwd,
		At:    at,
	}
	arg := func(k string) string { return unquoteArg(tc.Args[k]) }

	switch tc.Name {
	case "run_command":
		a.Kind = agent.KindCommand
		cmd := arg("CommandLine")
		summary := arg("toolSummary")
		if summary != "" {
			a.Title = truncate(summary, 80)
		} else {
			a.Title = truncate(firstLine(cmd), 80)
		}
		a.Detail = capStr(cmd, detailCap)

	case "read_file":
		a.Kind = agent.KindRead
		p := arg("Path")
		a.File = p
		a.Title = shortPath(p, s.cwd)
		a.Detail = p

	case "edit_file":
		a.Kind = agent.KindEdit
		p := arg("Path")
		a.File = p
		a.Title = shortPath(p, s.cwd)
		oldText, newText := parseEditArgs(tc.Args)
		a.OldText, a.NewText = oldText, newText
		a.Added, a.Removed = diffLines(oldText, newText)
		a.Detail = p

	case "write_file":
		a.Kind = agent.KindWrite
		p := arg("Path")
		content := arg("Content")
		a.File = p
		a.Title = shortPath(p, s.cwd)
		a.NewText = content
		a.Added = countLines(content)
		a.Detail = p

	case "search_web", "grep_search", "find_by_name":
		a.Kind = agent.KindSearch
		q := arg("query")
		if q == "" {
			q = arg("Query")
		}
		if q == "" {
			q = arg("Pattern")
		}
		a.Title = truncate(firstLine(q), 80)
		a.Detail = capStr(q, detailCap)

	case "invoke_subagent":
		a.Kind = agent.KindSubagent
		role := arg("Role")
		if role == "" {
			role = arg("TypeName")
		}
		prompt := arg("Prompt")
		a.Title = truncate(role, 80)
		a.Detail = capStr(prompt, detailCap)

	case "call_mcp_tool":
		srv := arg("ServerName")
		tn := arg("ToolName")
		a.Title = truncate(srv+"/"+tn, 80)
		a.Detail = capStr(arg("Arguments"), detailCap)

	default:
		a.Title = tc.Name
		if len(tc.Args) > 0 {
			if b, err := json.Marshal(tc.Args); err == nil {
				a.Detail = capStr(string(b), detailCap)
			}
		}
	}
	return a
}

// unquoteArg unwraps agy's JSON-encoded tool_call argument values (which may be
// double-encoded JSON strings, plain strings, numbers, booleans, or objects).
func unquoteArg(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		// Unwrap once more if the string itself is a JSON-encoded string.
		var inner string
		if json.Unmarshal([]byte(s), &inner) == nil {
			return inner
		}
		return s
	}
	return strings.TrimSpace(string(raw))
}

type editPair struct {
	Target      string `json:"Target"`
	Replacement string `json:"Replacement"`
}

func parseEditArgs(args map[string]json.RawMessage) (oldText, newText string) {
	if raw := args["Edits"]; len(raw) > 0 {
		var pairs []editPair
		if json.Unmarshal(raw, &pairs) != nil {
			var s string
			if json.Unmarshal(raw, &s) == nil {
				_ = json.Unmarshal([]byte(s), &pairs)
			}
		}
		if len(pairs) > 0 {
			var olds, news []string
			for _, p := range pairs {
				olds = append(olds, p.Target)
				news = append(news, p.Replacement)
			}
			return strings.Join(olds, "\n"), strings.Join(news, "\n")
		}
	}
	return unquoteArg(args["Target"]), unquoteArg(args["Replacement"])
}

func extractUserRequest(content string) string {
	const openTag = "<USER_REQUEST>"
	const closeTag = "</USER_REQUEST>"
	if i := strings.Index(content, openTag); i >= 0 {
		rest := content[i+len(openTag):]
		if j := strings.Index(rest, closeTag); j >= 0 {
			return strings.TrimSpace(rest[:j])
		}
		return strings.TrimSpace(rest)
	}
	return strings.TrimSpace(content)
}

func cleanToolOutput(content string) string {
	lines := strings.Split(strings.TrimSpace(content), "\n")
	start := 0
	for start < len(lines) && (strings.HasPrefix(lines[start], "Created At:") || strings.HasPrefix(lines[start], "Completed At:")) {
		start++
	}
	return strings.TrimSpace(strings.Join(lines[start:], "\n"))
}

func shortPath(p, cwd string) string {
	if p == "" {
		return ""
	}
	if cwd != "" {
		if rel, err := filepath.Rel(cwd, p); err == nil && !strings.HasPrefix(rel, "..") {
			return filepath.ToSlash(rel)
		}
	}
	return filepath.Base(p)
}

func countLines(s string) int {
	if s == "" {
		return 0
	}
	return strings.Count(s, "\n") + 1
}

func diffLines(oldText, newText string) (added, removed int) {
	if oldText == "" && newText == "" {
		return 0, 0
	}
	return countLines(newText), countLines(oldText)
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return s
}

func truncate(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max-1]) + "…"
}

func capStr(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "\n…(truncated)"
}
