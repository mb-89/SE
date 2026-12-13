---
id: EX1
title: Help
status: preliminary
element: Explain (side tool)
serves: [F8.g, DEC-6f, DEC-U1]
in: [ST1, PS1]
review: SE agent
---
# EX1 Help

## Bottom line

One help answers every question: what a command does, which guidance a step follows, why a guard refuses, what a
term means and where a value comes from (F8.g). In a session the person types `/se:help <question>`; in the shell,
`se help <words>` searches the same entries and starts no agent. Help only shows help: it never runs a command. Where
a command gives the answer, help names the command. This replaces the explain system (DEC-U1 replaces DEC-6f).

## Decisions to bless

| # | Proposal | Because | Instead (rejected) |
|---|---|---|---|
| D1 | Each element registers its help entries beside its commands: the help of each command, its glossary terms and its guidance topics | One place per element; old SE's commands carried their own help text | One central help file |
| D2 | `se help <words>` searches the entries: one match prints its text, several print a list, `se help` alone equals `se -h`. No agent | Fast and free in the shell | Start an agent from the shell |
| D3 | `/se:help <question>`: the agent searches the entries and shows the matching one; else it answers from the project and says that no entry exists | The person asks in plain words | Separate explain and why commands (DEC-6f) |
| D4 | Help runs no command. When a command answers the question (`cfg get`, `/se:next`), help names it and shows how to call it | Help that runs a command would hide what changed | Help that runs what it finds |

## Open points

1. **The glossary's home.** Problem: terms live on the board's glossary today. Risk: low. Confidence: medium.
   Proposal: the glossary moves to items, part of the book's move off the board (HANDOVER gap 4).
2. **The element's name.** The element is still called Explain in chapter 5's files. Proposal: rename it to Help
   in 6.3, keeping its ID.

## What this package covers

Declared: `help` (shell and session), the help entry form (set in 6.3). Reused: every element's command registry,
Settings (sources through `cfg get`), Process steps (guidance).

## Settled inputs

F8.g, Q5 (the "why" of every stop links to help), DEC-U1, Story 3 (meet a term), `stories/README.md`.

## Story

The person sees "refused: guard git.force-push". They type `/se:help why was my push refused` and read the guard's
entry: "Force pushes to dev are blocked so that no worker loses another's work." The entry names `cfg get
guard.git.force-push` for the guard's level and where it is set.

## Example

```shell
se help workers
# expect: a list: the setting workers.cap, the term Worker; each with one line
se help workers.cap
# expect: what the setting does; "for its value and source: se cfg get workers.cap"
```

## Goals and non-goals

- G1: every command, term and guidance topic has an entry, found by `se help` and `/se:help`.
- G2: help changes nothing and runs no command.
- G3: a question with no entry is answered by the agent and marked as not from an entry.
- Non-goals: the glossary's move (open point 1).

## How

`se/internal/help/` searches the entries that each element registers.

## Test plan

G1: every registered command, term and topic is found by its name. G2: a help call leaves the repository and the
settings unchanged. G3: an unknown question returns the marked answer.

## Builds on

- **quack5 src/failure, spec/failures, spec/vocabulary.** Every failure a node with level and remedies; the vocabulary as the terms source.

## Sources

F8.g, Q5, DEC-U1, Story 3.
