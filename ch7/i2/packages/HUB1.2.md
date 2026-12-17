---
id: HUB1.2
title: Values and requests
group: HUB1
serves: [Q11.c, Q14]
in: [HUB1.1, MSG1.3]
where: [se/internal/hub/route.go]
---
# HUB1.2 Values and requests

## What the package does

It builds the message port of HUB1 D4 on the `Conn` of HUB1.1. An element instance gets a port by its name in
`wiring.yaml`. Through the port it writes and reads values, and answers and calls requests, by standard name. A
reader gets the value's default, marked "not provided", while no writer answers. A request reaches the one
responder that the wiring names. The hub stamps each message with its time and source. The package also gives the
fake hub of `contracts.md` that every element suite uses with the kit.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| R1 | Subject of a name: `se.<workspace>.<name>`, with `/` turned into `.` (MSG1 D5). A value read asks `se.<workspace>.<name>.read`. A name has two parts, so the read subject cannot meet another name. | D5 and the MSG1.1 finding. One subject per name keeps callers free of producer names. | A subject per element: callers would name producers. |
| R2 | A value lives in its writer. The writer's port keeps the last write, publishes each write on the subject, and answers reads. A read with no responder gives the default of `contracts.json`, marked not provided (`Provided: false`). | quackitect's model: "a reader gets the built-in value, marked not provided, while no writer answers". No JetStream (HUB1.1 H7). | JetStream key-value: more start-up time (HUB1 open point 1). |
| R3 | The default comes from `values.<name>.default`: `{}` gives no message, `{unknown: true}` gives `Unknown`, a literal message is decoded, a `{fixture: …}` names a fixture. The bus resolves a fixture with an optional resolver; the fake hub resolves it with `kit.Load`. | The kit holds the fixtures; production code must not import a test kit. | Embed the kit's fixtures in the binary: the default fixtures do not exist yet, and the owning elements compute them. |
| R4 | A port checks the wiring at each call: only the one writer writes, only readers read, only the one responder answers, only callers call. A breach is a `*msg.Refusal`. | "A request reaches its one responder" (the card). The wiring loader proves one lead per name; the port keeps an element to its own ports. | Trust each element: a stray responder would split the requests. |
| R5 | The stamp: `source` is the instance; `at` is the clock's time in UTC, RFC 3339 with milliseconds. A `settings` message gets no `source` (MSG1.1 open 1). | Q14: one clock for the log. The hub sets the stamp, so no element can forget it. | Each element stamps its messages. |
| R6 | A request ask and its answer go as JSON bodies; the reply is `#Reply`: `{"answer": …}` or `{"refused": …}`. A responder's `*msg.Refusal` reaches the caller as it is; any other error becomes a refusal with cause, expectation and remedy. | Q5 for every refusal. `#Reply` is the contract's form. | A NATS error header: the body would not stand alone. |
| R7 | A message that a port receives is read strictly with `msg.DecodeInto` of the name's type. A newer version, an unknown field or the wrong type is refused before the element sees it. | MSG1 G2; the MSG1.1 finding "decode the head first". | Pass raw bytes to the element. |
| R8 | No NATS headers and no chunks. `type` and `v` stay in the body (MSG1.1 A3). The hub allows 8 MB per message; a larger body is refused with Q5. | SP1: the headers are optional; the decode of the head is cheap. No message type comes near 8 MB. | Chunks now: no message needs them; they cost a protocol and its tests. |
| R9 | The three wiring files are copied into `se/internal/hub/contracts/` and embedded. A test keeps them byte-equal to `ch6/i2/contracts/`. | The binary needs them; the Go module cannot embed a file outside it. | Install the files beside the binary: one more thing to install and to lose. |
| R10 | `Open` loads the embedded wiring first and refuses to start on its error (MSG1.3 finding). Then it starts or joins the hub. | A bad wiring must stop the start, not the first message. | Load the wiring lazily per name. |
| R11 | The port interface (`sio.Hub`, `sio.HubPort`, `sio.Value`) lives in `internal/io`, as the other door contracts do. `sio.IO` gets a field `Hub`. `main` gives a lazy hub that connects at the first `Port` call; `app.Run` closes it at the end. | No element uses the hub yet; a hub start for `se --list` would cost a spawn. `hub` imports `io`, so `io` cannot import `hub`. | A connect in every `se` call: a cost with no user yet. |
| R12 | The workspace of a project is its top folder's base name (letters, digits, `-`, `_` only) and 8 hex digits of the SHA-256 of its full path. | A subject part cannot hold a dot or a space. Two projects with one folder name stay apart. | The folder name alone: two clones would share one account. |
| R13 | The fake hub of `contracts.md` is the package `se/internal/hub/fakehub`. It runs the real bus on HUB1.1's fake machine, with the real wiring. | One package for every element suite. It uses the kit for fixtures and its `T`. | The fake hub in the kit: the kit would import the hub. |

