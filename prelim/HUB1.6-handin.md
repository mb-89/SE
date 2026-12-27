# HUB1.6 Modules as micro services: draft of the Implementation chapter

Provisional. The card (#2651) still waits for #2757, so this text is not handed in.
The work is on the branch `provisional/HUB1.6-next`, made from main 4205a597e.

## Implementation

**What the person gets.** A new command, `se services`, shows what runs behind SE in a project.
It lists each module, the requests it answers, how often each was asked, how long an answer took and how many were refused.
It is for the moment when SE is slow or does not answer.
The agent has the same list as a tool, and the chat has it as `/se:services`.
No line of the design names this command or its request `hub/services`. Whether it stays is your choice (OP3).

```
11 modules of SE 7.4.0 answer 23 requests, since the hub started:
items
  items/ids          1 ask, 27ms
vc
  ids/take           1 ask, 30ms
  vc/read            2 asks, 3ms on average, 1 refused
```

**What is safer.** Only the hub's own modules can answer a request. A program that joins a project as a client can neither answer nor overhear one.
The server itself refuses it, and the program gets a clear refusal (`hub-081`).

**What it costs.** `se services` takes about 0.3 seconds, because it waits up to 200 ms for modules that do not answer.
Three modules of the plan have nothing that answers yet: `agent`, `benchmark` and `programs`. So the wait is always the full 200 ms today.
No other command waits for this. A module that starts sends no lookup; it waits for one round trip to the server.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| M1 | Does a real session reach the new part, not only a test? | yes | | `se services` of a program built from the branch, in a new project with its own hub, printed the list above (shortened). In a project made with `se new` it lists 12 modules and 26 requests. |

### The design's decisions, one by one

| Decision | State | Where, or what is missing |
| --- | --- | --- |
| M1 one service per module, one endpoint per request | met | `services.go`. Micro allows no `/` in the name of an endpoint, so it is `ids-take`. The standard name is in its metadata. |
| M2 subject and queue group `se` | met | The subject is unchanged. |
| M3 protocol, instance and version | met in part | The protocol is the hash of the compiled catalog, as `contracts.json` is gone. A module program of its own tells no hash (DV3). |
| M4 no `$SRV.INFO` lookup before `Answer` | met | The bus refuses a second `Answer` in one process from its own list (S2, S9). |
| M5 other contracts are refused | met | `Bus.Services()` gives `hub-082`, and `se services` shows it. |
| M6 counts and times | met, with DV1 | `Bus.Stats()` reads `$SRV.STATS`; the numbers are SE's own. |
| M7 the error header at a refusal | met | Shown on the real server. |
| M8 `AddService` and `Services` on three transports | met | The real, the fake and the static one pass the same suite. |
| M9 the plan's count, at most 200 ms | met, with a limit | The bus waits for the names of the plan's modules, not only for their number. The plan does not say which modules start (OP1). |
| M10 only the hub's user hears request names | met | `auth.Check` denies `se.*.>` to each client of a workspace. |
| M11 the server's refusal reaches `Answer` | met | One flush after the subscribe, then the server's word is read. |

### Choices

| ID | Choice | Instead of | Why |
| --- | --- | --- | --- |
| CH1 | Write M5, M9 and M11 as the design says. | Copy the trial build, which left M5 out and solved M9 and M11 without the server. | The design is blessed. |
| CH2 | Bring the command `se services` over from the trial, until the person decides (OP3). | Functions that only tests call. | The outcome says that an agent can ask. |
| CH3 | Keep the connection's own error handler. | The handler of micro. | Micro stops a whole module when a slow answer loses one message. |
| CH4 | Flush before a module program starts. | The start without it. | A module that starts fast said its hello before the server knew who hears it. |
| CH5 | Leave the fix of the log's double line out. | Bring it over from 4cd285cbe. | It is no part of this card, and main does not have the fault: `jsStream.Append` differs there. |
| CH6 | Take nothing of HUB1.8. | Join the whole trial branch. | The card stands without it. |

### Deviations

| ID | Deviation | Why |
| --- | --- | --- |
| DV1 | SE counts the asks itself and gives the counts to micro as data (M6 rejected own timers). | An ask between two parts of the hub never passes the server, so the server's counts miss it. |
| DV2 | A request whose module stopped stays in the list, marked "nobody answers it now". | Micro cannot take one endpoint away. An ask gets the usual "no responder". |
| DV3 | A module program of its own is listed with no protocol, so M5 does not check it. | Its hello names a protocol number, not the hash. No such program with requests is installed today. |
| DV4 | `se services` is a new command and `hub/services` a new request. No line of the design names either. | See CH2. The person decides in OP3. |
| DV5 | One statement of `TestACommandOutlastsItsHub` is gone: that a client's own responder outlasts the hub. | M10 forbids such a responder. See "Tests that changed". |

### Tests

| Test of the design | Shown by |
| --- | --- |
| S1 a second responder in another process is refused | `servicesSuite`, case S1, on a bare connection. `TestACommandAnswersNothingFake` and `TestACommandAnswersNothingReal`, on the connection that commands have. |
| S2 a second responder in one process is refused | `servicesSuite`, case S2 |
| S3 a stopped responder frees the name | `servicesSuite`, case S3 with S4 |
| S4 stats show each request | `servicesSuite`, case S3 with S4 |
| S5 the handshake refuses other contracts | `servicesSuite`, case S5 |
| S6 services list each endpoint | `servicesSuite`, case S6 with S7 |
| S7 workspaces do not see each other's services | `servicesSuite`, case S6 with S7. The static router has one workspace, so it shows only S6. |
| S8 `Services` waits for the plan, not for silence | `servicesSuite`, case S8, on the fake clock and on the real one |
| S9 `Answer` sends nothing | `servicesSuite`, case S2, and `TestRealAnswerSendsNothing` on the real server |

`servicesSuite` is in `se/internal/hub/services_test.go`. `TestServicesFake`, `TestServicesStatic` and `TestServicesReal` run it.

`TestACommandAnswersNothing...` fails without the rule. With M10 switched off in the fake and in the server, both runs failed.

**What ran**, all with `se test` and named tests or folders.

On the state of now, after the repair of the tests:

- `se/internal/hub` with `SE_REAL=1`: 137 passed. The static router has no hub to stop, so one case does not run there.
- `app` and `testsel` with `SE_REAL=1`: 223 passed.
- `TestOffersAnswer`, `TestRealOffersAnswer` and `TestEveryPartIsReached` of `se/cmd/se`: passed.

On the state before that repair. It changed no code of the program, and none of the test kit:

- The real daemon of `se/cmd/se`, `se-hook` and `se-hub` with `SE_REAL=1`: 39 passed, 6 not run (see below).
- `land` and the findings test of `checks`: passed.
- `msg/contract`, `resolve`, `errid` and `tests/contracts`: all passed.
- `items`, `work`, `testkit`, `cli`, `agent`, `mcp`, `log` and `learn`: all passed.
- `sedoc`, `settings`, `io/clock`, `replay` and `memory_test.go`: all passed.
  Most of the last two lines ran on the first of the two code commits. The second one changes only tests, the test kit and one number.
- `fakehub`, `help`, `sedoc` and `settings` with the hub off (`SE_HUB_OFF=1`): 154 passed.

Two tests failed in the first runs, `TestAHookRowReadsTheSameOnALargeProject` and `TestEveryPartIsReached`. Both are repaired and pass.

**What did not run:**

- The whole selection of `se test`. By a count of the packages it would take about 2,416 of 2,463 tests.
- The six tests that need the program `claude`. It was off the PATH, so no paid session could start.
- The other tests with `SE_REAL=1` outside the folders and files named above.
- The tests that need valgrind, the time measurements of the overhaul, and Windows.
- A measurement of how long an `Answer` takes. The guard refused a `go test` by hand, and nothing replaced it.
- CI.

**Tests that changed.** No test was deleted or skipped. DV5 names the one statement that is gone.
M10 lets no client answer a request. So each test that answers one now does it on the hub's own bus (`Fake.Own`, `ownBus`).

| Test or helper | What changed | Why |
| --- | --- | --- |
| `hub/route_test.go`, `busSuite` | Seven cases stay on a command's bus. The seven others open the hub's own bus (`openOwn`). | The seven others answer requests. |
| `hub/route_test.go`, `TestReceiverRefusesABadMessage` and `TestTheModuleHostWaitsAsTheContractSays` | They open the hub's own bus. | They answer requests. |
| `hub/route_test.go`, `silent` and `spyConn` | They follow the new functions of `Conn`. | M8 replaces `Conn.Answer` by `AddService` and adds `Services`. |
| `hub/contract_test.go`, one responder of two processes | It calls `AddService`. | M8. |
| `hub/forward_test.go`, `newHostRig` | It opens the hub's own bus. | The module host answers through it. |
| `hub/last_test.go`, `TestACommandOutlastsItsHub` | A part of the next hub answers, not the command. | M10. See DV5. |
| `hub/last_test.go`, `TestAnOwnAnswerOutlastsTheHub` | It says the same as before, of a part of the hub. | Only such a part answers. |
| `hub/last_test.go`, `TestAnAskThatWasCutIsNotAskedTwice` and `TestAnAskWaitsForAResponderThatStarts` | The other side is a part of the hub. The caller stays a command. | The other side answers. |
| `app`: `fakeHub`, `busOf`, `hubWorld` | The command has a command's bus. The parts of the daemon have the hub's own. | A command that answers by itself is refused. |
| `app/hookinputs_test.go`, `app/next_test.go` | The parts of the daemon take `busOf`. | They answer. |
| `app/requests_test.go`, `hostedAnswers` | It also answers `hub/services`. | The command `se services` sends it. |
| `testsel`: `goWorld` | As in `app`. `TestTheHookAfterAnEditKeepsTheGoList` answers for the index on `busOf`. | As in `app`. |
| `checks/findings_kv_test.go`, `tests/memory_test.go` | The daemon's bus is the hub's own. | It answers. |
| `items/index_test.go`, `work/module_test.go`, `testkit/fakehub` | The one bus is the hub's own. | The module under test answers on it. |
| `land/dev_test.go`, `testsel/traced_test.go` | They open the hub with `fakehub.Open`. | One helper opens a command's bus. |
| `msg/contract/contract_test.go` | 69 names, not 68. | `hub/services` is new. |
| The recorded lists of names, commands, wiring and contract cases | The new entries: a name, a command, three ports and their cases. | `hub/services` and `se services` are new. |
| `cmd/se/testdata/unreached.yaml` | The number for this card goes down by two. | Two functions more have a caller. |

No command was found that answers a request by itself.
In the tests of single modules (`testkit/fakehub`, `items`, `work`) the module still has the rights of the hub. There a command that answers would not be noticed.

### Open points

| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
| --- | --- | --- | --- | --- | --- | --- |
| OP1 | The wait of `se services` is always the full 200 ms. | The plan names three modules, and nothing answers for them yet. | nothing now | Their cards build the answers (AB2.1, AB3.2, LN1.6, BM1.3, CK5.2). | Leave it. The wait gets shorter by itself once they are built. | |
| OP2 | `internal/module.Main` still has no caller, and `unreached.yaml` names this card for it. | The design of this card does not use it. | a card | Another card starts module programs. | Move the entry to MOD2 (#2863). | |
| OP3 | `se services` and its request `hub/services` stand in no line of the design. | The design gives only the functions `Bus.Services()` and `Bus.Stats()`. Without the command, only tests call them today. | decision | A new command is a promise to each user, and you did not bless it. | Keep it: the outcome says that an agent can ask. Or take it out, and leave the functions to the status band. | |

Bottom line: the card is built as designed on today's main, and a person notices one thing: the new command `se services`.
