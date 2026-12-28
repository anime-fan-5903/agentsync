package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/spxrogers/agentsync/internal/state"
)

func TestApply_CopilotLegacyUpgrade(t *testing.T) {
	root := t.TempDir()
	env := map[string]string{"AGENTSYNC_TARGET_ROOT": root}
	run := func(args ...string) {
		t.Helper()
		if out, err := runCLI(t, env, args...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	read := func(path string) []byte {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	write := func(path, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run("init")
	src := filepath.Join(root, ".agentsync")
	write(filepath.Join(src, "agentsync.toml"), "[agents]\ncopilot-cli = { enabled = true }\n[destination_directory_git_backup]\nmode = \"off\"\n")
	write(filepath.Join(src, "mcp", "managed.toml"), "[server]\ntype = \"stdio\"\ncommand = \"fixture-mcp\"\nagents = [\"copilot-cli\"]\n")
	native := filepath.Join(root, ".copilot", "mcp-config.json")
	foreign := filepath.Join(root, ".mcp.json")
	write(native, `{"mcpServers":{"foreign":{"type":"local","command":"keep","unmodeled":true}},"other":{"enabled":true}}`)
	write(foreign, `{"mcpServers":{"claude-only":{"command":"untouched"}},"other":true}`)
	foreignBefore := read(foreign)
	run("apply", "--agents", "copilot,copilot-cli")
	before := read(native)
	for _, want := range []string{"fixture-mcp", "keep", "unmodeled", "other"} {
		if !bytes.Contains(before, []byte(want)) {
			t.Fatalf("native config lost %q: %s", want, before)
		}
	}
	path := filepath.Join(src, ".state", "targets.json")
	owners, err := state.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for k, v := range owners.Keys {
		if k.Agent != "copilot" {
			continue
		}
		delete(owners.Keys, k)
		k.Agent = "copilot-cli"
		owners.Keys[k] = v
		count++
	}
	if count != 1 {
		t.Fatalf("got %d managed MCP owners; want 1", count)
	}
	if err := state.Save(path, owners); err != nil {
		t.Fatal(err)
	}
	run("apply", "--agents", "copilot-cli")
	if !bytes.Equal(before, read(native)) || !bytes.Equal(foreignBefore, read(foreign)) {
		t.Fatal("legacy ownership migration changed existing native or shared file")
	}
	raw := read(path)
	if bytes.Contains(raw, []byte("copilot-cli")) || !bytes.Contains(raw, []byte("7:copilot")) {
		t.Fatalf("persisted ownership not migrated: %s", raw)
	}
}
