---
id: IN1
title: Installation with the answers file
status: preliminary
element: Installation (side tool)
serves: [F1, F17, Q4, Q6, Q7, Q12, C14, IF2, IF10, DEC-4e]
in: [ST1]
review: person
---
# IN1 Installation with the answers file

## Bottom line

`RUNME setup` already installs, lists, upgrades, repairs and removes SE through the system package manager, keeps a
lockfile and registers SE in the harnesses. This package adds what iteration 2 needs. A project names the SE version
it needs. An update is announced, and the agent takes it by itself between two pieces of work (changed on 28 December 2026; before: "An update is announced and runs only on the person's yes"). Template changes are replayed from the
project's answers file (DEC-4e). The outside tools of the new elements are installed. The pilot finding (setup
does not replace an installed SE of the same version) is fixed.

## Decisions to bless

| # | Proposal | Because | Instead (rejected) |
|---|---|---|---|
| D1 | The project's settings item names `se.version` (a range); a session with a different installed version says so at start and names `se/RUNME update`. The agent of a session runs `se update` by itself between two pieces of work (changed on 28 December 2026; before: "A session updates SE only when the person asks for it") | F4.d, F1.e (no silent updates), DEC-U11 (no install in a session) | Use whatever SE is installed |
| D2 | Answers file: every answer a person gave to a template (filled forms, decisions) is kept with the template version. On an update with changed templates, SE replays the answers into the new templates and lists what needs a new answer | DEC-4e; Q6 (no manual migration) | Ask every question again |
| D3 | Outside tools installed by RUNME through the package manager or the tool's official release: Git, Go (exists), Vale (CK4), git-cliff (CK5). jj only when the undo tool is installed | Q7 (official sources only); DEC-U11 (only `RUNME setup` installs) | Install everything up front |
| D4 | `RUNME setup` reinstalls when the installed files' hashes differ from the release's, even at the same version | Pilot finding: a same-version SE was not replaced | Compare version strings only |
| D5 | Removal (F17) also removes the generated harness plugin and the hub's local state; it names each leftover with how to remove it | F17.b, F17.c | Leave the plugin |

## Open points

1. **One RUNME file for cmd, PowerShell and sh (C14).** Problem: today there are two files (`RUNME`, `RUNME.ps1`).
   A single file that each of the three shells runs unchanged needs a polyglot header. Windows also does not
   run a file without an extension from cmd. Risk: high. Confidence: low. Proposal: a short spike before this package
   (one day). Try a `RUNME.cmd` polyglot that sh also reads, and say whether C14 holds or needs the person's change.
2. **Where the answers file lives.** Proposal: `se/answers.md` in the project (an item, YAML front matter), since
   answers are the person's inputs and must outlive SE versions (C11: store inputs).
3. **Windows test.** Q12 needs Windows 11; today SE is tested on Linux only (`TestedOn`). Proposal: the Windows
   install is a suite-only demonstration through F1.d's self-test until a Windows runner exists.

## What this package covers

Declared: `se.version` in settings, the answers file and its replay, the new outside tools in the install list.
Reused: today's `se/internal/install` (lockfile, harness registration, OS door), `se/internal/runme`, Settings (ST1),
the generated plugin (AB1).

## Settled inputs

F1 (a to e), F17, Q4, Q6, Q7, Q12, C14, IF2, IF10, DEC-4e, `RUNME`, `RUNME.ps1`, `se/internal/install/install.go`
(packages: Git only today; harnesses: claude, copilot; tested on Linux).

## Story

A colleague's project needs SE 0.10. The person's machine has 0.9. At session start SE says "this project needs SE
0.10; you have 0.9; run `se/RUNME update`". The agent runs `se update` (changed on 28 December 2026; before: "The person runs it"). RUNME updates SE, finds two changed templates, replays the project's answers into
them, and asks one new question that the new template added.

## Example

```
SE 0.9.0 is installed; this project asks for ^0.10.
the agent takes 0.10.2 between two pieces of work
updated. Templates changed: requirement (2 answers replayed), settings (1 new field: workers.cap, default 1)
```

Changed on 28 December 2026. Before: "update to 0.10.2 now? [y/N] y".

## Goals and non-goals

- G1: install on a clean Ubuntu with only apt; on Windows through F1.d (suite-only).
- G2: a project asking for another version gets it from the agent; other programs of the machine change only with a yes (changed on 28 December 2026; before: "gets the offer; nothing changes without a yes").
- G3: an update with a changed template replays the answers and lists what needs a new answer.
- G4: `RUNME setup` replaces an installed SE of the same version whose files differ.
- G5: removal leaves nothing of SE, or names each leftover with its remedy.
- Non-goals: the polyglot RUNME itself (spike first, open point 1); side tool builds (TL1).

## How

`se/internal/install/` (version range, reinstall on hash), `se/internal/install/answers/` (replay), RUNME lists.

## Test plan

G1: suite-only clean-machine runs. G2, G3: fake release source with two versions and a changed template. G4: fake
installation with a changed file at the same version. G5: today's removal test plus the plugin and hub state.

## Builds on

- **quack5 RUNME.sh, RUNME.ps1, install.sh, src/modules/migration.** RUNME that always works and installs what is missing; RUNME.ps1 hands its words to Git's shell, which may make the polyglot RUNME of C14 unnecessary.
- **seold start (pins, upgrade); se1 internal/install, internal/runme.** Version pins and the upgrade on the person's yes.

## Sources

F1, F4.d, F17, Q4, Q6, Q7, Q12, C14, IF2, IF10, DEC-4e, HANDOVER pilot findings, `RUNME`, `se/internal/install/`.
