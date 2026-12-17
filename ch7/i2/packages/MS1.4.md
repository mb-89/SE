---
id: MS1.4
title: Install test in a clean container
group: MS1
serves: [MS1]
in: [MS1.1, MS1.3, AB1.1, AB1.5, AB5]
where: [se/internal/install/install.go, ch7/i2/packages/MS1.4.md]
estimate_min: 45
---
# MS1.4 Install test in a clean container

Outcome: The plugin installs, the hooks and MCP tools load, and the status bar shows; each failure has an issue.

Bottom line: in this cloud container, `RUNME setup install` from the branch installs SE in about 2 s with Go
present. A real Claude Code session then loads the plugin `se`, its 14 MCP tools, its hooks and the band's module.
One failure was small and is fixed: a second install of the same version kept the old programs.

## For the person

- What works, seen in a real `claude -p` session: plugin `se@skills-dir` loaded; MCP server `plugin:se:se`
  connected with 14 tools; agents `se:se` and `se:se-prose-review`; 10 `/se:` skills; all hook events answered.
- The band's module `se@skills-dir` loaded with `session.start` and `ui.render`, after a 74 ms wait for Claude
  Code's rollout flag. The feed holds SE's version; the counts are `??` (MS1.1).
- Fixed here: a reinstall from another branch at the same version now replaces `se` and `se-hook`.
- Not fixed, routed: the old start report still comes from `se hook SessionStart`; the running hub daemon keeps the
  old program after a reinstall; this cloud environment's setup script still carries the old `se-band`.

## Interfaces

No new way in or out. The fix changes the answer of `RUNME setup install`: a line `se <version>: another build;
replaced <files>` when the build's programs differ from the lock's hashes (`apm.lock`, `files`).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| R1 | When the install's target is the installed version, compare each SE file of the release with its hash in the lock. Any difference rewrites SE's files. | Development builds keep version 7.2.0. Without this, a branch's new code never reaches `~/.se/bin` (seen live). | A version bump per build: no release process yet. `setup remove --all` first: the person would not know to do it. |
| R2 | Do not restart the hub daemon in this card. | No stop command exists; a restart touches the hub's start and its lock. Bigger than a fix. | Kill the process by name from the installer: a guess at which process is SE's. |
| R3 | Do not remove the old `se-band` folder in the installer. | DEC-U66: no migration code. The folder comes from the environment's setup script. | A cleanup step in `setup install`. |

## Tests

- R1 `TestNewBuildSameVersionReplacesPrograms` (install): install; another build of 7.2.0 (the fake's new `Build`
  mark); install again. `bin/se` and `bin/se-hook` hold the new build; the answer says "replaced"; a third install
  replaces nothing.

## Red

- R1: `bin/se after another build of 7.2.0: "#!/bin/sh\n# the se program (fake)\n"; want the new build "#!/bin/sh\n# the se program (fake) 2\n"` (the same for `bin/se-hook`), and `answer ""; want a line that says SE's files were replaced`.

## Design output

### For the person

- **Outcome reached, with routed failures.** Plugin, hooks, MCP tools and the band's module load in a real session
  in this container. Each failure below has an issue.
- **Fixed (R1).** Live: the reinstall said `se 7.2.0: another build; replaced bin/se`, and `~/.se/bin/se` equals the
  new build. The next run replaced nothing.
- **Most important for tomorrow.** After a reinstall, stop the old hub daemon (`pkill -f '.se/bin/se hub'`), else
  hooks still run the old code. Hooks keep it busy, so it never stops idle.

### What I did

1. `sh RUNME.cmd setup install` on the branch: about 2 s (Go and the module cache were there). It wrote `~/.se/`
   (programs, agents, checks, `hooks/pre.sh`, `apm.lock`), `~/.config/se/hook.json` and the plugin in
   `~/.claude/skills/se/`. It left `~/.claude/settings.json` absent, as designed.
