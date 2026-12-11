package tui

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Decsr/decsr-tui/internal/plugins"
	"github.com/Decsr/decsr-tui/internal/ui"
)

type pluginsSection int

const (
	pSecSkills pluginsSection = iota
	pSecPlugins
	pSecMCP
	pSecWatchers
	pSecCustom
)

type pluginRowMeta struct {
	sec      pluginsSection
	isHeader bool
	idx      int
}

type pluginsPanel struct {
	snap      plugins.Snapshot
	loaded    bool
	loading   bool
	collapsed map[pluginsSection]bool
	list      list
	meta      map[string]pluginRowMeta
}

type pluginsMsg struct {
	dir  string
	snap plugins.Snapshot
}

func newPluginsPanel() pluginsPanel {
	return pluginsPanel{
		collapsed: map[pluginsSection]bool{},
		meta:      map[string]pluginRowMeta{},
	}
}

func (m *Model) pluginSources() plugins.Sources {
	if m.opts.PluginSources != nil {
		return *m.opts.PluginSources
	}
	return plugins.DefaultSources(m.repo.Dir)
}

func (m *Model) ensurePlugins() tea.Cmd {
	p := &m.plugins
	if p.loaded || p.loading {
		return nil
	}
	p.loading = true
	src, dir := m.pluginSources(), m.repo.Dir
	return func() tea.Msg {
		return pluginsMsg{dir: dir, snap: plugins.Discover(src)}
	}
}

func (m *Model) applyPlugins(msg pluginsMsg) {
	if msg.dir != "" && msg.dir != m.repo.Dir {
		return
	}
	m.plugins.loading = false
	m.plugins.loaded = true
	m.plugins.snap = msg.snap
}

func pluginHeaderKey(sec pluginsSection) string { return fmt.Sprintf("plug:hdr:%d", sec) }

func pluginChildKey(sec pluginsSection, name string, idx int) string {
	return fmt.Sprintf("plug:%d:%d:%s", sec, idx, name)
}

func (m *Model) pluginsItems(w int) []item {
	p := &m.plugins
	if p.collapsed == nil {
		p.collapsed = map[pluginsSection]bool{}
	}
	p.meta = map[string]pluginRowMeta{}

	addHeader := func(sec pluginsSection, title string, count int) item {
		mark := "▾"
		if p.collapsed[sec] {
			mark = "▸"
		}
		hk := pluginHeaderKey(sec)
		p.meta[hk] = pluginRowMeta{sec: sec, isHeader: true}
		return item{
			key:   hk,
			plain: fmt.Sprintf("%s %s (%d)", mark, title, count),
			styled: lipgloss.NewStyle().Foreground(ui.Accent).Bold(true).Render(mark) + " " +
				lipgloss.NewStyle().Foreground(ui.Text).Bold(true).Render(title) +
				sDim.Render(fmt.Sprintf(" (%d)", count)),
		}
	}

	var out []item

	// 1. Skills
	out = append(out, addHeader(pSecSkills, "SKILLS", len(p.snap.Skills)))
	if !p.collapsed[pSecSkills] {
		for i, sk := range p.snap.Skills {
			rk := pluginChildKey(pSecSkills, sk.Name, i)
			p.meta[rk] = pluginRowMeta{sec: pSecSkills, idx: i}
			left := "  " + sText.Render(sk.Name)
			right := sDim.Render(sk.Source)
			styled := splitRow(left, right, max(w, 10))
			out = append(out, item{key: rk, plain: "  " + sk.Name + " " + sk.Source, styled: styled})
		}
	}

	// 2. Antigravity Plugins
	out = append(out, addHeader(pSecPlugins, "PLUGINS", len(p.snap.Plugins)))
	if !p.collapsed[pSecPlugins] {
		for i, pl := range p.snap.Plugins {
			rk := pluginChildKey(pSecPlugins, pl.Name, i)
			p.meta[rk] = pluginRowMeta{sec: pSecPlugins, idx: i}
			out = append(out, item{key: rk, plain: "  " + pl.Name, styled: "  " + sText.Render(pl.Name)})
		}
	}

	// 3. MCP Servers
	out = append(out, addHeader(pSecMCP, "MCP SERVERS", len(p.snap.MCPServers)))
	if !p.collapsed[pSecMCP] {
		for i, srv := range p.snap.MCPServers {
			rk := pluginChildKey(pSecMCP, srv.Name, i)
			p.meta[rk] = pluginRowMeta{sec: pSecMCP, idx: i}
			status := sGreen.Render("on")
			if srv.Disabled {
				status = sDim.Render("off")
			}
			styled := splitRow("  "+sText.Render(srv.Name), status, max(w, 10))
			out = append(out, item{key: rk, plain: "  " + srv.Name, styled: styled})
		}
	}

	// 4. Agent Watchers
	out = append(out, addHeader(pSecWatchers, "WATCHERS", len(m.cfg.Agents)))
	if !p.collapsed[pSecWatchers] {
		for i, r := range m.cfg.Agents {
			rk := pluginChildKey(pSecWatchers, r, i)
			p.meta[rk] = pluginRowMeta{sec: pSecWatchers, idx: i}
			g := lipgloss.NewStyle().Foreground(runnerColor(r)).Render(runnerGlyph(r, iconsUnicode))
			out = append(out, item{key: rk, plain: "  " + r, styled: "  " + g + " " + sText.Render(r)})
		}
	}

	// 5. Custom Commands
	out = append(out, addHeader(pSecCustom, "CUSTOM COMMANDS", len(m.cfg.CustomCommands)))
	if !p.collapsed[pSecCustom] {
		for i, cc := range m.cfg.CustomCommands {
			rk := pluginChildKey(pSecCustom, cc.Key, i)
			p.meta[rk] = pluginRowMeta{sec: pSecCustom, idx: i}
			left := "  " + lipgloss.NewStyle().Foreground(ui.Accent).Bold(true).Render(showKey(cc.Key)) + " " + sText.Render(cc.Description)
			out = append(out, item{key: rk, plain: "  " + cc.Key + " " + cc.Description, styled: left})
		}
	}

	return out
}

