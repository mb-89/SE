---
id: AB1.5
title: Hook as a bridgehead
group: AB1
kind: port
serves: [DEC-U84, DEC-U86, IF1.b, DEC-3b]
in: [AB1.2, SP13]
do: "Make the hook a bridgehead: HTTP hooks on Claude Code to a loopback TCP port of the daemon, a thin forwarder for SessionStart and Copilot; the daemon answers pass unless a filter for the event type catches it; port, then delete the CUE and the rules in se-hook."
out: bridgehead hook
where: [se/cmd/se-hook/, se/internal/agent/plugin/, se/internal/hub/]
test: "with no daemon every call passes; a recorded session passes through with the same verdicts; under 5 ms per call; one bad hook entry never drops the settings file"
estimate_min: 160
---
# AB1.5 Hook as a bridgehead

Outcome: An agent's tool call costs about 1 ms of SE time in place of about 125 ms, and a stopped SE never blocks or
slows the agent.

## For the person

1. Port: SE listens on `127.0.0.1`, first choice 27183. `se install` takes the first free port of 27183 to 27214,
   starting at a place that the user name gives. It writes that port into the hook entries.
2. Second SE on one machine: another user gets their own port and token through the same search. A test or
   development SE (`SE_HUB_DIR` set) takes a random port and writes no harness files.
3. Other local processes: each hook sends a secret token in a header. The daemon refuses a post with no token, a wrong
   `Host` or no JSON body. The token is in files that only your user can read.
4. Valid settings: SE's hook entries go in SE's own plugin hooks file, not in your `settings.json`. A bad SE entry can
   then drop only SE's hooks. A writer check and a real Claude Code test catch a bad entry first.
5. Main choice: HTTP hooks on Claude Code; the thin `se-hook` forwarder for `SessionStart` and for Copilot. The CUE,
   the hub client and the rules leave `se-hook`. Rejected: one forwarder for all events (4.9 ms against 0.7 ms).
6. Risk taken: while SE is down, another process can listen on the port and read events and the token. The daemon
   reports a taken port at its start; `se install` then picks a new one.

## Changes at bless

The person blessed this design input with these changes. They replace the rows they name.

- HTTP hooks on Claude Code are the main way. The thin forwarder is only for Claude Code's `SessionStart` (no HTTP
  hook there) and for Copilot (its blocking hooks take only `https://` or an environment variable). H10, H15 hold.
- The loopback port belongs to a door module on the hub: the local door, package `se/internal/io/localdoor`. It owns
  SE's local ports: the port choice, `hook.json`, the token, the `Host` and body checks. A module registers a route
  on it by name. The hook route `/hook/<harness>` is the first; an editor's language server may come later. This
  replaces the "daemon serves HTTP" part of H1, H2, H3, H6 and H7: the door does it, the daemon starts the door.
- The part that decides before an action is the sentinel. PS3.1 renames it and is not merged. This package does not
  depend on it: the filter table sends `PreToolUse` to the name `guard/check` that the contracts have today. With no
  answer from that name, the call passes with no text (H8, H10).
- DEC-U88: the filter table and the hook route live in the agent module (`se/internal/agent/bridgehead`), not in
  the hub. The hub names neither the door nor the agent: `se hub` hands its parts to `hub.Serve`. No shared file
  lists modules. The place that hands the parts over is an open point.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| H1 | The daemon (`se hub`) serves HTTP on `127.0.0.1:<port>`, route `POST /hook/<harness>`. The event name comes from the body (`hook_event_name`). Only the loopback address (DEC-U86). | One listener, one route per harness; the body already names the event. | A route per event; `0.0.0.0`. |
