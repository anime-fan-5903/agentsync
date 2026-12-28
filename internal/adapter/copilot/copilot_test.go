package copilot

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/spxrogers/agentsync/internal/adapter"
	"github.com/spxrogers/agentsync/internal/secrets"
	"github.com/spxrogers/agentsync/internal/source"
	"github.com/spxrogers/agentsync/internal/testenv"
)

func TestNativeMCPUsesOnlySelectedHome(t *testing.T) {
	testenv.RequireContainer(t)
	root := t.TempDir()
	selected := filepath.Join(root, "native")
	a := New(Options{TargetRoot: root, CopilotHome: selected})
	c := source.Canonical{MCPServers: []source.MCPServer{
		{ID: "synthetic", Server: source.MCPServerSpec{Type: "stdio", Command: "fixture-mcp", Agents: []string{"copilot-cli"}}},
	}}
	ops, _, err := a.Render(secrets.ForRender(c), adapter.ScopeUser, "")
	if err != nil || len(ops) != 1 {
		t.Fatalf("got %d ops, error %v", len(ops), err)
	}
	if ops[0].Path != filepath.Join(selected, "mcp-config.json") {
		t.Fatalf("unexpected destination %s", ops[0].Path)
	}
	var got struct {
		MCPServers map[string]map[string]any `json:"mcpServers"`
	}
	if err := json.Unmarshal(ops[0].Content, &got); err != nil || got.MCPServers["synthetic"]["type"] != "local" {
		t.Fatalf("unexpected MCP dialect: %s (%v)", ops[0].Content, err)
	}
	if a.KeyMergeStrategyForPath(filepath.Join(root, ".copilot", "mcp-config.json")) != "" {
		t.Fatal("the inactive MCP config must not be orphan-cleaned")
	}
	project := filepath.Join(root, "project")
	ops, _, err = a.Render(secrets.ForRender(c), adapter.ScopeProject, project)
	if err != nil || len(ops) != 1 || ops[0].Path != filepath.Join(project, ".vscode", "mcp.json") {
		t.Fatalf("the project compatibility projection must not own .mcp.json: %+v %v", ops, err)
	}
}