## Ports and message types

- Uses `Conn` (HUB1.1), `msg.Wiring` and `msg.Names` (MSG1.3), all 15 types of `msg` (MSG1.1), `sio.Clock`.
- Gives `sio.Hub` and `sio.HubPort`: `Write`, `Read`, `Watch`, `Call`, `Answer`.
- No message type of its own. The read reply is `#Reply` with a list of messages.

## Tests

The suite runs on the fake machine always and on the real machine with `SE_REAL=1`, as in HUB1.1.

- B1 `a value reads its default before the first write` (the card): each default kind (empty, unknown, literal,
  fixture), not provided.
- B2 `a reader reads the last write`, provided, with the writer's stamp.
- B3 `a watcher gets each write`.
- B4 `a request reaches its one responder` (the card): the responder runs once; a second instance cannot answer.
- B5 `a call with no responder is refused` with Q5.
- B6 `a responder's refusal reaches the caller`; a plain error becomes a Q5 refusal.
- B7 `a newer ask is refused` before the responder runs.
- B8 `each message is stamped` with source and time; settings carry no source.
- B9 `the wrong type is refused`: write, ask and answer.
- B10 `a port keeps to its wiring`: a non-writer write, a non-reader read, a non-caller call.

In memory only:

- B11 `TestSubject` and `TestWorkspace`.
- B12 `TestEmbeddedContractsEqual`.
- B13 `TestOpenRefusesBadWiring`: no hub spawns.
- B14 `TestLazyHub`: no connect before the first `Port`; `Close` closes it. `app.Run` closes the hub.

Fake hub (`fakehub`), each against a fake `T`:

- F1 a reader gets the default, not provided; F2 a given value is read.
- F3 scripted calls are answered in order; F4 a call not in the script fails and is refused; F5 a call out of order
  fails; F6 a scripted call that never happens fails `Done`.
- F7 `log/append` is answered for every caller; a listed `log/append` must happen.
- F8 `Ask` drives the instance as a responder.
- F9 `ScriptJSON` reads the `calls` of `contracts.json`.

## Red

The tests ran first against stubs: every function of `route.go` returned "not built", and the fake hub gave a port
whose calls all returned "not built". Each test failed as below.

- B1 to B10 (`TestBusFake/...`): `route_test.go: Open: not built`, from each case's first `Open`. This is one
  line for ten cases, as in HUB1.1. The mutation checks below show that each case fails for its own reason.
- B11 `TestSubject`: `Subject("w1", "findings/checks") = "", not built; want "se.w1.findings.checks"`.
  `TestWorkspace`: `two projects of one folder name share the workspace ""`.
- B12 `TestEmbeddedContractsEqual` passed in red: the files were copied in before the test ran. A changed copy
  makes it fail (checked by hand once with one byte changed).
- B13 `TestOpenRefusesBadWiring`: `Open with an unbound port: not built; want a *msg.WiringRefused`.
- B14 `TestLazyHub`: `Port(agent): not built`. `TestRunClosesTheHub` (app), with the change to `app.Run` held
  back: `se [--list]: 0 closes and 0 ports, want 1 close and no port` (and one line per command form).
