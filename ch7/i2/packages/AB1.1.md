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

Outcome: a person who installs SE finds SE's hooks, its MCP tools, its `/se:` commands and its agent in every
Claude Code session, and one removal takes them all away.

Bottom line: the installer generates one Claude Code plugin named `se` from the registry and installs it with Claude
Code's own plugin command. The plugin holds SE's hooks, the MCP entry `se mcp`, the `/se:` skills and the agent
files. Uninstall removes it as one unit. Today's hook lines in `settings.json` go away.

## For the person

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
| UserPromptSubmit | all | `se-hook` | AB6's note to the agent (AB6 finding), and a typed `/se-config` (C33). |
| PreToolUse | `Bash\|Write\|Edit\|MultiEdit\|NotebookEdit` | `hooks/pre.sh` | Today's guards (`checks.Guard`): the tools it reads. |
| PreToolUse | `Skill\|CronCreate\|ScheduleWakeup\|SendMessage\|RemoteTrigger\|mcp__.*` | `se-hook` | AB6's sender check. All tools once PS3 answers `guard/check`. |
| PostToolUse | `Write\|Edit\|MultiEdit` | `se hook PostToolUse` | The checks of the changed file. |
| PreCompact | all | `se hook PreCompact` and `se-hook` | Hand-over (today) and `session/events`. |
| SessionEnd | `clear` | `se hook SessionEnd` | Hand-over before a clear. |
| SessionEnd | all | `se-hook` | `session/events`. |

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
   server. A probe showed `CLAUDE_CODE_SESSION_ID` in the server's environment. In a nested run, though, that value
   was the parent session's. So it is not shown to name the server's own session. Still open, for RG1.3's next step.
3. **Project scope for a cloud box** (AB1 Open 2). This package installs at user scope only.

## Red

The tests ran first against stubs: `Generate` gave no files, and the installer still wrote today's hook lines.

- G1 `TestThePluginIsGeneratedFromTheRegistry`: `plugin.json: unexpected end of JSON input`.
- G2 `TestTheHookTable`: `hooks.json: unexpected end of JSON input`.
- G3 `TestEveryFileIsGenerated`: `no skills/cfg/SKILL.md among 0 files`. It first passed on the stub (two empty maps
  are equal), so the test now needs the cfg skill first.
- G4 `TestSkillBody`: `skills/cfg/SKILL.md has no "name: cfg\n"` (and `se_cfg_get`, `se_cfg_set`, `$ARGUMENTS`).
- I1 `TestInstallPlacesThePlugin`: `/h/.claude/settings.json is written; SE writes only its plugin folder` (and
  `~/.claude.json`, `agents/se.md`), `README.md in the installed folder: not found`, `bin/se-hook: not found`.
- I2 `TestConfigFolderIsHonoured`: `plugin.json in the config folder: not found`.
- I3 `TestRemoveTakesThePluginAway` passed on the stub: nothing was written, so nothing was left. The mutation
  check below guards it.
- I4 `TestUpgradeGeneratesAgain`: `plugin.json after the upgrade:` (empty), `a skill of the old plugin stays`.
- I5 `TestRepairWritesThePluginAgain`: `verify: []`.

Mutation checks after green, one at a time:

- `register` keeps files the new plugin does not have: I4 fails.
- `unregister` does nothing: I3 and `TestAgentFiles` fail.
- `CLAUDE_CONFIG_DIR` is ignored: I2 fails.
- `registered` does not compare the number of files: I5 fails (a missing agent file).
- The `UserPromptExpansion` row is gone from table H: R1 fails (`no answered UserPromptExpansion hook`).

## Output

### For the person

- Outcome reached: a real Claude Code loads SE's plugin with the agent `se:se`, the `/se:` skills, the MCP server
  `se` (connected) and SE's hooks. `RUNME setup remove --all` takes all of it away.
- **Changed from the blessed design: the plugin folder goes into Claude Code's skills folder** (`~/.claude/skills/se`,
  or `CLAUDE_CONFIG_DIR`). Claude Code loads it there at user scope as `se@skills-dir`. No `claude plugin` command
  runs, and SE writes no settings. Why: the integrator reported that a cloud session loads only user-scope plugins,
  from this folder. So one route works on a machine and in the cloud. Rejected: the marketplace route of P2, which
  needs the harness's command and a cached copy, and is not tested in the cloud. Risk: managed settings can block
  this folder.
- No migration (DEC-U66): an older SE's hook lines in `settings.json` and its `~/.claude/agents/se.md` stay. On an
  upgraded machine every hook then runs twice, until the person removes the old lines or asks an agent to.
- A session start now shows two SE texts: the old start report and AB1.3's notice. The real run showed both. This
  goes against DEC-U62; the package that moves the old start to `se-hook` must drop one.
- Until AB6 merges, `se-hook` passes a typed `/se:` line on to the agent as a skill. Today's typed-command route
  (`se hook UserPromptExpansion`) is no longer registered.

### What was built

