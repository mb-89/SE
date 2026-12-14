---
title: Retro
---
# Retro

## Bottom line

| What went badly | Cause | What we change |
|---|---|---|
| Timing asserts in the normal suite, one failed under load | Seven wall-clock asserts in six test files break the standing rule "time measurements only at overhauls". The integrator widened one instead of moving it. | Normal tests read time only from the clock port (CL1, a fake in tests). Budgets in normal tests count work: process starts, Git calls, bytes read. Wall time runs only in the overhaul tier, against the reference task, A and B in turns on one machine, judged over repeats. |
| Contract tests for ports a package does not call | The verification rows gave every port of an element to its first package, not to the package that first calls the port. Workers built thin readers only to pass them: dead code. | A port's contract tests go to the package that first calls it. The thin readers and their tests go until then. |
| Two pushes refused, most went through | The obs repositories say "push only through se's public check". Each session's own check judged a push without it alone, so the verdicts differed. One session could not attach a second repository. | One repository per session. Each obs repository allows `git push origin claude/*` in its `.claude/settings.json`. If a push is still refused, the worker commits, names the session and commit in its report, and stops. |
| Settled policy came back as questions | The brief asked for every choice with a confidence, and did not send workers to `ch5/i2/records.md`. The integrator then put two settled points at the top of the handover. | Forgiveness, not permission: a choice that a record answers cites the record and is not an open point. |

Not changed, because a rule must earn its keep:

- **A shared fixture broke another test once.** The kit's fixtures are the contract examples, part of the interface. One test took whichever answer example came first; a new, valid example with empty text came first. The test now names the example it needs. Step 5 of the brief (merge and rerun before the report) catches the rest.
- **One card named a folder that does not fit the module layout (SH1.1).** The worker moved it and said why. Once is accepted.

## What went well

- **Small packages with a full brief.** All 43 packages were green at their first report, with no round of fixes.
- **Red first, then a mutation check.** Workers broke their own code once after green. This found weak tests three
  times (MSG1.2, PC1, IT1.5) before the integrator saw them.
- **Findings passed forward.** Later packages used the notes of earlier ones and needed no question.
- **Three at a time.** The integrator kept up: a merge and the four checks take about two minutes.
- **One ledger.** `packages.md` held the state of every package through a context compaction.