| H2 | Port range 27183 to 27214. The start in the range is a hash of the user name, mod 32. `se install` takes the first port where nothing answers, round the range. | Under the Linux (32768) and Windows (49152) ephemeral ranges, so an outbound socket does not take it. The hash spreads users. The build checks IANA's list for the range. | A fixed port: two users clash. A random port at each start: the URL is a literal (SP13). |
| H3 | Port and token live in `<user config folder>/se/hook.json`, mode 0600, written by `se install`. The daemon reads it at start. | The runtime folder is wiped at logout; the URL in the hooks stays. | The runtime folder; the hub book. |
| H4 | `SE_HUB_DIR` set: the daemon takes a random port, writes `hook.json` in that folder, and `se install` writes no harness files. | A test or a second SE of one user does not take over the person's hooks. | A second port range. |
| H5 | Token: 32 random bytes, hex. Claude Code sends it as a literal header `Authorization: Bearer <token>` in SE's plugin hooks file. The forwarder reads it from `hook.json`. | SP13: the harness does not get `$SE_TOKEN` from SE. A command-line token shows in `ps`. | `allowedEnvVars`; no token. |
| H6 | The daemon refuses with HTTP 401 a post with a wrong token, with HTTP 421 a `Host` other than `127.0.0.1:<port>`, and with HTTP 415 a body that is not `application/json`. The token check takes constant time. Body limit 8 MiB. | A web page cannot set the header, and a rebound DNS name fails the `Host` check. A refused post passes the call (SP13), so a refusal never blocks work. | Trust any local process. |
| H7 | The port is taken at daemon start: the daemon runs on without HTTP and writes the critical finding `hub.port.taken` with the remedy `se install --new-port` (DEC-U81). | DEC-U86: with no listener, hooks pass. | Stop the daemon. |
| H8 | The daemon's default answer is `{}` (pass). A filter table, event type to subject, sends a caught event to an element. Today: `PreToolUse` to `guard/check`; `SessionStart`, `PreCompact`, `SessionEnd` to `session/events`. The maps A3 and A4 of AB1.2 move into the daemon. | DEC-U84: every rule on the daemon side. | Rules in the hook. |
| H9 | `cwd` in the body gives the workspace through the hub book. An unknown `cwd` passes. | One hub serves every workspace of the user. | One port per workspace. |
| H10 | `se-hook` becomes the thin forwarder: read stdin, read `hook.json`, post with a 2 s wait, print the answer. No answer: exit 0, no output. It drops the CUE, the hub client, `SE_ROLE` and the critical finding of AB1.2 A6. | DEC-U84: "the hook does nothing and the call passes". SP13: 4.9 ms. | Keep A6's finding: noise on each call. |
| H11 | `SessionStart` with no answer: the forwarder starts `se hub` detached, as AB1.2 A8 did, then passes. An HTTP post counts as activity for the hub's idle timer. | Only `SessionStart` runs a command on Claude Code; without it nothing starts the daemon. | Start the hub on every event. |
| H12 | The hooks go in the hooks file of SE's plugin (`se/internal/agent/plugin`, `plugin.Hooks`). If AB1.1 is not merged, this package adds the hooks file and its registration only. `install/harness.go` stops writing hooks into `~/.claude/settings.json`. | SP13: one bad HTTP entry drops its whole source. A source of SE's own can only drop SE's hooks. | The person's `settings.json`. |
| H13 | `plugin.Hooks` builds each entry from a Go struct and checks it before the write: `type` `http`, URL `http://127.0.0.1:<port>/hook/claude`, `timeout` 2, a known event, no `SessionStart` or `Setup` HTTP entry. A failed check writes nothing and gives an error with an ID. | SP13: `SessionStart` has no HTTP hooks; a variable in the URL is invalid. | Write text; trust the harness. |
| H14 | Per entry `timeout: 2` (SP13: default 600 s). `SessionEnd` shares 1.5 s, so it gets `timeout: 1`. | A slow SE must not stall the agent. | The default. |
| H15 | Copilot: forwarder entries for each event. Its HTTP hook needs `https://` or a variable in its environment. | SP13 recommendation. | HTTP on Copilot. |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| A Claude Code event | Claude Code | HTTP `POST http://127.0.0.1:<port>/hook/claude`, headers `Authorization: Bearer <token>`, `Content-Type: application/json` | the hook JSON: `session_id`, `cwd`, `hook_event_name`, `tool_name`, `tool_input`, ... | 200 with `{}`, or the hook output: `hookSpecificOutput.permissionDecision` and `permissionDecisionReason`, `additionalContext`, `updatedInput`; or 401, 415, 421 |
| A forwarded event | Claude Code (`SessionStart`), Copilot (each event) | command `se-hook --harness claude` or `--harness copilot`, stdin | the same hook JSON | stdout: the body of the daemon's answer; exit 0 |
| Port and token | `se install`, the daemon, `se-hook` | file `<user config folder>/se/hook.json` | - | `{port, token}` |
| A caught event | the daemon | hub call `guard/check` (`action` to `verdict`); hub value `session/events` (`session`) | as AB1.2 | as AB1.2 |
| Write the hooks | `se install` | Go call `plugin.Hooks(port, token, se) ([]byte, error)` | port, token, path of `se-hook` | the plugin's hooks file, or an error with ID `plugin.hook.invalid` |
| Choose a new port | person | CLI `se install --new-port` | - | the new port; the hooks file again |

