package tui

import (
	"github.com/atotto/clipboard"

	"github.com/Decsr/decsr-tui/internal/ui"
)

var writeClipboard = clipboard.WriteAll

func (m *Model) copyTarget() (label, value string, ok bool) {
	switch m.sidebarPanel() {
	case pExplorer:
		if path, _, ok := m.selExplorer(); ok && path != "" {
			return "path", path, true
		}
	case pSearch:
		if h, ok := m.selSearchHit(); ok {
			return "path", h.Path, true
		}
	case pCompare:
		if cf, ok := m.selCompareFile(); ok {
			return "path", cf.Path, true
		}
	case pPlugins:
		if meta, ok := m.plugins.meta[m.plugins.list.key]; ok && !meta.isHeader && meta.idx >= 0 {
			switch meta.sec {
			case pSecSkills:
				if meta.idx < len(m.plugins.snap.Skills) {
					return "path", m.plugins.snap.Skills[meta.idx].Path, true
				}
			case pSecPlugins:
				if meta.idx < len(m.plugins.snap.Plugins) {
					return "plugin", m.plugins.snap.Plugins[meta.idx].Name, true
				}
			case pSecMCP:
				if meta.idx < len(m.plugins.snap.MCPServers) {
					return "MCP", m.plugins.snap.MCPServers[meta.idx].Name, true
				}
			}
		}
	case pBranches:
		if m.branches.drill != nil {
			if m.branches.drill.sub != nil {
				if f, ok := m.selDrillFile(); ok {
					return "path", f.Path, true
				}
			}
			if c, ok := m.selDrillCommit(); ok {
				return "SHA", c.Hash, true
			}
		}
	case pCommits:
		if m.commits.sub != nil {
			if f, ok := m.selCommitFile(); ok {
				return "path", f.Path, true
			}
		}
		if c, ok := m.selCommit(); ok {
			return "SHA", c.Hash, true
		}
	case pSCM:
		switch m.effectiveFocus() {
		case pFiles:
			if _, path, _, ok := m.selFile(); ok && path != "" {
				return "path", path, true
			}
		case pCommits:
			if c, ok := m.selCommit(); ok {
				return "SHA", c.Hash, true
			}
		case pBranches:
			switch m.branches.tab {
			case tabTags:
				if t, ok := m.selTag(); ok {
					return "tag", t.Name, true
				}
			case tabWorktrees:
				if w, ok := m.selWorktree(); ok {
					return "worktree", w.Path, true
				}
			default:
				if b, ok := m.selBranch(); ok {
					return "branch", b.Name, true
				}
			}
		case pStash:
			if s, ok := m.selStash(); ok {
				return "stash", s.Ref, true
			}
		}
	}
	if m.head.Branch != "" {
		return "branch", m.head.Branch, true
	}
	return "", "", false
}

func (m *Model) copySelected() {
	label, val, ok := m.copyTarget()
	if !ok || val == "" {
		return
	}
	if err := writeClipboard(val); err != nil {
		m.say(ui.ResultError, "Copy failed: "+firstLine(err.Error()))
		return
	}
	m.say(ui.ResultOK, "Copied "+label+": "+truncateOneLine(val, 40))
}
