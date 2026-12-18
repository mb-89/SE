---
id: MOD1.12
title: Hook door as a module
group: MOD1
kind: port
serves: [DEC-U88, MOD1 D2, MOD1 P16]
in: [MOD1.2, MOD1.8, MOD1.9]
where: [se/cmd/se/, se/internal/agent/, se/internal/process/, se/internal/module/]
estimate_min: 180
---
# MOD1.12 Hook door as a module

Outcome: the hook door, the sentinel and the status band's heartbeat run as module programs that the resolver
starts, and `se-hub` names none of them.

Bottom line: today `se/cmd/se` hands six parts to the daemon by name: `localDoor`, `sentinel`, `band`,
`background`, `queue` and `documents`. This card moves the first three into their modules: the door and the band's
beat into Agent, the sentinel into Process. Each module gets one entry point, `Run(host)`, that the module host of
MOD1.9b calls with a port into each workspace. The other three parts move the same way in MOD1.9b, because they
belong to Checks, Work and the documents module. One point needs you: P1.

## For the person

1. **P1 Order.** **Recommended:** build MOD1.12 right after MOD1.9b, with the module host already there. Its three
   parts are the first users of `Run(host)`; MOD1.9b moves the other three with the same entry point. Rejected:
   MOD1.12 before MOD1.9b; it would need a second, temporary way to start a part.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| Q1 | A module's main package gives `Run(h module.Host) (stop func(), err error)`. `module.Host` gives a port into each workspace (`Each`), a session hold (`Session`) and a refusal (`Refuse`): today's `hub.Host`. | The module SDK the card asks for. | One entry point per part. |
| Q2 | Agent's `Run` starts the local door and the band's beat; Process's `Run` starts the sentinel. | Each part to the module whose duty it is (MOD1.7 P1). | |
| Q3 | `door.go`, `sentinel.go` and `band.go` leave `se/cmd/se/`. | MOD1 P16. | |

## Tests

- T1 (card): a hook call passes the sentinel with no part named in `se-hub` (the PS3.7 real test, with the parts
  in the module host).
- T2 (card): the band's beat arrives every 5 s (the AB5.4 real test).
- T3: `go list -deps ./cmd/se-hub` names neither Agent's nor Process's packages.

## Open

- P1 above. The card waits for MOD1.9a and MOD1.9b.

## Red

- `TestWorkspaceAfterEveryStarter`: with the wait for every part's starters taken out of `Host.Workspace`, the door
  got the workspace before the sentinel's starter ran there, in 5 of 5 runs.
- T1: the first real run after the move failed. A force push passed after 1.5 s, because the hook's guard/check
  timed out. `TestCallInsideAnAnswer` shows the cause: with one handler at a time per subject, a call inside an
  answer waits behind the outer call and times out.
- T3 is `TestCoreNamesNoModule` of MOD1.9.1, which went red then.

## Design output

### For the person

- Outcome reached. The door, the sentinel and the band's beat run in the module host, which the supervisor starts
  from the module files. `se-hub` names none of them. All 8 real hook tests pass: the sentinel (T1), the band
  (T2), the hub down and the open session.
- `se hub` now runs no part: it is the core, as `se-hub` is, and starts `se modules agent checks process sedoc vc
  work`. Every part of SE runs in the module host.
- A hook that comes while the module host starts waits until every part ran its starters. So the sentinel answers
  before the door lets a call through.

### What I built

- `internal/agent/part`: Agent's `Run`, the local door with the hook route, the band's beat and the band's notes.
- `internal/process/part`: Process's `Run`, the sentinel first and then the steps.
- `internal/vc/part.go`: vc's `Run`, vc/read and ids/take.
- `part: true` in the module files of Agent, Process and vc. `cmd/se` keeps only `se modules` and its table.
- `module.RunHost` begins to take workspaces only after every part's `Run` returned. `Host.Workspace` waits for
  that and runs the starters of the workspace before it returns.
- The hub serves each ask of an operation in its own goroutine. Before, a call inside an answer waited behind its
  outer call on the same subject. The sentinel logs while it answers, so every hook call timed out and passed.
- The tests of the parts moved with them. New: `TestWorkspaceAfterEveryStarter`, `TestCallInsideAnAnswer`.

### How it differs from the design input

- The card names three parts. Two more were added since then, the steps (PS1.5) and vc/read (VC2.6), and their
  comments say MOD1.12 moves them. I moved all five, so `se hub` has no part left.
- The parts of Agent and Process are in packages of their own, `part`, as the Checks part of MOD1.9.2 is.
- `module.Host` has no `Refuse`. A refusal goes as `Finding`, as in the daemon today.
- With the hub off (HUB1.3), `se` still runs the steps and vc/read in its own process, through `part.Steps` and
  `vc.Start`.

### Findings

- MOD1.9.2's forwarder ran one ask of an operation at a time. Its in-memory fake runs handlers at once, so its
  tests did not see it, and no part of MOD1.9.2 calls inside an answer. Fixed here, with a test on NATS in memory.
  → mb-89/SE#2784
- In the module host, the asks of one responder still come one at a time. Two hooks at once wait in turn, each a
  few milliseconds. → no issue: no deadlock, as a responder does not call itself

- `se` still spawns `se hub`, not the `se-hub` program, because the installer does not ship `se-hub`. The two now
  run the same core. → mb-89/SE#2759
- Each part package has its own copy of the files door's set-up, `disk`. → no issue: four short copies, until a
  shared helper of the module SDK is needed.

### Time

- **Work:** 120 minutes: the moves, the wait for the starters, the goroutine per ask, the tests, the real runs.
- **Overhead:** 15 minutes: this file and the report.
- **Lost:** 25 minutes: the failed real run of the sentinel, a test that slept, and a test file that a checkout
  reset.

## Status: partial

- This work is partial. The person stopped all design work before the card was finished.
- Before the merge of night, the suite and all real tests passed. After the merge, the suite passes. Four real hook
  tests fail, three of them because `claude -p` exits with status 1. I did not find the cause.
