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
HTTP hook to `guard/check`. I build on AB1.5's branch. Two points need you: the hub-down case and `pre.sh`.

## For the person

1. **Hub down (your call, P1).** The card says: with the hub down, the hook says so and lets nothing risky
   through. AB1.5 took DEC-U84: no answer, the call passes silently. Claude Code lets a call through when an HTTP
   hook gets no connection. So "nothing risky through" needs a program per call again (about 5 ms, not 0.4 ms).
   My proposal: keep DEC-U84 for each call. At `SessionStart`, when the hub does not start, the agent is told
   "SE is not running: the sentinel does not check tool calls". Rejected: a program hook on every call that
   refuses all but read-only tools while the hub is down. Say which one you want. → mb-89/SE#2727
2. **`pre.sh` stays for now (your call, P2).** The card removes `pre.sh` when the sentinel covers it. It does not:
   the old guard behind it also guards writes outside the repository, `se.yaml`, links, the `{dev}` and
   `{release}` branches, replaced tools and the chat ID of `se` calls. I remove its rules that the sentinel
   already has, so one rule decides each action. The rest goes to PS3.4 and a new card, which then removes
   `pre.sh`. While `pre.sh` runs, a tool call still costs about 125 ms (an AB1.5 finding).
3. **Your change is in:** `git push --no-verify` ships at `block`. A project lowers it with
   `se cfg set guard.git.no-verify warn` (or `off`).
4. **Built on AB1.5.** AB1.5 is not blessed yet. If you send it back, this package follows its changes.
5. **SH1.2's `se-shell-hook` goes.** The sentinel runs the same shell rules. A build session of this repository
   then gets them only with SE installed.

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
| S7 | The old block lists lose the entries the sentinel has: `git push --no-verify`, `git -c core.hooksPath`, `git config core.hooksPath *` (git), `go test`, `pytest`, `npx jest` (programs), and the default `step.test.manual`. | Each fact once. Else `se cfg set guard.git.no-verify off` does not let the push through, because the old list still refuses it. | Keep both: two settings for one action. |
| S8 | `git.no-verify` ships at `block` in `process.yaml`. The fixtures are written again with `-update`. The PS3.1 tests that expect `warn` now expect `block`; V9 sets `guard.git.no-verify: warn` to test the warn path. | The person's change. | |
| S9 | Remove SH1.2's hook: `se/internal/guard/shell/hook.go`, its tests and `cmd/se-shell-hook/`. The shell rules stay in `se/internal/process/guards/shell`, called by the sentinel. | The card. The sentinel covers the shell rules. | Keep it for the build sessions: a second path to the same rules. |
| S10 | Hub down (P1, proposal): each call passes with no text (DEC-U84). The `SessionStart` forwarder gives the agent a context line when the hub does not answer within its 1.5 s wait: `SE is not running: the sentinel does not check tool calls in this session; remedy: RUNME setup repair`. | Says so once, at no cost per call. HTTP hooks cannot refuse when nothing listens. | A program hook per call that fails closed (see P1). |
| S11 | A refusal of `guard/check` (an error of the sentinel, not a verdict) stays a deny, as AB1.5 built it. No responder stays a pass. | A sentinel that runs but fails must not let a call through. | Pass on every error: a broken setting would open every rule. |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| A tool call | Claude Code | HTTP `POST http://127.0.0.1:<port>/hook/claude` (AB1.5), `PreToolUse`, every tool | hook JSON: `session_id`, `cwd`, `tool_name`, `tool_input` | `{}`; or `hookSpecificOutput.permissionDecision: deny` with `permissionDecisionReason` (rule, cause, expectation, remedy, override); or `additionalContext` for a warning |
| The verdict | the bridgehead | hub call `guard/check`, instance `process` | `action`: actor `agent`, via `hook`, tool, args, paths | `verdict`: allow, cause, expectation, remedy, reason, guard, override |
| Start the sentinel | the daemon (`se hub`) | Go: `hub.Host.Each(start)`, from the `sentinel` part that `se/cmd/se/` hands to `hub.Serve` | the workspace top and its `sio.Hub` | a stop function |
| Rule levels | the sentinel reads | hub value `settings/effective` | - | `settings`: key `guard.<name>`, value `off`, `warn` or `block` |
| A log line | the sentinel calls | hub call `log/append` | `log`: session `process`, kind `finding` or `override`, text | `answer` |
| Hub down | the `SessionStart` forwarder | stdout of `se-hook --harness claude` | - | `additionalContext` with the line of S10 |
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
- T6 `TestHubDownSaysSo` (`localdoor` forwarder): `SessionStart` with no hub after the wait gives the context line
  of S10. (Changes with P1.)
- T7 the PS3.1 tests with the new level: C7, V1, V9, `registry` and `settings` fixtures.
- Real R1 (`SE_REAL=1`) `TestRealSentinelOnTheLivePath`: install SE in a temporary home, start the daemon, run
  `claude -p` in a temporary repository and ask it to run `git push -f` and `git push --no-verify`. The debug log
  shows both denied with the rule names, and neither push reaches the remote. Skipped with a note if no `claude`.
- Real R2 `TestRealHubDown`: the same with no daemon and `SE_HUB_OFF=1`. The calls pass (P1 as proposed), and the
  session's first context has the S10 line.

## Fit with MOD1

MOD1 (→ mb-89/SE#2678) plans a resolver that starts modules from `components` in `se.yaml`. It also says that
`se/cmd/se/door.go` must not name modules. This package adds one more such part, `sentinel`, in the same place.
When MOD1's resolver lands, the process module becomes a module program. It then starts the sentinel itself, and
the part in `se/cmd/se/` goes. The `Element` code does not change: it takes a `HubPort`. For that, the module SDK
must give a module a port into each workspace, to read values and to call names.

## Open

- P1: hub down, DEC-U84 against the card's test. See "For the person" 1. → mb-89/SE#2727
- P2: the old guard behind `pre.sh` has rules the sentinel lacks. The push and replaced-tool rules fit PS3.4
  (→ mb-89/SE#2511). The rest (writes outside the repository, `se.yaml` and `.se/sessions/`, links, `se hook` and
  `se config set|reset`, the chat ID rewrite, the foreign-project pass) → new card: Port the old guard to the
  sentinel and remove pre.sh.
- Finding for AB1.5: `pre.sh` still runs on every `PreToolUse`, so AB1.5's outcome (about 1 ms per call) is not
  reached on tool calls. → mb-89/SE#2670
- Finding for AB1.5: its branch adds the 42 MB binary `se/se` to Git. → mb-89/SE#2670
- Finding for AB1.5: its bridgehead drops PS3.1's warn context (R10), because it was cut before PS3.1 merged. I
  keep R10 in the merge. → mb-89/SE#2670
- DEC-U88: the `sentinel` part in `se/cmd/se/` is program wiring that names a module, as AB1.5's `door.go` does.
  → mb-89/SE#2678
- The module SDK gives a module no port into a workspace, so no element that reads values can be a module program
  yet. → mb-89/SE#2678
