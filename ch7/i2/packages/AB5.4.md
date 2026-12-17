---
id: AB5.4
title: Status band shows a hub that stops during a session
group: AB5
kind: feature
serves: [IF4.a, DEC-U84]
in: [AB5, AB1.5, PS3.7]
where: [se/internal/agent/statusbar/, se/cmd/se/]
estimate_min: 90
---
# AB5.4 Status band shows a hub that stops during a session

Outcome: when the SE hub stops during a session, the status band shows a critical within 20 seconds. The person
sees that the sentinel does not check tool calls, with no new session and no command.

Bottom line: the daemon writes a heartbeat into the band's feed every 5 s. The band compares it with its own clock
every 2 s. A heartbeat older than 15 s shows `C!!` in red and "SE hub not running" on line 2. One point needs a
decision: the hub stops by itself after 30 idle minutes, and then the band shows this critical in a quiet session.

## For the person

1. **Main choice: a heartbeat in the feed.** The daemon, which is the only writer of `.se/status.json`, adds the
   field `beat` and writes the feed again every 5 s. The band already reads the feed every 2 s. Rejected: the band
   asks the daemon over HTTP. That needs the door's token in the mod and a network rule on each surface.
2. **What the band shows.** Line 1: the C slot reads `C!!` in red. Line 2: `SE hub not running: tool calls are not
   checked. Remedy: start a new session.` The open dashboard (`[+]`) says the same in the C row.
3. **Point for the integrator (P1): the hub's idle stop.** The daemon stops after 30 minutes with no hook call
   (`hub.IdleStop`). Only `SessionStart` starts it again; an HTTP hook cannot. So after a 30-minute pause, the rest
   of the session runs with no sentinel, and this band shows the critical. The band is right, but the gap is real.
   My proposal: a separate card makes the daemon stay up while a session of the workspace is open (from
   `SessionStart` to `SessionEnd`). → new card: The hub stays up while a session is open. Rejected here: the
   heartbeat counts as activity, which keeps the daemon up for ever.
4. **The live test needs a terminal.** `claude -p` draws no band. R1 runs Claude Code in a pseudo-terminal and
   reads the screen, as AB5 did with `tui-try.py`.
5. **Branch.** My session may push only to `claude/happy-tesla-va0d5i-night-ps3-7`. This file is there, on top of
   night `e70b59a`. Night does not yet have PS3.7's last commit `948f3a5` (the `SessionStart` notice); it rides
   along.

## What the package does

Today the band shows the counts that the daemon wrote at the last hook event. When the daemon stops, the feed stays
as it was, and the band still looks healthy. DEC-U84 lets every call pass then, so the person needs the band to say
it.

