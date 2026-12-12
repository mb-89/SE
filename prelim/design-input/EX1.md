---
id: EX1
title: Explain
status: preliminary
element: Explain (side tool)
serves: [F8.g, DEC-6f]
in: [ST1, PS1]
review: SE agent
---
# EX1 Explain

## Bottom line

One explain system answers what a thing is, why it is there, and what a term means (F8.g). Each kind of thing (a
setting, a step, a rule, a finding, a term, a guard) has its own explain answer, and every resolved value carries its
source (DEC-6f). A kind with no answer of its own falls back to asking the agent, clearly marked as such.

## Decisions to bless

| # | Proposal | Because | Instead (rejected) |
|---|---|---|---|
| D1 | `se explain <thing>`: the thing is resolved by kind from its id (`rule links.missing`, `step 3.2`, `setting workers.cap`, `term DSM`); one line first, then the source and a link to the book section | Bottom line first (F32.a); one system (F8.g) | One explain command per element |
| D2 | Each element answers explain for its own kinds through a `request` of kind `explain`; the Explain tool only routes and formats | Explain is a side tool nobody depends on (5.5); elements own their meaning | Explain reads every element's data |
| D3 | Every value shown carries its source: the setting layer, the template and version, the step definition and use, the glossary entry | DEC-6f (source on every value) | Show values only |
| D4 | No answer of its own: SE says so and hands the question to the agent with what it knows; the answer is marked "from the agent, not from SE's data" | Honest about what SE knows | Make up an answer from names |

## Open points

1. **The glossary's home.** Problem: terms live on the board's glossary today. Risk: low. Confidence: medium.
   Proposal: the glossary moves to items (`docs/glossary/*.md` or one item), part of the book's move off the board
   (HANDOVER gap 4).

## What this package covers

Declared: `se explain`, the `explain` request kind. Reused: Settings (sources), Process steps (steps, guidance),
Checks (rules), today's `explain` registry tool.

## Settled inputs

F8.g, Q5 (the "why" of every stop links to explain), DEC-6f, today's `explain` tool in the registry.

## Story

The person sees "refused: guard git.force-push". They type `se explain guard git.force-push` and read: "Force pushes
to dev are blocked so that no worker loses another's work. Source: process guards, git.yaml, level error (project
default). Book: 5.4 DEC26."

## Example

```
$ se explain setting workers.cap
workers.cap = 1 (project, set by the person on 14 Dec: "one worker until the dispatcher is proven")
default 1; registered by Work queue; what it does: the most workers the dispatcher starts at once (C1.d)
```

## Goals and non-goals

- G1: explain of a setting names its value and source; of a step, its guidance and why; of a rule, what it checks.
- G2: an unknown kind falls back to the agent and is marked.
- Non-goals: the glossary's move (open point 1).

## How

`se/internal/explain/` routes; each element registers an explain handler for its kinds.

## Test plan

G1: table over the four kinds with fakes for the elements. G2: an unknown kind returns the marked fallback.

## Builds on

- **quack5 src/failure, spec/failures, spec/vocabulary.** Every failure a node with level and remedies; the vocabulary as the terms source.

## Sources

F8.g, Q5, DEC-6f, the `explain` registry entry.