## Tests

In memory, unless named. The HTTP handler runs on `httptest`-style in-memory pipes, so no test opens a socket.

- H-1 `TestNoDaemonPasses` (card): `se-hook` with no listener and with a refused connection: exit 0, no output.
- H-2 `TestRecordedSessionSameVerdicts` (card): AB1.2's `testdata/session.jsonl` through the handler gives the same
  `guard/check` asks, verdicts and `session/events` as AB1.2's T1.
- H-3 `TestDefaultIsPass`: an event that no filter catches gives `{}` and no hub call.
- H-4 `TestRefusals`: wrong token 401, wrong `Host` 421, form body 415, unknown `cwd` `{}`.
- H-5 `TestPortChoice`: the hash start, the walk round the range, a full range gives `hub.port.none`.
- H-6 `TestPortTaken`: the daemon runs on and writes `hub.port.taken` with its remedy.
- H-7 `TestHubDirIsolated`: with `SE_HUB_DIR`, a random port and no harness file written.
- H-8 `TestHooksFileChecked` (card): each bad entry of H13 is refused and nothing is written.
- H-9 `TestPersonSettingsUntouched`: install leaves `~/.claude/settings.json` byte for byte.
- Real (`SE_REAL=1`) R-1 `TestRealClaudeAcceptsHooks` (card): `claude -p --debug hooks` with the generated plugin;
  the debug output has no "invalid", "Skipping" or "ignored" line for an SE entry. Skipped with a note if no `claude`.
- Real R-2 `TestRealCallCost` (card): one `PreToolUse` by HTTP to the real daemon under 5 ms, in instructions
  (DEC-U38); the forwarder under 5 ms too.
- Removed with their code (DEC-U52): AB1.2's T3, T4, T5 (the critical finding) and the CUE start in R1.

## Open

- Finding for AB1.1: the plugin's hooks file is now SE's only hook source; AB1.1 must keep H13's check.
- Finding for MSG1.4: with no CUE in `se-hook`, its red budget test goes; the choice it asked of the person is moot.
- Not checked: whether Claude Code takes `type: http` in a plugin hooks file. R-1 checks it. If not, H12 falls back
  to `~/.claude/settings.json`, with H13's check, and the design output says so.

## Red

Each new test failed first because its code did not exist yet (Go reports a missing name at compile time):

- localdoor (H-4 to H-7): `localdoor_test.go:17:26: undefined: Door`, `undefined: New`, `undefined: Config`.
- bridgehead (H-2, H-3, H-4): `route_test.go:17:8: undefined: EntrypointHeader`, `route_test.go:41:7: undefined: Bridge`.
- plugin (G2, H-8): `plugin_test.go:19:14: assignment mismatch: 2 variables but Generate returns 1 value`,
  `unknown field Door in struct literal of type Input`.