The package adds a liveness signal. The daemon writes the time of each feed write as `beat`. For each workspace it
has opened, it also writes the feed every 5 s, which keeps the counts fresh too. The band reads the feed every 2 s
and compares `beat` with `$.clock.now()`. Older than 15 s: the hub does not run, and the band shows the critical.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| B1 | `Feed` gets `beat`: Unix milliseconds of the write. `statusbar.Refresh(h, fs, now)` sets it. Every writer of the feed is in the daemon (AB1.5 moved the write there), so a beat means the daemon runs. | One file, one writer, one field. The band reads the file already. | A second file for the beat: the band would read two files. HTTP from the mod (see For the person 1). |
| B2 | A `band` part of the daemon uses `hub.Host.Each` (PS3.7). For each workspace bus it starts a 5 s ticker that calls `statusbar.Refresh` with the real clock. The stop ends the ticker. | `Each` exists for exactly this: a part's work in each open workspace. The counts also refresh within 5 s. | A ticker in the bridgehead: the agent module would hold a timer per workspace. |
| B3 | The band: `beat` older than 15 000 ms by `$.clock.now()` gives the state `down`. A feed with no `beat` gives no critical: the state is not known. | 15 s is three missed beats; the band reads every 2 s, so it shows within about 17 s. A feed with no beat comes from a writer that is not the daemon (this repository's `.claude/se-status.sh`). | A critical with no beat: every band of this repository would show it. |
| B4 | `down` shows `C!!` in the `error` colour and the line-2 text of For the person 2. The counts keep their last values, dimmed. | The person reads it in one look; the C slot is where criticals are. | A toast: it is gone after some seconds. |
| B5 | The beat is written with the daemon's clock port; the band reads `$.clock.now()`. Both are the same machine's clock. | The engine runs on the machine where the daemon runs, also when the app shows it on a phone. | |
| B6 | The idle stop is not changed here (P1). | It is a change of the daemon's life, not of the band. | Count the beat as activity (see For the person 3). |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| The feed | the daemon writes; the band's mod reads | file `.se/status.json` in the project | - | `Feed`: `v`, `version`, `update`, `counts`, `step`, and new `beat` (Unix ms) |
| The beat | the `band` part of `se hub` | Go: `hub.Host.Each(start)`; a 5 s ticker per workspace calls `statusbar.Refresh(h, fs, now)` | the workspace's hub and files | the feed written |
| The values | `statusbar.Refresh` reads | hub values `work/state`, `install/record`, instance `agent` | - | as AB5 |
| The drawing | Claude Code draws the band | the mod's `ui.render` hook on `AbovePrompt`; `$.fs.read` and `$.clock.now()` every 2 s | - | two lines; `C!!` and the line-2 text when the beat is old |

## Tests

In memory unless named:

- T1 `TestRefreshWritesTheBeat` (`statusbar`): the feed has `beat` equal to the given time in milliseconds.
- T2 `TestBandPartBeatsEachWorkspace` (`cmd/se`): with a fake clock, the part writes the feed of each opened
  workspace once per 5 s; after its stop it writes no more.
- T3 the mod test `band.test.tsx` (run by `claude plugin test`): a beat 20 s old shows `C!!` and the line-2 text;
  a beat 2 s old shows the counts; no beat shows the counts.
- T4 `TestBridgeheadFeedHasTheBeat` (`bridgehead`): the feed written at a hook event carries the beat.
- Real R1 (`SE_REAL=1`) `TestRealBandShowsTheHubDown`: a real daemon, Claude Code with SE's plugin in a
  pseudo-terminal, one prompt. Then the test kills the daemon and reads the screen for up to 30 s. The band must
  show `C!!` and "SE hub not running". Skipped with a note when `claude` or `pyte` is missing.

## Changes at bless

The integrator blessed the design input under the MS1 delegation. P1 went to its own card, HUB1.11 (mb-89/SE#2736),
which I build next on the same branch. The branch stays `claude/happy-tesla-va0d5i-night-ps3-7`.

## Open

- P1: the hub's idle stop ends the sentinel in a quiet session. → mb-89/SE#2736 (HUB1.11)
- Finding from PS3.7 (closed): its outcome "every tool call goes through the sentinel" holds only while the hub
  is up; after 30 quiet minutes it does not. The same card closes it. → mb-89/SE#2736 (HUB1.11)

## Red

The tests ran before the code: `Refresh` did not set the beat, `beater` was a stub, the mod was unchanged.

- T1 `statusbar_test.go:201: beat 0; want 1797498000000`.
- T2 `band_test.go:43: at the start: {... Beat:0}, written false; want the beat 1797498000000`.
- T3 `(fail) a beat older than 15 s: C!! in red and the hub down on line 2, on every surface`:
  `AssertionError: expect(received).toBeDefined()`.
- T4 `band_test.go:70: the feed {"v":1,"version":"7.2.0","counts":{}} has no beat 1797498000000`.
- R1 was written after the code; it passed at its first run.

## Design output

### For the person

- Outcome reached. In a real Claude Code terminal session with SE's plugin and the real daemon, the test killed the
  daemon. 16 s later, with no new session, the band showed `C!!` and "SE hub not running: tool calls are not
  checked. Remedy: start a new session." (test R1, a pseudo-terminal read with pyte).
- What you see: line 1's C slot turns to a red `C!!`; line 2 says the hub is down, in red. `[+]` says the same in
  the C row. When the daemon writes again, the band is normal within 2 s.
- Choice taken: the daemon's heartbeat in the feed, not an HTTP probe from the band. The counts also refresh every
  5 s now, not only at prompts.
- The idle stop after 30 quiet minutes is HUB1.11 (mb-89/SE#2736), built after this. Correction from HUB1.11: in
  a normal session SE's MCP server already holds the hub; the gap is real only without it.

### What I built

- `se/internal/agent/statusbar/statusbar.go`: `Feed.Beat` (Unix ms); `Refresh(h, fs, now)` sets it; `Writer`
  (files and clock) writes the feed at its clock's time.
- `se/internal/agent/bridgehead/`: the feed of a hook event is written through a `*statusbar.Writer`, so it carries
  the beat. `se/cmd/se/door.go` gives it the real clock.
- `se/cmd/se/band.go` (new), `main.go`: the `band` part. Through `hub.Host.Each` it writes the feed of each open
  workspace at once and then every 5 s, only where `se.yaml` is at the top (AB5 B2: no file in a foreign project).
- `se/internal/agent/statusbar/mod/`: the band reads `$.clock.now()` with the feed every 2 s. A beat older than 15 s
  sets the state `hubDown`; the band redraws only when that state or the feed changes. Types: `beat`, `hubDown`.
- `se/cmd/se-hook/live_test.go`, `testdata/band_screen.py`: R1. `pluginDir` is now shared by the live tests; the
  rig keeps its daemon's machine, to find its pid.

### Tests

T1 to T4 and R1 pass, with the AB5 tests. Added: T2b `TestBandPartSkipsAForeignProject`. The mod tests run in
`TestRealPluginCarriesTheBand` (`claude plugin test`), now 10 cases.

### How it differs from the design input

- B2: the part checks for `se.yaml` at each beat, as the bridgehead does; the design input did not say it.
- B1: the bridgehead's writer takes a clock through `statusbar.Writer`, not a new parameter of each call.
- The mod keeps a `hubDown` flag, not the time, so the band does not redraw every 2 s.

### Findings

- A feed from `.claude/se-status.sh` (this repository's own band, AB5.3) has no beat, so that band never shows the
  hub down. It is the build sessions' band, and they run no SE daemon. → no issue: no daemon there to watch
- The band row shows `[+] [-]` on the terminal screen of R1, before and after the kill. It looks like a second
  button label. Not changed by this package. → mb-89/SE#2556
- `TestValuesSeededAndWatched` style check in `se/internal/hub/values_test.go:127` failed once with `SE_REAL=1`
  ("the watcher got [2], want [1 2]") and passed three times after. Two quick writes can reach a real watcher as
  one. AB5.4 does not touch the hub. → new card: The real hub's watch test expects every write
- The R1 helper needs `pyte`; the container had none, so I installed it with pip for the run. The test skips without
  it. → no issue: a test tool, named in the skip note

### Time

- **Work:** 50 minutes: the design input, the beat, the band part, the mod, the tests and this file.
- **Overhead:** 20 minutes: reading the mod API, the merges of night, the full suite runs, the reports.
- **Lost:** 15 minutes: a mod test that registered a hook twice; two ticker races (its stop against its tick, and
  a wait asked after the write), the second seen only under the full suite's load.
