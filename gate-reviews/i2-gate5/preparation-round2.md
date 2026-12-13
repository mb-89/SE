# Gate 5, round 2: preparation

Round 1 (`report.md`) proposed "failed, with a small repair". The person said the gate passes once the findings are
fixed. This round reviews only what changed since round 1. The person's answers are in `answers.md`; the changes are
in `changes/CR-17.md` and `changes/CR-18.md`.

## Checks run (all pass)

| Check | Tool | Result |
|---|---|---|
| Trace, both ways | `ch5/i2/fit/trace56.py` | 0 not reached, 0 facet link errors |
| A case per element | `ch5/i2/fit/cases56.py` | every element carries a requirement alone |
| RAID register | `tools/raid.py check` | ok; the heat map equals `raid.py heat` |
| Budgets | `ch5/i2/fit/budgets56.py` | 5 budgets, no errors |
| Pugh note | `ch5/i2/build51.py` | W 33, O 21; no one-step flip; W wins all 10,000 weight draws |
| Plan | `prelim/plan.py` | rc 0 |

## Findings of round 1, each with its state

| Finding | State |
|---|---|
| G5-1, G5-6 | Fixed: the note computes on the side-by-side marks; the old matrix is removed. 9a changed after the scoring; a fresh delta mark changes no W mark (`scoring/marks-9a-delta.json`). |
| G5-2 | Fixed: `spikes/acp.md`, "Back to 5.1". |
| G5-3 | Fixed: `elements/interfaces.md`, derived by `interfaces55.py` (an upper bound). |
| G5-4 | Fixed: the rejected reasons are true; options W also took are not rejected. |
| G5-5, GQ5-1 | Answered: one place per decision; a decision with a tripwire lives only in RAID. |
| G5-7 | Fixed: Simplicity recorded as a 4.2 change (CR-18 A7); the checklist line is corrected. |
| G5-8 | Fixed: CR-18 Part A records the changes, with suspects. |
| G5-9, GQ5-3 | Settled earlier; not reopened ("only a person" guards against a careless agent). |
| G5-10 | Fixed: DEC19's fallback does not use the SDK (CR-18 D3). |
| G5-11 | Decided: issues close only through merged pull requests (CR-18 B2). |
| G5-12 | Fixed: RAID states; nothing stale is live; the heat map is derived. |
| G5-13 | Fixed: the trace goes through the facets, checked both ways (CR-18 Part E). |
| G5-14, GQ5-4 | CR-17: the hub can be switched off as an experiment; the benchmark runs with and without. |
| G5-15 | Fixed: the step models are exported with the board. |
| G5-16 | Decided: two layers of test selection and the pure core (CR-18 B3 to B6). |
| G5-17 | Fixed: Q21 states the need; the design is DEC29 (CR-18 D1, D2). |
| GQ5-5 | Settled: the benchmark is the measurement of Q1. |
| T1 | Fixed: `optimal.md` 2a matches `optimal.json`. |
| T2 | Fixed: `walk.md` says the walk used direct allocations that the trace replaced. |
| T3 | Moot: `elements.md` is removed. |
| T4 | Fixed: Explain depends on Items and Settings. |
| T5 | No change: the synergy stays dropped; W now has neither L12 nor R4.26. |
| T6 | Fixed: the note lists W's shared doubts (3c, 2b). |
| T7 | Fixed with G5-7. |
| T8 | Fixed: the C12 design rule names the foreign mode (F13). |
| T9 | Fixed: the glossary has no integrator. |
| T10 | Fixed: the Q11 design rule cites no later decision. |
| T11 | Fixed: the note says how Efficiency is judged until the benchmark. |

## What the reviewer checks

Only the delta: CR-17, CR-18 and each fix above, against the 5.7 "Passes when" on the board. A settled answer is not
reopened without new evidence. Out of scope: the function and message names of the 4.x models and the iteration 1
tables of chapters 6 to 8 (CR-18, "Not changed here").
