---
id: AB1.1
title: Harness plugin
group: AB1
serves: [IF1.g, DEC-3a, DEC-3d]
in: [RG1.3]
where: [se/internal/agent/plugin/]
estimate_min: 150
---
# AB1.1 Harness plugin

Bottom line: the installer generates one Claude Code plugin named `se` from the registry and installs it with Claude
Code's own plugin command. The plugin holds SE's hooks, the MCP entry `se mcp`, the `/se:` skills and the agent
files. Uninstall removes it as one unit. Today's hook lines in `settings.json` go away.

For the person:

- SE registers in Claude Code as one plugin, `se`. RUNME runs `claude plugin marketplace add` and `claude plugin
  install se@se`. Uninstall runs `claude plugin uninstall`. Rejected: SE writes the hook lines into `settings.json`
  itself, as today (DEC-3a rejected that route: leftovers, clobbered hand edits).
- The agent sees SE's 12 MCP tools beside its own (DEC-3d). This reverses today's "no MCP entry for Claude Code".
  The typed commands `/se:cfg`, `/se:help`, `/se:next` and the others come from the same plugin.
- Which program answers each hook (table H below): the new client `se-hook` where a built package moved the duty
  there (typed commands, the session start notice); the old `se hook` where the old duty still lives (guards, start
  state, hand-over). Both run on SessionStart and PreToolUse, in parallel.
