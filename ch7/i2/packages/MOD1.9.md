---
id: MOD1.9
title: Command line as a module
group: MOD1
kind: port
serves: [DEC-U88, MOD1 D2, MOD1 P12]
in: [MOD1.2, MOD1.8]
where: [se/cmd/se/, se/cmd/se-hub/, se/internal/app/, se/internal/hub/]
estimate_min: 600
---
# MOD1.9 Command line as a module

Outcome: the core program `se-hub` names no module package, and every story command still answers through the
command line module.

Bottom line: the card is three to four times larger than its 240 minutes. `internal/app` imports about 30 module
packages and calls them as functions. The daemon `se hub` runs six module parts in its own process (sentinel,
band, background, queue, documents, local door). Most requests have no responder that runs anywhere yet, so a
command cannot simply send its request. I recommend three cards in order. The first splits the programs; the
second runs the daemon's parts as module programs; the third moves the commands to requests, one family at a time,
as each responder starts to run. Two points need you: P1 and P2.

## For the person

1. **P1 Split the card.** **Recommended:** three cards.
   - **MOD1.9a Core program:** a new `se/cmd/se-hub` with the hub, the configuration, the catalog and the
     resolver. `se hub` becomes a call of `se-hub`. The six parts stay in a module host for now (MOD1.9b).
     Test: `go list -deps ./cmd/se-hub` names no module package.
   - **MOD1.9b Module host:** one program `se-modules <module>...` runs the parts of the modules the plan names;
     `se-hub` starts it from the plan. The local door goes with MOD1.12. Test: the PS3.7, AB5.4 and HUB1.11 real
     tests pass with the parts in their own process.
   - **MOD1.9c Commands send requests:** each command whose request has a running responder sends it and imports
     no module package; the others stay on a shrinking list with the card of their responder. Test: every story
     command still answers; the list only shrinks.
   Rejected: one card of 600 minutes; no step could be checked on its own.
2. **P2 What runs a module.** **Recommended:** one host program for all built-in modules, started once per
   project with the plan's modules as arguments. A separate program per module comes with an outside module
   (MOD1.11). Rejected: one program per module now; seven programs to build and install for no gain.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| L1 | `se-hub` imports only `hub`, `resolve`, `msg`, the doors it needs and `se` (the modules' files). | MOD1 D2. | |
| L2 | The module host opens each module's port by its `ModuleName` (MOD1.8) and runs its part. | One way to start a module. | |
| L3 | A command that sends its request prints the answer with the command line's answer form (C43, Q5). | Same output for the person. | |

## Tests

- T1 `TestCoreNamesNoModule` (card, MOD1.9a): `go list -deps ./cmd/se-hub` names no package in a module's
  `code:`.
- T2 (MOD1.9b): the real tests of the daemon pass with the parts in the module host.
- T3 `TestEveryStoryCommandAnswers` (card, MOD1.9c): the story runner's command cases pass.

## Open

- P1, P2 above. With P1 blessed, the integrator makes the cards MOD1.9a to MOD1.9c. → new card: Core program;
  → new card: Module host; → new card: Commands send requests
