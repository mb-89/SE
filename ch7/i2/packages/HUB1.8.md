---
id: HUB1.8
title: Real NATS in tests
group: HUB1
kind: port
serves: [DEC-U38, DEC-U52, DEC-U46]
in: [HUB1.1, HUB1.5, MSG1.4]
where: [se/internal/hub/, se/internal/testkit/]
estimate_min: 240
---
# HUB1.8 Real NATS in tests

Outcome: every test that uses the hub runs on the real NATS server, in process and with no network port, so a test
can no longer pass on a behaviour that only the fake has.

Bottom line: `hub/fake.go` (458 lines) fakes the NATS connection and the daemon's machine, and `testkit/fakehub`
runs elements on it with scripted answers; 78 test files use them. The transport fake goes: each test binary starts
one NATS server in process (`DontListen`), with the daemon's real account setup, and each test gets its own
workspace accounts on it. The scripted answers stay, because a test still needs to play the other elements; the
script kit moves onto the real server as `testkit/hubkit` with the same API. The machine fake becomes the real
`hub.Serve` in a goroutine, on a test folder and the fake clock.

## For the person

1. **Why:** a fake transport can agree with SE's own wrong ideas of NATS. Twice in this iteration a behaviour
   differed between the fake and the real hub (a watch that merges two writes, HUB1.13; the subscribe rules of
   MOD1 D15). Real NATS in every test closes that gap.
2. **Decision P1, what goes and what stays:** the fake transport and the fake machine go. The script kit stays (a
   test must still answer for the elements it does not test), renamed `hubkit`, with the same calls (`New`,
   `Script`, `Given`, `Done`), so the 78 files change their import only. Rejected: deleting the script kit, which
   would make each test start every element it talks to.
3. **The hub-off mode stays:** `SE_HUB_OFF=1` (the static router, HUB1.3) is a product mode for the benchmark,
   not a test fake.
4. **Cost:** one server per test binary, not per test. The card's budget is checked by instruction count.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| R1 | `testkit/hubkit`: a NATS server per test binary (`sync.Once`), `DontListen: true`, the daemon's account setup (`hub.ServerConfig`, taken out of `daemon.go`); clients connect with `nats.InProcessServer`. | No port, no network (tests run in memory); the real routing and permissions. | A server per test: start cost times thousands of tests. |
| R2 | Each test gets fresh workspace accounts (a unique workspace name per test), so tests do not see each other's values. | Isolation without a new server. | A server reset between tests. |
| R3 | The script kit's API is kept: `hubkit.New(t, instance)`, `Script`, `Given`, `GivenMessages`, `Hub`, `Port`, `Ask`, `Done`. Its responders answer on the real server. `fakehub` is deleted; the imports change. | P1. | New calls in 78 files. |
| R4 | `hub.Fake` (the machine) is replaced by `hubkit.Machine`: `hub.Serve` in a goroutine on `t.TempDir()`, with the fake clock and `FakeProcs`; `Kill` ends the goroutine and keeps the standing file, as a SIGKILL does. | The lifecycle tests (HUB1.1) then run the real daemon code. | Keep the machine fake: half the gap stays. |
| R5 | `hub/fake.go` and `fakeConn` are deleted (DEC-U52). | The card. | |
| R6 | Cost: the contract kit's tests and the route tests stay within their instruction budgets (DEC-U38); the server's start is counted once per binary. | The card's test. | Wall-clock timing. |

## Interfaces

| Way | Who | Through what | What |
|---|---|---|---|
| A test's hub | element tests | `hubkit.New(t, instance)` | a port of the instance on the real in-process server, with scripted other elements |
| A machine | the hub's lifecycle tests | `hubkit.Machine(t, clock)` | the real daemon in a goroutine |
| The server setup | the daemon and the kit | `hub.ServerConfig(dir)` | the accounts and permissions, one source |

## Tests

- T1 the contract kit and the route tests pass on the real server (card), within their cost budgets.
- T2 `TestNoFakeTransport`: no package imports `fakehub`, and `hub` has no `fakeConn`.
- T3 `TestAccountsApart`: two tests' workspaces on one server do not see each other's values.
- T4 HUB1.1's lifecycle tests (spawn, kill, lock, idle) pass on `hubkit.Machine`.
- T5 HUB1.13's watch test runs here, as it now runs on the real server everywhere.

## Open

- P1: the script kit stays as `hubkit`. → mb-89/SE#2653
- HUB1.13's flaky watch test becomes a test on the real server everywhere. → mb-89/SE#2747
