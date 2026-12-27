# Handover of the keeper of provisional/dev-next

**Where it stands.** `provisional/dev-next` 202bb67cc is green in every run here on Linux: 2960 tests of the full suite, 406 real tests and walks, and the two costs
tests. GitHub's check never ran on it. So `provisional/dev` and `provisional/dev-tested` stay at 551460231.

**What to do next, in this order**

1. Run `check.yml` on `provisional/dev-next`. When Linux is green, move `provisional/dev` and `provisional/dev-tested` forward to 202bb67cc.
2. Do not push the stack 147bbaf47 as it is. It has two faults, both from release-no-red (below).
3. Everything else waits for a word on what of the trial line goes on.

## The stack for after the check: provisional/quoted-names 147bbaf47

It is 202bb67cc plus quoted-names, look-once, notes-tests and release-no-red 24189c1b6. Full suite 3101 passed, 0 failed; real tests and walks green. Open:

- **se push starts one program too many** (24, and 23 are allowed): `go env` runs a second time. The repair is begun in `provisional/rest-crashes` 5e17dbfdd and is
  not measured.
- **A release runs the suites of the I/O modules sealed**, with no Git and no network. Checked by reading: `se/internal/testsel/golang.go` sets `modules = nil` for a
  release and gives that to `goRun`, which picks the suites by it. The repair for main stands in 19f36e222, with the test
  TestAReleaseRunsTheSuiteOfAnIOModuleOutside.
- 202bb67cc plus the first three alone is 4cf7bc250. It is green and has neither fault.

## Branches for the trial line that wait

| Branch | Head | State |
| --- | --- | --- |
| hub-starts-again | 66f044c82 | read and played, "goes in once its full suite is green"; the suite did not run. A later commit stands in rest-crashes |
| rest-crashes | 5e17dbfdd | unfinished: its message has the list. Holds hub-starts-again on 147bbaf47 |
| no-crash | c56e7736c | yes of the reader for its content, full suite on this head open; comes after the hub |
| slow-is-not-dead | 2e752b0ed | with the reader; comes after no-crash |
| call-repairs | b1ac49f45 | cleared by both readers; the full suite did not run on this head |
| backlog-by-issue | ca2096230 | built, 3104 passed, no reader yet. The head of the branch, 05cbaf80d, is a draft that does not compile |
| answers-24 | 1506a0d29 | joined with a3027e7af by its author; no word from the reader yet |
| start-once | 690218b23 | with its author; three small conflicts with slow-is-not-dead |
| contest-next | ccee169c0 | wave 2 of the contests; the lines solved by hand in the last joins are not read yet |

## For main, by issue, each after its yes

- The calls: `provisional/calls-in-order-3`. #2626 ends at 44b86a4f6, #2627 at 77105aad3, #2628 at 04a38a511. All three have the yes of the reader. The result of
  the three full suites never came.
- The gates: `provisional/gates-on-main` e1a080d83, unfinished in #2712. Still to do: the full suite, and `provisional/gates-in-order` with each repair behind its piece.
- Nothing red gets out with a release: `provisional/release-no-red-on-main` 3bdac5140, unfinished; its message has the list.
- The way of the other pieces: way-to-main.md, gates-on-main.md and reader-findings.md in this folder. 20 pieces are green on main 4205a597e.
- On branches from main without SE_PAID in `se/internal/testkit/real/agent.go`, SE_REAL=1 starts paid sessions of the agent when `claude` is on the PATH.

## Questions for the owner

- May the build cache of Go be emptied on the test machines? It fills them (47 GB on one).
- May an agent put an item into the backlog on the branch of an issue, so that the bless of the issue is the yes? It is built that way; the old text of #2526 says that only
  the person does it.
- May an agent take a gate out of the process with the bless of an issue? Today it can do it with none.
- Looks that wait for the person: UC2, UC7, UC12, UC14, F61, the tests of IF4.c, and 18 on the gate branch.
- Words of the owner that changed on the trial line: two lines of IF4, UC21, story 2, and one sentence in RULES.md (the setup installs obs at a fixed version).

## Known and open

- The installed SE 7.4.0 keeps one to two cores busy in a project that is far ahead of main. The repair is in #3030.
- A hub that dies at a bad moment is not started again, on main too. The repair for main was begun; see rest-crashes-main.
- `se check --trace` tells some 36 losses between main and the trial line; seven parts of the plan have no word why: PG1.4, PS2.1, PS2.2, PS2.9, CK2.1, CK5.1, WQ2.1.
- The keeper changed nothing on GitHub but branches: no issue, no pull request, no bless.
