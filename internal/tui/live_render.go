package tui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/Decsr/decsr-tui/internal/agent"
	"github.com/Decsr/decsr-tui/internal/ui"
)

// ── Running line ─────────────────────────────────────────────────────────────

// tokCompact is a token count as "512", "2.1k", "182k" or "1.2M".
func tokCompact(n int) string {
	switch {
	case n >= 999_500:
		return strings.TrimSuffix(fmt.Sprintf("%.1f", float64(n)/1e6), ".0") + "M"
	case n >= 10_000:
		return fmt.Sprintf("%dk", (n+500)/1000)
	case n >= 1000:
		return strings.TrimSuffix(fmt.Sprintf("%.1f", float64(n)/1000), ".0") + "k"
	}
	return fmt.Sprintf("%d", n)
}

// liveRun is what the running line shows about one agent session.
type liveRun struct {
	State   agent.State
	Runner  string
	Model   string
	Effort  string
	Started time.Time
	Ended   time.Time // zero while running
	Usage   agent.Usage
	// Estimated marks the counts as "~": the last turn of a running node is still open.
	Estimated bool
}

// runningLine is "⠋ claude · opus-5-5 · effort medium · 1m 12s · ↑ 182k
// (164k cached) ↓ 2.1k". The spinner shows while the session runs; a finished
// one shows ✓ or ✗ and its final duration.
func runningLine(r liveRun, spin string, now time.Time) string {
	dim := lipgloss.NewStyle().Foreground(ui.Muted)
	text := lipgloss.NewStyle().Foreground(ui.Text)
	var glyph string
	end := r.Ended
	switch r.State {
	case agent.StateRunning:
		if spin == "" {
			spin = "▖"
		}
		glyph = lipgloss.NewStyle().Foreground(ui.Accent).Render(spin)
		end = now
	case agent.StateDone:
		glyph = lipgloss.NewStyle().Foreground(ui.OK).Render("✓")
	case agent.StateFailed:
		glyph = lipgloss.NewStyle().Foreground(ui.Fail).Render("✗")
	default:
		glyph = dim.Render("·")
	}
	parts := []string{}
	if r.Runner != "" {
		parts = append(parts, text.Render(r.Runner))
	}
	model := r.Model
	if i := strings.LastIndex(model, "/"); i >= 0 {
		model = model[i+1:]
	}
	if model == "" {
		model = "(default)"
	}
	parts = append(parts, text.Render(model))
	if r.Effort != "" {
		parts = append(parts, dim.Render("effort "+r.Effort))
	}
	if !r.Started.IsZero() && !end.IsZero() && !end.Before(r.Started) {
		parts = append(parts, text.Render(feedDuration(end.Sub(r.Started))))
	}
	if u := r.Usage; promptTokens(u) > 0 || u.Output > 0 {
		est := ""
		if r.Estimated {
			est = "~"
		}
		tok := "↑ " + est + tokCompact(promptTokens(u))
		if u.CacheRead > 0 {
			tok += " (" + est + tokCompact(int(u.CacheRead)) + " cached)"
		}
		tok += " ↓ " + est + tokCompact(int(u.Output))
		parts = append(parts, dim.Render(tok))
	}
	return glyph + " " + strings.Join(parts, dim.Render(" · "))
}

// ── Changed files of a running session ───────────────────────────────────────

type liveFile struct {
	path           string
	added, removed int
}

// liveFiles is the files the session edited so far, summed from its
// activities, the newest first.
func liveFiles(acts []agent.Activity) []liveFile {
	idx := map[string]int{}
	last := map[string]int{}
	var out []liveFile
	for i, a := range acts {
		if (a.Kind != agent.KindEdit && a.Kind != agent.KindWrite) || a.State == agent.StateFailed {
			continue
		}
		p := a.File
		if p == "" {
			p = a.Title
		}
		p = oneLine(sanitizeText(p))
		if p == "" || p == "patch" {
			continue
		}
		j, ok := idx[p]
		if !ok {
			j = len(out)
			idx[p] = j
			out = append(out, liveFile{path: p})
		}
		out[j].added += a.Added
		out[j].removed += a.Removed
		last[p] = i
	}
	sort.SliceStable(out, func(a, b int) bool { return last[out[a].path] > last[out[b].path] })
	return out
}

// liveItem is one entry of the live timeline: a line of text or a step.
type liveItem struct {
	text string
	act  *agent.Activity
}

// liveTimeline is the session's activities in order: a message is a text item,
// everything else a step.
func liveTimeline(acts []agent.Activity) []liveItem {
	var out []liveItem
	for i := range acts {
		a := &acts[i]
		if a.Kind != agent.KindMessage {
			out = append(out, liveItem{act: a})
			continue
		}
		t := a.Detail
		if strings.TrimSpace(t) == "" {
			t = a.Title
		}
		if t = strings.TrimSpace(sanitizeText(t)); t != "" {
			out = append(out, liveItem{text: t})
		}
	}
	return out
}

