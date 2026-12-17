---
id: MSG1.3
title: Wiring loader
group: MSG1
serves: [Q17.c, Q11.c]
in: [MSG1.1]
where: [se/internal/msg/wiring.go]
---
# MSG1.3 Wiring loader

## What the package does

It reads the ports of each instance (`ports.yaml`), the wiring (`wiring.yaml`) and the standard names
(`contracts.json`). It binds each port to its names. It refuses bad wiring at the start: an unbound port, a type
mismatch, two writers or two responders on one name, and the other wiring checks of `contracts63.py` (MSG1 D1).
The hub (HUB1.2) uses the result to know which instance writes or answers each name.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| C1 | `LoadWiring(ports, wiring []byte, names Names)` is pure: it takes the bytes and gives a `*Wiring` or an error. `ParseNames(contractsJSON)` gives the names. | No file system and no package state (`TestNoGlobalState`). HUB1.2 decides where the three files come from. | Reading the files inside the loader: it would fix their place in the installation now. |
| C2 | Port the wiring checks of `contracts63.py`: bad port spec, instance without ports, wire on no such port or name, port direction against name kind, ask type, answer type, an out port on a list, unbound port, not one writer or responder. | The card names these checks. The Python script checks the files at chapter 6; the loader checks them again at each start. | Only the three checks of the card: the others are cheap and a wrong wiring file fails the same way. |
| C3 | Keep quackitect's shape: collect every fault, then refuse once with all of them (`WiringRefused`, a list of `Fault`). | A person fixes the file in one pass, not one fault per start. | Stop at the first fault: slow to fix. |
| C4 | Each `Fault` has a kind, the place (`<instance>.<port>` or a name) and cause, expectation and remedy, as `msg.Refusal`. | Q5: every refusal names cause, expectation and remedy. A test can check the kind, not the words. | Text only: tests would match on words. |
| C5 | A type of a port or a name must be one that `msg.Version` knows (not 0). | The hub can only carry types of `msg`. A typo in `ports.yaml` is refused at start. | Trust `contracts.json`: a type with no Go record would fail only at the first message. |
| C6 | Only the instances in `wiring.instances` load. The ports of other instances are ignored; a wire on one is refused. | Q17.c: removing a component from the list makes each name it alone wrote have no writer, and the start refuses that. | Load every instance of `ports.yaml`: a removed component could not be modelled. |
| C7 | A duplicate key in a YAML mapping is refused (yaml.v3 does this). | `contracts63.py` refuses a wire bound twice; YAML would keep the last one. | None. |
| C8 | Not ported: the `relies` check, the built-in value check, examples, stories, I/O and proofs. | They check the contracts, not the wiring. The `relies` check needs the examples; the kit (MSG1.2 B5) does it per element. | Port the whole script: most of it generates `contracts.md`. |
| C9 | A name with no reader or caller is not refused. | `contracts63.py` only warns. | Refuse it: a new name would need a reader before it can start. |

## Ports and message types

No ports of its own. It uses the 15 types of `msg` through `msg.Types()` and `msg.Version()`, and the 16 instances
of `ports.yaml` and `wiring.yaml`.

## Tests

- W1 `TestRealWiringLoads`: the files of chapter 6 load with no fault; each name has its one writer or responder.
- W2 `TestUnboundPortRefused`: a port with no wire is refused as `Unbound`.
- W3 `TestTypeMismatchRefused`: a port type, an answer type and a direction that differ from the name are each
  refused as `Mismatch`.
- W4 `TestTwoWritersRefused`: two writers on a value and two responders on a request are each refused as
  `NotOneLead`.
- W5 `TestRemovedComponentRefused`: an instance removed from the list leaves its names with no writer (Q17.c).
- W6 `TestUnknownPortNameOrType`: a wire on no such port, a wire to no such name, a wire on an instance not loaded
  and a port type that `msg` does not know are refused.
- W7 `TestWireTwiceRefused`: a wire key twice in `wiring.yaml` is refused.
- W8 `TestAllFaultsAtOnce`: three faults give one refusal with three faults, each with cause, expectation and
  remedy.
- W9 `TestOutPortWritesOneName`: an out port bound to a list is refused.
- W10 `TestBindingLookup`: `Names` of a port, `Lead` and `Followers` of a name give the bindings.

