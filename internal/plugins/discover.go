// Package plugins discovers installed Skills, Antigravity plugins, and MCP
// server metadata read-only while strictly redacting secrets and credentials.
package plugins

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Skill is one SKILL.md discovered from project or user skill folders.
type Skill struct {
	Name        string
	Source      string // e.g. "repo", "antigravity", "claude"
	Path        string // path to SKILL.md
	Description string
}

// Plugin is one installed Antigravity plugin directory.
type Plugin struct {
	Name        string
	Path        string // plugin root directory
	Description string
	ReadmePath  string // optional README or manifest path for preview
}

// MCPServer is one configured MCP server with secrets redacted.
type MCPServer struct {
	Name     string
	Command  string
	Args     []string // secret-like flags redacted
	URL      string   // query params redacted
	EnvKeys  []string // sorted key names only (values never read/stored)
	Disabled bool
}

// Snapshot holds everything discovered from configured local sources.
type Snapshot struct {
	Skills     []Skill
	Plugins    []Plugin
	MCPServers []MCPServer
}

// SkillDir names a skills folder and the short source label shown in the UI.
type SkillDir struct {
	Dir    string
	Source string
}

// Sources configures where Discover looks. Injectable for fake-backed tests.
type Sources struct {
	SkillsDirs    []SkillDir
	PluginsDir    string
	MCPConfigPath string
}

// DefaultSources returns the standard Antigravity / Claude local metadata paths.
// It never includes credential files (.credentials.json, auth.json, etc.).
func DefaultSources(repoDir string) Sources {
	home, _ := os.UserHomeDir()
	var dirs []SkillDir
	if repoDir != "" {
		dirs = append(dirs, SkillDir{Dir: filepath.Join(repoDir, ".claude", "skills"), Source: "repo"})
	}
	if home != "" {
		dirs = append(dirs,
			SkillDir{Dir: filepath.Join(home, ".gemini", "config", "skills"), Source: "agy"},
			SkillDir{Dir: filepath.Join(home, ".claude", "skills"), Source: "claude"},
		)
	}
	var pluginsDir, mcpPath string
	if home != "" {
		pluginsDir = filepath.Join(home, ".gemini", "config", "plugins")
		mcpPath = filepath.Join(home, ".gemini", "config", "mcp_config.json")
	}
	return Sources{
		SkillsDirs:    dirs,
		PluginsDir:    pluginsDir,
		MCPConfigPath: mcpPath,
	}
}

// Discover reads skill manifests, plugin folders, and MCP config read-only.
func Discover(src Sources) Snapshot {
	return Snapshot{
		Skills:     discoverSkills(src.SkillsDirs),
		Plugins:    discoverPlugins(src.PluginsDir),
		MCPServers: discoverMCP(src.MCPConfigPath),
	}
}