func (m *Model) pluginsToggleIfHeader(key string) bool {
	meta, ok := m.plugins.meta[key]
	if !ok || !meta.isHeader {
		return false
	}
	m.plugins.collapsed[meta.sec] = !m.plugins.collapsed[meta.sec]
	return true
}

func (m *Model) pluginsKey(k string) (tea.Cmd, bool) {
	p := &m.plugins
	its := m.items(pPlugins, 40)
	if p.list.navKey(k, its, 10) {
		return nil, true
	}
	meta, ok := p.meta[p.list.key]
	if !ok {
		return nil, false
	}
	if meta.isHeader {
		switch k {
		case "enter", " ":
			p.collapsed[meta.sec] = !p.collapsed[meta.sec]
			return nil, true
		case "right", "l":
			if p.collapsed[meta.sec] {
				p.collapsed[meta.sec] = false
				return nil, true
			}
		case "left", "h":
			if !p.collapsed[meta.sec] {
				p.collapsed[meta.sec] = true
				return nil, true
			}
		}
		return nil, false
	}
	switch k {
	case "enter":
		if meta.sec == pSecCustom && meta.idx < len(m.cfg.CustomCommands) {
			return m.runCustom(m.cfg.CustomCommands[meta.idx]), true
		}
		m.mainFocus = true
		return nil, true
	case "e":
		switch meta.sec {
		case pSecSkills:
			if meta.idx < len(p.snap.Skills) {
				return m.editorCmdAbs(p.snap.Skills[meta.idx].Path), true
			}
		case pSecPlugins:
			if meta.idx < len(p.snap.Plugins) && p.snap.Plugins[meta.idx].ReadmePath != "" {
				return m.editorCmdAbs(p.snap.Plugins[meta.idx].ReadmePath), true
			}
		}
		return nil, true
	case "R":
		p.loaded = false
		return m.ensurePlugins(), true
	}
	return nil, false
}

