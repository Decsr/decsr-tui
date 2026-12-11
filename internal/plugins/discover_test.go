package plugins

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestDiscoverSkillsPluginsAndRedactsMCPSecrets(t *testing.T) {
	tmp := t.TempDir()
	repoSkills := filepath.Join(tmp, "repo", ".claude", "skills")
	agySkills := filepath.Join(tmp, "agy-skills")
	pluginsDir := filepath.Join(tmp, "plugins")
	mcpPath := filepath.Join(tmp, "mcp_config.json")

	// Same skill in repo and agy: repo wins (first directory), no duplicates.
	mustWrite(t, filepath.Join(repoSkills, "tui-design", "SKILL.md"), "---\nname: tui-design\ndescription: Project TUI guide\n---\nBody\n")
	mustWrite(t, filepath.Join(agySkills, "tui-design", "SKILL.md"), "---\nname: tui-design\ndescription: Global duplicate\n---\n")
	mustWrite(t, filepath.Join(agySkills, "cmd-art", "SKILL.md"), "---\nname: cmd-art\ndescription: \"ASCII effects\"\n---\n")

	mustWrite(t, filepath.Join(pluginsDir, "agy-hud", "README.md"), "# AGY HUD\n")
	mustWrite(t, filepath.Join(pluginsDir, "agy-hud", "plugin.json"), `{"description": "Heads-up display"}`)

	mustWrite(t, mcpPath, `{
	  "mcpServers": {
	    "github": {
	      "command": "npx",
	      "args": ["-y", "@mcp/github", "--token=ghp_supersecret123", "--api-key", "sk_live_secret"],
	      "url": "https://user:pass@mcp.example.com/sse?secret=xyz",
	      "env": {
	        "GITHUB_TOKEN": "ghp_actual_secret_value",
	        "API_SECRET": "do_not_leak"
	      },
	      "headers": {
	        "Authorization": "Bearer secret_bearer"
	      }
	    }
	  }
	}`)

	snap := Discover(Sources{
		SkillsDirs: []SkillDir{
			{Dir: repoSkills, Source: "repo"},
			{Dir: agySkills, Source: "agy"},
		},
		PluginsDir:    pluginsDir,
		MCPConfigPath: mcpPath,
	})

	if len(snap.Skills) != 2 {
		t.Fatalf("expected 2 deduplicated skills, got %+v", snap.Skills)
	}
	if snap.Skills[0].Name != "cmd-art" || snap.Skills[1].Name != "tui-design" || snap.Skills[1].Source != "repo" {
		t.Fatalf("unexpected skills: %+v", snap.Skills)
	}

	if len(snap.Plugins) != 1 || snap.Plugins[0].Name != "agy-hud" || snap.Plugins[0].Description != "Heads-up display" {
		t.Fatalf("unexpected plugins: %+v", snap.Plugins)
	}

	if len(snap.MCPServers) != 1 {
		t.Fatalf("expected 1 MCP server, got %+v", snap.MCPServers)
	}
	srv := snap.MCPServers[0]
	wantEnv := []string{"API_SECRET", "GITHUB_TOKEN"}
	if !reflect.DeepEqual(srv.EnvKeys, wantEnv) {
		t.Fatalf("env keys = %+v, want %+v", srv.EnvKeys, wantEnv)
	}
	joined := strings.Join(srv.Args, " ") + " " + srv.URL
	for _, secret := range []string{"ghp_supersecret123", "sk_live_secret", "ghp_actual_secret_value", "do_not_leak", "secret_bearer", "user:pass", "xyz"} {
		if strings.Contains(joined, secret) {
			t.Fatalf("secret leaked in MCP metadata: %q in %q", secret, joined)
		}
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestRedactURLFragmentAndArgs(t *testing.T) {
	gotURL := redactURL("https://user:pass@example.com/mcp?token=abc#access_token=secret")
	if gotURL != "https://example.com/mcp?redacted#redacted" {
		t.Fatalf("unexpected redacted URL: %q", gotURL)
	}

	gotArgs := redactArgs([]string{
		"--auth",
		"--url", "https://example.com",
		"-H", "Authorization: Bearer topsecret",
		"X-Api-Key: secret123",
		"Bearer abcdef",
		"--token=xyz",
	})
	want := []string{
		"--auth",
		"--url", "https://example.com",
		"-H", "Authorization: <redacted>",
		"X-Api-Key: <redacted>",
		"<redacted>",
		"--token=<redacted>",
	}
	if len(gotArgs) != len(want) {
		t.Fatalf("len %d != %d: %#v", len(gotArgs), len(want), gotArgs)
	}
	for i := range want {
		if gotArgs[i] != want[i] {
			t.Errorf("arg[%d] = %q, want %q", i, gotArgs[i], want[i])
		}
	}
}
