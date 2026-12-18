---
id: AB5.9
title: The band shows a stopped hub in time, every run
group: AB5
kind: fix
serves: [AB5.4, DEC-U84]
in: [AB5.4]
where: [se/cmd/se-hook/testdata/band_screen.py, se/cmd/se-hook/live_test.go]
estimate_min: 60
---
# AB5.9 The band shows a stopped hub in time, every run

Outcome: `TestRealBandShowsTheHubDown` passes in each of five runs in a row on night.

Bottom line: the band and the heartbeat work. The test killed the daemon while Claude Code was still starting
SE's MCP server, a few seconds after the band shows. When the MCP server started after the kill, it started a new
hub, as any SE program does on first use. The new hub wrote fresh beats, so the band rightly showed a running hub.
The test now waits until the session's MCP server runs before it kills the daemon. It keeps its 40 s limit.

## For the person

- No point needs you. The fix is in the test's setup, not in its time limit and not in the band.
- What this means outside the test: when the hub stops during a session's first seconds, SE's MCP server can start
  it again, and the band then shows it running. That is the right state: the sentinel answers again.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| B1 | The screen helper waits up to 30 s for a child `se mcp` of the session that has run for 2 s. Without it, the test fails. | The race between the kill and the MCP server's start. | A longer time limit: the card forbids it, and it hides the race. |
| B2 | The band, the beat and `STALE_MS` stay as they are. | They were right in every failed run: a new hub was beating. | |

## Tests

- The real test itself, five times in a row (`SE_REAL=1 go test -count=1 -run TestRealBandShowsTheHubDown
  ./cmd/se-hook`).

## Red

- Three runs before the change with a list of processes 20 s after the kill: twice the test failed, and each time
  `se mcp` was 20 s old and its child `se hub` 19 s old: a hub started after the kill. Once it passed, and no new
  hub ran.

## Design output

### For the person

- Outcome reached. Five runs in a row pass: the band showed the hub down 14.1, 14.0, 14.0, 14.1 and 14.1 s after the
  kill (each run 21.5 to 21.6 s).

### What I built

- `testdata/band_screen.py`: it waits for the session's MCP server before the kill and reports `mcp_before`.
- `live_test.go`: the test fails with a clear cause when the MCP server does not start; its comment says why.

### How it differs from the card

- The card asks for the fix "in the band or in the hub's heartbeat". Neither had a fault; the race was in the test's
  setup. The time limit is unchanged.

### Findings

- Reading another process's environment to find the hub's starter was blocked by this session's auto mode; a list
  of processes showed it instead. → no issue: a limit of the tools, not of SE

### Time

- **Work:** 25 minutes: the process lists, the helper's wait, the test, this file.
- **Overhead:** 20 minutes: about ten real runs of 25 to 45 s, the report.
- **Lost:** 5 minutes: the blocked read of a process's environment.