- F1, F2: `the fake hub failed a right element: work/state: {…} not built`.
- F3: `vc/write: [] not built`, `the calls made: []`.
- F4, F5, F5b `TestAskDiffersFails`, F6: `the fake hub passed a wrong element`.
- F7: `an unscripted log/append: [] not built` and `the fake hub passed a wrong element`.
- F8: `Answer: not built`. F9: `the fake hub opens the port of another instance`, `notes/artifact: [] not built`.

After the first build, B6 failed once for a fault of the test: its plain error was set off by the actor "robot",
which the caller's own check refuses first. The test now sets it off by the tool.

A mutation check after green, one at a time:

- With the lead check of the port off, B4 and B10 fail.
- With the default off (every read before a write gives nothing), B1 and F1 fail.
- With no `source` in the stamp, B2, B4, B8 and F2 fail.

## Design output

**Built.**

- `se/internal/hub/route.go`: `Subject`, `Workspace`, `Contracts` and `Embedded`, `Bus` (`Open`, `OpenSE`, `NewBus`,
  `Port`, `Wiring`, `Workspace`, `Close`), the port (`Write`, `Read`, `Watch`, `Call`, `Answer`), and `Lazy`.
- `se/internal/hub/contracts/`: `contracts.json`, `ports.yaml`, `wiring.yaml`, copied from `ch6/i2/contracts/` and
  embedded (R9).
- `se/internal/hub/fakehub/`: the fake hub of `contracts.md` (R13).
- `se/internal/io/io.go`: `Hub`, `HubPort` and `Value`, and the field `IO.Hub`.
- `se/cmd/se/main.go`: `IO.Hub` is a lazy hub that calls `hub.OpenSE` with the real machine at the first port.
- `se/internal/app/app.go`: `Run` closes the hub when the command ends.
- HUB1.1 code: `Conn.Request` gives `hub.ErrNoResponders` on both machines when no one answers.
- Tests: `route_test.go` (B1 to B14, and `TestOpenSE`), `fakehub_test.go` (F1 to F9), `app/hub_test.go`.

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass, the old tests included. `SE_REAL=1 go test -race
./internal/hub/...` passes; the bus suite runs on the real NATS hub too. `GOOS=windows go build ./...` passes.

**Differences from the design input.**

- `Call` and `Answer` carry a list of messages, not one. Some answers are lists: `log/read` answers with log lines
  (contracts.json, example "/se:retro"). One message goes on the wire as one object; none or more as a list.
- HUB1 D4 names `Publish`, `Subscribe` and `Request`. The port has `Write`, `Read`, `Watch`, `Call` and `Answer`,
  because a value and a request have different rules (default, one writer, one responder).
- HUB1 D5 (every message to the Log element) is not built. The Log element does not exist yet (LOG1.1).
- `OpenSE` and `WorkspaceEnv` came in during the build, with `TestOpenSE`. A program that se starts joins with its
  token; it also needs the workspace name, because the subjects carry it and a worker may run in another folder.
- `Lazy` (R11): no element opens a port yet, so `se` connects to no hub today. The wiring is checked at the first
  port, not at each `se` call. The embedded wiring cannot change after the build, and B12 and `TestOpenSE` load
  it in every test run.

**Findings for later packages.**

- A value lives as long as its writer's process. A short `se` call that writes a value and ends leaves its readers
  with the default again. An element that must keep a value between calls needs a long-lived writer (the daemon) or
  JetStream key-value (HUB1 open point 1).
- `Watch` drops a write that this build cannot read (a newer version). The reader is not told. A later package
  that needs the refusal should give `Watch` an error callback.
- The default fixtures (`settings/all-defaults-from-manifests.yaml`, `item/manifests-built-into-se.yaml`,
  `item/install-record-of-the-running-binary.yaml`, `step/every-gate-not-ready.yaml`) are not in the kit. The fake
  hub fails a reader's default test of these values until the owning package records the fixture. In the binary,
  `Value.Fixture` names the fixture and `Messages` stay empty: the reader must know that default itself.
