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

- P1, P2 above.
