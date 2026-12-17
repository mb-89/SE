---
id: MOD1.7
title: Hook duties from the modules
group: MOD1
kind: port
serves: [DEC-U88, MOD1 P11, MOD1 D14]
in: [MOD1.3, MOD1.6]
where: [se/internal/agent/plugin/, se/internal/install/, "<each module folder>/module.yaml", "<module folder>/agents/"]
estimate_min: 120
---
# MOD1.7 Hook duties from the modules

Outcome: SE's hook table is built from the `hooks:` entries of the modules, and each module brings its agent files.

Bottom line: the 12 rows of `plugin.Hooks()` move into the `module.yaml` of the module whose duty each row
serves, as `hooks:`. `plugin.Generate` builds `hooks.json` from the merged entries. The two agent files of
`se/internal/install/release/agents/` move into the folders of their modules, named in `agents:`. Two points need
you: P1 and P2. Each has a recommendation.

## For the person

1. **P1 Which module owns each row.** **Recommended:** the table below. The old `se hook <event>` rows and the
   hook forwarder serve the agent binding. The door's PreToolUse row serves the sentinel of Process, and
   `hooks/pre.sh` serves Process's shell guard. Rejected: all rows in the agent binding; Process's duties would
   then sit in another module.
2. **P2 Order.** Claude Code runs the hooks of one event side by side, so their order has no meaning.
   **Recommended:** `hooks.json` sorts the entries of an event by module and row; the test compares each event's
   entries as a set. Rejected: an `order:` field to keep today's order byte for byte.

## The rows

| Event | Matcher | Kind | Module |
|---|---|---|---|
| SessionStart | | `{install}/bin/se hook SessionStart` | agent |
| SessionStart | | `{install}/bin/se-hook --harness claude` | agent |
| UserPromptExpansion | | the door (HTTP) | agent |
| UserPromptSubmit | | the door (HTTP) | agent |
| PreToolUse | | `{install}/hooks/pre.sh` | process |
| PreToolUse | | the door (HTTP): the sentinel | process |
| PostToolUse, PreCompact, Stop, SessionEnd | | `{install}/bin/se hook <event>` | agent |
| PreCompact, SessionEnd | | the door (HTTP) | agent |

| Agent file | Module |
|---|---|
| `se.md` | agent |
| `se-prose-review.md` | process (the prose check, VC2.3) |

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| K1 | `hooks: [{event, matcher, command}]` or `{event, matcher, door: true}` in `manifest/1`; `{install}` stands for the installation folder. | The form of a row of table H. | |
| K2 | `agents: [<file>]`: the module's agent files, from its folder (`agents/<name>.md`). | MOD1 D14. | |
| K3 | `plugin.Hooks()` goes; `plugin.Input` takes the merged hook entries; `install` takes the agent files from the modules, not from `release/agents/`. | MOD1 P11. | |
| K4 | `HooksFile` keeps its checks: an unknown event or a bad matcher still refuses the plugin (H13). | | |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Hook duties | the plugin generator | `module.yaml`: `hooks:`, merged by `resolve` | - | rows of table H |
| Agent files | the installer | `module.yaml`: `agents:` and the files | - | the plugin's `agents/` |

## Tests

- T1 `TestHooksJSONHoldsTodaysRows` (card): the generated `hooks.json` holds, per event, the same entries as the
  `hooks.json` of today, taken before the move.
- T2 `TestNewDutyNeedsNoPluginChange` (card): a module with a new `hooks:` entry gives a `hooks.json` with that
  row; `plugin.go` is unchanged (the test runs on planted modules).
- T3 `TestAgentFilesFromModules`: the plugin's `agents/` holds the same two files, byte for byte.
- The existing plugin tests (H1 to H13) pass.
- Live: the PS3.7 and HUB1.11 real tests pass with the generated plugin.

## Open

- None. P1 and P2 were blessed as recommended.

## Red

- The golden `testdata/hooks.golden.json` was written from `plugin.Hooks()` before the move, in its own commit.
- The live tests generate their own plugin. Without the modules' rows in their `plugin.Input`, the two real Claude
  Code tests failed: `live_test.go:34: ... the force push ran`, and the log named no sentinel rule.
- T2 first planted the event `Notification`, which Claude Code does not have; `HooksFile` refused it (H13 holds).

## Design output

### For the person

- Outcome reached. `hooks.json` is built from the `hooks:` of Agent (10 rows) and Process (2 rows); per event it
  holds today's entries (T1). A new duty is a row in a module's `module.yaml` (T2). The two agent files sit in
  their modules' folders and reach the plugin byte for byte (T3).
- On the live path, a real Claude Code session with the generated plugin: `git push -f` and `git push
  --no-verify` were refused by the sentinel through the door, and a quiet session stayed guarded (PS3.7, HUB1.11).

### What I built

- `manifest/1`: `hooks: [{event, matcher, command, door}]` and `agents: [<file>]`; `resolve.Table` merges them.
- `se/modules.go` embeds `internal/*/agents/*.md` too.
- `plugin.Hooks(rows, install)` builds table H from the rows; `plugin.Input.Hooks`; the installer reads the agent
  files from the modules. `se/internal/install/release/agents/` is gone.
- Tests: T1 `TestHooksJSONHoldsTodaysRows`, T2 `TestNewDutyNeedsNoPluginChange` (`plugin`), T3
  `TestAgentFilesFromModules` (`install`).

### How it differs from the design input

- Nothing in the design. The live test rigs build their own plugin, so they pass the rows too.

### Findings

- `TestRealBandShowsTheHubDown` fails on night `4604e1d` too: 40 s after the kill the band does not show the hub
  down. → mb-89/SE#2731
- The story cases F10.vd and F10.vg fail with MOD1.6's lists built in; they wait for the person (MOD1.6).
  → mb-89/SE#2754

### Time

- **Work:** 45 minutes: the golden file, the fields, the rows, the plugin and installer, the tests, this file.
- **Overhead:** 25 minutes: the full suite, the real tests, the night check of the band test.
- **Lost:** 10 minutes: the test rigs' own plugin; the band test's failure on night.
