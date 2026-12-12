# 5.1 Pugh matrix: the format

5.1 writes its decision as an obs decision note with one `pugh` fence; obs-html renders it as one portable HTML
page, styled by obs-html-style-generic. Sources: obs `spec/capabilities/pugh-decisions.md` and
`spec/design_input/input-model.md` ("Pugh decision figures"); obs-html `spec/artifact-ui.md`. Iteration 1's 5.1 used
the same fence (`ch5/5.1-pugh.md`).

## The note

Markdown, one decision per note, front matter `obs: {bless: pending}` when a person blesses it. Before the fence:
`## Current situation`, `## The problem`, `## What others do` (old SE's rule). The page shows Current situation, The
problem, then Potential solutions (with the suggested one), Proposed winner and Details. Each `##` section after the
fence becomes a tab under Details.

## The fence

```pugh
title: Which architecture SE is built on
chosen: C                      # optional: the author's pick, which the figure checks
context: <the situation>       # with concern: the one-sentence verdict (Y-statement)
concern: <what the decision answers>
criteria:
  - {key: efficiency, label: Efficiency, weight: 3, better: higher, kind: judged}
  - {key: latency, label: Step latency (ms), weight: 2, better: lower, tolerance: 0.2, floor: 1}   # measured
candidates:
  - key: A
    label: Old SE on the hub
    short: Baseline            # at most 5 words; shown as "A · Baseline"
    what: <one sentence, what it is>
    values: {latency: 40}      # measured criteria
    marks:
      efficiency: {mark: 1, because: <reason>}   # judged; a list [2, 1, 2] = several raters, median counts
    wins: <its own gains>
    losses: <its own losses>
    success: <its success criterion>
gates:
  - {criterion: latency, maxRatio: 2, why: <reason>}   # or max/min on a measured value
datum: {prefer: [A]}
checklist:
  - {item: Keep what we have, answer: <one line>, pass: true}
  - {item: Consistency, answer: <one line>, pass: false, options: [D]}
checklistWeight: 3
```

## What the engine does (in the reader's page)

- Marks run from −− to ++ (−2 to +2) against the datum. Measured criteria are marked from their values: within the
  tolerance 0, ±1 up to the `strong` ratio (×2), ±2 beyond. Judged ones carry their mark and reason.
- Gates and vetoes drop an option that does not fit, each with its reason; the person can lift a tool veto.
- Totals are weight × mark; the first fitting option is the suggestion.
- Sensitivity: one weight at a time, all together, and seeded random draws within ±`step`. The page says whether the
  choice holds or depends on the weights, and which reasonable change makes a runner-up tie.
- Weak spots: criteria where the suggestion is worse than the datum, with the options that are better there.
- Failed checklist items become one more criterion (weight `checklistWeight`) against the options they name.
- The reader changes weights and marks in place (what-if), each with a comment, and blesses by a radio per option or
  "None of the above". The answered page is the record; comments come back with the file.
- The same fence gives the same verdict everywhere (no clock, seeded draws). obs can also print the verdict as text
  for an agent.

## Applied to iteration 2

- Criteria: the 11 of 4.2, judged, weights 3, 2, 1. Where a probe measured something (latency of a hook, a state
  fold), it may become a measured criterion with a gate.
- Datum: line A (old SE on the hub), "keep what we have".
- Candidates: lines B to E; each mark's reason cites the box cells that earn it.
- The checklist: old SE's nine items (class or case, is the problem real, keep what we have, a named loser, fair
  criteria, right before cheap, what if, undo cost, consistency).
- Weak spots feed grafting (5.3): a runner-up's cell that is better on a weak spot is tried on the leader, against
  the excluded pairs; a graft that fits becomes one more candidate and is marked like the others.