## Red

The tests ran first against a stub with the API only (no binding, no fault). Each failed for the right reason:

- W1 `TestRealWiringLoads`: `0 names, want 20 values and 37 requests`; `0 instances, want 16`.
- W2 `TestUnboundPortRefused`: `want a fault "unbound port" at work.findings, got []`.
- W3 `TestTypeMismatchRefused`: `want a fault "type mismatch" at work.findings, got []` (also at `checks.guard`,
  `process.guard`, and the direction case).
- W4 `TestTwoWritersRefused`: `want a fault "not one writer or responder" at findings/checks, got []` (and at
  `guard/check`).
- W5 `TestRemovedComponentRefused`: `want a fault "not one writer or responder" at findings/checks, got []`.
- W6 `TestUnknownPortNameOrType`: `want a fault "no such port, name or instance" at work.nothing, got []` (and the
  five other cases).
- W7 `TestWireTwiceRefused`: `a wire bound twice is not refused by its key: <nil>`.
- W8 `TestAllFaultsAtOnce`: `error <nil> is not a *WiringRefused`.
- W9 `TestOutPortWritesOneName`: `want a fault "type mismatch" at checks.findings, got []`.
- W10 `TestBindingLookup`: `work.findings is bound to []`.

After the first build, W8 failed once: `4 faults, want 3`. A responder with a wrong answer type was dropped, so its
name also got "no responder". The fix keeps a binding after a type fault, as `contracts63.py` does.

## Design output

**Built.** `se/internal/msg/wiring.go` and `se/internal/msg/wiring_test.go` (W1 to W10, plus
`TestTinyWiringLoads`).

- `ParseNames(contractsJSON) (Names, error)`: the 20 values and 37 requests of `contracts.json`.
- `LoadWiring(portsYAML, wiringYAML, names) (*Wiring, error)`: binds and checks. On a fault it gives
  `*WiringRefused`, a list of `Fault` (kind, place, and `msg.Refusal` with cause, expectation and remedy).
- `Wiring`: `Instances`, `Port`, `NamesOf`, `Lead` (the one writer or responder of a name) and `Followers` (its
  readers or callers, in file order).
- Fault kinds: `Unbound`, `Mismatch` (type, answer type, direction, out port on a list), `NotOneLead` (two writers,
  two responders, or none while a reader or caller needs one), `NoSuch` (port, name, instance), `BadPort` (bad spec,
  a type that `msg.Version` does not know, `relies` on a port that is not a reader).
- `gofmt`, `go vet ./...` and `go test ./...` in `se/` pass, the old tests included.

**Differences from the design input.** None in the decisions. One detail: a binding with a type fault still counts
for its name (see Red). The package `msg` now imports `gopkg.in/yaml.v3`, which `go.mod` already holds for the kit.

**Findings for later packages.**

- HUB1.2: call `ParseNames` and `LoadWiring` at the start and refuse to start on an error. `Lead(name)` gives the
  one responder of a request; `Followers(name)` gives the readers to deliver a value to. The loader does not know
  subjects (`se.<workspace>.<name>`, D5); the hub maps a name to its subject.
- HUB1.2 or IN1: the three files live in `ch6/i2/contracts/`, outside the Go module. The se binary needs them
  embedded or installed. W1 reads them from the chapter 6 folder by a relative path, as the tests of MSG1.1 do.
- A reader of a name that has no writer is refused (Q17.c). The quackitect model gives such a reader its built-in
  value, marked "not provided". That is a run-time state of the hub (a writer that has not written yet), not a
  missing writer in the wiring; HUB1.2 owns it.
- `wiring.yaml` reaches each port of the 16 instances; Undo and the call listener have no ports and no wires
  (DEC-U32). No change is needed for them.

## Open

1. **A name with no reader or caller.** `contracts63.py` only warns. The loader accepts it and does not warn,
   because it has no log port. Question for the person: should the start refuse it, or log it once HUB1.2 and
   LOG1.1 exist?
2. **The `relies` check at the start.** Not ported (C8): it needs the examples, and the kit does it per element.
   Question for the person: is a per-element check enough, or must the start also refuse an unmet `relies`?