- `se/internal/agent/plugin/plugin.go`: `Generate` (the plugin's files from the registry, the version, the installed
  folder and the agent files), `Hooks` (table H) and `Name`. A skill body names each command's MCP tool, or `se
  <name>` in the shell when the command has no tool place, then the manifest's `session` text.
- `se/internal/install/harness.go`, rewritten: `register`, `unregister` and `registered` for Claude Code write,
  remove and compare the plugin folder whole. A file the plugin no longer has is removed. Copilot keeps its agent
  files. `Agent(h)` gives `se:se` for Claude Code and `se` for Copilot. Today's `settings.json` and `~/.claude.json`
  code is deleted.
- `se/internal/install/install.go`: the programs `bin/se` and `bin/se-hook` come from the release source; `verify`
  says "SE is not registered in claude". `release/README.md` is new and goes into the installed folder (AB1.3).
- The releases port: `Program(name)`. `RUNME` and `RUNME.ps1` build `se-hook` beside `se`.
- `--agent se:se` in the install's session start, the showcase (`app/showcase.go`) and the benchmark
  (`learn/bench.go`).

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass. `SE_REAL=1 go test ./internal/install ./cmd/se-hook` passes.
`GOOS=windows go build ./...` passes.

### Tests

- `se/internal/agent/plugin/plugin_test.go`: G1 to G4 as designed.
- `se/internal/install/plugin_test.go`: I1 `TestInstallPlacesThePlugin`, I2 `TestConfigFolderIsHonoured`, I3
  `TestRemoveTakesThePluginAway`, I4 `TestUpgradeGeneratesAgain`, I5 `TestRepairWritesThePluginAgain` (a changed, a
  stray and a missing file).
- `se/internal/install/real_test.go`, R1 `TestRealPluginLoads` (`SE_REAL=1`, about 2.5 s). It builds `se` and
  `se-hook`, installs into a temporary home with real files, and starts a real Claude Code there. The model address
  is a closed local port, and the test stops at the init line, so no model call happens. It checks the plugin
  `se@skills-dir`, both agents, the skills, the MCP server `plugin:se:se` as `connected`, and both SessionStart
  programs. It also checks that `se-hook` answered UserPromptSubmit and UserPromptExpansion. After `remove --all`,
  the plugin folder is gone and a new start loads no plugin `se`.

How each place was tested:

- **On a machine:** R1 is the machine case. Claude Code reads its config folder, and the installer writes there.
- **In a cloud session:** R1 ran in a cloud container, with the same Claude Code (2.1.346). Its config folder was a
  temporary one, and the folder that loads is the one AB5.3's setup script fills. A fresh cloud session that
  starts with SE installed was not tested; no tool here starts one with a setup script.

### Old tests changed, and why

| Test | Change | Why |
|---|---|---|
| `install` `TestClaudeHasNoMCPEntry` | deleted | CR-13 #814 (no MCP entry) is replaced by DEC-3d; the removal of an older entry is migration (DEC-U66). |
| `install` `TestRepair` | the `settings.json` half removed | I5 covers the plugin. |
| `install` `TestAgentFiles` | the plugin's `agents/` for Claude Code, `~/.copilot/agents/` for Copilot | P9. |
| `install` `TestSessionGetsTheTerminal`, `app` `TestShowcaseHandsOverTheTerminal`, `tests` `TestAgentArgs` | `--agent se:se` | Claude Code names a plugin's agent `se:se`. |
| `install` `TestNoHarness`, `TestExecutable`, `TestProgram` | the plugin's `plugin.json`; `bin/se-hook`; `Program("se")` | The new paths and the port's argument. |
| cases `C21.u1b`, `C21.u14`, `C21.u1l` | `--agent se:se`; the agent file in the plugin | The same. |
| cases `F17.vb`, `F10.ve` | the plugin folder; the breach is a changed `hooks/hooks.json` | `settings.json` holds no SE line now. |

### Differences from the design input

1. Registration in the skills folder, not the marketplace (above). P2, P3, P5 and P6 fall away: no harness command
   is run, so none can be refused. The "Interfaces" rows "Install in the harness" and "Remove" become file writes
   and removals through the files port. "Registered check" compares the folder with the generated plugin.
2. P4 is dropped (DEC-U66, no migration).
3. P12's fallback is dropped. RUNME builds `se-hook` beside `se`, so the release always has it. I6 is not written.
   An install with no `se-hook` fails like one with no `se`.
4. R1 starts a real session up to its init line, in place of `claude plugin details`. This proves more: the MCP
   server connects and the hooks answer.

### Decisions taken alone

- The skills-folder route (high: tested in a real Claude Code; medium for a fresh cloud session).
- No migration of old hook lines (high: DEC-U66 says so).
- `se-hook` always in the release (high).
- `Agent(h)` as the one place for the agent's name (high).
- The skill body's wording (medium: the agent reads it only when it calls the skill itself).

### Findings for later packages

- AB5.3 and the environment setup: `RUNME setup install` writes the plugin into `~/.claude/skills/se` itself. The
  setup script can run the install and needs no copy step.
- Stories 2, 3 and 4 say `claude --agent se`. With the plugin, the name is `se:se`. The stories are not changed here
  (rule); the person decides.
- The old start (`state.Start`) and AB1.3's notice both print at SessionStart (DEC-U62). The package that moves the
  start to `se-hook` should drop one.
- PS3 and AB4.1: table H gives `se-hook` only the prompt-sending tools on PreToolUse. Change the matcher to all tools
  when `guard/check` has a responder (one row in `plugin.Hooks`).
- Copilot: DEC-3a binds a generator per harness. Copilot reads the same plugin format; a spike should check its hook
  and agent names before SE writes a Copilot plugin.
