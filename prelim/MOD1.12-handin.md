# MOD1.12 Hook door as a module: where the provisional build stands

Provisional, and paused by the integrator on 2026-12-27 for other work. The card is mb-89/SE#2760. This is not a hand-in: no test ran in this session, and one fault is open (F1).

- Branch: `provisional/MOD1.12-next`, made from a96a75762 (the trial build). It holds main 4205a59.
- This session added this file only. The code is that of a96a75762.
- #2757 (MOD1.9) is still open, in wait-output. Its branch `work/MOD1.9` (f6ca4f3a) has the same files as main, so its merge changes nothing here.

## Is the design still right?

Yes. On main the door, the sentinel and the band are still in `daemonParts` (`se/cmd/se/main.go`), and the module host is there to take them. The other three parts of the overview are in the module host on main already.

One line of the card is old: at the hand-in, write `in: [MOD1.2, MOD1.8, MOD1.9.2]` (the find of 24 Dec on the card).

## Compared with the design

By reading the code, not by running it.

| Point | State | Where |
|---|---|---|
| Q1 one entry point | Met. `module.Part` is `func(h Host) (stop func(), err error)`. Agent's `Run` takes the commands and the socket, and gives such a part. | `se/internal/module/host.go`, `se/internal/agent/part/part.go` |
| Q1 `Refuse` in `module.Host` | Deviation. There is none: a refusal goes as `Finding`, as on main. | `se/internal/module/host.go` |
| Q2 each part in its module | Met. Agent runs the door and the band, Process the sentinel. See F1 for their order. | `se/internal/agent/part/`, `se/internal/process/part/` |
| Q3 the files leave `se/cmd/se/` | Met for `door.go`, `sentinel.go` and `band.go`. | |
| T1 a hook passes the sentinel | Test written, not run here: `TestRealAHookPassesTheSentinelWithTheCoreAsHub` (SE_REAL=1). | `se/cmd/se-hub/door_real_test.go` |
| T2 the band's beat every 5 s | Differs. The code looks once a minute (`Look`) and after each write of a value it shows; there is no beat of 5 s. That was so before the move. `TestRealTheBandLearnsOfTheHubWithNoWrite` is the nearest test; not run here. | `se/internal/agent/part/band.go` |
| T3 `se-hub` names no module | `go list -deps ./cmd/se-hub` lists no package of Agent or Process. Its test `TestCoreNamesNoModule` did not run here. | `se/cmd/se-hub/main_test.go` |

## Open

- **F1, a likely fault, not repaired.** `Run` in `se/internal/agent/part/part.go` starts the band at once, and the door opens later (`Host.Last`). Until then `socket.Port()` is 0, so the first feed of a workspace that is open already can name no door. That happens when the module host starts again. The feed then stays so until a value is written or `Look` (1 minute) is over. On main the band started after the door for this reason. Found by reading, not reproduced. Proposed repair: start the band inside `Host.Last`, after `openDoor`, with a test that the first feed names the port.
- **OP3, the four hook tests that failed.** The record of the partial design (`ch7/i2/packages/MOD1.12.md` at tag `archive/claude/happy-tesla-va0d5i-night-ps3-7`) says that three of them failed because `claude -p` ended with status 1. It gives no cause for that, and none for the fourth. The same record found a real trap: a call inside an answer waited behind its outer call, and the hook timed out. Main has the cure for it (`answerEach` for `OpCall` in `se/internal/hub/forward.go`). So the cause of OP3 is still not known.
- **Not read to the end:** the changed tests, and the restart and hand-over of the socket (`se/internal/io/localdoor/held.go`) beyond one reading.
- **Windows:** the handle of the socket goes to the module host there too. It was not tried.
- **Looks:** SE asks for a look at C14, DEC16, MSG1 and TL1, because the trial build changed the text of Q17 in `board-export/work.md`. Not done.

## Tests

- Ran: `go build ./...`, `gofmt -l .`, and `go vet ./...` for Linux and Windows. None printed a finding.
- Did not run: every test. The repository's guard refuses `go test` by hand (`tests.direct`); the way is `se test`.
- The rule of the integrator for each worker now: only `se test` (what the change touches) or named tests. No `se test --all`, no `go test ./...`, no check.yml by hand.
- With SE_REAL=1, keep `claude` off the PATH: some tests start paid sessions. Here it is `/opt/node22/bin/claude`, in the same folder as `node`.
- `TestRealTheLanguageServer` is red on Windows on main, and belongs to #3030.

## Draft of the Implementation chapter

To finish once F1 is settled and the tests have run.

**What the person gets.** Nothing new to see. The hook door, the status band and the sentinel now run in the module host and not in the hub. The build is meant to do this: when a part breaks, SE starts only the parts again, and a hook that comes in that moment waits and is still checked.

**Choices.**

- The hub holds the socket of the door and gives it to each module host it starts. Else each restart loses the hooks of that moment.
- With no module host for one second the hub closes the port. Else each tool call waits 2 seconds for nobody.
- The door opens after all parts and closes before them (`Host.Last`). Else the first hook meets no sentinel.
- The sentinel asks `cfg/get` for a look at the settings, for their owner runs in another program now.
- The hub makes a finding when a part asks as a module that does not run there. Such a refusal had hidden every finding of an edit.
- The trial measured about 1 ms more for a hook, and 6 ms more where a rule refuses. The limit is 2 seconds. Not measured again here.

**Deviations from the design.**

- `module.Host` has no `Refuse`, and gets `Last`.
- The steps moved with the sentinel, and the answers of the command line got a part of their own (module `shell`).
- The settings, `vc/read`, the log, the items and the answers of the pages and the help stay in the daemon. The code names MOD2 for `vc/read` and the items.
- T2 names a beat of 5 seconds that the code does not have.

## Next steps

1. Repair F1 with its test.
2. Run `se test`, then T1 and T2 by name with SE_REAL=1 and `claude` off the PATH.
3. Do the open looks, finish the chapter, and hand in once #2757 is closed.
