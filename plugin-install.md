# Installing a generated local plugin into Claude Code and GitHub Copilot

Research date: 2026-12-06. Tags:
- **[checked]**: read in the primary source linked.
- **[secondary]**: from a summary or a related page, not the authoritative one.
- **[unchecked]**: my inference, not confirmed in any source.

Sources:
- CC-MKT: https://code.claude.com/docs/en/plugin-marketplaces
- CC-CLI: https://code.claude.com/docs/en/plugins/cli-reference.md
- CC-LOAD: https://code.claude.com/docs/en/plugins/loading.md
- CC-MAN: https://code.claude.com/docs/en/plugins-reference (plugin manifest reference)
- CC-SET: https://code.claude.com/docs/en/settings-reference (`enabledPlugins`, `extraKnownMarketplaces`)
- GH-CLI: https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-plugin-reference
- GH-CREATE: https://docs.github.com/en/copilot/how-tos/copilot-cli/customize-copilot/plugins-creating
- GH-CFG: https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-config-dir-reference
- GH-CON: https://docs.github.com/en/copilot/concepts/customizations/plugins
- GH-CLOUD: https://docs.github.com/en/copilot/how-tos/use-copilot-agents/cloud-agent/configuring-agent-settings
- GH-HOOKS: https://docs.github.com/en/copilot/reference/hooks-reference
- VSC-USE: https://code.visualstudio.com/docs/copilot/customization/agent-plugins
- VSC-REF: https://code.visualstudio.com/docs/agents/reference/agent-plugin-reference

## 1. Claude Code

**Non-interactive install.** A local marketplace is a directory that contains `.claude-plugin/marketplace.json`, and each plugin entry has `"source": "./plugins/<name>"`. Run these commands from a script:
```
claude plugin validate <mkt-dir>
claude plugin marketplace add <mkt-dir> [--scope user|project|local] [--json]
claude plugin install <plugin>@<marketplace> [--scope user|project|local] [--json]
```
- **[checked]** (CC-MKT, CC-CLI) A `./path`, `/path` or `~/path` source becomes source type `directory` and is read in place, not cloned. The exit code is 0 or 1. `--json` prints a result object. A repeat add or install exits 0 with "already ...".
- **[checked]** (CC-CLI) `enable`, `disable`, `update` and `uninstall` exist and take the same `--scope`.

**Settings-only alternative** **[checked]** (CC-SET, CC-LOAD). In a settings file, set `extraKnownMarketplaces.<name>.source = {"source":"directory","path":"/abs/mkt"}` and `enabledPlugins["<plugin>@<name>"] = true`.
- `marketplace add` writes to `extraKnownMarketplaces` itself and also records the marketplace in `~/.claude/plugins/known_marketplaces.json`.
- Claude Code registers a marketplace that is declared in settings but not yet known in the background after session start.
- A relative-path plugin in a local-path marketplace "loads at session start" with nothing to install.
- `extraKnownMarketplaces` in a repo's `.claude/settings.json` is honored only after the workspace trust dialog.

**Other zero-command routes** **[checked]** (CC-LOAD, CC-CLI):
- A plugin folder that contains `.claude-plugin/plugin.json` and is placed under `~/.claude/skills/` loads as `<name>@skills-dir`. Managed settings can block this.
- `--plugin-dir <path>` or the `CLAUDE_CODE_PLUGIN_DIRS` env var loads a plugin for one session only, as `@inline`.

**Scopes** **[checked]** (CC-CLI, CC-LOAD). `--scope` names the settings file that gets written:

| Scope | File | Applies to |
|---|---|---|
| `user` (default) | `~/.claude/settings.json` | you, in every project |
| `project` | `.claude/settings.json` | everyone who clones the repo |
| `local` | `.claude/settings.local.json` | you, in this repo only |

- `managed` exists only for policy. It can be the target of `update`, but you can't install to it.
- When more than one file sets the same key, precedence from lowest to highest is: user < project < local < `--settings` flag < managed.
- A project-scope plugin is still installed per machine. Its MCP servers need per-server approval and its monitors don't load.

