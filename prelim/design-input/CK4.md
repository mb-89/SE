---
id: CK4
title: Prose checks through Vale
status: preliminary
element: Checks
serves: [F32, DEC-8c]
in: [CK1, IN1]
review: SE agent
---
# CK4 Prose checks through Vale

## Bottom line

The prose rules a tool can decide (F32) run through Vale with an SE style package; their hits become findings in the
common shape at the level each rule's setting gives (default: warning). The rules that need judgment stay with the
one review agent at the end of the implementation step.

## Decisions to bless

| # | Proposal | Because | Instead (rejected) |
|---|---|---|---|
| D1 | Vale runs as an outside program through the programs port with SE's style package (`se/process/vale/SE/*.yml`) and a generated `.vale.ini` per run; its JSON output maps to findings | DEC-8c (Vale with SE style); a format a chosen tool forces comes with the tool (C10) | Our own prose linter in Go |
| D2 | Tool-decidable rules: sentence length over 25* words, paragraphs over 6* sentences, words from a list of vague words and escape clauses, passive voice (Vale's existing check), guess markers ("I think", "probably", "TBD"), inside baseball words from a project list | F32.c, F32.f; the requirement template's checks (no vague words, no escape clauses) | Everything to the review agent |
| D3 | Judged rules (bottom line first, once, reader, references resolve meaning) stay with the review agent (F32 names it); Vale does not try them | A tool only where a tool can decide (F32) | Heuristics that misfire |
| D4 | Each rule is a registered setting with its level (ST1); the person can switch one off for a chat or the project | F51.b, Q10 | Fixed rules |

## Open points

1. **Code blocks and quotes.** Vale skips code by default; quoted sources must also be skipped. Proposal: a scope rule
   in the style package for block quotes.
2. **Today's own prose checks** (`checks/prose.go`). Proposal: the rules it has that Vale covers move to Vale; the
   rest (if any) stay as Go checks; decided by listing them in the package.

## What this package covers

Declared: the SE style package, the Vale adapter, the prose rules' settings. Reused: findings (CK1), Settings, the
programs port, Vale installed by RUNME (IN1).

## Settled inputs

F32 (a to g), DEC-8c, C10, Q10, the requirement template's checks (e335), today's `se/internal/checks/prose.go`.

## Story

An agent writes "It should probably be fast, if possible." Vale reports three warnings: a guess marker, a vague word
and an escape clause, each with the rule's expectation and a remedy.

## Example

```
warning docs/design.md:12 prose.guess "probably"
  expected: say what holds, or mark an open point
  remedy: remove "probably" or move the question to the open points
```

## Goals and non-goals

- G1: each rule fires on its sample and stays quiet on its counter-sample.
- G2: hits become findings in the common shape at the rule's level; a rule switched off stays quiet.
- G3: Vale is installed by RUNME and its absence is a finding with the install remedy.
- Non-goals: the review agent's rules.

## How

`se/internal/checks/prose/` (adapter), `se/process/vale/` (style), samples in test data.

## Test plan

G1, G2 with recorded Vale JSON output through the fake programs port; one suite-only run with the real Vale.
G3: the fake programs port without Vale.

## Builds on

- **quack5 src/rules, src/prose.** Vale's rule format ported to Go; no binary on the box. **Open point:** Our pick runs the Vale binary. Recommend quack5's port, which reads the same rule files.

## Sources

F32, DEC-8c, C10, Q10, requirement template e335, `se/internal/checks/prose.go`.
