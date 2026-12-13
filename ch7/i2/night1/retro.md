---
title: Retro
---
# Retro

A small retro of the night run, written by the integrator. The person reads it and keeps what helps.

## What went well

- **Small packages with a full brief.** Each worker got one brief, one card, its design input and the findings of
  the packages before it. All 28 planned packages and the extra ones were green at their first report.
- **Red first, then a mutation check.** Workers wrote the failing reason down and then broke their own code once.
  This found weak tests three times (MSG1.2, PC1, IT1.5) before the integrator saw them.
- **Findings passed forward.** A worker read the packages before it and wrote what the next ones need. RG1.4 to
  RG1.7, CL1 and IT1.5 used those notes and needed no question.
- **Three at a time.** Three sessions kept the integrator busy but not behind. A merge and the four checks take
  about two minutes.
- **One ledger.** `packages.md` held the state of every package. Nothing was lost across the context compaction.

## What went badly

- **Hidden coupling through fixtures.** One worker's empty answer fixture broke another package's test after a
  merge. The brief then got step 5: merge the night branch and run everything again before the report.
- **Timing tests under load.** A timing test that asserted half its budget failed at 100.4 ms when the suite ran
  twice. Timing asserts in the normal tier need a margin against a loaded machine.
- **Pushes to the obs repositories.** The obs session's own permission check refused its push without se's public
  check. Handing the commit to the integrator was refused too, correctly. The obs work waits for the person.
- **Contract tests for unused ports.** The verification rows ask for contract tests on every port of an instance.
  Two workers built thin readers only to satisfy tests for ports they did not use.
- **Card locations.** Some cards named a folder that does not fit the module layout (SH1.1). The worker moved it
  and said why, but a check of each card's "where" before the night would have saved the guess.

## What we change

| # | Change | Owner |
|---|---|---|
| 1 | Keep step 5 of the brief (merge and rerun before the report) for every future run. | integrator |
| 2 | Timing asserts in the normal tier take the whole budget; half the budget belongs to the timed tier. | process |
| 3 | A run that pushes to the obs repositories gets the person's approval for the push before it starts. | person |
| 4 | Verification rows hand contract tests only for ports the package calls. | process (6.3) |
| 5 | Before a run, check each card's "where" against the module layout. | integrator |
| 6 | Policy questions (proof of a person, privacy lists) go to the person before the package, not after. | integrator |