**Updates** **[checked]** (CC-LOAD, CC-MKT):
- A relative-path plugin in a marketplace added from a local path loads **in place** from the source folder. Edits take effect at the next session start or after `/reload-plugins`, and `version` doesn't need a bump. `${CLAUDE_PLUGIN_ROOT}` points at the source dir.
- Every other marketplace plugin is copied to `~/.claude/plugins/cache/<mkt>/<plugin>/<version>/`. A copied plugin is updated only when its computed version changes: the manifest `version`, then the entry `version`, then the git SHA.
- Claude Code doesn't run `npm install` for in-place plugins, so SE must install a Node MCP server's dependencies itself.
- A `CLAUDE.md` inside a plugin is **not** loaded, so guidance must go in a skill. Alternatively, SE can write `~/.claude/CLAUDE.md` outside the plugin **[checked, CC-MAN]**.

## 2. GitHub Copilot

### Copilot CLI
**[checked]** (GH-CLI, GH-CREATE, GH-CFG)

- **Install a plugin directly:**
  - `copilot plugin install ./my-plugin` (or `/abs/path`). The other subcommands are `list --json`, `enable`, `disable`, `update [--all]` and `uninstall`.
  - The files are copied to `~/.copilot/installed-plugins/_direct/<id>/`. "To pick up changes made to a local plugin, install it again."
- **Install through a local marketplace** (this is the better route for SE):
  - `copilot plugin marketplace add <local path>`, then `copilot plugin install <plugin>@<mkt>`.
  - Alternatively, write `~/.copilot/settings.json` with `extraKnownMarketplaces: {<name>: {source: {source: "directory", ...}}}` and `enabledPlugins: {"<plugin>@<mkt>": true}`. `enabledPlugins` is "declarative plugin auto-install". **[checked]** that the `directory` source type exists. **[unchecked]** whether its field is named `path`, as it is in Claude Code.
  - "Path-sourced plugins in a local (directory-source) marketplace load live from their real directory": edits apply on `/restart` or in a new session.
- **Manifest lookup order** for a legacy (non-Agent-Plugins) plugin: `.plugin/plugin.json`, then `plugin.json`, then `.github/plugin/plugin.json`, then **`.claude-plugin/plugin.json`**. `marketplace.json` is also found in `.claude-plugin/`.
- **Components it loads:** skills (`skills/`), agents (`agents/*.agent.md`), hooks (`hooks.json` or `hooks/hooks.json`), MCP (`.mcp.json` or the `mcpServers` field), LSP and commands.
  - **Instructions are not a plugin component** in the legacy format. The Agent Plugins 1.0 format has `com.github.copilot/rules/`.
  - Outside a plugin, SE can write user instructions to `~/.copilot/copilot-instructions.md` or `~/.copilot/instructions/*.instructions.md`.
- **Repo-level config:**
  - `.github/copilot/settings.json` accepts `enabledPlugins`, `extraKnownMarketplaces` and `hooks`. `.github/copilot/settings.local.json` overrides it.
  - The CLI also reads `.claude/settings.json` and `.claude/settings.local.json` for `enabledPlugins`, `extraKnownMarketplaces` and `hooks`.
- **Non-interactive setting edits:** `copilot config` sets settings from the shell. `--repo` or `--local` targets the repo files instead of the user file.

### VS Code
**[checked]** (VSC-USE, VSC-REF)

- **Turn plugins on:** set `chat.plugins.enabled`.
- **Register a local plugin without installing it:** use the experimental `chat.pluginLocations` setting in VS Code user `settings.json`:
  ```
  { "chat.pluginLocations": { "/path/to/plugin": true } }
  ```
  A script can write this.
- **Other install routes:**
  - The command **Chat: Install Plugin from Source** accepts a Git repo or a local folder, but it is UI-driven.
  - `chat.plugins.marketplaces` accepts `owner/repo`, a git URL or `file:///` marketplace sources.
  - Repo defaults come from `.claude/settings.json` or `.github/copilot/settings.json`, using `extraKnownMarketplaces` and `enabledPlugins`.