- Risk: `se-hook` on PreToolUse prints a critical finding on each call until a `guard/check` responder runs (AB1.2
  Open 1). Proposal: give `se-hook` only the tools that send prompts (AB6's sender check) until PS3; then all tools.
- The agent file moves into the plugin. Claude Code then names the agent `se:se`, not `se`. A person who starts
  `claude --agent se` must type `--agent se:se`.
- Not covered: Copilot keeps today's agent file only; a cloud box needs a project-scope install (AB1 Open 2), which
  is a later package.

## What the package does

It answers IF1.g (SE registers in the harness) with DEC-3a (generated from SE's registry) and DEC-3d (MCP beside the
native tools). A generator in `se/internal/agent/plugin/` writes a local marketplace folder in SE's installed folder.
The installer registers that folder through the harness's own command line, and removes it the same way.

What the plugin holds, all generated:

- `.claude-plugin/plugin.json`: name `se`, SE's version, the description, and the MCP entry `se` that starts
  `<install>/bin/se mcp` (RG1.3's server).
- `hooks/hooks.json`: the hook table H.
- `skills/<word>/SKILL.md`: one skill per first word of each registry command with the place `session` (RG1.1).
  Today: `benchmark`, `cfg`, `cockpit`, `help`, `next`, `note`, `release`, `retro`.
- `agents/*.md`: the release's agent files (`se.md`, `se-prose-review.md`), as they are.

It also puts `README.md` into SE's installed folder (AB1.3's finding: the start notice points to it).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| P1 | The generator is a pure function: registry, version, install folder and hook table in, a map of file path to bytes out. The installer writes the map through the files port and records each file in the lock. | One source (DEC-3a). Pure gives in-memory tests. The lock lets `repair` and `verify` find a changed file. | Embedded static plugin files: the install folder and the version differ per machine. |
| P2 | Register with `claude plugin marketplace add <install>/harness/claude` and `claude plugin install se@se --scope user`, through the programs port. A probe with Claude Code 2.1.346 did both and wrote only `extraKnownMarketplaces` and `enabledPlugins`. | DEC-3a: one unit that the harness installs and removes as a whole. | Write those two settings keys ourselves: the harness's cache and `installed_plugins.json` would not know the plugin. Write each hook into `settings.json` (today, R3.25): rejected in DEC-3a. |
| P3 | Uninstall runs `claude plugin uninstall se@se` and `claude plugin marketplace remove se`, then removes the generated folder. The probe left `{}` for both keys and nothing else. | The card: "is gone after uninstall". F17.b: nothing of SE remains. | Remove the folder only: Claude Code keeps a dead marketplace entry. |
| P4 | Register also removes the old hook lines of this installation from `settings.json` (today's `without`), and an old `se` MCP entry from `~/.claude.json`. The person's own lines stay. | Else every hook fires twice after an upgrade. | Leave them: double guards and double start reports. |
| P5 | Install and upgrade both re-register: uninstall (an error is ignored), then add and install. | The plugin is copied into Claude Code's cache at install; a changed plugin needs a new install. One path for both cases. | `claude plugin update`: it needs a version bump to act, and an editable build keeps its version. |
| P6 | A refused `claude plugin` call fails the install with its cause and the remedy `RUNME setup repair`. SE then writes no settings itself. | Fail with cause (Q5). DEC-U42 already needs Claude Code 2.1.346, which has the command. | A fallback that writes the settings: two routes to test, and the one DEC-3a rejected. |
| P7 | Hook table H (below) is one Go table in the generator. A row is event, matcher, program and argument. | One place to change when a duty moves to `se-hook` (AB4.1, PS3). | A YAML file: one more format for a table of nine rows. |
| P8 | A skill is the first word of a session command. Its description is the commands' purposes. Its body tells the agent to call the MCP tool `se_<name>` with `$ARGUMENTS` and then to do what the manifest's `session` text says. | SP7: `/se:cfg get` and `/se:cfg set` are one skill `cfg` with arguments. A typed line is caught by AB6's hook before the model; an agent's own call reaches the body. | One skill per command (`cfg-set`): `/se:cfg set` would not resolve. |
| P9 | The agent files go into the plugin. | One unit (DEC-3a); uninstall removes them too. | Keep them in `~/.claude/agents/`: a second place to clean, but the name stays `se`. |
| P10 | Copilot: unchanged (its agent file in `~/.copilot/agents/`). | DEC-3a binds a generator per harness; the card asks for Claude Code's plugin. | A Copilot plugin now: no spike of its format. |
| P11 | The MCP entry sets no `SE_CHAT`. | No harness variable for the session id in the MCP entry is known. RG1.3's calls then carry no session. | Guess a variable name. See Open 2. |

### Hook table H

Programs are `<install>/bin/se-hook` (AB1.2, reads the event name from standard input) and `<install>/bin/se hook
<Event>` (today's route). `pre.sh` stays the fail-open wrapper of the old PreToolUse route.

| Event | Matcher | Program | Why |
|---|---|---|---|
| SessionStart | all | `se hook SessionStart` | Old start state (`state.Start`). |
| SessionStart | all | `se-hook` | `session/events` (AB1.2) and the start notice (AB1.3). |
| UserPromptExpansion | all | `se-hook` | Typed commands (AB6). Replaces today's `se hook UserPromptExpansion`, so a `/se:cfg set` runs once. |
| UserPromptSubmit | all | `se-hook` | AB6's note to the agent (AB6 finding). |
| PreToolUse | all | `hooks/pre.sh` | Today's guards (`checks.Guard`). |
| PreToolUse | `Skill\|CronCreate\|ScheduleWakeup\|SendMessage\|RemoteTrigger\|mcp__.*` | `se-hook` | AB6's sender check. All tools once PS3 answers `guard/check`. |
| PostToolUse | all | `se hook PostToolUse` | Today. |
| PreCompact | all | `se hook PreCompact` and `se-hook` | Hand-over (today) and `session/events`. |
| Stop | all | `se hook Stop` | Today. |
| SessionEnd | all | `se hook SessionEnd` and `se-hook` | Today and `session/events`. |

`se-hook` needs a program in the installed folder. The release source gives only `bin/se` today. P12: the installer
gets `bin/se-hook` from the release source beside `bin/se` (AB1.2 A8: both in one folder). If the release source
has no `se-hook`, the rows of `se-hook` are left out and the install names it as a warning.

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Generate | the installer (`install.register`) | Go call `plugin.Generate(Input)` | `Input`: `Registry *registry.Registry`, `Version string`, `Install string`, `Agents map[string][]byte`, `HookClient bool` | `map[string][]byte`: path below `<install>/harness/claude/` to file bytes |
| Register | the person | `RUNME setup install`, `RUNME setup upgrade`, `RUNME setup repair` | none new | the install report; a refused step gives cause and remedy |
| Install in the harness | the installer | programs port: `claude plugin marketplace add <dir>`, `claude plugin install se@se --scope user` | arguments only | exit code; the text of a failure |
| Remove | the person, then the installer | `RUNME setup remove se`; programs port: `claude plugin uninstall se@se`, `claude plugin marketplace remove se` | arguments only | exit code |
| Registered check | `install.registered`, `verify` | files port: read `<config>/settings.json` | none | `enabledPlugins["se@se"]` is true and the generated files match the lock |
| Hooks | Claude Code, per event | the commands of table H; stdin is the hook JSON | the harness's hook event (unchanged) | the hook answer of `se hook` or `se-hook` (unchanged) |
| MCP | Claude Code, at session start | `<install>/bin/se mcp` on stdio (RG1.3) | JSON-RPC (unchanged) | the 12 tools of RG1.3 |
| Skills | the person types `/se:<word>`; the agent calls `Skill` | `skills/<word>/SKILL.md` | `$ARGUMENTS` | the typed line is caught by AB6; the agent's call reads the body |

No hub message and no NATS subject: the package has no row in `verification.md`'s contract column (AB1.1: `-`).
Ports used: files (`Read`, `Write`, `Remove`), programs (`Run`), OS (`Mode`), releases (`Program`). The releases
port gets a name argument for `se-hook` (P12); this is the only port change.

## Tests

In `se/internal/agent/plugin/plugin_test.go`, in memory:

- G1 `TestThePluginIsGeneratedFromTheRegistry`: `plugin.json` has name `se`, the version, and the MCP entry `se`
  with `<install>/bin/se` and `mcp`; one skill per session word, exactly the eight of today; each skill's
  description holds the purposes of its commands; the agent files are byte for byte the release's.
- G2 `TestTheHookTable`: `hooks.json` holds exactly the rows of H; every command is under `<install>`; with
  `HookClient` false, no row names `se-hook`.
- G3 `TestEveryFileIsGenerated`: two runs give the same bytes; a changed manifest purpose changes its skill and
  nothing else.
- G4 `TestSkillBody`: the body names `se_cfg_get`, `se_cfg_set` and `$ARGUMENTS` for `cfg`.

In `se/internal/install/install_test.go`, with the fake programs and files ports:

- I1 `TestInstallRegistersThePlugin` (card, first half): the calls are marketplace add and install, in that order,
  with the generated folder; the lock holds each generated file; `README.md` is in the installed folder.
- I2 `TestOldHookLinesAreRemoved`: a `settings.json` with today's hook lines and one of the person's own: after the
  install, only the person's line remains; `~/.claude.json` has no `se` entry.
- I3 `TestRemoveTakesThePluginAway` (card, second half): uninstall and marketplace remove are called; the generated
  folder is gone; the person's settings lines stay.
- I4 `TestARefusedPluginCommandFails`: `claude plugin install` exits 1; the answer has its cause and `RUNME setup
  repair`; `settings.json` is not written by SE.
- I5 `TestUpgradeReinstalls`: a second install with a new version uninstalls first, then installs; `plugin.json`
  has the new version.
- I6 `TestNoHookClientInTheRelease`: a release source with no `se-hook`: the plugin has no `se-hook` row, and the
  install report warns.
- The old tests that check hook lines in `settings.json` change to the plugin. Each change is listed in the Output.

Real suite (`SE_REAL=1`), in `se/internal/install/real_test.go`:

- R1 `TestRealPluginInstalls` (IF1.g demonstration): a real `claude` with `CLAUDE_CONFIG_DIR` in a temporary folder.
  After install, `claude plugin details se@se` lists the eight skills, the two agents, the hook events of H and the
  MCP server `se`. After remove, `claude plugin list` has no `se`, and `settings.json` has empty
  `enabledPlugins` and `extraKnownMarketplaces`. No session runs, so no model call.

## Open

1. **DEC-U47 to DEC-U51 are not in `ch5/i2/records.md` of the base.** The file ends at DEC-U46. This design input
   follows the brief's text for DEC-U49 to DEC-U51. Hub, modules and pages do not touch this package.
2. **The session of an MCP call.** RG1.3 reads `SE_CHAT`. Claude Code sets no such variable for a plugin's MCP
   server that I know of. R1 can show what the server's environment holds; the answer goes to the Output.
3. **Project scope for a cloud box** (AB1 Open 2). This package installs at user scope only.
