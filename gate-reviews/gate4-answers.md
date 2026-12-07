**Gate 4: answers to the review** (round 7; the review is in `gate-reviews/gate4-first-pass.md`)
Fixed:
- Criteria said two ways: the old "First pass on SE" row in the 4.2 step model is gone; the 4.2 table holds.
- Candidate ids collided with constraints C1 to C7: the lines are now L0 to L4.
- K1.10 "No installer" broke F1 and IF2: pruned; L1 and L3 install with the bootstrap line.
- L3 Lean breaks requirements by design: now a reference line for the benchmark, not for approval.
- Counts (prior art 64, other finders 24); flow kinds defined; 16 options marked as not searched.
- The line check was hollow: `tools/trace.py` now checks source to requirement to function to option to line, with the option map in `ch4/option_functions.json`.
Open points:
- The trace check finds each line short of 6 to 10 functions; f15 Explain the guidance has no option at all. Fill in the next pass (`ch4/trace.out.txt`).
- Two shapes missing: SE owns design input while an outside framework does design output (the vision's scope, DEC1); SE as its own agent on the vendor SDKs. Add as L5 and L6.
- New prior art: Agent Plugins 1.0 (rewrite A7), AGENTS.md, Markdown trace tools, GSD.
- Chapter 3 gaps, now found by the tool: Modularity and Without an agent have no requirement; F8, F20, F28 and Q5 trace to no source.
- 4.1 black box; the own review rounds in 4.5; two prunes that break no requirement; pre-push hooks can be skipped (A8, for 5.2).
- The person delegated the criteria order and weights to the agent: recorded, open to change.
Rejected:
- "A7 to A11 are in no file": they are in the RAID register (RAID page); the reviewer's copy was older.
Verdict: the person's. Proposal: pass with open points. The form failed and the lines have gaps, but the gaps were found, and none breaks the candidate set at its core.
