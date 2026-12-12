# 5.3 brief: combination search on the walked line

You are a fresh agent for step 5.3 (synergies) of SE, iteration 2. Read the repository `mb-89/SE`, branch
`claude/project-thread-8sz7a6`. The step model is "5.3 Synergies" in `ch5/method5.md`.

## Inputs

- `ch5/i2/decisions.md`: the line W the person decided, facet by facet, with each decision's note. The notes are
  binding: they are the person's decisions.
- `ch5/i2/synergies.md`: combinations already collected (facet scorers, whole-line scorer, the walk).
- `ch4/i2/box/box.json` and `ch4/i2/rows/row-N.md`: every option of the box with its sources; `ch4/i2/box/unused.txt`.
- The criteria below; requirement texts in `board-export/work.md`.

## Your task

1. Search the box for combinations: options from different facets that do more together than apart (one mechanism
   serving two facets, one option making another free, two options that remove a seam between them), and unused
   options that W's decisions now make attractive. Do not repeat what `synergies.md` already lists unless you add to it.
2. For every combination, from `synergies.md` and your own: say `kept` (W already has it, or it fits W and improves
   it without changing a decision), `dropped` (with the reason), or `flag` (it shows a function, requirement or use
   that chapters 3 and 4 did not list, or a conflict between two of W's decisions). A combination that would change
   one of the person's decisions is always `flag`, never `kept`.
3. Mark W as a whole against the datum A (old SE on the hub, the column A in `ch5/i2/scoring/box-lines-O.md`) on the
   11 criteria, -2 to +2, each with a reason; list the interactions you see.

## Output

Write `ch5/i2/synergy-review.json` on your own branch and push it; report the commit and branch to the thread
"Walk chapter 3 together". Shape:

```json
{
  "combinations": [{"options": ["3c R3.13", "10a N7"], "idea": "...", "verdict": "kept|dropped|flag", "because": "..."}],
  "W": {"efficiency": {"mark": 1, "because": "..."}},
  "interactions": [{"cells": ["..."], "effect": "..."}]
}
```

## The criteria

| # | Criterion | Weight | Definition | How judged in 5.1 | Source | Requirements |
|---|---|---|---|---|---|---|
| 1 | Efficiency | 3 | Same or better quality than a plain agent at a lower total effort: tokens, and the person's answers, blessings and correction rounds | Proxy: per typical step, the model calls the line needs and the times the person is asked, counted from its cells; plus the per-call overhead the probes measured | VP Efficiency | Q1, Q2, F55 |
| 2 | Guidance | 3 | The agent gets only the guidance and tools a step needs, and SE can say which it followed and why | How the line loads guidance (on demand or always) and whether it can explain a step's guidance, from rows 3 and 6 | VP Guidance | F7, F8 (not b) |
| 3 | Two fronts | 3 | The person designs ahead while blessed work is built; each item reaches the person twice through one queue | Whether building and designing run at once without the person waiting, and what a crash mid-stream loses, from rows 4 and 9 | Group: UC14, UC15 | F56, F57, F58, Q18, Q19.a |
| 4 | Guardrails | 3 | Improper work does not land or reach a release; walls are few, overrides are logged | Which acts the line can stop (action, push, landing, release, reserved act), and how each can be got around, from row 7 and its probes | VP Guardrails | F10, F26, F51, F15.c |
| 5 | Tools | 2 | Frequent work runs as fast, deterministic tools for the agent and the person | The share of a step's parts the line serves by tool, and the tool overhead the probes measured | VP Tools | F8.b, F22.d, F22.e, F33, C5, F62 |
| 6 | Lean output | 2 | Output carries only what a requirement needs; what none needs is found | Whether the line traces each output to a requirement and finds orphans and padding, from row 8 | VP Lean output | F31, F32, F37.d |
| 7 | Project state and recovery | 2 | Anyone sees where each item stands, and work resumes after a crash or restart | How state is derived, how long a read takes (probes), and what a crash loses, from row 4 | Group: UC9, R18 | F4, Q19 (b on), C13 |
| 8 | Stays in bounds | 2 | SE changes nothing outside its installation and the project, and only reads a foreign project | Where the guard stands and what it can see (shell commands, other tools), from rows 3 and 7 | Group: UC12, R5, R8 | Q3, F13 |
| 9 | Modularity | 1 | Components are chosen and ordered per machine and project; private parts stay private | How many components a typical change spans, and what loads unused, from row 3 and the hub contracts | VP Modularity | Q17, F11.h |
| 10 | Version moves | 1 | SE updates on the person's yes without breaking a project | What an update must migrate in the line: stored formats, outside tools and their versions | Group: UC1, R6 | F1.e, Q6 |
| 11 | Without an agent | 1 | Every step can be done by a person with the CLI and HTML pages | The steps the line leaves that need an agent, from rows 2 and 6 | VP Without an agent | Q20, IF4.b, IF5, F59 |

## Do not read

`gate-reviews/`, `HANDOVER.md`.
