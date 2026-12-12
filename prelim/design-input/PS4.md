---
id: PS4
title: Foreign projects
status: preliminary
element: Process steps
serves: [F13, IF9, Q3.b]
in: [PS1, PS3]
review: SE agent
---
# PS4 Foreign projects

## Bottom line

In a repository without SE's marker file SE is a guest: it reads only the project's house rules, follows them over
its own guidance, and its monitors and guards only advise. Today this exists as a mode (`state.Mode` returns
"foreign" and the guard stays silent); this package makes it one switch that every element reads and adds the house
rules reading.

## Decisions to bless

| # | Proposal | Because | Instead (rejected) |
|---|---|---|---|
| D1 | The mode is a `settings` value (`project.mode`: se or foreign), derived from the marker file, published on change; elements read it, none checks the marker file itself | One source; Settings is the shared record | Each element checks the file (today) |
| D2 | In foreign mode every verdict is "allow" with the finding attached as advice; nothing is refused, nothing is committed by SE | F13.b; Q3.b (no file outside its bounds changes) | Refuse with a lower level |
| D3 | House rules read: agent files (`AGENTS.md`, `CLAUDE.md`, `.github/copilot-instructions.md`), contribution guides (`CONTRIBUTING*`), and what code and history show (commit style, branch names) through the version control port | IF9 lists exactly these | Read SE's guidance first |
| D4 | Where a house rule is unclear, SE asks (F13.c); where SE's way differs, it recommends once per session, never enforces (F13.d) | F13.c, F13.d | Silent |

## Open points

1. **A removed marker file in an SE project** (F13.d, Story 4). Proposal: the same foreign mode; at session start
   SE says "no marker file: SE only advises here" so the person notices.

## What this package covers

Declared: `project.mode`, the house-rules reader. Reused: Settings, the guard (PS3), the version control port.

## Settled inputs

F13, IF9, Q3.b, Story 4, today's `state.Mode` and the guard's foreign silence (`checks/guard.go`).

## Story

The person opens a colleague's repository that has a CONTRIBUTING file asking for conventional commits. SE reads it,
writes commit messages that way, and when the agent pushes to main it only says "SE would check this first; this
project does not use SE".

## Example

```
foreign project (no se/ marker): SE advises and does not refuse.
house rules read: CONTRIBUTING.md (conventional commits, PRs to main), AGENTS.md
```

## Goals and non-goals

- G1: in a sample foreign project a breach gives advice and no refusal.
- G2: the reads stay within IF9's list.
- G3: removing the marker file turns the project foreign at the next start.
- Non-goals: house rules that change SE's process steps.

## How

`se/internal/process/foreign/`; the mode setting registered by Process steps.

## Test plan

G1, G3 with a fake repository; G2 by recording the files port's reads.

## Builds on

- **quack5 src/vehicle, spec/design_output/vehicle.md.** A vehicle drives another project; the work root inherits; a project names its driver.

## Sources

F13, IF9, Q3.b, Story 4, `se/internal/state/mode.go`, `se/internal/checks/guard.go`.
