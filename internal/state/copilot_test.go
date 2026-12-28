package state

import "testing"

func TestCopilotOwnerMigration(t *testing.T) {
	s := New()
	legacy := Key{Agent: "copilot-cli", Scope: "user", Path: "${HOME}/.copilot/mcp-config.json", Pointer: "/mcpServers/demo"}
	canonical := legacy
	canonical.Agent = "copilot"
	entry := KeyEntry{SHA256: "old-synthetic-hash", SourceID: "mcp/demo"}
	s.Keys[legacy] = entry
	if err := migrateCopilotOwners(s); err != nil || len(s.Keys) != 1 || s.Keys[canonical] != entry {
		t.Fatalf("ownership not carried across: %+v %v", s.Keys, err)
	}
	if err := migrateCopilotOwners(s); err != nil || len(s.Keys) != 1 {
		t.Fatalf("repeated conversion changed ownership: %+v %v", s.Keys, err)
	}
	s.Keys[legacy] = KeyEntry{SHA256: "different-synthetic-hash", SourceID: entry.SourceID}
	if err := migrateCopilotOwners(s); err == nil {
		t.Fatal("conflicting ownership was silently accepted")
	}
}
