# 5.1 Pugh matrix: the format

5.1 uses the decision note format of old SE, rendered by obs with its adapter obs-html. Iteration 1's 5.1 used it
already (`ch5/5.1-pugh.md`, with the engine `tools/pugh.py`).

## The note

An Obsidian Markdown note, one per decision. Front matter `obs: {bless: pending}` when a person blesses it. Then, in
this order, before any option:
1. `## Current situation`: what exists today, in plain technical English.
2. `## The problem`: what is wrong with it, and what shows it.
3. `## What others do`: at least two outside solutions, each with a concrete example.

Then one `pugh` fence. Longer material goes in `##` sections after it; obs shows them as tabs.

## The `pugh` fence

```pugh
context: <the situation, for the one-sentence verdict>
concern: <what the decision answers>
criteria:
  - {key: efficiency, label: Efficiency, weight: 3, better: higher, kind: judged}
datum: {prefer: [A]}
candidates:
  - key: A
    label: <name>
    short: <one word, at most five>
    what: <what it is, in its own words; names no other option>
    marks:
      efficiency: {mark: 1, because: <reason>}
    wins: <its own wins>
    losses: <its own losses>
    success: <its success criterion>
checklist:
  - {item: Keep what we have, answer: <...>, pass: true}
  - {item: Consistency, answer: <...>, pass: false, options: [C]}
```

- Marks are -1, 0 or +1 against the datum. The datum is what exists today ("keep what we have"); its marks need no
  reason.
- Weights are set before the first mark. Effort to build is a criterion only where it is exceptional.
- `chosen` only where the decider prefers an option the matrix does not pick.
- The verdict names the chosen option only: "In the context of ..., facing ..., we decided for A, to achieve ...,
  accepting ...".
- The checklist has nine items: class or case, is the problem real, keep what we have, a named loser, fair criteria,
  right before cheap, what if, undo cost, consistency. Items about particular options name the ones they fail.
- `tools/pugh.py` computes totals, vetoes, the Pareto front, weak spots and the sensitivity of the weights.

## Applied to iteration 2

- Criteria: the 11 of 4.2, weights 3, 2, 1.
- Datum: line A, old SE on the hub (it is what exists).
- Candidates: lines B to E; each mark cites the cell of its line in the box that earns it.
- Grafting (5.3): after the first scoring, the strongest cells of the losing lines are tried on the leader, one row at
  a time, against the excluded pairs; a graft that wins becomes a new candidate and is marked like the others.

## Where the format is defined

The fields belong to obs (its capability note `spec/capabilities/pugh-decisions.md` and its input model). obs is a
separate repository; SE's main branch documents the parts SE relies on in `guidance/decision/` and `templates/pugh.md`.