// liveSteps is the newest rows of the timeline of acts, the newest at the
// bottom: text wrapped to w cells and one line per step. A thinking step shows
// as "thinking…" only. The step in progress, when it is last, shows spin.
func liveSteps(acts []agent.Activity, w, rows int, spin string, now time.Time) []string {
	dim := lipgloss.NewStyle().Foreground(ui.Muted)
	text := lipgloss.NewStyle().Foreground(ui.Text)
	items := liveTimeline(acts)
	if len(items) > rows {
		items = items[len(items)-rows:]
	}
	var out []string
	for _, it := range items {
		switch {
		case it.act == nil:
			for _, l := range strings.Split(ansi.Wrap(it.text, max(w, 1), ""), "\n") {
				out = append(out, text.Render(l))
			}
		case it.act.Kind == agent.KindThinking:
			out = append(out, dim.Render(actGlyph(it.act.Kind)+" thinking…"))
		default:
			out = append(out, activityLine(*it.act, now, w))
		}
	}
	if len(out) > rows {
		out = out[len(out)-rows:]
	}
	if len(items) == 0 {
		out = append(out, dim.Render("waiting for the first output…"))
	} else if a := items[len(items)-1].act; a != nil && a.State == agent.StateRunning && spin != "" && len(out) > 0 {
		last := len(out) - 1
		out[last] = strings.Replace(out[last], actGlyph(a.Kind), lipgloss.NewStyle().Foreground(ui.Accent).Render(spin), 1)
	}
	for len(out) < rows {
		out = append(out, "")
	}
	return out[:max(rows, 0)]
}

// ctxRow is "ctx 18k / 200k ███░░░ 9%  ·  ~$0.42 est.": the context meter
// (only when the window of the model is known) and the estimated cost (only
// when a price is known). "" when there is neither.
func (m *Model) ctxRow(n wnode, w int) string {
	var parts []string
	if ctx := n.usage.Context; ctx > 0 {
		lim := ctxLimit(n.model, ctx)
		s := "ctx " + tokCompact(int(ctx))
		if lim > 0 {
			s += " / " + tokCompact(int(lim))
			mw := min(max(w-ansi.StringWidth(s)-24, 6), 14)
			parts = append(parts, sDim.Render(s)+" "+ui.Meter(float64(ctx)/float64(lim), mw))
		} else {
			parts = append(parts, sDim.Render(s))
		}
	}
	if usd, ok := nodeCost(m.cfg, n); ok && usd > 0 {
		parts = append(parts, sDim.Render("~"+usdLabel(usd)+" est."))
	}
	return strings.Join(parts, sDim.Render("  ·  "))
}

// runLine is the running line of a node cut to w cells.
func (m *Model) runLine(n wnode, w int) string {
	st := agent.StateRunning
	switch n.state {
	case "done", "idle":
		st = agent.StateDone
	case "failed":
		st = agent.StateFailed
	}
	r := liveRun{State: st, Runner: n.runner, Model: n.model, Started: n.started, Usage: n.usage, Estimated: n.running()}
	if !n.running() {
		r.Ended = n.last
	}
	return ansi.Truncate(runningLine(r, m.spinFrame(), m.now()), max(w, 1), "…")
}

// nodeSteps is the timeline of a node, rows lines of w cells: text and steps
// in order, the newest at the bottom. A thinking step shows "thinking…", with
// the pixel spinner while it is the last thing a running node does. Only the
// newest items that fill rows lines are drawn.
func (m *Model) nodeSteps(n wnode, w, rows int) []string {
	now, spin := m.now(), m.spinFrame()
	dm := lipgloss.NewStyle().Foreground(ui.Muted)
	txt := lipgloss.NewStyle().Foreground(ui.Text)
	items := liveTimeline(n.acts)
	if len(items) == 0 {
		return exact([]string{dm.Render("waiting for the first output…")}, w, rows)
	}
	var lines []string // the newest lines, in order
	accent := lipgloss.NewStyle().Foreground(ui.Accent)
	for i := len(items) - 1; i >= 0 && len(lines) < rows; i-- {
		it := items[i]
		last := i == len(items)-1
		var part []string
		switch {
		case it.act == nil:
			for _, l := range strings.Split(ansi.Wrap(it.text, max(w-2, 1), ""), "\n") {
				part = append(part, "  "+txt.Render(l))
			}
		case it.act.Kind == agent.KindThinking:
			g := actGlyph(it.act.Kind)
			if last && n.running() {
				g = accent.Render(spin)
				part = append(part, "  "+g+dm.Render(" thinking…"))
			} else {
				part = append(part, "  "+dm.Render(g+" thinking…"))
			}
		default:
			l := activityLine(*it.act, now, max(w-2, 3))
			if it.act.State == agent.StateRunning {
				l = strings.Replace(l, actGlyph(it.act.Kind), accent.Render(spin), 1)
			}
			part = append(part, "  "+l)
		}
		lines = append(part, lines...)
	}
	return exact(lines[max(len(lines)-rows, 0):], w, rows)
}
