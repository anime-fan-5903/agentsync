// Package copilot owns the native GitHub Copilot user configuration and the
// existing project projections for both the editor and CLI.
package copilot

import (
	"fmt"
	"io"
	"path/filepath"
	"reflect"

	"github.com/spxrogers/agentsync/internal/adapter"
	"github.com/spxrogers/agentsync/internal/adapter/generic"
	"github.com/spxrogers/agentsync/internal/paths"
	"github.com/spxrogers/agentsync/internal/secrets"
	"github.com/spxrogers/agentsync/internal/source"
)

type Options struct {
	TargetRoot  string
	CopilotHome string
	LookPath    func(string) (string, error)
	Stderr      io.Writer
}

type Adapter struct {
	native, editor, shared *generic.Adapter
	home, root             string
}

func New(opts Options) *Adapter {
	home := opts.CopilotHome
	if home == "" {
		home = filepath.Join(opts.TargetRoot, ".copilot")
	}
	home = filepath.Clean(home)
	newPart := func(root string, spec generic.Spec) *generic.Adapter {
		spec.Name = "copilot"
		return generic.New(spec, generic.Options{TargetRoot: root, LookPath: opts.LookPath, Stderr: opts.Stderr})
	}
	return &Adapter{
		home: home, root: filepath.Clean(opts.TargetRoot),
		native: newPart(home, generic.Spec{
			DetectBin: "copilot", DetectDir: ".",
			Memory: generic.FileTarget{User: "copilot-instructions.md"},
			MCP:    generic.MCPTarget{User: "mcp-config.json", TransportKey: "type", StdioValue: "local"},
		}),
		editor: newPart(opts.TargetRoot, generic.Spec{
			Memory: generic.FileTarget{Project: ".github/copilot-instructions.md"},
			Skills: generic.FileTarget{User: ".copilot/skills", Project: ".github/skills"},
			// Compatibility only. Do not take ownership of Claude's shared
			// .mcp.json until project MCP has an explicit ownership policy.
			MCP: generic.MCPTarget{Project: ".vscode/mcp.json", RootKey: "servers", TransportKey: "type"},
		}),
		shared: newPart(opts.TargetRoot, generic.Spec{
			Memory: generic.FileTarget{Project: "AGENTS.md"},
			Skills: generic.FileTarget{User: ".agents/skills", Project: ".agents/skills"},
		}),
	}
}

func (*Adapter) Name() string             { return "copilot" }
func (*Adapter) KeyMergeStrategy() string { return "merge-jsonc-keys" }

// KeyMergeStrategyForPath gates stale-key cleanup on the active native path.
func (a *Adapter) KeyMergeStrategyForPath(path string) string {
	if filepath.Clean(path) == filepath.Join(a.home, "mcp-config.json") ||
		(filepath.Base(path) == "mcp.json" && filepath.Base(filepath.Dir(path)) == ".vscode") {
		return a.KeyMergeStrategy()
	}
	return ""
}

func (a *Adapter) validateHome() error {
	if !filepath.IsAbs(a.home) || filepath.Dir(a.home) == a.home || paths.ContainsDirResolved(a.home, a.root) {
		return fmt.Errorf("COPILOT_HOME must be an absolute directory not at or above the user home")
	}
	return nil
}

func (a *Adapter) Detect() (bool, error) {
	if err := a.validateHome(); err != nil {
		return false, err
	}
	return a.native.Detect()
}

func (a *Adapter) SetStderr(w io.Writer) {
	a.native.SetStderr(w)
	a.editor.SetStderr(w)
	a.shared.SetStderr(w)
}

// VersionRoots retains the two legacy skill roots and adds the selected native
// root. It does not version a repository's shared files separately.
func (a *Adapter) VersionRoots(scope adapter.Scope, _ string) []string {
	if scope != adapter.ScopeUser || a.validateHome() != nil {
		return nil
	}
	roots := []string{a.home, filepath.Join(a.root, ".agents", "skills")}
	if legacy := filepath.Join(a.root, ".copilot"); legacy != a.home {
		roots = append(roots, filepath.Join(legacy, "skills"))
	}
	return roots
}

func (a *Adapter) primary(scope adapter.Scope) *generic.Adapter {
	if scope == adapter.ScopeProject {
		return a.editor
	}
	return a.native
}

func (a *Adapter) Render(r secrets.Resolved, scope adapter.Scope, project string) ([]adapter.FileOp, []adapter.Skip, error) {
	if err := adapter.RequireProjectRoot(scope, project); err != nil {
		return nil, nil, err
	}
	if scope == adapter.ScopeUser {
		if err := a.validateHome(); err != nil {
			return nil, nil, err
		}
	}
	ops, skips, err := a.primary(scope).Render(r, scope, project)
	if err != nil {
		return nil, nil, err
	}
	parts := []*generic.Adapter{a.shared}
	if scope == adapter.ScopeUser {
		parts = append(parts, a.editor)
	}
	for _, part := range parts {
		more, _, err := part.Render(r, scope, project)
		if err != nil {
			return nil, nil, err
		}
		ops = append(ops, more...)
	}
	if scope == adapter.ScopeUser {
		// Skills are rendered by the two compatibility projections.
		kept := skips[:0]
		for _, skip := range skips {
			if skip.Component != "skill" {
				kept = append(kept, skip)
			}
		}
		skips = kept
	}
	return ops, skips, nil
}

func (a *Adapter) Ingest(scope adapter.Scope, project string) (source.Canonical, error) {
	if err := adapter.RequireProjectRoot(scope, project); err != nil {
		return source.Canonical{}, err
	}
	if scope == adapter.ScopeUser {
		if err := a.validateHome(); err != nil {
			return source.Canonical{}, err
		}
	}
	c, err := a.primary(scope).Ingest(scope, project)
	if err != nil {
		return source.Canonical{}, err
	}
	parts := []*generic.Adapter{a.shared}
	if scope == adapter.ScopeUser {
		parts = append(parts, a.editor)
	}
	for _, part := range parts {
		more, err := part.Ingest(scope, project)
		if err != nil {
			return source.Canonical{}, err
		}
		if more.Memory.Body != "" {
			if c.Memory.Body != "" && c.Memory.Body != more.Memory.Body {
				return source.Canonical{}, fmt.Errorf("Copilot repository instructions differ between AGENTS.md and .github/copilot-instructions.md; choose which to import")
			}
			c.Memory = more.Memory
		}
		for _, skill := range more.Skills {
			duplicate := false
			for _, current := range c.Skills {
				if current.Name != skill.Name {
					continue
				}
				if !reflect.DeepEqual(current, skill) {
					return source.Canonical{}, fmt.Errorf("Copilot skill %q differs between native skill directories", skill.Name)
				}
				duplicate = true
				break
			}
			if !duplicate {
				c.Skills = append(c.Skills, skill)
			}
		}
	}
	return c, nil
}

func (a *Adapter) IngestMCPSpec(raw map[string]any) source.MCPServerSpec {
	// "local" is native user stdio, while the editor uses "stdio"; the
	// native decoder accepts both, with identical URL and extras handling.
	return a.native.IngestMCPSpec(raw)
}

var (
	_ adapter.Adapter         = (*Adapter)(nil)
	_ adapter.MCPSpecIngester = (*Adapter)(nil)
)

func (a *Adapter) Apply(ops []adapter.FileOp, w adapter.DestWriter) error {
	return a.native.Apply(ops, w)
}
