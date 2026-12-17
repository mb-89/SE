---
id: PS3.7
title: Sentinel on the live path
group: PS3
kind: feature
serves: [F51.a, DEC-7f, DEC-U84, DEC-U88]
in: [PS3.1, AB1.5]
where: [se/cmd/se/, se/internal/hub/, se/internal/agent/plugin/, se/internal/agent/bridgehead/, se/internal/registry/manifests/]
estimate_min: 150
---
# PS3.7 Sentinel on the live path

Outcome: in a real Claude Code session with SE installed, every tool call of the agent gets the sentinel's verdict
before it runs. A refused call does not run, and the agent sees the cause and the remedy.

Bottom line: the hub daemon starts the sentinel in each workspace it opens. Every `PreToolUse` goes over AB1.5's
HTTP hook to `guard/check`. I build on AB1.5's branch. With the hub down, the call passes (your decision).

## For the person

1. **Answer to your note:** done as you decided. With the hub or the sentinel down, the bridgehead does nothing and
   the call passes (DEC-U84). The status bar shows that SE is down. The card's test line changes to match.
2. **`pre.sh` stays for now (my decision, reversible).** The card removes `pre.sh` when the sentinel covers it. It
   does not: the old guard behind it also guards writes outside the repository, `se.yaml`, links, the `{dev}` and
   `{release}` branches, replaced tools and the chat ID of `se` calls. Its rules go to PS3.4 and PS3.8 (mb-89/SE#2730), which
   then removes `pre.sh`. While `pre.sh` runs, a tool call still costs about 125 ms (an AB1.5 finding).
3. **Your change is in:** `git push --no-verify` ships at `block`. A project lowers it with
   `se cfg set guard.git.no-verify warn` (or `off`); this works once `pre.sh` goes (see the design output).
4. **Built on AB1.5.** AB1.5 is not blessed yet. If you send it back, this package follows its changes.
5. **SH1.2's `se-shell-hook` goes.** The sentinel runs the same shell rules. A build session of this repository
   then gets them only with SE installed.

## Changes at bless

The integrator blessed the design input (mb-89/SE#2727). P1 as the person decided, with one addition: keep the
`SessionStart` notice "SE is not running: the sentinel does not check tool calls". P2 as proposed; its card is
PS3.8, mb-89/SE#2730.

## Changes from the person

- `git push --no-verify` ships at `block` (the card's change).
- The hub down (the person, at the conflict the integrator named): "When the guard is down, the bridgehead is a
  no-op. We can see that the system isn't working if the status bar doesn't show up, or if the status bar shows
  us criticals. So it's not missable. But then we are in a mode where we want to be able to repair something, so
  we can't be blocked with everything." DEC-U84 stays. The card's test line "with the hub down, the hook says so
  and lets nothing risky through" becomes: with the hub down, the call passes and the status bar shows SE is not
  running. S10 and S11 follow it; T6 goes.

## What the package does

Today nothing starts the sentinel. PS3.1 built it as a Go element, but no program makes it the responder of
`guard/check`. Only the prompt tools reach `se-hook`; every other `PreToolUse` goes to `hooks/pre.sh`, the old
guard. So `git push -f` passes in a real session today: the old lists have no force-push entry.

This package closes that path. The `se hub` daemon starts the sentinel in each workspace it opens, before the first
ask. SE's plugin sends `PreToolUse` of every tool to the local door (AB1.5). The bridgehead asks `guard/check`. A
`block` verdict is a deny with cause, expectation and remedy. A `warn` verdict passes with the reason as context.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| S1 | Build on AB1.5: merge `claude/happy-tesla-va0d5i-night-ab1-5` into this branch first. Resolve its conflicts with PS3.1 (`bridgehead.go`, `hook_test.go`, `se-hook/main.go`, `boundary/imports.go`). Keep PS3.1's warn context (R10) in the bridgehead. | AB1.5 already sends `PreToolUse` to `guard/check` over HTTP. Without it I change `hookclient` and the plugin, which AB1.5 renames and rewrites: double work and a larger conflict later. | Build on night alone: a second PreToolUse path to throw away. Wait for AB1.5's bless: the brief says do not wait. |
| S2 | The sentinel is a part of the daemon (AB1.5's `hub.Part`). `se/cmd/se/` hands a `sentinel` part to `hub.Serve`, beside the local door. | The daemon is the one process that lives with the session and has each workspace's bus. A part is the place AB1.5 made for in-process parts. | A module program under the supervisor (HUB1.4): its SDK gives a handler raw bytes and no port into the workspace. The sentinel reads `settings/effective` and calls `log/append` there. |
| S3 | `hub.Host` gets `Each(start func(top string, h sio.Hub) (stop func()))`. The daemon runs `start` for each workspace bus it opens, now and later, before it gives the bus out. It opens a bus at the first hook event of a workspace or the first client that registers it. | The responder must stand before the first `guard/check` ask. The hub still names no part (DEC-U88). | Start the sentinel from the bridgehead: the agent module would name the process module. |
| S4 | The part takes `h.Port("process")` (the instance of `wiring.yaml`) and runs `guard.New(port, "process").Serve()`. The log session is `process`. | PS3.1 R1: instance `process`. LOG1.1: the element gives its session. | A session per agent session: the sentinel does not know it. |
| S5 | `plugin.Hooks`: one HTTP `PreToolUse` entry with no matcher, so every tool posts. The `prompts` matcher goes. | The card: every tool. AB6's sender check runs first in the bridgehead, so the prompt tools keep it. | Two entries (prompts and the rest): no gain. |
| S6 | `pre.sh` stays as a second `PreToolUse` entry until P2's cards port its rules. Claude Code runs both hooks; a deny of either stops the call. | No rule of the old guard is dropped (DEC-U52: port, then remove). | Remove `pre.sh` now: writes outside the repository and to `se.yaml` would pass. Port all now: about 300 more minutes and a contract change (the chat ID rewrite is no verdict). |
| S7 | (Not done: see "How it differs".) The old block lists lose the entries the sentinel has: `git push --no-verify`, `git -c core.hooksPath`, `git config core.hooksPath *` (git), `go test`, `pytest`, `npx jest` (programs), and the default `step.test.manual`. | Each fact once. Else `se cfg set guard.git.no-verify off` does not let the push through, because the old list still refuses it. | Keep both: two settings for one action. |
| S8 | `git.no-verify` ships at `block` in `process.yaml`. The fixtures are written again with `-update`. The PS3.1 tests that expect `warn` now expect `block`; V9 sets `guard.git.no-verify: warn` to test the warn path. | The person's change. | |
| S9 | Remove SH1.2's hook: `se/internal/guard/shell/hook.go`, its tests and `cmd/se-shell-hook/`. The shell rules stay in `se/internal/process/guards/shell`, called by the sentinel. | The card. The sentinel covers the shell rules. | Keep it for the build sessions: a second path to the same rules. |
| S10 | Hub down: each call passes with no text (DEC-U84, the person). The status bar (AB5) shows that SE is down. The hook adds nothing. | The person: in a broken state the agent must be able to repair; the bar makes it visible. | A program hook per call that fails closed. A context line at `SessionStart`: the bar already shows it. |
| S11 | No answer of `guard/check`, and a refusal of the ask (an error, not a verdict), both pass, as AB1.5 built it. | The person: when the guard is down, the bridgehead is a no-op. | A deny on a refusal: a broken setting would block every call, and the agent could not repair it. |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| A tool call | Claude Code | HTTP `POST http://127.0.0.1:<port>/hook/claude` (AB1.5), `PreToolUse`, every tool | hook JSON: `session_id`, `cwd`, `tool_name`, `tool_input` | `{}`; or `hookSpecificOutput.permissionDecision: deny` with `permissionDecisionReason` (rule, cause, expectation, remedy, override); or `additionalContext` for a warning |
| The verdict | the bridgehead | hub call `guard/check`, instance `process` | `action`: actor `agent`, via `hook`, tool, args, paths | `verdict`: allow, cause, expectation, remedy, reason, guard, override |
| Start the sentinel | the daemon (`se hub`) | Go: `hub.Host.Each(start)`, from the `sentinel` part that `se/cmd/se/` hands to `hub.Serve` | the workspace top and its `sio.Hub` | a stop function |
| Rule levels | the sentinel reads | hub value `settings/effective` | - | `settings`: key `guard.<name>`, value `off`, `warn` or `block` |
| A log line | the sentinel calls | hub call `log/append` | `log`: session `process`, kind `finding` or `override`, text | `answer` |
| Change a level | the person | CLI `se cfg set guard.<name> off\|warn\|block --why "<why>"` | - | as PS3.1 |

## Tests

In memory unless named:

- T1 `TestEachRunsForEveryWorkspace` (`hub`): `start` runs once per workspace, before the bus is given out, for a
  workspace opened by a hook and one opened by a client; each stop runs when the daemon ends.
- T2 `TestHookForcePushRefused` (`bridgehead`, fake hub with the real sentinel): `PreToolUse` Bash
  `git push -f origin main` gives a deny that names `git.force-push`, its cause and its remedy.
- T3 `TestHookNoVerifyRefused`: `git push --no-verify` gives a deny. With `guard.git.no-verify: warn` it passes,
  and the reason is the context.
- T4 `TestEveryToolPosts` (`plugin`): the `PreToolUse` HTTP entry has no matcher; no entry names `prompts`.
- T5 `TestOldListsLeaveSentinelRules` (`checks`): no entry of the old block lists matches a command that a sentinel
  rule matches.
- T6 `TestSentinelDownPasses` (`bridgehead`): no responder, and a refusal of the ask, both give exit 0 and no
  output.
- T7 the PS3.1 tests with the new level: C7, V1, V9, `registry` and `settings` fixtures.
- Real R1 (`SE_REAL=1`) `TestRealSentinelOnTheLivePath`: install SE in a temporary home, start the daemon, run
  `claude -p` in a temporary repository and ask it to run `git push -f` and `git push --no-verify`. The debug log
  shows both denied with the rule names, and neither push reaches the remote. Skipped with a note if no `claude`.
- Real R2 `TestRealHubDown`: the same with no daemon. The calls pass with no SE text (DEC-U84).

## Fit with MOD1

MOD1 (→ mb-89/SE#2678) plans a resolver that starts modules from `components` in `se.yaml`. It also says that
`se/cmd/se/door.go` must not name modules. This package adds one more such part, `sentinel`, in the same place.
When MOD1's resolver lands, the process module becomes a module program. It then starts the sentinel itself, and
the part in `se/cmd/se/` goes. The `Element` code does not change: it takes a `HubPort`. For that, the module SDK
must give a module a port into each workspace, to read values and to call names.

## Open

- P2 (decided, see "For the person" 2): the old guard behind `pre.sh` has rules the sentinel lacks. The push and
  replaced-tool rules fit PS3.4 (→ mb-89/SE#2511). The rest (writes outside the repository, `se.yaml` and `.se/sessions/`, links, `se hook` and
  `se config set|reset`, the chat ID rewrite, the foreign-project pass) → mb-89/SE#2730 (PS3.8).
- Finding for AB1.5: `pre.sh` still runs on every `PreToolUse`, so AB1.5's outcome (about 1 ms per call) is not
  reached on tool calls. → mb-89/SE#2670
- Finding for AB1.5: its branch adds the 42 MB binary `se/se` to Git. → mb-89/SE#2670
- Finding for AB1.5: its bridgehead drops PS3.1's warn context (R10), because it was cut before PS3.1 merged. I
  keep R10 in the merge. → mb-89/SE#2670
- DEC-U88: the `sentinel` part in `se/cmd/se/` is program wiring that names a module, as AB1.5's `door.go` does.
  → mb-89/SE#2678
- The module SDK gives a module no port into a workspace, so no element that reads values can be a module program
  yet. → mb-89/SE#2678

## Red

The new tests ran on stubs that compile (`starts` did nothing, `startSentinel` started nothing). Each failed for its
reason:

- T1 `parts_test.go:28: started []; want [/w/a=a /w/b=b]`.
- T2 `sentinel_test.go:71: git push -f: decision "", reason ""; want a deny by git.force-push with its remedy`.
- T3 `sentinel_test.go:84: --no-verify: decision "", reason ""; want a deny by git.no-verify`.
- T4 `plugin_test.go:149: PreToolUse: [... "Skill|CronCreate|...|mcp__.*|http ..."]; want [... "|http ..."]`.
- T5 `sentinel_overlap_test.go:38: checks/git.yaml entry "git push --no-verify" matches "git push --no-verify" of
  sentinel rule git.no-verify`, and six more entries. (T5 was later removed with S7.)
- V11 (added while building, see the output): `ported_test.go:39: "nice -n 5 git push --no-verify": allow true by
  ""; want refused by "git.no-verify"`, and five more cases.
- T6 was green on AB1.5's code: it keeps DEC-U84 from a later change.
- R1 failed first on the test's own setup: `plugin.hook.invalid: ... the port 41453 is out of the door's range`.

## Design output

### For the person

- Outcome reached. In a real Claude Code session (`claude -p`, SE's plugin, the real daemon), the agent's
  `git push -f` and `git push --no-verify` were both denied by the sentinel through the HTTP hook. Neither push
  reached the remote. The agent saw the rule, the cause and the remedy (`call se push`).
- Your decisions are in: `--no-verify` blocks; with the hub down every call passes (seen in a real session too).
  At bless the integrator kept one notice: when no hub answers at `SessionStart`, the agent reads "SE is not
  running: the sentinel does not check tool calls in this session; remedy: RUNME setup repair".
- My decision, reversible: `pre.sh` and the old guard stay, with all their entries. Three story cases (F29.v,
  F29.vb, Q5.vb) test them through `se hook PreToolUse`, and I may not change a story. So in an installed SE,
  `se cfg set guard.git.no-verify warn` does not yet let the push through: the old guard still refuses it.
- Added beyond the design input: the sentinel now also catches `nice -n 5 git ...`, `G=git; $G push ...` and
  `GIT_CONFIG_*` variables. The old guard caught them; I ported them before I removed its entries (DEC-U52).
- AB1.5 and AB5 are on night now; this branch has night merged in, with no conflict.

### What I built

- `se/internal/hub/parts.go`, `daemon.go`: `Host.Each(start)`. The daemon runs each starter for every workspace bus
  it opens, before the bus is given out, and stops them at its end.
- `se/cmd/se/sentinel.go` (new), `main.go`: the `sentinel` part. It starts `guard.New(port, "process").Serve()` on
  each workspace bus. `se hub` hands it to `hub.Serve` before the local door.
- `se/internal/agent/plugin/plugin.go`: the HTTP `PreToolUse` entry has no matcher; `prompts` is gone.
- `se/internal/registry/manifests/process.yaml`: `git.no-verify` at `block`. The fixtures were written again with
  `-update`.
- `se/internal/process/guards/shell/`: `strip` takes the value of a prefix option (`nice -n 5`, `sudo -u me`). The
  new `Runs` gives each simple command with the variables in force, and puts in a word that is only `$G`.
- `se/internal/guard/verdict.go`: the sentinel reads commands through `Runs`. For git it turns `GIT_CONFIG_KEY_<n>`
  and `GIT_CONFIG_PARAMETERS` into `-c` settings, so the patterns see them.
- `se/internal/io/localdoor/forward.go`: a `SessionStart` that gets no answer after the hub start gives the agent
  the notice `NotRunning`. With `SE_HUB_OFF=1` (the hub off on purpose) it stays silent.
- Removed: SH1.2's `se/internal/guard/shell/` (`hook.go`, its tests, `cmd/se-shell-hook`).
- The merge of AB1.5 (`afbe46f`): its bridgehead keeps PS3.1's warn context; `door.go` imports `io/vcs` (IO1.1's
  rename that AB1.5 did not have); the door map has the row `localdoor`. The binary `se/se` of AB1.5 is not in Git,
  and `.gitignore` ignores it.

### Tests

The tests of the design input are written and pass: T1 to T4, T6, the PS3.1 tests with the new level, R1 and R2
with `SE_REAL=1`. T5 is gone with S7 (see below). Added: V11 `TestOldGuardCasesPorted`, 25 cases of the old
guard's tests on `--no-verify`, `core.hooksPath` and the test runners, now also caught by the sentinel.
AB1.5's `TestRealCallCost` now asks the daemon's own sentinel, not a responder of the test.

### How it differs from the design input

- S3: the starters run when a part opens a workspace (the first hook event), not when a client registers one. An
  ask on `guard/check` before the first hook event of a workspace passes. In a session the hook comes first.
- S7 is not done. I removed the old entries first, and then the story cases F29.v, F29.vb and Q5.vb failed: they
  test the refusals through the old `se hook PreToolUse`. A story is not mine to change, so the old entries are
  back. The port of `nice -n`, `$G` and `GIT_CONFIG_*` into the sentinel (V11) stays: it makes the sentinel as
  strict as the old guard, so the old entries can go later.
- S10: the `SessionStart` notice is back, as the integrator asked at bless (test T6b `TestHubDownSaysSo`). AB1.5's
  `TestStartWaitsForTheHub` now expects the notice from a hub that never answers.
- S11 holds as the person decided: an error of the sentinel passes too. AB1.5 already did so.
- R1 points the generated plugin at the test daemon's random port; the plugin's check allows only the range.

### Findings

- AB5: the status bar is written at `SessionStart` only. A daemon that stops in the middle of a session is not
  shown until the next session. The person's decision relies on the bar. → mb-89/SE#2556
- AB1.5: `pre.sh` still runs on every `PreToolUse` (about 125 ms), so AB1.5's outcome of about 1 ms per call is not
  reached on tool calls until `pre.sh` goes. → mb-89/SE#2670
- AB1.5's branch had the 42 MB binary `se/se`, dropped PS3.1's warn context and imported the old `io/git`. All
  three are fixed on night since AB1.5 merged there. → no issue: fixed on night
- The story cases F29.v, F29.vb (RF.json) and Q5.vb (RQ.json) test `--no-verify` and `go test` through the old
  `se hook PreToolUse` and the setting `step.test.manual`. While they stand, the old entries stay, and
  `guard.git.no-verify` and `guard.tests.direct` cannot be lowered in a real session. The card that removes `pre.sh`
  must move these cases to the sentinel. → mb-89/SE#2730 (PS3.8)
- The old guard behind `pre.sh` keeps rules the sentinel lacks. The push and replaced-tool rules → mb-89/SE#2511.
  The rest → mb-89/SE#2730 (PS3.8).
- SH1.1: `sudo -u me git push -f` is now caught, and `GIT_CONFIG_*` too. `Rules.Check` still stops at its first
  refusal. → mb-89/SE#2721
- DEC-U88: the `sentinel` part in `se/cmd/se/` names a module, as `door.go` does. → mb-89/SE#2678
- The module SDK gives a module no port into a workspace, so the sentinel cannot be a module program yet.
  → mb-89/SE#2678
- A build session of this repository has no shell rules now unless SE is installed there (SH1.2 removed).
  → no issue: the card asks for the removal, and an installed SE covers it.

### Time

- **Work:** 75 minutes: the design input, the hub starters, the sentinel part, the plugin, the levels, the port of
  the three old behaviours, the tests and this file.
- **Overhead:** 30 minutes: reading in (the old guard, AB1.5, MOD1, the supervisor), the full suite runs, the
  issue search, the reports.
- **Lost:** 25 minutes: the AB1.5 merge conflicts and its stale import; the test port outside the door's range;
  S7 built and then undone for the story cases; a T5 check that first counted the branch rules.
