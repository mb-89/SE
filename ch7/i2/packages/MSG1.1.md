---
id: MSG1.1
title: Message types
group: MSG1
serves: [Q11.c]
in: [SP1]
where: [se/internal/msg/]
---
# MSG1.1 Message types

## What the package does

It writes the 15 message types of 6.3 (`ch6/i2/contracts/contracts.cue`, `#types`) as Go types with a version
each. It encodes a message to JSON and decodes JSON back to its Go type. A reader refuses a message it cannot
read with cause, expectation and remedy (Q5). The refusal type is the `#Refusal` of the hub reply.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| A1 | One Go package `se/internal/msg` holds all 15 types, in `types.go` as the card says. | The aim of D1 is that an element depends on the record, never on its producer. A package with records only, and no producer code, meets that aim. MSG1.2 and MSG1.3 need one table of all types; with 15 packages that table imports all 15 anyway. | One package per type (D1): 15 packages of about 15 lines each, more import noise, no gain in decoupling. |
| A2 | The Go types are written by hand. A test reads `contracts.cue` and compares each type's fields and their optionality with the Go struct tags. A second test compares the versions with `contracts.json`. | `contracts.json` has only the version of each type, not its fields. The `cue` tool is not installed, and `cue exp gengotypes` is experimental. A drift test gives the same safety as generation, with no build step and no new dependency. | Generation from CUE: a new tool in the build, for 15 small types. |
| A3 | `type` and `v` stay in the JSON body (D2, SP1 finding). `at` and `source` are optional stamp fields. | The body stands alone. HUB1.2 may copy `type` and `v` into NATS headers for a fast refusal. | Headers only: the body would not stand alone. |
| A4 | `v` is the major version. Each type is at version 1. A reader refuses any other version: a newer one with the remedy "update se", an older or missing one with the remedy "the sender must stamp v 1". | The card asks to refuse an unknown version. With one version per type, every other version is unknown. | Read older versions: there is none yet. |
| A5 | The decode is strict: a field the type lacks is refused. | The CUE definitions are closed, so CUE refuses an extra field too. MSG1.2 needs this check ("an element that sends a field its type lacks"). | A lenient decode: a sender of a newer, unbumped type would be misread silently. |
| A6 | Each type has a `Check` that mirrors the CUE rules: required text is not empty, enums hold, a refusing verdict has cause, expectation and remedy, a step's state fits its kind. `Decode` runs it. | Without the `cue` tool, the Go check is the only gate at run time. The drift test (A2) keeps the field lists equal; the rules are checked by tests per rule. | No check: a `finding` with no cause would pass, against Q5. |
| A7 | Free values (`args`, `fields`, `values`, `parameters`, `value`, `was`) are `any` or `map[string]any`. Required lists and maps encode as `[]` and `{}`, never `null`. | CUE `[...string]` and `{...}` refuse `null`. | `json.RawMessage`: awkward for every user. |

## Ports and message types

No ports. The package declares all 15 types: session, action, verdict, request, answer, finding, item, state,
settings, step, trace, result, package, log, note. It also declares `Refusal` and `Reply` (the hub reply).

## Tests

- T1 `TestRoundTrip`: every type, with every field set, goes Go to JSON to Go unchanged and passes its check.
- T2 `TestEveryTypeHasASample`: the samples of T1 cover the 15 types of the registry.
- T3 `TestFieldsMatchContracts`: the Go fields and their optionality equal the fields of each `#Type` in
  `contracts.cue`.
- T4 `TestVersionsMatchContracts`: the versions equal the `types` of `contracts.json`.
- T5 `TestNewerVersionRefused`: a message with `v: 2` is refused; cause, expectation and remedy are not empty, and
  the remedy names an update of se.
- T6 `TestOlderVersionRefused`: `v: 0` and a missing `v` are refused with cause, expectation and remedy.
- T7 `TestUnknownTypeRefused`: an unknown `type` is refused with cause, expectation and remedy.
- T8 `TestUnknownFieldRefused`: a field the type lacks is refused and the cause names the field.
- T9 `TestCheckRules`: a table of planted faults (empty required text, bad enum, refusing verdict with no cause,
  gate with a step state, negative duration) each give a refusal.
- T10 `TestRequiredListsNotNull`: a type with nil lists encodes them as `[]` and `{}`.

