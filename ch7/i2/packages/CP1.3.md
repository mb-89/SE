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


## Red

Ten new tests, T44 to T53, written first. Each failed against the page before the build, for the right reason:

- T44 park: `assert the label from another device parks it here too: got "[]", want "[3]"`
- T45 heads: `timeout waiting for days and hours: about 50 h`
- T46 no estimate: `assert three problems: [...]: got "[5]", want "[1,2,3]"` (only the accepted item was a problem)
- T47 writer check: `assert a good item passes: node:internal/modules/cjs/loader` (no `check.cjs`)
- T48 startable buffer: `assert blocked items are not in the buffer: got "[2,4,3,5]", want "[4,5]"`
- T49 calibration in Git: `timeout waiting for factor from the file: next · by pat-person · about 15 min`
- T50 integrator accepts: `timeout waiting for integrator accepts listed: []`
- T51 done out of sight: `assert: only open lists (and the head probe): ... closed/100 ...`
- T52 version star: `assert: the page has a version`
- T53 offline: `assert parked from the saved state: got "[]", want "[4]"`

## Design output

Outcome: the person parks what they do not understand yet, reads each queue as a number and a time, and never sees
an item in the wrong shape. **Reached.**

### For the person

1. **Park.** Every waiting item has Park between Bless (Accept) and Send back. A parked item moves to "Parked" under
   "Waiting for you" and has Unpark. The label `se:parked` is the only write: no comment, no state change. An answer
   to a parked item removes the label too.
2. **Heads are numbers.** "Waiting for you 2 · 3 h 20 min": the count and one time pill. Times read "40 min",
   "3 h 20 min" or "2 d 2 h". "about" and "building 3 of 4" are gone. Waiting shows the build time its items hold.
3. **No estimate, no queue.** An open item without `estimate_min` is under Problems and in no queue or time. Today
   that is about 100 cards; they show as problems until CS1 fixes them.
4. **Writer check.** `node tools/cockpit/check.cjs issue.json [comments.json]` runs the page's own checks (the same
   code, read from the page). Exit 1 means: do not write. The agent block tells every writer to run it first.
5. **Startable buffer, live links.** Blessed or sent-back items with an open blocker count as Blocked. Each poll now
   asks the open list with its ETag, so a new dependency link shows at the next poll, also after a reload.
6. **Done out of sight; integrator accepts once; calibration in Git; version star.** No closed issue is read and
   the Done count is gone. An integrator accept shows once under "Accepted by the integrator", with Send back. Times
   use `.se/calibration.yaml` (warning first, no entries yet). The title shows `v1.3`; a newer file on
   `claude/happy-tesla-va0d5i-night` adds a star, and a click downloads it. **Risk:** the token now needs
   **Contents: Read-only** for the calibration and the star; without it both stay off, silently.

### What was built

| File | What |
|---|---|
| `tools/cockpit/cockpit.html` | `<script id="item-checks">` (the shared checks: state labels, answer record with the integrator accept, estimate); Park and Unpark; parts Parked and "Accepted by the integrator"; head pills; the open-list poll with page ETags; the calibration read; the version star; help and agent block updated. Version `1.3`, cache `cp1-13`. |
| `tools/cockpit/check.cjs` | The writer check. It loads the checks from the page with Node's `vm`; it holds no check of its own. |
| `.se/calibration.yaml` | The warning lines, the format, `builds: []`. |
| `.gitignore` | `/.se/` was ignored as a whole; now `/.se/*` with `!/.se/calibration.yaml`, so only this file is tracked. |
| `tools/cockpit/test/run.cjs`, `fake-github.cjs` | T44 to T54. The fake serves the contents API and the repository comment list. |

Tests: `node tools/cockpit/test/run.cjs` gives `all passed` (53 tests, T54 included), two full runs in a row. In `se/`: `gofmt -l`
is empty, `go vet ./...` and `GOOS=windows go vet ./...` pass, `go test ./...` passes. No Go code changed.

### Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| Writer check | any agent that writes an issue; the integrator's helpers | CLI `node tools/cockpit/check.cjs <issue.json\|-> [<comments.json\|->]` | GitHub issue JSON (`title`, `state`, `labels`, `body`); comment list (`body`, `user`) | exit 0, or exit 1 with one line `#n title: problem` each; exit 2 on bad input |
| Park, Unpark | the person | page; GitHub REST `POST /issues/{n}/labels {labels:["se:parked"]}`, `DELETE /issues/{n}/labels/se:parked` | none | the label |
| Poll | the page | `GET /issues?labels=se:package&state=open&per_page=100`, `If-None-Match` per page | none | 304, or the open list |
| Integrator accepts | the page, only when a new open `se:accepted` item shows | `GET /issues/comments?sort=created&direction=desc&per_page=100&since=<item change - 1 h>` | none | comments; the newest record per issue decides |
| Calibration | the page reads; the integrator appends | `GET /contents/.se/calibration.yaml` (raw, ETag) | none | `builds: [{item, estimate_min, real_min}]` |
| Version | the page | `GET /repos/mb-89/SE/contents/tools/cockpit/cockpit.html?ref=claude/happy-tesla-va0d5i-night` (raw, ETag) | none | the file; its `PAGE_VERSION` |

### How it differs from the design input

1. **Time on "Waiting for you":** the sum of its items' calibrated estimates. The design input gave no rule for it.
2. **The buffer's time covers all buffer items** (blessed, sent back, ready), not only blessed ones. Because the
   buffer has no blocked item any more, the schedule's dependency wait is gone (T43 changed with it).
3. **Integrator accepts are found without reading the accepted items:** one read of the repository's recent
   comments, only when a new accepted item shows. "Shown once" means: an accept seen while the page was visible stays
   away from the next start on, per browser.
4. **Calibration: the page only reads the file.** The integrator writes the entries (DEC-U71). The in-browser
   measurement from closed items' events is gone, with its stored key.
5. **The head probe stays only for the connection mark at the start.** Polls and reloads ask the open list.
6. **"Design output" (added during the build, from the person at PS2.6's bless):** the page reads only the heading
   `## Design output`, not `## Output` (DEC-U66). It says "Design input" and "Design output" to the person: the
   part "Design outputs: accept the result", the panel line, "Read the full design output", the answer comment
   "(design output)", the help and the agent block. The labels `se:wait-input`, `se:wait-output` and the answer field
   `tab` stay. PS2.6 migrates the package files and the brief; this file already uses the new heading. T54 tests it;
   red first: `assert: old heading not read: acme/proj · Built: accept the resultOutputFor the person`.

### Findings for later packages

1. **CS1:** every open card needs `estimate_min` before the cockpit offers it. Run `check.cjs` on each card.
2. **The integrator (IS1.x):** there is no helper in the repository that writes issues. Its procedure must call
   `check.cjs` before each write, close an issue when its output is accepted and merged, and append one calibration
   entry per accepted output.
3. **IS1.1:** create the label `se:parked`; GitHub creates it with a default colour on first use.
4. **A page without a summary** (no "For the person") is not a problem in the shared checks; the page offers only
   Park and Send back. A markdown summary check could join the shared checks later.
5. **T36 is timing-bound** (`waitForSelector` 1000 ms). It failed once in the baseline run before any change, under
   full-suite load, and passed alone three times.
6. **The person's token:** add Contents: Read-only, or the times stay uncalibrated and no star shows.

### Time

- **Work:** 29 min: tests, the shared checks, `check.cjs`, page changes, the old tests brought to the new rules,
  this output, the "Design output" change.
- **Overhead:** 11 min: reading CP1, the page and its tests; the baseline run; four full suite runs; two base merges; the Go checks.
- **Lost:** 4 min: a full suite run that outran the foreground limit; T44 clicked an open row closed; a park made
  the opened copy stale, so the next bless was refused until the page took the new ETag; a help line broke a phrase that T17 looks for; T40 missed its 1.5 s bound by 1 ms once under load.
