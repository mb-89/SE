# Gate 1, iteration 2: the person's answers and the fixes

The review is in `report.md`. This file records the person's answers and where each fix went.

**Verdict (the person): passed.** The listed fixes are in.

## Blocking findings

- **F1, the bet has no refutation.** Agreed. The measure is cost against quality over a build and a few changes.
  - Kill criterion, in The bet: SE costs many times more than a plain agent and its result is not substantially better.
  - Goal system ruling: at the same quality SE costs less; higher quality may cost more, in proportion to the gain.
- **F2, the full process by default.** Agreed. Guidance walks every task through the full process. A rigor matrix comes later ("Later, and must slot in").

## Open points

| Finding | Answer | Place |
|---|---|---|
| F3 "no trade-off" states a hope as a fact | Replaced by the cost-against-quality ruling | Goal system |
| F4 factor is dollars, up to 2.7 | No numbers in the FAQ: it refers to the benchmark history, which owns them. Each number has one owner (working rules) | Hostile FAQ |
| F5 correction round undefined | Defined: one time the person sends delivered work back. The person's answers count as effort too | Efficiency |
| F6 the efficiency need has no evidence | Logged | RAID A15 |
| F7 the engineer has no measure | Steps the engineer does alone after the agent showed them once | Guidance |
| F8 "cannot test" too broad | The benchmarks are named | Hostile FAQ, RAID I1 |
| F9 weigh ColBench and MINT | Kept in mind for the Loop Tuner; ingest the prior art before it is built | Bench manager |
| F10 undefined names in I1 | Rewritten with the design file and its branch | RAID I1 |
| F11 time stated twice | Now only in Efficiency | Goal system |
| F12 FAQ repeats I1 | Shortened; it refers to I1 | Hostile FAQ |
| F13 Goals heading has history | Removed | Goals |
| F14 open points of the last review not listed | Gate preparation lists them from the next gate on | Method p2 |
| F15 Q1 and F33 trace to Speed | Note for the chapter 3 review | Below |
| F16 R1 cites no evidence; I1 impact | R1 cites L2; I1 impact 4 | RAID |
| Steelman: a cheap third arm | Agreed: a plain agent plus one line, "ask for exact examples" | Bench manager |
| Tools must be fast | A tool slower than the agent by hand at the same quality has failed | Tools |

## Method change

A finding about a later chapter is a note for that chapter's review. It does not count in the current verdict (method p2, round 7). A notes system is a chapter 2 function.

## Notes for later reviews

- **Chapter 2:** the notes system: a review writes notes, and the next review reads them.
- **Chapter 3:** restate Q1 without the time target; retrace Q1 and F33 to Efficiency or Tools.
- **Chapter 3, how Q1 is judged:** three zones, not exact thresholds.
  - Clear failure: far more cost and no clear gain in quality.
  - Clear win: same quality at clearly lower cost, or much better quality at a cost in proportion.
  - The middle: not clear. SE starts here, and iterations move it toward the win.
  The person's rough markers show the scale only: at least 25% cheaper at the same quality; half the errors at about 5 times the cost; about 20 times the cost without better quality fails. Quality is hard to measure, so no number is a pass mark.
- **Benchmark (Loop Tuner):** ColBench and MINT as prior art; the third arm; count correction rounds and the person's answers; report cost against quality, not cost alone.