func (m *Model) wantPlugins() want {
	p := &m.plugins
	meta, ok := p.meta[p.list.key]
	if !ok || meta.isHeader {
		return want{
			ident: "plug:overview",
			title: "Plugins & Extensions",
			secs: []section{{
				label: "Extensions Overview",
				text: fmt.Sprintf("Skills:          %d\nPlugins:         %d\nMCP Servers:     %d\nWatchers:        %d\nCustom Commands: %d",
					len(p.snap.Skills), len(p.snap.Plugins), len(p.snap.MCPServers), len(m.cfg.Agents), len(m.cfg.CustomCommands)),
			}},
		}
	}
	switch meta.sec {
	case pSecSkills:
		if meta.idx >= len(p.snap.Skills) {
			return want{}
		}
		sk := p.snap.Skills[meta.idx]
		return want{
			ident: "plug:skill:" + sk.Name,
			title: "Skill · " + sk.Name,
			load: func() []section {
				b, err := os.ReadFile(sk.Path)
				if err != nil {
					return []section{{quiet: true, text: err.Error()}}
				}
				return []section{
					{label: fmt.Sprintf("Source: %s  (%s)", sk.Source, sk.Path), md: true, text: string(b)},
				}
			},
		}
	case pSecPlugins:
		if meta.idx >= len(p.snap.Plugins) {
			return want{}
		}
		pl := p.snap.Plugins[meta.idx]
		return want{
			ident: "plug:plugin:" + pl.Name,
			title: "Plugin · " + pl.Name,
			load: func() []section {
				info := "Path: " + pl.Path
				if pl.Description != "" {
					info += "\nDescription: " + pl.Description
				}
				secs := []section{{label: pl.Name, text: info}}
				if pl.ReadmePath != "" {
					if b, err := os.ReadFile(pl.ReadmePath); err == nil {
						secs = append(secs, section{label: "Manifest / README", md: strings.HasSuffix(strings.ToLower(pl.ReadmePath), ".md"), text: string(b)})
					}
				}
				return secs
			},
		}
	case pSecMCP:
		if meta.idx >= len(p.snap.MCPServers) {
			return want{}
		}
		srv := p.snap.MCPServers[meta.idx]
		var sb strings.Builder
		fmt.Fprintf(&sb, "Status:   %s\n", map[bool]string{true: "disabled", false: "enabled"}[srv.Disabled])
		if srv.Command != "" {
			fmt.Fprintf(&sb, "Command:  %s %s\n", srv.Command, strings.Join(srv.Args, " "))
		}
		if srv.URL != "" {
			fmt.Fprintf(&sb, "URL:      %s\n", srv.URL)
		}
		if len(srv.EnvKeys) > 0 {
			sb.WriteString("\nEnvironment Keys (values redacted):\n")
			for _, k := range srv.EnvKeys {
				fmt.Fprintf(&sb, "  %s = <redacted>\n", k)
			}
		}
		return want{
			ident: "plug:mcp:" + srv.Name,
			title: "MCP Server · " + srv.Name,
			secs:  []section{{label: srv.Name, text: strings.TrimRight(sb.String(), "\n")}},
		}
	case pSecWatchers:
		if meta.idx >= len(m.cfg.Agents) {
			return want{}
		}
		r := m.cfg.Agents[meta.idx]
		count := 0
		live := 0
		for _, s := range m.store.sessions {
			if s.Runner == r {
				count++
				if s.Live {
					live++
				}
			}
		}
		return want{
			ident: fmt.Sprintf("plug:watcher:%s:%d:%d", r, count, live),
			title: "Watcher · " + r,
			secs: []section{{
				label: runnerGlyph(r, iconsUnicode) + " " + r,
				text:  fmt.Sprintf("Enabled in config.yml\nSessions in repo: %d (%d live)\nRead-only session watcher (doc/provider-policy.md).", count, live),
			}},
		}
	case pSecCustom:
		if meta.idx >= len(m.cfg.CustomCommands) {
			return want{}
		}
		cc := m.cfg.CustomCommands[meta.idx]
		return want{
			ident: "plug:custom:" + cc.Key + ":" + cc.Description,
			title: "Custom Command · " + cc.Key,
			secs: []section{{
				label: cc.Description,
				text: fmt.Sprintf("Key:     %s\nContext: %s\nOutput:  %s\nConfirm: %v\nCommand: %s\n\nPress Enter to execute.",
					cc.Key, cc.Context, cc.Output, cc.Confirm, cc.Command),
			}},
		}
	}
	return want{}
}