2. `claude plugin list`: `se@skills-dir` 7.2.0, user scope, loaded. `claude plugin validate`: passed with warnings.
3. `se mcp`, by hand: `initialize` gives `se 7.2.0`; `tools/list` gives 14 tools.
4. `SE_REAL=1 go test ./internal/agent/plugin/`: `claude plugin test` runs the band's 7 cases; all pass.
5. Two `claude -p` sessions (Claude Code 2.1.351) with a debug file. The second ran `echo` with Bash and called
   `mcp__plugin_se_se__se_help`.

### What each part did in the real session

| Part | Seen |
|---|---|
| Plugin | `se@skills-dir` admitted at user scope; 2 agents, 10 skills |
| MCP | `plugin:se:se` connected; 14 tools in the session; `se_help` answered "not built yet" (no help element yet) |
| SessionStart | `se-hook`: exit 0, no output (band present, MS1.3); old `se hook SessionStart`: exit 0, the old start report |
| UserPromptSubmit | HTTP hook to the local door: 200, `{}`; the feed was written |
| PreToolUse | Bash: `pre.sh` 145 ms; MCP call: HTTP hook 200 `{}` and `pre.sh` |
| PostToolUse, Stop | old `se hook`: exit 0, about 100 to 150 ms each |
| Band module | not loaded at engine start (rollout flag not yet answered), loaded 180 ms later with `session.start`, `ui.render` |
| Feed | `.se/status.json` = `{"v":1,"version":"7.2.0","counts":{}}` |

### After the merge of night with PS3.7 and WQ1.6

- A new `claude -p` session on the merged build: MCP `plugin:se:se` connected with 14 tools; `PreToolUse:Bash` now
  goes to the door (HTTP 200) as well as `pre.sh`; all hooks exit 0. The old start report still comes (finding 3).
- `se status` names the project here (WQ1.6).

### Findings

1. Fixed: a reinstall of the same version kept the old programs (R1). → mb-89/SE#2676
2. The hub daemon keeps running the old program after `setup install` and after `setup remove --all` (it ran on with
   its file deleted). Hooks touch it, so the 30 min idle stop never comes. → new card: The hub daemon follows a new
   install
3. The old `se hook SessionStart` still adds its start report to every session: "SE 7.2.0, a systematic engineering
   agent. Docs: https://github.com/mb-89/SE / mode: SE / no steps done; out of date: kickoff, 6.1-6.3; next:
   kickoff". It repeats the identity that MS1.3 removed, and its step model is the old one. → new card: Remove the
   old start report of se hook SessionStart
4. This container also loaded the old `se-band@skills-dir` 0.1.0, from the cached image. Both band modules loaded,
   so the session draws two bands. The environment "general" still runs AB5.3's copy script; MS1.2 asks the person
   to replace it with the install line. → mb-89/SE#2674 (closed; the environment change is the person's)
5. `pre.sh` costs about 145 ms per tool call, and the old `se hook` about 100 to 150 ms on PostToolUse and Stop.
   → mb-89/SE#2730
6. `se_help` and `se help` answer "not built yet". An agent that follows the README's `/se:help` gets an error.
   → no issue: the help element is a planned package; MS1 does not need it.
7. A `claude -p` run started inside this cloud session inherits `CLAUDE_CODE_ENTRYPOINT=remote`, so it gets no
   notice. → no issue: no person reads a nested headless run.
8. Claude Code holds plugin modules until its rollout flag answers. Here it took 74 ms and the band loaded. In AB5's
   fresh config folder it did not load. → no issue: the harness's switch; AB5 already names the risk.

### Decided without a person

- R1, compare with the lock's hashes. Sure: high. The lock already holds them.
- R2 and R3, route the daemon restart and the old band. Sure: medium. Both are small to do by hand tomorrow.

### Time

- **Work:** 30 min (install runs, the two sessions and their reading, R1 test and fix, live check).
- **Overhead:** 15 min (reading the install code and the hook table, the full test run, this file).
- **Lost:** 5 min (finding that the old daemon still served after the reinstall).
