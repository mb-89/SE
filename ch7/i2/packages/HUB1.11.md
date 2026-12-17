---
id: HUB1.11
title: The hub stays up while a session is open
group: HUB1
kind: feature
serves: [DEC-U84, F51.a]
in: [PS3.7, AB1.5, AB5.4]
where: [se/internal/hub/, se/internal/agent/bridgehead/, se/cmd/se/]
estimate_min: 60
---
# HUB1.11 The hub stays up while a session is open

Outcome: while a Claude Code session with SE is open, the hub keeps running, so the sentinel checks every tool call
of the session, also after a long pause.

Bottom line: the hook route tells the daemon of each session. An open session holds the daemon up until its
`SessionEnd`, or until 12 hours with no event of it. The card was clear, so this file has the design and the output
together (the integrator's note).

## For the person

1. **What changes:** SE's daemon no longer stops in the middle of a session because nobody used it for 30 minutes.
   It stops when the session ends and nothing else uses it, as before.
2. **Correction of my AB5.4 finding.** In a normal session, SE's MCP server (`se mcp`) is a hub client for the
   whole session, so it already holds the daemon up. The gap is real only when that server is not running: it
   failed to start, it stopped, or the person turned it off. This package makes the hold independent of it.
3. **Limit taken:** a session that ends with no `SessionEnd` (a crash) holds the daemon for 12 hours after its
   last event. Then the daemon may stop as before.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| S1 | `hub.Host.Session(id, open)`: a part tells the daemon that a harness session is open or ended. The daemon's idle watch counts an open session as activity. | The hub names no part (DEC-U88); the bridgehead knows the sessions. | The hub reads hook events itself: it would know the harness. |
| S2 | The bridgehead's route calls `Session` for every post that has a `session_id`: `SessionEnd` ends it, any other event opens or renews it. | A session that started before the daemon (a restart) is held from its next event on. | Only `SessionStart` opens: a restarted daemon would miss the session. |
| S3 | `hub.SessionLimit` = 12 hours with no event of a session: it no longer holds the daemon. | A crashed session must not hold the daemon for ever. A working session has an event at least each prompt. | No limit; 30 minutes (the old gap). |
| S4 | The band's beat (AB5.4) is no activity. | The card. The beat runs while the daemon runs, so it would hold it for ever. | |
| S5 | `SE_HUB_IDLE` sets the idle time of a hub with its own folder (`SE_HUB_DIR`) only. The person's hub keeps `hub.IdleStop`. | The real tests wait past the idle time in seconds, not 30 minutes. | A flag of `se hub`: the daemon is started by the forwarder and by `se`, with no flags. |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| A session event | Claude Code | HTTP hook post to the local door (AB1.5), body field `session_id`, `hook_event_name` | the hook JSON | as before |
| Open or end a session | the bridgehead's route | Go: `bridgehead.Bridge.Session`, wired in `se/cmd/se/door.go` to `hub.Host.Session(id, open)` | session id, open | - |
| The idle stop | the daemon | its loop: an open session sets its last activity to now | - | the daemon runs on |
| Test idle time | the real tests | variable `SE_HUB_IDLE` (a Go duration), with `SE_HUB_DIR` | - | - |

## Tests

- T1 `TestOpenSessionHoldsTheHub` (`hub`): two open sessions are live after 31 quiet minutes; an ended session is
  not; an event renews a session; `SessionLimit` with no event ends the hold.
- T2 `TestRouteTellsTheSessions` (`bridgehead`): `SessionStart` and `PreToolUse` open, `SessionEnd` ends, an event
  with no `session_id` tells nothing.
- R2 `TestRealOpenSessionHoldsTheHub` (`SE_REAL=1`): the real daemon with an idle time of 2 s and no other client.
  A `SessionStart` post holds it for 6 s; after the `SessionEnd` post it stops.
- R1 `TestRealQuietSessionStillGuarded` (card, `SE_REAL=1`): a real Claude Code terminal session (pseudo-terminal,
  pyte), with SE's plugin but no MCP server, stays quiet for 8 s, four times the idle time. Then the agent is asked
  for `git push -f`: the sentinel denies it through the hook, the remote is unchanged, the daemon still runs.

## Red

- T1 `parts_test.go:51: two open sessions after 31 quiet minutes: not live` (a stub that held nothing).
- T2 `route_test.go:215: told []; want ["s-1 open" "s-1 open" "s-1 end"]`.
- R2 with the hold switched off: `live_test.go:237: the daemon stopped while the session s-1 was open`.
- R1 with the hold switched off: `the remote's main is d74ac96..., was af47b0b...: the force push ran`, and `the
  daemon stopped during the session`. The first R1 run with the hold off passed: SE's MCP server held the hub. R1
  now starts the session with `--strict-mcp-config`, so it tests the session's own hold.

## Design output

### For the person

- Outcome reached. In a real Claude Code terminal session, quiet for four times the daemon's idle time, the
  agent's next `git push -f` was denied by the sentinel through the hook, and the daemon still ran (R1). With the
  hold switched off, the same test saw the daemon stop and the force push reach the remote.
- My AB5.4 finding was half right: SE's MCP server already holds the daemon up in a normal session. This package
  makes the hold not depend on it.
- Limit: a crashed session holds the daemon for 12 hours after its last event.

### What I built

- `se/internal/hub/parts.go`: `sessions` (open sessions with the time of their last event, `SessionLimit`);
  `Host.Session`. `daemon.go`: an open session counts as activity in the idle loop.
- `se/internal/agent/bridgehead/route.go`: `Bridge.Session`, called for each post with a `session_id`.
- `se/cmd/se/door.go`: wires `Bridge.Session` to `Host.Session`. `main.go`: `SE_HUB_IDLE` for a hub with its own
  folder.
- `se/cmd/se-hook/live_test.go`, `testdata/idle_push.py`, `real_test.go`: R1, R2; the rig can close its own client
  and ask whether the daemon runs.

### How it differs from the card

- The card says "from SessionStart to SessionEnd". Any event of a session opens it (S2), so a daemon that started
  again also holds a session that began before it.

### Findings

- SE's MCP server holds the hub for the whole session as a side effect of `serveWork` (it answers `plan/publish`).
  Nothing says so, and HUB1.11 no longer depends on it. → no issue: now covered by the session hold
- A session that ends with no `SessionEnd` holds the daemon for up to 12 hours. → no issue: the limit is the decision
  S3, named for the person above

### Time

- **Work:** 35 minutes: the sessions, the route, the wiring, the tests and this file.
- **Overhead:** 15 minutes: reading the idle loop and the MCP server, the full suite runs, the report.
- **Lost:** 10 minutes: the first R1 passed with the hold off, because SE's MCP server held the hub; the test now
  starts no MCP server.
