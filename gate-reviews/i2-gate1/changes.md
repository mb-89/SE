# Gate 1, iteration 2: what changed

Review only these changes and what they touch. Chapter 1 passed its gate in iteration 1.

## Chapter 1
- **Guidance:** it also serves the engineer, who may have no training in systematic engineering. By default the
  agent walks a task through SE's process; the person can override that. New measure: steps skipped without the
  person's word.
- **Tools:** they serve the agent and the engineer.
- **Guardrails:** guidance does most of the steering; walls are few.
- **The bet:** a condition was added. It pays off where the work has specific requirements that only the person holds;
  on unspecific or one-shot work SE does not win.
- **Speed became Efficiency.** The measure is tokens and correction rounds until the work meets requirements that only
  the person holds, against a plain agent. Time counts with a low weight.
- **Goal system:** the goals are good output and low effort (tokens, the person's corrections). Time has a low weight.
- **Hostile FAQ:** a new question, "Do benchmarks show that SE is better?", with an honest "not yet" and the reason the
  open benchmarks cannot test the bet.
- **Big idea and pitch:** SE teaches the agent and the engineer.

## RAID register
- R1: the process costs too much effort (tokens, corrections), not "takes too long".
- I1: the open benchmarks do not test the bet; a benchmark with hidden specific requirements is designed, not built.
- A2: the plain agent is the baseline for efficiency, not speed.

## Method
- The gate does not change the work. Gate preparation is the last step that changes it. The reviewer runs rounds 1 to
  7 and rates each finding (round 7); the person gives the verdict (round 8): passed, passed once the listed fixes
  are made, or failed.

## Background (evidence for the reviewer to check, not part of the work)
- The benchmark results: branch `bench-results`, `EXECUTIVE-SUMMARY.md` and `LESSONS.md` (L1 to L15).
