---
id: MS1.3
title: Start notice sees the new status bar
group: MS1
serves: [MS1, F1.b]
in: [AB1.3, AB5, AB1.5]
where: [se/internal/agent/start/identify.go]
estimate_min: 30
---
# MS1.3 Start notice sees the new status bar

Outcome: The start notice no longer says "This session shows no SE status bar" when the bar shows.

Bottom line: the start check now looks for SE's plugin with the band's module, at user scope, on a surface that
draws it. The old check for a `statusLine` that runs `se` is removed. A cloud session in the Claude app counts as a
surface now.

## For the person

- Where SE's band shows, the session start adds nothing: the terminal, a cloud session in the Claude app, VS Code
  and the desktop app. Headless runs (`claude -p`) and Copilot still get the notice.
- How SE knows: the entry point is one of `cli`, `remote`, `claude-vscode`, `claude-desktop`. The plugin `se` is in
  `<config>/skills/se/`, and its `hooks.json` names `./register.tsx`, which exists.
- Choice: check the files the install wrote. Rejected: a mark that the band ran, because the band draws after
  SessionStart (the reason AB1.3 gave for I9).
- Risk: Claude Code can turn plugin modules off (a rollout switch, seen in AB5). Then the band does not show, but
  the notice does not come either. SE cannot see that switch.

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Bar check | AB1.5's hook route (`bridgehead.identify`), at SessionStart | Go call `start.BarShows(dialect, env, files)` | dialect, `CLAUDE_CODE_ENTRYPOINT` (header `X-SE-Entrypoint`), `CLAUDE_CONFIG_DIR`, `HOME` | `bool` |
| Plugin read | `start.BarShows` | files port (`Read`) | `<config>/skills/se/.claude-plugin/plugin.json`, `hooks/hooks.json`, `hooks/register.tsx` | present and parsed, or not |

No hub name, no message type, no MCP tool. The answer to the harness does not change (AB1.3 I1).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| B1 | The surfaces are `cli`, `remote`, `claude-vscode`, `claude-desktop`. Any other value, empty included, is no band. | AB5: the band is an `AbovePrompt` row; AB5.3 saw it in the Claude app (`remote`). A headless run has no prompt. | Only `cli` (AB1.3 I9): the statusLine was terminal only; the band is not. |
| B2 | The band is there when the plugin `se` is in the skills folder of the config folder, its `hooks.json` names `./register.tsx` in `modules`, and the module file exists. | AB1.1 installs there (`install.pluginDir`); AB5 ships the band as that module. A cloud session loads user scope only (AB5.3). | A project copy in `.claude/skills/se/`: AB5 removed it, and a cloud session skips it before trust. |
| B3 | The `statusLine` check goes (DEC-U52). | AB5 replaced the status line (DEC-U61). No `se` command draws a status line. | Keep both checks: an old path beside the new one. |
| B4 | The names `se` and `./register.tsx` are constants in `start`. A test of the installer ties them to the plugin it writes. | `start` stays light: it runs on each SessionStart within its cost budget (AB1.3 I8). | Import `plugin` and `statusbar` into `start`: the registry and the embedded mod for two strings. |

## Tests

- T10 `TestWhenTheBarShows` (start), new table: the four surfaces with the band; headless, `sdk-ts`, empty and unknown
  entry points; no plugin; the old status line only; no module; module file missing; broken `hooks.json`; no
  `plugin.json`; another plugin's name; a project copy only; `CLAUDE_CONFIG_DIR` with and without the plugin.
- T6 `TestCopilotHasNoBar` and T8 `TestIdentifyCost`: now with the band's files.
- T9 `TestBarShowsNothingAdded` (bridgehead): terminal and cloud session with the band; startup, clear and resume
  add nothing but AB4.3's restate; with no band, the notice comes.
- B4 `TestInstalledBandIsSeenAtStart` (install): before the install, no band; after it, `BarShows` is true.
- T1 and T4 (bridgehead) now run with no band, since a cloud session with the band is silent.

## Red

- T10: `terminal with the band: BarShows = false; want true`, the same for cloud, VS Code, desktop and
  `CLAUDE_CONFIG_DIR`, and `the old status line only: BarShows = true; want false`.
- T9: `remote startup with SE's band: exit 0, stdout "{…This session shows no SE status bar…}"; want exit 0 and ""`.
- B4: `after the install: BarShows = false; want true: the plugin se with the band's module is in /h/.claude/skills/se/`.
- The AB1.2 recordings (`TestARecordedSessionPassesThrough`, `TestRecordedSessionSameVerdicts`,
  `TestResumeRestatesStartDoesNot`) failed the same way on the bar world: the notice came.

## Design output

### For the person

- **Outcome reached on the live path.** After `RUNME setup install` here, a SessionStart through the installed
  `se-hook` and the daemon gave no output for entry points `remote` and `cli`. For `sdk-cli` it gave the notice.
- Built as designed (B1 to B4). The old `statusLine` rule is gone.
- Seen on the way: a second `RUNME setup install` at the same version keeps the old `se` and `se-hook`. I had to run
  `setup remove --all` first. MS1.4 takes that finding.

### What was built

- `se/internal/agent/start/identify.go`: `BarShows` checks the surfaces and the plugin files; `config` gives the
  config folder; `surfaces`, `plugin`, `module`. The `program` and `settings` helpers are removed.
- Tests: `start/identify_test.go` (`band` helper, T10 table), `bridgehead/identify_test.go` (`seBand`, T9 with
  `remote`), `install/plugin_test.go` (B4).

### Differences from the design input

- None.

### Findings

1. A same-version reinstall does not replace the programs. → MS1.4 (mb-89/SE#2676) records and routes it.
2. The identity context still says "This session shows no SE status bar". The words are right for the no-band path,
   so they stay. → no issue: the text is correct where it shows.
3. VS Code and the desktop app draw the band per the mod API, but no person has seen it there yet (AB5 open point).
   If a surface does not draw it, the notice must come back there. → mb-89/SE#2672: the milestone's check on a
   machine covers it.

### Decided without a person

- B1, the four surfaces. Sure: medium. `remote` is seen (AB5.3); VS Code and desktop come from the API only.
- B2, user scope only. Sure: high. It is where AB1.1 installs.

### Time

- **Work:** 20 min (tests, `BarShows`, live check).
- **Overhead:** 15 min (reading AB1.3, AB5, AB5.3; full test runs; this file).
- **Lost:** 5 min (the first live check ran old programs, because the reinstall kept them).