- **VS Code picks up CLI installs automatically:** it discovers plugins that the Copilot CLI installed under `~/.copilot/installed-plugins/`. So `copilot plugin install` covers VS Code too.
- **Formats:** VS Code reads Agent Plugins 1.0, Copilot, **Claude** (`.claude-plugin/plugin.json`) and legacy OpenPlugin formats.
- **Components:** skills, MCP, custom agents, custom instructions (supplied as "plugin rules"), hooks, slash commands and automation templates. Support depends on the harness. The "Local" harness is deprecated and will be removed in February 2027.
- **Claude-format paths VS Code reads:** `hooks/hooks.json`, `.mcp.json`, and `${CLAUDE_PLUGIN_ROOT}` expansion.
- **Updates:** use **Chat: Update Plugins**, or rely on auto-update when `extensions.autoUpdate` is on. **[unchecked]** whether a `chat.pluginLocations` dir is read live. Its "register without installing" wording suggests it is.

### Copilot cloud agent
**[checked]** (GH-CLOUD, GH-CFG, GH-HOOKS)

- **Only repository settings:** the cloud agent reads plugins only from the committed `.github/copilot/settings.json` (`extraKnownMarketplaces` + `enabledPlugins`), with "no local override".
- **No user-level files:** the sandbox "does not ship with user-level hook files, `settings.json` ... or installed plugins". Hooks come from `.github/hooks/*.json`.
- **[unchecked]** A plugin at a path on the user's machine can't reach the cloud. It needs a reachable marketplace, such as a GitHub repo, or plain repo files: `.github/skills`, `.github/agents`, `.github/copilot-instructions.md`, `.github/hooks`.

## 3. One folder for both?

**Partly. Claude format plus Copilot's compatibility layer goes a long way:**
- Copilot CLI and VS Code both accept `.claude-plugin/plugin.json`, `.claude-plugin/marketplace.json`, `skills/<n>/SKILL.md`, `.mcp.json` (the `mcpServers` map) and `hooks/hooks.json` **[checked]**.
- Copilot accepts PascalCase events such as `PreToolUse`, with Claude matcher semantics and Claude tool names in the payload **[checked, GH-HOOKS]**.
- VS Code expands `${CLAUDE_PLUGIN_ROOT}` in a Claude-format plugin **[checked]**.
- Copilot CLI documents `${CLAUDE_PLUGIN_ROOT}` as an alias only in the `mcp-servers` frontmatter of plugin agents **[checked]**. **[unchecked]** whether it also expands the alias in a legacy plugin's `.mcp.json` and hooks.

**Gaps to handle:**
- **Agents:** Copilot looks for `*.agent.md` and Claude Code for `agents/*.md`. **[unchecked]** whether each accepts the other's naming and frontmatter, for example `tools` lists and model names.
- **Hooks:**
  - Copilot's own hook files use `{"version":1, ...}` and camelCase events. **[unchecked]** whether Copilot requires `version` in a Claude-format plugin's `hooks/hooks.json`.
  - The event sets and output contracts differ, so hook scripts must handle both payload shapes.
- **Instructions:** neither tool's plugin format carries them in a shared way.
  - Claude Code ignores `CLAUDE.md` in a plugin, so use a skill.
  - Copilot uses `rules/` in the Agent Plugins or VS Code format.
  - Otherwise, write them per harness outside the plugin: `~/.claude/CLAUDE.md` for Claude Code, `~/.copilot/copilot-instructions.md` for Copilot.
- **Agent Plugins 1.0 option:** a root `plugin.json` with `$schema` takes precedence over `.claude-plugin/` in Copilot. That format puts skills in `skills/`, MCP in `mcp.json` (no dot, with its own `$schema`), and Copilot extras in `com.github.copilot/`. **[unchecked]** whether Claude Code reads Agent Plugins 1.0. No Claude Code page I read mentions it.
- **Install steps still differ:** Claude Code uses `claude plugin marketplace add` + `install`, or its settings keys. Copilot uses `copilot plugin marketplace add` + `install`, or `~/.copilot/settings.json`. VS Code then picks up the Copilot CLI install. One directory marketplace can serve both, because both read `.claude-plugin/marketplace.json` with relative `source` paths **[checked for both; joint use unchecked]**.
- **Cloud agent:** it can't use a local path at all. It needs committed repo files or a hosted marketplace.
