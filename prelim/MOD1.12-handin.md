# MOD1.12 Hook door as a module: draft of the Implementation chapter

Provisional. The card is mb-89/SE#2760, and it still waits for #2757. This is not a hand-in.

- Branch: `provisional/MOD1.12-next`. It holds main 4205a59.
- The design is not overtaken.
- F1 is repaired. The likely cause of OP3 is found, and it is not in this change.
- T1 and T3 pass. T2 passes only in the form that the code has: there is no beat of 5 seconds.
- Still to do: four looks that `se check` asks for, and the last test runs named below.

## Implementation

### What the person gets

Nothing new to see. SE checks each tool call as before, and the status band shows the same.

The difference shows when a part of SE breaks. SE then starts only its parts again, and not the whole hub. A tool call that comes in that moment waits, and is still checked. The band knows at once where to ask whether SE runs.

If the parts stay down, SE closes its port. A tool call then goes on at once and does not wait for nobody.

### What was built

- Agent runs the hook door and the status band. Process runs the sentinel. Each is a part of the module host.
- `se-hub` names none of them.
- `door.go`, `sentinel.go` and `band.go` left `se/cmd/se/`.

### Choices

- **The hub holds the socket of the door.** It gives the socket to each module host that it starts. Else each restart loses the hooks of that moment.
- **The port closes after one second with no module host.** Else each tool call waits 2 seconds for nobody.
- **The door opens after all parts and closes before them** (`Host.Last`). Else the first hook meets no sentinel.
- **The band starts after the door.** Its first feed then names the port of the door (F1 below).
- **The sentinel asks `cfg/get` for a look at the settings.** Their owner runs in another program now.
- **The hub makes a finding when a part asks as a module that does not run there.** Such a refusal had hidden every finding of an edit.

The trial build measured about 1 ms more for a hook, and 6 ms more where a rule refuses. The limit is 2 seconds. This was not measured again.

### Deviations from the design

- **Q1:** `module.Host` has no `Refuse`. A refusal goes as `Finding`, as on main. `module.Host` has a new `Last`.
- **T2:** the design names a beat of 5 seconds. The code never had it, also not on main. The band looks after each write of a value it shows, and once a minute.
- **More moved than the three parts.** The steps moved with the sentinel. The answers of the command line got a part of their own (module `shell`).
- **Some parts stay in the daemon:** the settings, `vc/read`, the log, the items, and the answers of the pages and the help. The code names MOD2 for `vc/read` and the items.
- **The front matter:** at the hand-in, write `in: [MOD1.2, MOD1.8, MOD1.9.2]`. This is the find of 24 Dec on the card.

### F1: the first feed named no door

It was a fault, and it is repaired in 88d6ac4c.

- **Fault:** the band started before the door opened. After a restart of the module host, a project is open already. Its first feed then named no door, until a value was written or a minute was over.
- **Shown in the built program:** a throw-away test ended the module host twice. Both first feeds had no door. The second still had none 3 seconds later.
- **Repair:** the band starts in `Host.Last`, after the door. On main the order was the same.
- **Test:** `TestTheFirstFeedNamesTheDoor` in `se/internal/agent/part/part_test.go`. It failed before the repair ("names the door 0") and passes now. The built program named the door in both first feeds after the repair.

### OP3: the four hook tests that failed

This change did not cause three of them, as far as the evidence goes. The fourth is a likely match, not a proof. The old logs are gone, and the old record does not name the four tests.

- **Three tests** failed because `claude -p` ended with status 1. Exactly three hook tests call it: `TestRealSentinelOnTheLivePath`, `TestRealHubDown` and `TestRealClaudeAcceptsHooks`.
- **Two of these three start no hub.** So the move of the parts cannot make them fail.
- **All three pass now on the same old commit** (7cc0cec3). So the code was not the cause. The `claude` program or its account at that time is the likely one.
- **The fourth is probably `TestRealCallCost`.** It fails on the old commit where the user's Claude folder holds SE's plugin. The session start then says nothing, and the test wants a notice.
- **With an empty Claude folder it passes on the old commit.** Main has the cure already: the test uses a folder of its own (in main since 9ad5dba4).
- **The night merge** changed no code of the hub, the module host or the door.

For D3 of the design: the trap is the machine of the test, not the move.

### The tests of the design

| Test | Shown by | Result |
|---|---|---|
| T1 a hook passes the sentinel | `TestRealAHookPassesTheSentinelWithTheCoreAsHub`, `TestRealCallCost` | pass |
| T2 the band's beat | `TestRealTheBandLearnsOfTheHubWithNoWrite`, `TestBandPartLooksWhenAValueIsWritten`, `TestTheFirstFeedNamesTheDoor` | pass, with no beat of 5 seconds |
| T3 `se-hub` names no module | `TestCoreNamesNoModule` | pass |

### What `se test` selected

- **The whole change against main:** 2358 of 2452 tests selected. 2127 passed, none failed, 231 did not run.
- **How:** `se test` takes what changed since the last commit. So it ran in a copy with the branch on main, not committed.
- **By name with SE_REAL=1, on Linux:** 31 tests passed and none failed. They are the hook tests, the door as hub, the band, the faults and restarts, the starts of programs, and the socket.

### What did not run

- **231 of the selected tests.** Most need the real modules (SE_REAL=1), or a tool that is not here, such as valgrind. Only the real tests named above ran.
- **94 tests** that the change does not touch.
- **Five hook tests on this branch need a paid session:** the three of OP3, `TestRealBandShowsTheHubDown` and `TestRealQuietSessionStillGuarded`.
- **Windows:** nothing ran there. The handle of the socket goes to the module host there too, so it needs a run.

**A break of the rule on paid sessions.** The run on the old commit had `claude` on the PATH by mistake. It started three short `claude -p` sessions. The three results of OP3 come from it. Every real run after it checked first that no `claude` is on the PATH.

### `se check`

`se check --all` gives four errors and no warning. All four are looks that wait: C14, DEC16, MSG1 and TL1 serve Q17. The trial build changed the test text of Q17 in `board-export/work.md`. Nobody has looked at them yet, and this session closed none.

## Next steps

1. Do the four looks.
2. Run the change on Windows, by the check of the pull request.
3. Correct the front matter, and hand in once #2757 is closed.
