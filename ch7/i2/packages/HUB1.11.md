---
id: HUB1.11
title: The hub stays up while a session is open
group: HUB1
serves: [MS1]
in: [AB1.5, PS3.7]
where: [se/internal/hub/sessions.go, se/internal/hub/daemon.go, se/internal/agent/bridgehead/route.go, se/cmd/se/door.go]
estimate_min: 45
---
# HUB1.11 The hub stays up while a session is open

Outcome: while a Claude Code session with SE is open, the hub keeps running, so the sentinel checks every tool call
of the session.

Bottom line: the daemon now keeps a list of open sessions from the hooks it routes. While one is open it does not stop
idle; after the last `SessionEnd` the 30 idle minutes count as before. Seen live with a 20 s idle build: the daemon
stayed up 45 s with a session open and stopped after its end.

## For the person

- A session counts as open from any hook of it until its `SessionEnd`. A session with no hook for 12 hours (a crash
  with no `SessionEnd`) is dropped, so it cannot keep the hub up for ever.
- The band's heartbeat (AB5.4) is no hook, so it does not count, as the card asks.
- Choice: track sessions in the daemon from the hook route. Rejected: a longer idle time, which only moves the gap.
- Risk: a crashed session keeps the hub up for at most 12 hours.

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Session mark | the hook route (`bridgehead.Bridge.Route`), for each caught hook with a `session_id` | Go: `hub.Host.Session(id, open)` | open: any event but `SessionEnd` | - |
| Idle stop | the daemon's tick | `idleWatch.hold(now, sessions)` then `done` | - | no stop while a session is open |

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| H1 | Every caught hook marks its session open; `SessionEnd` closes it. | `SessionStart` goes through the forwarder; prompts and tool calls through HTTP hooks; all reach the route. | `SessionStart` only: a daemon restarted mid-session would not know the session. |
| H2 | `sessionStale` = 12 hours since the session's last hook. | A crash sends no `SessionEnd`; a working day fits in 12 hours. | No limit: a crash keeps the hub up for ever. |
| H3 | The tracker lives in the daemon (`hub`), fed through `Host.Session`; the route only reports. | The idle stop is the daemon's; the hub names no part (DEC-U88). | The route keeps the hub busy with `Touch`: a beat per tick. |

## Tests

- S1 `TestOpenSessionsKeepTheHubUp` (hub): open after a hook, closed after `SessionEnd`, dropped after 12 hours.
- S2 `TestIdleWaitsForTheOpenSession` (hub): no stop at 45 minutes with a session open; no stop 10 minutes after its
  end; a stop 31 minutes after its end.
- R1 `TestRouteMarksTheSession` (bridgehead): start and prompt mark open, `SessionEnd` closes; a hook with no session
  and an event the filter does not catch mark nothing.

## Red

- S1: `an open session two hours after its last hook: any = false; want the hub kept up`.
- S2: `45 minutes with no hook, a session open: done; want the hub up`.
- R1: `marks []; want [s-1 true s-1 true s-1 false]`.

## Design output

### For the person

- **Outcome reached on the live path**, with a throw-away build whose idle time was 20 s (not committed): after a
  real `SessionStart` through `se-hook`, the daemon was still up at 45 s; 35 s after `SessionEnd` it was gone. Control:
  a session that started and ended at once let the daemon stop within 45 s. The card's own test (wait 30 minutes,
  then `git push -f`) was not run.

### Findings

1. `se mcp` holds a hub connection for its whole session, and a workspace connection already keeps the hub up. Where
   it runs, the gap of the card did not show; this change covers sessions without it. → no issue: both now hold.

### Decided without a person

- H1 to H3. Sure: high. H2's 12 hours: medium.

### Time

- **Work:** 25 min. **Overhead:** 10 min. **Lost:** 0.
