# 6.8 Red for the right reason

<!-- a state of the past: the script that made it is gone, and Git has it -->

The concept form of the red run. The real red run is AT1.3 (round 17), with the iteration 1 red and can-fail modes (F57.b). Each test below is red at that run for the reason shown: a package it needs is not built yet. Each integration test has a then clause that fails if SE does nothing.

52 tests (37 integration, 15 story); can fail: 37 of 37 integration tests (judged ones not counted as weak). Contract tests on 90 packages: 386 red at the red run. 277 were written red in the build of a package before it, with the contract kit (MSG1.2). Their can-fail check is the runner's can-fail mode at the red run. Errors: 0.

## Each test and its red reason

| Kind | Test | Turns green at | Round | Needs not built at the red run | Red reason |
|---|---|---|---|---|---|
| integration | IT28 (Q11.c) | AT1.4 | 15 | 0 of 5 | not implemented: AT1.4 (seen red at its own build, before AT1.3) |
| integration | IT29 (Q11.d) | AT1.5 | 18 | 1 of 3 | not implemented: AT1.5 |
| integration | IT35 (Q3.a) | PS3.1 | 25 | 2 of 3 | no responder: guard/check |
| integration | IT20 (F64.b) | PS3.5 | 28 | 2 of 2 | not implemented: PS3.5, RG1.6 |
| integration | IT33 (Q2) | IN1.2 | 31 | 1 of 2 | not implemented: IN1.2 |
| integration | IT17 (F57.h) | LN2.2 | 32 | 2 of 3 | no responder: retro/run |
| integration | IT12 (F54.c) | LN1.3 | 35 | 2 of 3 | no responder: notes/collect, notes/open, notes/list |
| integration | IT10 (F44.d) | PS2.2 | 37 | 1 of 2 | no responder: findings/process |
| integration | IT4 (F22.c) | BD1.2 | 41 | 2 of 2 | no responder: retro/run |
| integration | IT37 (Q9.b) | PS5.2 | 47 | 2 of 2 | no responder: gate/verdict |
| integration | IT27 (IF6.d) | VC3.2 | 50 | 2 of 2 | not implemented: VC1.4, VC3.2 |
| integration | IT1 (C1.a) | AB3.1 | 53 | 2 of 4 | not implemented: AB3.1, WQ3.1 |
| integration | IT23 (IF4.f) | AB6 | 55 | 1 of 2 | not implemented: AB6 |
| integration | IT34 (Q20) | BD1.3 | 55 | 1 of 2 | not implemented: BD1.3 |
| story | story-03-continue-a-project | AB6 | 55 | 6 of 7 | no responder: help/ask, work/state, next/get and more |
| integration | IT3 (F1.d) | IN1.4 | 60 | 2 of 2 | no responder: release/confirm, release/status |
| story | story-01-first-run | IN1.5 | 60 | 10 of 10 | no responder: help/ask |
| story | story-06-remove-se | IN1.7 | 60 | 1 of 1 | no responder: findings/install |
| story | story-08-read-the-work-without-se | IN1.7 | 60 | 2 of 2 | no responder: findings/install |
| integration | IT31 (Q17.b) | IN1.8 | 61 | 1 of 2 | not implemented: IN1.8 |
| integration | IT32 (Q17.c) | IN1.8 | 61 | 1 of 3 | not implemented: IN1.8 |
| integration | IT36 (Q4.b) | PG15 | 64 | 2 of 2 | not implemented: DOC1.2, PG15 |
| integration | IT14 (F57.a) | PG6 | 65 | 1 of 2 | not implemented: PG6 |
| integration | IT15 (F57.b) | PG6 | 65 | 2 of 6 | no responder: plan/bless |
| integration | IT22 (IF4.c) | PG2.3 | 65 | 3 of 5 | not implemented: PG15, PG2.3, PG5 |
| integration | IT24 (IF5.b) | PG2.3 | 65 | 3 of 3 | not implemented: PG1.3, PG2.2, PG2.3 |
| integration | IT5 (F31.a) | PG9 | 66 | 3 of 3 | no responder: trace/current |
| story | story-03.2-feed-forward-a-late-idea | PG9 | 66 | 9 of 9 | no responder: trace/current, notes/add, steps/gates and more |
| integration | IT8 (F43) | PS1.4 | 67 | 3 of 3 | not implemented: PS1.1, PS1.3, PS1.4 |
| integration | IT9 (F44.c) | PS2.4 | 68 | 1 of 2 | not implemented: PS2.4 |
| story | story-03.1-change-how-se-behaves | PS3.2 | 68 | 6 of 7 | no responder: cfg/get, cfg/set |
| story | story-05-deliver | PS3.2 | 68 | 7 of 7 | no responder: release/start, release/confirm, release/status |
| story | story-07-se-learns-from-its-own-work | PS3.2 | 68 | 8 of 8 | no responder: notes/add, retro/run, retro/accept |
| story | story-04-work-on-a-foreign-project | PS4.2 | 69 | 4 of 4 | not implemented: AB5, PS3.2, PS4.1 and more |
| integration | IT21 (F8.e) | ST1.3 | 71 | 2 of 2 | no responder: notes/add |
| integration | IT30 (Q13) | PS7 | 71 | 2 of 2 | not implemented: AB3.3, PS7 |
| story | story-02-start-a-project | PS6 | 71 | 6 of 6 | no responder: help/ask, project/new |
| story | story-09-develop-and-release-se | ST1.7 | 72 | 6 of 6 | no responder: benchmark/run, benchmark/history, benchmark/advice and more |
| story | story-15-share-for-review-and-discuss-in-a-call | UN1 | 73 | 4 of 4 | not implemented: PG3.3, TL1.2, TL2.3 and more |
| integration | IT26 (IF6.b) | WQ2.3 | 74 | 4 of 6 | no responder: host/issues |
| integration | IT7 (F4.e) | WQ1.5 | 74 | 2 of 2 | not implemented: UN1, WQ1.5 |
| integration | IT16 (F57.d) | WQ3.5 | 75 | 2 of 4 | not implemented: WE1.2, WQ3.5 |
| integration | IT2 (C1.d) | WQ3.4 | 75 | 2 of 2 | not implemented: WQ3.2, WQ3.4 |
| integration | IT25 (IF5.c) | WQ3.5 | 75 | 2 of 2 | no responder: person/ask |
| integration | IT13 (F57.c) | WQ6 | 77 | 3 of 3 | no responder: work/packages |
| integration | IT18 (F57.i) | WQ5.7 | 77 | 2 of 2 | not implemented: PG11, WQ5.7 |
| story | story-10-bless-a-work-item | WQ6 | 77 | 5 of 6 | no responder: work/bless, work/send-back, work/packages |
| story | story-11-build-your-product-on-two-fronts | WQ6 | 77 | 7 of 9 | no responder: work/bless, work/packages, plan/bless |
| integration | IT11 (F53.a) | WQ7.4 | 78 | 2 of 2 | no responder: work/backlog, work/unbacklog |
| story | story-12-run-the-build-in-streams | WQ7.4 | 78 | 8 of 11 | no responder: steps/gates, gate/verdict, cfg/get and more |
| integration | IT19 (F58.a) | WQ7.5 | 79 | 2 of 3 | not implemented: PG7, WQ7.5 |
| integration | IT6 (F4.d) | WQ7.6 | 79 | 2 of 2 | no responder: install/record |