## Red

The tests ran first against stubs: the 15 struct types, `Check` returning nil, `Encode` and `Decode` returning
"not built", an empty registry. Each test failed for the reason below.

- T1 `TestRoundTrip`: `msg_test.go:123: not built` (for each of the 15 types).
- T2 `TestEveryTypeHasASample`: `Types gives 0 types, want 15: []`.
- T3 `TestFieldsMatchContracts`: `contracts.cue has type step; msg lacks it` (for each type).
- T4 `TestVersionsMatchContracts`: `type state: version 0, contracts.json says 1` (for each type).
- T5 to T9, T11 `TestDecodeIntoWrongType`: `not built`.
- T12 `TestEncodeChecks` (added): `want a refusal, got not built`.
- T10 `TestRequiredListsNotNull`: first a panic on the nil message; the test was fixed to fail with
  `New("action") gives no message`.
- T13 `TestReplyAndRefusalShape` (added): `Error() = ""`.

A mutation check after green: a required `package` in `Session` and a renamed `reason` in `Verdict` each made T3
fail with both field lists.

## Design output

**Built.** `se/internal/msg/`:

- `types.go`: the 15 types, `Stamp`, `Refusal` (the hub's `#Refusal`, an `error`) and `Reply` (`#Reply`).
- `msg.go`: `Types`, `New`, `Version`, `NameOf`, `Fields`, `Encode`, `Decode`, `DecodeInto`. The type table is a switch,
  not a map: `TestNoGlobalState` in `cmd/se` forbids package variables.
- `check.go`: one `Check` per type, which mirrors its CUE rules.
- `msg_test.go`: T1 to T10, plus T11 `TestDecodeIntoWrongType`, T12 `TestEncodeChecks` and T13
  `TestReplyAndRefusalShape`.

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass, the old tests included.

**Differences from the design input of MSG1.**

- One package for all types, not one per type (A1).
- No CUE schema files under `se/internal/msg/schema/` and no `cue vet` of fixtures: the `cue` tool is not installed.
  `contracts.cue` stays the one schema; T3 ties the Go fields to it, and `Check` holds its rules (A2, A6).
- No fixture files. T1 uses one Go sample per type, with every field set. The fixtures (YAML or JSON) belong to the
  kit of MSG1.2.
- `Encode` changes the message in place: it sets `type` and `v`, and fills nil required lists and maps.

**Findings for later packages.**

- MSG1.2 (kit): `Decode` already refuses a field the type lacks (cause names the field). `Sends` can call `Encode`
  then `Decode`; `Fields(m)` gives each JSON field of a type and whether it is optional. `New(name)` and `Types()` give
  the table.
- MSG1.3 (wiring): `Types()` and `Version()` give what a type check of the wiring needs. The value and request
  names of `contracts.json` map to a type through `values.<name>.type`; requests carry `request`, `answer` and the
  refusal.
- HUB1.1/HUB1.2: decode the head first and refuse before the body. `Refusal` implements `error`; a reply carries
  it as `{"refused": {...}}`. Subjects (`se.<workspace>.<name>`, D5) are not in this package; HUB1.2 owns them.
- A sender can write `"package": ""` for an optional text. CUE refuses it; Go reads it as "not set". The gap is
  small, because `Encode` never writes it.
- `answer.choices: []` round-trips as "not set": `omitempty` drops an empty optional list. CUE treats the two
  the same for a reader, so no test needs it.

## Open

1. **`source` means two things in `settings`.** `#Stamp` has `source?: string` (the sending element). `#Settings`
   has `source: "default" | "project" | "session"`. CUE unifies the two, so a settings message cannot name its
   sender in `source`. Provisional decision: the Go field is `Settings.Origin` with JSON name `source`; the stamp's
   `Source` is hidden for this type. Question for the person: rename the settings field in `contracts.cue` (for
   example `origin`), or keep it and let the hub not stamp `source` on settings? Not changed here: chapter 6 rule.
2. **The card's ref `ch6/i2/contracts/types.yaml` does not exist.** `contracts.cue` replaced it (its header says
   so). The card should name `contracts.cue`.
3. **D1 against the card's `where`.** Decided for one package (A1). The person should confirm, because D1 is a
   "decision to bless".
