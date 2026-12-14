---
id: MSG1.2
title: Contract kit
group: MSG1
serves: [Q11.b, Q11.c]
in: [MSG1.1]
where: [se/internal/msg/kit/]
---
# MSG1.2 Contract kit

## What the package does

It gives every element suite one small kit for its contract tests. The kit holds recorded fixtures per message type.
`Sends` checks a message that an element sends against a fixture. `Expects` hands a fixture to an element's reader.
The kit fails the suite when an element sends a field its type lacks, sends less than a recorded message, or
relies on a field that no fixture carries (MSG1 G3).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| B1 | The kit works on messages, not on an element. `Sends` takes the message the element sent; `Expects` takes the element's read function. | No element interface and no hub exist yet (HUB1.2). A function and a message fit every element, with or without a hub. | An `Element` interface now: HUB1.2 and the ports would have to fit it before they exist. |
| B2 | Fixtures are YAML files in `kit/fixtures/<type>/<name>.yaml`, embedded in the kit. The path is the form that `contracts.json` uses (for example `item/plan-links-f99.yaml`). A file holds one message or a list (a set value). | One store that every suite reads from any folder. YAML follows C10 and the design input. The contract examples already name fixtures in this form. | Fixtures beside each element: a reader could not load the writer's fixture without importing the writer. JSON files: C10 keeps JSON for protocols. |
| B3 | A fixture is read strictly: YAML to JSON, then `msg.Decode`. A fixture with an unknown field, a bad version or a broken rule fails the suite that loads it. | A fixture must be a message a writer may send; else a reader is tested against a message no writer sends. | Lenient fixtures: a reader could pass against a field that does not exist. |
| B4 | `Sends` builds on `msg.Encode` then `msg.Decode` (MSG1.1 finding). Raw JSON is decoded directly. The sent message must have the type of the fixture and carry at least the fields of one message in the fixture. | Readers are tested against the fixtures (`Expects`). A writer that drops a field a recorded message carries can break a reader without a type change. | Same values as the fixture: an element's output differs in values per input; the contract is the fields. |
| B5 | `Expects` calls the read function with each message of the fixture and fails on an error. Each field the reader relies on must be a field of the type and carried by some fixture of that type. | G3: "expects one that the fixtures never carry". It is the Go form of the `relies` check of `contracts63.py`. | Checking only the given fixture: a reader that handles an absent optional field would need a second fixture per test. |
| B6 | `Newer` gives a fixture's first message with `v` raised by one; `Refused` checks that an error is a `*msg.Refusal` with cause, expectation and remedy. | Every reader and responder has the contract test "refuses a newer major version" (MSG1 G2). | A kit function that runs the whole test: it would need the element's raw-bytes entry point, which HUB1.2 defines. |
| B7 | The kit takes a small interface `T` (`Helper`, `Errorf`, `Fatalf`). `*testing.T` fits it. | The kit's own tests must see the kit fail an element, without failing themselves. | `testing.TB`: it cannot be faked outside the testing package. |
| B8 | One fixture per type now, recorded from the examples of `contracts.json` and the MSG1 example. Owning packages add the fixtures their contract examples name. | Each type needs a fixture for the kit to run; `contracts.md` says owning packages write the rest. | Writing the 36 named fixtures now: their content belongs to the packages that own the values. |
| B9 | The kit does not run the generated contract tests of `contracts.md` (fake hub, scripted calls, `assume`). | They need the hub (HUB1.2) and the CUE constraints `assume` and `guarantee`, which `contracts.json` does not export. | A fake hub here: it would fix the hub's interface before HUB1.2. |

## Ports and message types

No ports. The kit uses the 15 types of `se/internal/msg` and has one fixture per type.

## Tests

