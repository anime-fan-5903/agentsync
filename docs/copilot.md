# GitHub Copilot CLI and VS Code

Use the one adapter named **copilot**. The retired name **copilot-cli** is
accepted in existing configuration, MCP allowlists, agent management commands,
and run filters. On load, two old entries with conflicting enablement fail
closed: keep one **copilot** entry with the intended setting. The next agent
configuration edit writes the new name. Existing state is re-keyed to the new
owner with its hashes, modes, source IDs, and exact paths intact; conflicting
ownership must be reconciled in the older release first.

User MCP and instructions go to **mcp-config.json** and
**copilot-instructions.md** in **COPILOT_HOME**, defaulting to **~/.copilot**.
The override is not a search path. It replaces the default for those two
files, and inactive MCP configs are not orphan-cleaned. Existing user skill
directories are left at their previous paths.

This change keeps the previous VS Code Local/editor project MCP projection
(**.vscode/mcp.json**) for existing workflows. It is not the modern Copilot
harness's native workspace MCP. The adapter neither reads nor writes the
shared root **.mcp.json** until an ownership policy can safely accommodate
Claude Code and Copilot. It also does not migrate editor Profile MCP and
secret storage or implement hooks or scoped instructions.

Repository instructions and skills retain both previous layouts. Import
refuses conflicting copies instead of arbitrarily selecting one.

Upstream references: [VS Code native MCP configuration](https://code.visualstudio.com/docs/agents/reference/mcp-configuration)
and [GitHub Copilot CLI instructions](https://docs.github.com/en/copilot/how-tos/copilot-cli/customize-copilot/add-custom-instructions).
