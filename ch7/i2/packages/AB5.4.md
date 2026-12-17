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

## Open

- P1: the hub's idle stop ends the sentinel in a quiet session. → new card: The hub stays up while a session is open
- Finding from PS3.7 (closed): its outcome "every tool call goes through the sentinel" holds only while the hub
  is up; after 30 quiet minutes it does not. The same new card closes it. → new card: The hub stays up while a
  session is open