- K1 `TestEveryFixtureLoads`: each fixture decodes strictly, passes its check, and lies in the folder of its type.
- K2 `TestEveryTypeHasAFixture`: the fixtures cover the 15 types.
- K3 `TestSendsPassesARecordedMessage`: a message equal to a fixture, as a Go value and as JSON, passes `Sends`.
- K4 `TestSendsFailsAFieldTheTypeLacks` (the card's test): JSON with an extra field fails, and the failure names the field.
- K5 `TestSendsFailsAMissingField`: a message without a field that the fixture carries fails, and the failure names it.
- K6 `TestSendsFailsAnotherType` and a broken rule: both fail.
- K7 `TestExpectsPassesAReader`: a reader that reads the fixture passes; it gets every message of a list fixture.
- K8 `TestExpectsFailsAReaderError`: a reader that returns an error fails the suite.
- K9 `TestExpectsFailsAnUncarriedField`: a field that the type lacks, or that no fixture carries, fails.
- K10 `TestNewerIsRefused`: `msg.Decode` of `Newer` gives a refusal that `Refused` accepts.
- K11 `TestRefusedFailsAPlainError`: a plain error, nil, and a refusal with no remedy each fail.
- K12 `TestLoadFailsABadFixture`: an unknown path and a fixture with an unknown field fail.

## Red

The tests ran in two stages. First all kit functions were stubs with an empty store. Then the fixtures and the
loader were in, and `Sends`, `Expects`, `Newer` and `Refused` were still stubs that pass everything.

Stage 1 (no store):

- K1 `TestEveryFixtureLoads`: `Fixtures gives no fixture`.
- K2 `TestEveryTypeHasAFixture`: `no fixture for the types [action answer finding ... verdict]`.
- K3 to K11: `no fixture of type finding` (and so on). This is not yet the right reason, so stage 2 followed.

Stage 2 (store and loader built, checks stubbed). K1, K2, K3 and K12 passed; each other test failed for its own reason:

- K4 `TestSendsFailsAFieldTheTypeLacks`: `the kit passed a wrong element`.
- K5 `TestSendsFailsAMissingField`: `the kit passed a wrong element`.
- K6 `TestSendsFailsAnotherType`, `TestSendsFailsABrokenRule`: `the kit passed a wrong element`.
- K7 `TestExpectsPassesAReader`: `note/two-open-notes.yaml: the reader got 0 messages, the fixture has 2` (and one line
  per fixture).
- K8 `TestExpectsFailsAReaderError`, K9 `TestExpectsFailsAnUncarriedField`: `the kit passed a wrong element`.
- K10 `TestNewerIsRefused`: `action: Newer gives ; Decode says refused: the message is not a JSON object`.
- K11 `TestRefusedFailsAPlainError`: `the kit passed a wrong element`.

A mutation check after green: with the refusal of `msg.Decode` ignored in `Sends`, K4 fails; with the fixture
search of `Expects` off, K9 fails.

## Design output

**Built.** `se/internal/msg/kit/`:

- `kit.go`: `T`, `Sends`, `Expects`, `Newer`, `Refused`.
- `load.go`: the embedded store, `Fixtures` and `Load`. A fixture is YAML of one message or a list; it is turned into
  JSON and read with `msg.Decode`.
- `fixtures/<type>/<name>.yaml`: one fixture per type, 15 in all. Each records an example of `contracts.json`; its
  name is the example's name. `note/two-open-notes.yaml` is a list of two notes.
- `kit_test.go`: K1 to K12, run against a fake `T` that records failures.
- `go.mod`: `gopkg.in/yaml.v3` v3.0.1, the one new dependency, for YAML fixtures.

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass, the old tests included (`TestNoGlobalState` allows the
embedded `embed.FS`).

**Differences from the design input of MSG1.**

- The path is `se/internal/msg/kit/` (the card), not `msgtest/`. The package name is `kit`.
- D4 names `msgtest.Sends(t, element, fixture)`. Here the element is the message it sent (`Sends`) or its read
  function (`Expects`), because no element interface exists yet (B1).
- No `cue vet` of fixtures: the `cue` tool is not installed. `msg.Decode` and the `Check` of MSG1.1 stand in (B3).
- The kit does not run the 558 generated contract tests. It gives the parts they need at the message level (B9).

### Usage for the next packages

Import `se/internal/msg/kit`. Every function takes the test's `*testing.T`.

- A writer of a value: build the message the element writes for an example, then call
  `kit.Sends(t, m, "finding/a-link-that-names-no-item.yaml")`. `m` is a `msg.Message` or the JSON bytes the
  element writes. The kit fails when the message has a field its type lacks, breaks a rule of its type, has another
  type, or drops a field that the fixture carries. The stamp fields `at` and `source` are not compared.
- A reader of a value: `kit.Expects(t, el.Read, "finding/a-link-that-names-no-item.yaml", "rule", "cause")`.
  `el.Read` has the form `func(msg.Message) error`; adapt with a closure. The last arguments are the fields the
  reader relies on (the `relies` of `ports.yaml`). Each must be in the type and in some fixture of the type.
- A newer major version: `_, err := el.ReadBytes(kit.Newer(t, fixture)); kit.Refused(t, err)`. `Refused` gives the
  `*msg.Refusal`, so a test can check its words.
- A responder's answer and a caller's ask: `kit.Sends` with a fixture of the answer or ask type.
- More fixtures: add `fixtures/<type>/<name>.yaml`. Use the fixture names that `contracts.json` gives under
  `given` (for example `item/plan-links-f99.yaml`); `contracts.md` says the owning package writes them.
  `kit.Load(t, path)` gives the messages of a fixture, for example to seed an element's input. `kit.Fixtures()`
  lists every path.

**Findings for later packages.**

- HUB1.2 and AT1.4: the fake hub, the scripted `calls`, the default "not provided" and the order of calls are not
  in the kit. A fake hub can build on `Load` (given values, scripted replies) and `Sends` (each message the element
  sends). Name the element's bytes entry point so that `Newer` can reach it.
- The caller rule "every ask meets `assume`" and the responder rule "the answer meets `guarantee`" need the CUE
  constraints. `contracts.json` exports only the concrete examples. Either export the constraints in a form Go can
  check, or write them as Go checks per name.
- `Sends` mutates a `msg.Message` in place (it calls `msg.Encode`, which stamps `type` and `v`).
- A reader that relies on the stamp field `source` of a non-settings type fails `Expects`: the kit leaves the hub's
  stamp fields out of the fixture fields.

## Open

1. **No fake hub and no `assume` check in the kit.** Provisional decision: the kit stays at the message level (B9).
   Question for the person: does the fake hub of `contracts.md` belong to HUB1.2, to AT1.4 or to a new MSG1
   package? Almost every later package needs it for its caller and responder tests.
2. **A new dependency, `gopkg.in/yaml.v3`.** Provisional decision: take it, because the design input and
   `contracts.json` name YAML fixtures (C10). Question for the person: is the dependency accepted, or should
   fixtures be JSON?
3. **The kit's `Sends` asks for the fields of a recorded message, not only the fields of the type.** This is
   stricter than the card's test. It follows G3 and the story of MSG1. If a writer may drop an optional field
   that a fixture carries, the owner records a second fixture without it.
