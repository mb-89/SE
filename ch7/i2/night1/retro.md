---
title: Retro
---
# Retro

> [!bluf]
> The night fell short of its target: 75 % of the packages need no follow-up, and we want over 90 %. The main
> lesson is to build the guardrails before the work they guard. By our reading, the time guard, the can-fail
> runner (AT1.1) and step 5 would have caught all 11 defects before the merge. Five changes follow.

## What went badly, and what we change

| What went badly | Cause | What we change |
|---|---|---|
| The guardrails came after the work | The night's cut had no can-fail runner (AT1.1), no import check (AT1.5) and no guard against time in tests. The obs push rule named a tool that a cloud session cannot run. | The next night starts with the guardrail packages. A rule names only tools that run where the work runs. |
| Wall-clock asserts in normal tests (AB1.2, IT1.1, IT1.2, IT1.4); one failed under load | Only the case-file suite had a time tier. Plain Go tests had no guard. The integrator widened one assert instead of moving it. | DEC-U38: requirements keep times marked *. Only the benchmark measures time; it also measures a factor in instructions per millisecond. Every other test counts instructions under Cachegrind. A guard test refuses time asserts. |
| Ports that nothing calls, with tests that cannot fail (SH1.1, ST1.1, PC1, EX1.1; CL1, CK1.1 test the hub) | The verification rows gave every port of an element to its first package. Workers built thin readers to pass them: dead code. | A port and its tests come with the package that first calls it. The cleanup session removes the rest. |
| Pushes refused in obs, while obs-html pushed | Only obs's `AGENTS.md` sends pushes through se's old public check, which a cloud session cannot run. The style session tried to attach a second repository. | Cloud sessions push their own `claude/*` branch with plain `git push`; the public check runs before the merge into `main`. One repository per session. A refused push stops only its own worker: it commits and reports, and the rest of the night carries on. |
| Settled policy came back as questions, and the reports buried the actions | The brief did not send workers to `ch5/i2/records.md`. The integrator wrote for the record, not for the reader. | Forgiveness, not permission. Every document opens with its bottom line, then gives more detail on each pass (HANDOVER). |

Not changed, because a rule must earn its keep:

- **A shared fixture broke another test once (RG1.2).** The kit's fixtures are the contract examples, part of the
  interface. One test took whichever answer example came first; a new, valid example with empty text came first.
  The cleanup session makes the test name its example. Step 5 of the brief catches the rest.
- **One card named a folder that does not fit the module layout (SH1.1).** The worker moved it and said why.

## What went well

- **Small packages with a full brief.** All 43 packages were green at their first report, with no round of fixes.
- **Red first, then a mutation check.** Workers broke their own code once after green. This found weak tests three
  times (MSG1.2, PC1, IT1.5) before the integrator saw them.
- **Findings passed forward.** Later packages used the notes of earlier ones and needed no question.
- **Three at a time.** The integrator kept up: a merge and the four checks take about two minutes.
- **One ledger.** `packages.md` held the state of every package through a context compaction.
