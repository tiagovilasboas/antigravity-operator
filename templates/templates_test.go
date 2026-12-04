package templates

import (
	"encoding/json"
	"io/fs"
	"testing"
)

func TestMCPTemplates_PinNpxPackages(t *testing.T) {
	files, err := fs.Glob(FS, "mcps/*.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no MCP templates found in mcps/")
	}
	for _, f := range files {
		raw, err := FS.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var cfg struct {
			MCPServers map[string]struct {
				Command string   `json:"command"`
				Args    []string `json:"args"`
			} `json:"mcpServers"`
		}
		if err := json.Unmarshal(raw, &cfg); err != nil {
			t.Fatalf("%s: invalid JSON: %v", f, err)
		}
		if len(cfg.MCPServers) == 0 {
			t.Errorf("%s: no MCP servers", f)
		}
		for name, srv := range cfg.MCPServers {
			if srv.Command != "npx" {
				continue
			}
			pkg := NpxPackage(srv.Args)
			if !IsPinnedNpmPackage(pkg) {
				t.Errorf("%s: %s: npx package %q must be pinned as name@X.Y.Z", f, name, pkg)
			}
		}
	}
}

func TestMCPTemplates_AgyoUnified(t *testing.T) {
	manifestPath := "mcps/default-servers.json"
	raw, err := FS.ReadFile(manifestPath)
	if err != nil {
		t.Fatalf("failed to read %s: %v", manifestPath, err)
	}

	var cfg struct {
		MCPServers map[string]struct {
			Command string   `json:"command"`
			Args    []string `json:"args"`
		} `json:"mcpServers"`
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatalf("invalid JSON in %s: %v", manifestPath, err)
	}

	if _, hasLegacy := cfg.MCPServers["google-calendar"]; hasLegacy {
		t.Fatalf("mcpServers must not contain removed 'google-calendar' entry")
	}

	srv, ok := cfg.MCPServers["agyo"]
	if !ok {
		t.Fatalf("mcpServers must contain unified 'agyo' server")
	}
	if srv.Command != "agyo" {
		t.Errorf("srv.Command = %q; want %q", srv.Command, "agyo")
	}
	if len(srv.Args) != 1 || srv.Args[0] != "mcp" {
		t.Errorf("srv.Args = %v; want [\"mcp\"]", srv.Args)
	}
}