func discoverSkills(dirs []SkillDir) []Skill {
	seen := map[string]bool{}
	var out []Skill
	for _, sd := range dirs {
		if sd.Dir == "" {
			continue
		}
		entries, err := os.ReadDir(sd.Dir)
		if err != nil {
			continue
		}
		for _, ent := range entries {
			if strings.HasPrefix(ent.Name(), ".") {
				continue
			}
			full := filepath.Join(sd.Dir, ent.Name())
			info, err := os.Stat(full) // follow symlinks safely
			if err != nil || !info.IsDir() {
				continue
			}
			md := filepath.Join(full, "SKILL.md")
			b, err := os.ReadFile(md)
			if err != nil {
				continue
			}
			name, desc := parseSkillFrontmatter(string(b))
			if name == "" {
				name = ent.Name()
			}
			if seen[name] {
				continue
			}
			seen[name] = true
			out = append(out, Skill{
				Name:        name,
				Source:      sd.Source,
				Path:        md,
				Description: desc,
			})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func parseSkillFrontmatter(text string) (name, desc string) {
	lines := strings.Split(text, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return "", ""
	}
	for i := 1; i < len(lines); i++ {
		line := strings.TrimRight(lines[i], "\r")
		if strings.TrimSpace(line) == "---" {
			break
		}
		if k, v, ok := strings.Cut(line, ":"); ok {
			k = strings.TrimSpace(k)
			v = strings.Trim(strings.TrimSpace(v), `"'`)
			switch k {
			case "name":
				if name == "" {
					name = v
				}
			case "description":
				if desc == "" && v != ">" && v != "|" && v != ">-" && v != "|-" {
					desc = v
				}
			}
		}
	}
	return name, desc
}

func discoverPlugins(dir string) []Plugin {
	if dir == "" {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []Plugin
	for _, ent := range entries {
		if strings.HasPrefix(ent.Name(), ".") {
			continue
		}
		full := filepath.Join(dir, ent.Name())
		info, err := os.Stat(full)
		if err != nil || !info.IsDir() {
			continue
		}
		p := Plugin{Name: ent.Name(), Path: full}
		for _, cand := range []string{"README.md", "readme.md", "plugin.json", ".claude-plugin/plugin.json", "package.json"} {
			cp := filepath.Join(full, cand)
			if st, err := os.Stat(cp); err == nil && !st.IsDir() {
				p.ReadmePath = cp
				break
			}
		}
		p.Description = readPluginDesc(full)
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func readPluginDesc(dir string) string {
	for _, cand := range []string{"plugin.json", ".claude-plugin/plugin.json", "package.json"} {
		b, err := os.ReadFile(filepath.Join(dir, cand))
		if err != nil {
			continue
		}
		var m struct {
			Description string `json:"description"`
		}
		if json.Unmarshal(b, &m) == nil && m.Description != "" {
			return m.Description
		}
	}
	return ""
}

type rawMCPFile struct {
	MCPServers map[string]struct {
		Command  string            `json:"command"`
		Args     []string          `json:"args"`
		URL      string            `json:"url"`
		Env      map[string]string `json:"env"`
		Headers  map[string]string `json:"headers"`
		Disabled bool              `json:"disabled"`
	} `json:"mcpServers"`
}

func discoverMCP(path string) []MCPServer {
	if path == "" {
		return nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var raw rawMCPFile
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil
	}
	var out []MCPServer
	for name, srv := range raw.MCPServers {
		envKeys := make([]string, 0, len(srv.Env))
		for k := range srv.Env {
			envKeys = append(envKeys, k)
		}
		sort.Strings(envKeys)
		out = append(out, MCPServer{
			Name:     name,
			Command:  srv.Command,
			Args:     redactArgs(srv.Args),
			URL:      redactURL(srv.URL),
			EnvKeys:  envKeys,
			Disabled: srv.Disabled,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func redactArgs(args []string) []string {
	if len(args) == 0 {
		return nil
	}
	out := make([]string, len(args))
	redactNext := false
	for i, a := range args {
		if redactNext {
			redactNext = false
			if !strings.HasPrefix(a, "-") {
				out[i] = redactHeaderOrValue(a)
				continue
			}
		}
		low := strings.ToLower(a)
		if k, _, ok := strings.Cut(a, "="); ok && looksSecretKey(k) {
			out[i] = k + "=<redacted>"
			continue
		}
		if k, _, ok := strings.Cut(a, ":"); ok && looksSecretKey(k) {
			out[i] = k + ": <redacted>"
			continue
		}
		if strings.Contains(low, "bearer ") {
			out[i] = "<redacted>"
			continue
		}
		if strings.HasPrefix(low, "-") && (looksSecretKey(low) || low == "-h" || low == "--header") {
			redactNext = true
		}
		out[i] = a
	}
	return out
}

func redactHeaderOrValue(a string) string {
	if k, _, ok := strings.Cut(a, ":"); ok {
		return k + ": <redacted>"
	}
	return "<redacted>"
}

func looksSecretKey(s string) bool {
	s = strings.ToLower(s)
	for _, tok := range []string{"token", "secret", "key", "auth", "pass", "bearer", "cookie"} {
		if strings.Contains(s, tok) {
			return true
		}
	}
	return false
}

func redactURL(raw string) string {
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "<invalid-url>"
	}
	u.User = nil
	if u.RawQuery != "" {
		u.RawQuery = "redacted"
	}
	if u.Fragment != "" {
		u.Fragment = "redacted"
	}
	return u.String()
}
