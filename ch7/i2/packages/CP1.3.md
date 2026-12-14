---
id: CP1.3
title: Park an item, numbers-only heads, writer check
kind: feature
in: [CP1.2]
where: [tools/cockpit/cockpit.html, tools/cockpit/check.cjs, .se/calibration.yaml]
estimate_min: 150
---
## Versions

| Version | Event | What changed |
|---|---|---|
| v1 | Card | From the person's request in chat. |
| v2 | Scope added | Queue heads as numbers only, missing estimate is a problem, writer check, version star (DEC-U68, DEC-U69). |
| v3 | Scope added | The buffer holds only startable work; blessed or sent-back items with an open blocker are under Blocked (DEC-U70). A new dependency link refreshes the counts. Calibration in one file in Git (DEC-U72). |
| v4 | Scope added | Integrator accepts are no problem (DEC-U76). Done items are not checked and not downloaded. |

# CP1.3 Park an item, numbers-only heads, writer check

**Outcome:** The person parks what they do not understand yet, reads each queue as a number and a time, and never sees an item in the wrong shape.

## For the person

- **Park.** A Park button next to Bless / Accept and Send back. A Parked part under "Waiting for you" lists parked items; Unpark puts each back. The label `se:parked` keeps phone and desktop in step. The agents see no change.
- **Queue heads.** Each head shows its count and one time pill, for example "12 · 3 h 20 min". The lead sentence goes. The time uses minutes, hours and minutes, or days and hours. "Building 3 of 4" goes from "Blessed, waiting for a free worker".
- **No estimate is a problem.** An open item without `estimate_min` is listed under Problems. It never counts as zero minutes. About 100 cards have none today; CS1 fixes them (DEC-U68).
- **Writer check.** `tools/cockpit/check.cjs` runs the cockpit's own item checks on one issue. Every writer runs it before it writes; a failing write is refused. The integrator's helpers use it first.
- **Buffer is startable work only.** A blessed or sent-back item with an open blocker goes under Blocked, not Buffer. A new dependency link must show at the next poll. Today it never does: adding a link does not change the issue's update time, so the head probe answers 304 and the saved copy stays, across reloads too. Fix: each poll reads the open list with its own ETag (a 304 is free; a changed link changes the list). A full buffer always means work a free worker can start now.
- **Calibration in Git.** The cockpit keeps the estimate calibration in `.se/calibration.yaml`, so phone and desktop agree. Its first lines tell agents not to read it, because it biases their estimates (DEC-U72). The queue times use it.
- **Integrator accepts (DEC-U76).** A comment that starts "Accepted by the integrator (DEC-U76)" is a valid record for `se:accepted`. It is no problem. Such items show once, one line each with Send back, under "Accepted by the integrator", until you have seen them.
- **Done is out of sight.** The cockpit does not check accepted items and does not download them. The "Done" count goes. The integrator closes an issue when its output is accepted and merged; the cockpit reads open issues only, plus the integrator's recent accepts.
- **Version star.** The page shows its version. If the file in Git is newer, the version gets a star and links to that file for download.

## Questions

1. Which branch is "the file in Git" for the star? My default: the integration branch, until the cockpit has a release.
2. Closing an accepted issue also clears it as a blocker on GitHub. My default: the integrator closes it when the output is merged into the integration branch.

Your words: "Just make the estimate a pill and drop the whole line." "We're not accepting something without an estimate." "Something that's already done shouldn't be scrutinized anymore... we don't even need to download that anymore."