- `Write`, `Call` and `Answer` stamp the caller's messages in place (`msg.Encode` does).
- The process that starts a program must set `SE_WORKSPACE_TOKEN` and `SE_WORKSPACE` (AGB, PR1).
- `sio.IO.At` builds a new lazy hub per folder; `Run` closes only its own. A hook that opens a port through
  `x.At(dir)` leaves that connection to the end of the process.
- Q11.c has no contract tests of its own for HUB1.2: `verification.md` "Per package" has no HUB1.2 row. The card's
  two tests are B1 and B4. AT1.4 can drive the fake hub from the examples of `contracts.json` (`ScriptJSON`).

### Usage of the fake hub

Import `se/internal/hub/fakehub` and `se/internal/msg/kit`. The fake hub runs the real bus in memory with the real
wiring, so an element can only use the names its ports are bound to.

- `h := fakehub.New(t, "checks")` gives a fake hub for the instance `checks`. Give the element `h.Port()`, or put
  `h.Hub()` in its `sio.IO` as `Hub`; that hub opens only the port of `checks`.
- Given values: `h.Given("settings/effective", "settings/a-session-setting.yaml")` writes the fixture as the value's
  writer would. `h.GivenMessages(name, ms...)` takes messages.
- The default: give nothing. `Read` gives the default of `contracts.json` with `Provided: false`; `Unknown` marks
  the default "?"; a fixture default loads from the kit.
- Scripted calls: `h.Script(fakehub.Call{Name: "vc/write", Reply: reply})`, where `reply` is the JSON `{"answer": {…}}`, or
  `h.ScriptJSON(callsOfTheExample)`. The calls must happen in that order. A call that is not due fails the test and
  gets a refusal. `Call.Ask`, when set, must be held by the sent ask (field by field; `at` and `source` not
  compared). `h.Made()` gives the calls made.
- `log/append` is answered for every caller with no script. A scripted `log/append` must happen, at any place.
- A responder under test: start it on `h.Port().Answer(name, fn)`, then `h.Ask(name, ask)` calls it as one of the
  name's callers. Check the answer with `kit.Sends`.
- A writer under test: let it write on `h.Port()`, then `h.Read(name)` reads the value as one of its readers.
- End each test with `h.Done()`: it fails for each scripted call that did not happen.
- The stamps use `h.Clock()`, a fake clock at a fixed time.

## Open

1. **Chunks and headers (R8).** The integrator's note says to write the headers, stamps and chunking of
   quackitect's spec. Stamps are built. Headers and chunks are not: the body stands alone (MSG1.1 A3), and the hub
   allows 8 MB per message, which no message type nears. A larger message is refused with Q5. Question for the
   person: are chunks needed for a known message, or can they wait for one?
2. **Values die with their writer (R2).** Provisional decision: no JetStream, as HUB1.1 H7. Question: which values
   must outlive a short `se` call, and does the daemon or JetStream keep them?
3. **Wiring checked at the first port, not at each start (R11).** The card's finding says "refuse to start on
   LoadWiring's error". The refusal happens in `Open`, before any connection; the lazy hub makes that the first
   port. Question: must every `se` call load the wiring (about 150 KB of JSON) even when it uses no hub?
4. **The workspace name (R12)** is the folder name and a hash of the path. A project moved to another folder gets a
   new workspace and a new token. Question: should the workspace come from the project's identity in `se.toml`?
5. **The embedded copy (R9).** A change to `ch6/i2/contracts/` needs a copy into `se/internal/hub/contracts/`;
   `TestEmbeddedContractsEqual` fails until then. Question: should `contracts63.py` write the copy?
6. **No HUB1.2 row in `verification.md` "Per package".** The card's Q11.c names HUB1.2, but no generated contract
   test is listed for it. Not changed here (chapter 6 rule).