- install (H-7, H-9) and se-hook (H-1): `se/internal/localdoor: no non-test Go files` (the door's first place) (build failed).

Reds of old tests while building, each fixed in the code it named:

- `TestNoGuardResponderIsReported` (replay): `unguarded false; want true`. The replay read the critical text that is
  gone; it now asks `guard/check` once itself.
- `TestCases/S6.r1c` (stories): `/se/hook.json is outside the repository, the installation and the temp folder`.
  A Windows machine with no `APPDATA` now takes the home folder's `AppData/Roaming`.
- `TestNoProcessOutsidePrograms`: `cmd/se-hook/main.go imports os/exec`. The forwarder now starts the hub through
  `programs.Process.Detached`, the door of the base.
- R-1, first run: two debug lines that are not SE's matched "invalid" and "skipping". The check now reads only
  lines about SE's plugin, and asks that an HTTP hook of SE ran.

## Design output

### For the person

- Outcome reached. An agent's tool call costs about 0.4 ms of SE's work in the daemon (TestRouteCost: 3.8 million
  instructions per call), against about 125 ms before. A stopped SE never blocks: the HTTP hook gets no connection
  and the call goes on (seen in a real Claude Code run).
- What SE does now: Claude Code posts each hook event to SE's local door on `127.0.0.1`, with a token. Only
  `SessionStart` goes through the small `se-hook` forwarder, which also starts the hub when none runs.
- Changed from the design input: the daemon registers a project it has not seen on its first hook call, as the old
  hook did. The design input said such a call passes. Without the change, a new project gets no SE notice and no
  guard until `se` runs once in it.
- Changed: the forwarder waits up to 1.5 s after it starts the hub, then posts the `SessionStart` again. So the first
  message of a session still names SE. Only `SessionStart` waits; every other event passes at once.
- Changed: the role and package of a session that SE started travel as headers (`X-SE-Role`, `X-SE-Package`). The
  design input dropped `SE_ROLE` from the hook; then a worker's session events would say "main".
- Risk taken: when guard/check does not answer, the call passes with no text at all (DEC-U84). The old hook told the
  agent "critical: SE did not answer". The benchmark replay still reports "no guard answered".

## What was built

- `se/internal/io/localdoor/` (new): the local door. It owns SE's loopback port: the port range 27183 to 27214 with
  the user's start, `hook.json` (port and token, mode 0600), the checks (401, 421, 415, 413, 404, 405) and the
  routes that modules register by name. It imports no hub, so the forwarder stays small.
- `se/internal/agent/bridgehead/` (was `hookclient`): the far side of the bridgehead. `Bridge.Route` is the hook
  route; its filter table catches `PreToolUse`, `SessionStart`, `PreCompact`, `SessionEnd`, `UserPromptSubmit` and
  `UserPromptExpansion`. Any other event gives `{}` with no hub call. The AB1.2 logic stays and gives its answer in
  the HTTP form. The critical finding of A6 is gone.
- `se/internal/hub/parts.go` (new) and `daemon.go`: `hub.Serve` takes parts from the program. A part gets the
  workspace's hub (one connection per workspace, contracts compiled once), an idle touch, and `refusals.json` for
  errors the daemon runs on with (`hub.port.taken`). The hub names no part.
- `se/cmd/se/door.go` (new): `se hub` hands the local door with the hook route to `hub.Serve`.
- `se/internal/checks/boundary/imports.go`: the door map has the row `localdoor`, which leads to the harness.
- `se/cmd/se-hook/` and `se/internal/io/localdoor/forward.go`: the thin forwarder. It reads `hook.json`, posts
  stdin with a 2 s wait, prints the answer. No CUE, no hub client, no rule. `--harness claude|copilot` names the
  route. The program only wires; the post is in the door, as AT1.5's boundary check asks.
- `se/internal/agent/plugin/`: the hooks file is built from Go structs and checked (`plugin.hook.invalid`). The HTTP
  entries have the literal URL, the token, `timeout` 2 (1 on `SessionEnd`), and the role and package headers.
- `se/internal/install/`: `RUNME setup install` writes `hook.json` once and keeps it; `--new-port` takes another
  port and token. `hook.json` and the plugin's `hooks/hooks.json` hold the token and get mode 0600. With `SE_HUB_DIR` set it writes no harness file. `remove --all` removes `hook.json`.
- The forwarder starts the hub through `programs.Process.Detached`, the base's door for a detached start (AT1.5).

## Tests

All of the design input's tests are written and pass: H-1 to H-9 in memory, R-1 and R-2 with `SE_REAL=1`. Added:
`TestForwardPosts`, `TestStartWaitsForTheHub`, `TestRefusalIsADeny`, `TestHTTPForm`, `TestConfigPath`, `TestDecode`,
`TestHubDirWritesNoHarnessFile` and `TestRouteCost` (the daemon's cost per call, normal tier). R-2 measured the
forwarder at 2.3 million instructions per call (budget 47 million for 5 ms). AB1.2's T3, T4 and T5 are removed with
the critical finding; the identity and restate tests now expect a silent pass with no hub.

## How it differs from the design input

- H9: an unknown workspace is registered, not passed (see "For the person").
- H10: the forwarder keeps `SE_ROLE` and `SE_PACKAGE` as headers; Claude Code's HTTP hooks send them through
  `allowedEnvVars`. With `SE_HUB_OFF=1` the forwarder starts no hub.
- H11: after the start of the hub, the forwarder posts the `SessionStart` again for up to 1.5 s.
- H6, H7: the error file is `refusals.json` in the hub's runtime folder. There is no machine-wide findings value
  yet, so `hub.port.taken` is not in the process model.
- The remedy is `RUNME setup install --new-port`, the installer's real command, not `se install --new-port`.
- The card's `where` names `se/internal/hub/`. The door is in `se/internal/io/localdoor/`: it is a door, not the hub
  (DEC-U63), as the person asked at bless, and AT1.5 keeps every door under `se/internal/io/`.
- PreToolUse goes to `guard/check` with a 1.5 s wait, under the hook's 2 s timeout.

## Findings

- Answered: Claude Code takes `type: http` in a plugin hooks file. R-1 saw SE's HTTP hooks post, and with no daemon
  the call went on (ECONNREFUSED). H12 needs no fall back to `settings.json`. → no issue: the question is closed.
- Copilot: the forwarder posts to `/hook/copilot`, but the bridgehead reads only Claude Code's dialect, so every
  Copilot event passes. A Copilot dialect in `harness` and the Copilot hook entries (H15) come with the second
  harness. → mb-89/SE#2552
- The sentinel: the filter table sends `PreToolUse` to `guard/check`. When the sentinel takes another name, change
  the one call in `bridgehead.check`. → mb-89/SE#2727
- `hub.port.taken` is kept in `refusals.json` of the hub's runtime folder. No machine-wide findings value exists, so
  the person sees it only in that file. → new card: Machine-wide findings of the hub daemon
- MSG1.4: the hook has no CUE now; its budget question is moot. → no issue: MSG1.4 is merged and needs no change.
- AB1.1: the plugin's hooks file is SE's only hook source and `HooksFile` checks it. → no issue: AB1.1 is merged,
  and H-8 keeps the check.
- A project with no git repository has its own folder as top. The route keeps the top of each folder for the
  daemon's life; a repository made later in that folder is seen after the next daemon start. → no issue: rare, and
  the hub stops when idle.

## Open

- DEC-U88: `se/cmd/se/door.go` names the local door and the agent's hook route when it starts the daemon. The hub
  names neither, and no shared file lists them, but the `se` program does. A registration of in-process parts by the
  modules themselves does not exist yet. Question for the person: is the program's own wiring the allowed place, or
  does it need a registration mechanism? → mb-89/SE#2678

### Time

- **Work:** 35 min (door, route, forwarder, plugin check, installer, daemon parts, tests).
- **Overhead:** 20 min (reading in, three merges, the full suite runs, the issue search, this output, the report).
- **Lost:** 20 min (a stray `cat` that blocked a command, a garbled scan-list edit, a too broad R-1 check, and the
  base's AT1.5: its move of the detached start replaced mine, and its boundary check moved the door and the
  forwarder's post under `se/internal/io/`).

## Port to night

- Merged AB5's port (0c8a6c3: night 5c16dd3 plus AB5) into this branch, so this branch holds night, AB5 and AB1.5.
- `bridgehead.RunWith`: night's PS3.1 warn branch (a verdict that allows with a guard and cause gives its reason as
  context) is kept. This package's rule stays: no verdict, the call passes with no text (DEC-U84). Night's
  `TestAWarningReachesTheAgent` moved into `bridgehead`; the critical-finding tests stay deleted, as before.
- AB5's status band feed now runs in the daemon: `bridgehead.Place` has `Feed`, `se/cmd/se/door.go` sets it to the
  workspace's files port, and the route passes it to `RunWith`. AB5's `band_test.go` moved to `bridgehead`.
  `se-hook` stays the forwarder of this package; AB5's change to it is gone with the in-process client.
- `plugin.HooksFile` keeps this package's checked entries and adds AB5's `modules: ["./register.tsx"]`. The plugin
  tests call `generate(t, …)`, since `Generate` now also gives an error.
- Night renamed the git door to `io/vcs` (IO1.1): `door.go` follows; the boundary table keeps night's rows plus
  `localdoor`.
- `se/se`, a 42 MB build of the `se` program, was committed by mistake in this package. It is untracked, and
  `.gitignore` names `/se/se` and `/se/se.exe`.
- No design choice was needed.
