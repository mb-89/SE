---
id: CP1.9
title: Queue times add up to their rows
group: CP1
kind: fix
serves: [DEC-U62, DEC-U72]
in: [CP1.7]
where: [tools/cockpit/cockpit.html, tools/cockpit/test/run.cjs, tools/cockpit/README.md]
estimate_min: 60
---
# CP1.9 Queue times add up to their rows

Outcome: the person adds up the times of a queue's rows and gets the time in the queue's header, in every queue,
also after the calibration changes.

Bottom line: each row shows one time, its calibrated estimate rounded to 5 minutes. Each header is the sum of the
times its rows show. The schedule with workers goes: it answered "when is all of it done", but it mixed a different
question into the same place and could never match the rows.

## For the person

1. **One rule for every row,** in every queue: the estimate times the calibration factor, rounded to 5 minutes.
   No minus for the time a build already ran. Rows under "Waiting for you" now show their time too.
2. **The header is the sum of the rows as shown.** The page adds the rounded row values, so your sum and the
   header agree to the minute. Items in design count too; today they show a time but are left out of the header.
3. **Main choice: the schedule goes.** It ran the builds in parallel with the worker limit and subtracted the time
   since the build label. Rejected: keep it as a labelled line ("done in about 2 h with 4 workers"). The page has no
   "about" today (T45), it needs the label history of each build (one more API call per build), and it answers a
   question you did not ask on this page (DEC-U62). Say so if you want the forecast back, as its own line.
4. **The worker setting stays** in the settings, unchanged. With the schedule gone, the page itself no longer uses
   it; the agents' rule "start a build only while fewer than the worker limit are in se:build" still names it.

## What the package does

Today "Being worked on" shows the end of the last build in a parallel schedule, with the time already spent
subtracted. "Buffer" shows when its last package would end after the builds. "Waiting for you" sums its items, but
its rows show no time. Items in design are counted but not timed. So no header matches its rows.

After this package, one function gives a row's minutes, and the header sums the same values.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| Q1 | `rowMin(i)` = `round5(estimate_min × factor)`. Every row of every queue shows `fmtMin(rowMin(i))`. | One rule (the card). The rounding is done once, on the row. | Raw minutes on the rows and rounding only the header. The sum of what the person sees would differ by up to 2 min per row. |
| Q2 | A queue's header = `fmtMin(Σ rowMin)` over the rows it shows, all its parts included. An empty queue shows no time. | The card's test. | The sum of unrounded values. |
| Q3 | "Being worked on" counts design and build rows alike. | The person's report: 15 items, a time that matched none. | Builds only. |
| Q4 | Remove `simulate()`, `buildStart`, `needsStart()`, `startTask()` and the read of each build's label events for it. | DEC-U52: the old path goes with its code. Fewer API calls per poll. | Keep the code unused. |
| Q5 | From one day on, `fmtMin` rounds to whole hours, as today. A header above a day may then differ from the row sum by under an hour; the help says so. | Days of minutes are noise for the person. | Minutes on day-long headers: a long, false precision. |
| Q6 | The help's "Times" item says: each row shows its estimate, calibrated; each header is the sum of its rows. The agent block needs no change. | The page's own help must say the rule. | |

## Interfaces

| Way | Who | Through what | What |
|---|---|---|---|
| A row's time | the person reads | the row's tag, `[data-item] .tag` | `fmtMin(rowMin(i))`, in every queue |
| A queue's time | the person reads | `[data-queue] .qtime` | `fmtMin(Σ rowMin)`; empty when the queue is empty |
| The calibration | the page reads | `.se/calibration.yaml` in Git (CP1.x, unchanged) | the factor `f`; the designer does not read the file |
| Help | the person reads | the help's "Times" item | the rule of Q1, Q2 and Q5 |

## Tests

In `tools/cockpit/test/run.cjs`, on the fake GitHub API, no network:

- T67 `queue time is the sum of its rows` (card): three buffer rows of 30, 60 and 90 minutes, factor 1; the rows show
  30 min, 1 h and 1 h 30 min; the header shows 3 h.
- T68 `rows and header follow the calibration together` (card): the same rows; then the calibration file changes to
  a factor of 2; the rows show 1 h, 2 h, 3 h and the header 6 h, with no reload.
- T69 `design rows count`: "Being worked on" with one item in design (20 min) and one in build (40 min) shows 1 h.
- T70 `waiting rows show their time`: two waiting rows of 45 and 155 minutes show 45 min and 2 h 35 min; the header
  3 h 20 min.
- T71 `the sum uses the rounded rows`: rows of 32 and 33 minutes show 30 min and 35 min. The header shows 1 h 5 min.
- Changed: T32 (header of "Being worked on" and "Buffer" now sums), T45 (the same), the worker tests near line 1108
  (removed with the schedule). T46 stays: no estimate is never zero minutes.

## Open

- The worker setting is used by nothing on the page once the schedule goes. The agents' rule names it, but agents
  cannot read the person's browser storage. → new card: Worker limit where agents can read it

## Red

On the old page (`cockpit.html` before this package), `node tools/cockpit/test/run.cjs "(CP1.9)"`: 5 of 5 fail.

- T67: the header shows 1 h 30 min (the end of the schedule), not 3 h.
- T68: the header stays at 1 h 30 min with factor 1, not 3 h.
- T69: "Being worked on" shows 10 min; the design row is not counted.
- T70: the waiting rows show no time.
- T71: the header shows 35 min (the longer row), not 1 h 5 min.

## Design output

### For the person

1. Every row in every queue shows one time: its estimate times the calibration factor, rounded to 5 minutes.
2. Each header is the sum of the times its rows show. Rows in design count, and waiting rows now show their time.
3. The schedule with workers is gone. The page reads no label events for the times now.
4. The worker setting stays in the settings. The page no longer uses it.

### What was built

- `tools/cockpit/cockpit.html`:
  - `rowMin(i)`: the rounded, calibrated minutes of a row, or null without an estimate.
  - Each row's tag shows `fmtMin(rowMin(i))`, in every queue.
  - Each header shows `fmtMin(Σ rowMin)`; an empty queue shows no time.
  - `simulate`, `buildStart`, `needsStart`, `startTask`, `lastLabeled` and `eventsOf` are removed.
  - `calibrate()` draws the page again when the factor changes.
  - The help's "Times" item says the new rule, and that a day-long header can differ by under an hour.
- `tools/cockpit/test/run.cjs`:
  - New tests T67 to T71.
  - Changed: T32, T43 (now about blocked items and empty queues), T29 (the row now shows its time) and T39 (no events read).

### Differences from the design input

- T68 changes the calibration file and then clicks Refresh. The poll does not read the file; only a start or Refresh does. That was so before this package.
- T29 and T39 also changed. T29 checked for an empty tag on a waiting row. T39 counted the event reads of the builds.
- T45 and T46 pass unchanged.

### Findings

- The poll does not read `.se/calibration.yaml`. A new factor shows after Refresh or the next start, not at the next poll. → no issue: the design input keeps the calibration read as it is (CP1.x, unchanged).
- The worker setting is no longer used by the page. → new card: Worker limit where agents can read it (named in the design input).
- T40 failed once before this package, on its 1.5 s timing assert. It passed at the final run. → no issue: a timing assert on a loaded machine, not a fault of the page.

### Decided without a person

- T68 uses Refresh, not a poll, to load the new calibration file. Reading the file at each poll would add one request per poll, and that is out of this card's scope.
- `calibrate()` now draws the page again when the factor changes. Without it, a start from the cache would keep the old row times until the next change of an item.

### Time

estimate_min: 60 (my guess at design time). I did not measure the time.
