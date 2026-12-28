package state

import "fmt"

// migrateCopilotOwners aliases the retired name without changing destinations,
// hashes, modes, or SourceIDs. Identical ownership can be collapsed; unrelated
// or conflicting ownership cannot be inferred from timestamps.
func migrateCopilotOwners(t *Targets) error {
	if err := mergeCopilotOwners(t.Files, func(a, b FileEntry) bool {
		return a.SHA256 == b.SHA256 && a.Mode == b.Mode && a.SourceID == b.SourceID
	}); err != nil {
		return err
	}
	return mergeCopilotOwners(t.Keys, func(a, b KeyEntry) bool {
		return a.SHA256 == b.SHA256 && a.SourceID == b.SourceID
	})
}

func mergeCopilotOwners[T any](entries map[Key]T, identical func(T, T) bool) error {
	for old, entry := range entries {
		if old.Agent != "copilot-cli" {
			continue
		}
		key := old
		key.Agent = "copilot"
		if existing, found := entries[key]; found {
			if !identical(existing, entry) {
				return fmt.Errorf("conflicting copilot and copilot-cli ownership for %q pointer %q; reconcile with the previous agentsync version before upgrading", key.Path, key.Pointer)
			}
		} else {
			entries[key] = entry
		}
		delete(entries, old)
	}
	return nil
}
