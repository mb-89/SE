---
id: MF1.1
title: Manifest format
group: MF1
serves: [Q17.a, DEC-6f]
in: [MSG1.2]
where: [se/internal/registry/manifest.go]
---
# MF1.1 Manifest format

## What the package does

It defines the one manifest that each element declares (DEC-U21): its commands with their places, its parameters,
its guards and its help entries. It reads a manifest strictly: an unknown field, a second document or a broken rule
is refused with cause, expectation and remedy (Q5). It turns the manifests into the value `registry/manifests`: one
`item` per manifest, keyed by path. The registry (RG1), Help (EX1) and Settings (ST1) read that value.

There is no design input for MF1. The inputs are RG1 (the tool entry), EX1 (help entries), the stories' rule on
places, the 6.3 contracts and the old `se/internal/app/registry/*.toml` (`component/1`).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| F1 | One YAML file per element, template `manifest/1`, in `se/internal/registry/manifests/<element>.yaml`. The files are embedded in the binary. | C10 (YAML for data people and agents edit); DEC-U21 (one manifest per element). The embedded files are the default of `registry/manifests` ("manifests built into SE"). | One file per tool (RG1 D1): it splits the help and the parameters of one element over many files. TOML (`component/1`): C10. |
| F2 | Strict read: `yaml.v3` with known fields only. An unknown field, a duplicate key, a second document or a wrong template is refused. | The card's test. A typo in a hand-written file must not vanish silently. | A lenient read that drops unknown fields. |
| F3 | `element` is the instance ID of `ports.yaml` (for example `settings`), or a component's name. | One ID for the hub, the wiring and the manifest. | The element's long name: it has spaces and is not unique in the files. |
| F4 | A command has `name` (the words after `se`), `purpose` (C5), `places` and optional `help`, `request`, `inputs`, `replaces`, `needs`. | RG1 D1 and the old `component/1` fields. `name` gives `se cfg set`, `/se:cfg set` and the agent tool `cfg_set` from one entry. | A separate `kind` (tool or step): every manifest entry under `commands` is a command; steps are not in the manifest. |
| F5 | `places` is a map from place to one line of what the command does there. The places are `shell`, `session` and `tool` (the agent tool). A place left out means the command is not there. | The stories: "Each command declares what it does in each place ... A place it declares nothing for, it does not appear in." A map is short to write. | A list of places: it cannot say what differs per place (the shell does the mechanical part, the session adds a skill). |
| F6 | `request` names the standard name of `contracts.json` that the command sends (for example `cfg/set`). It is optional. | The registry dispatches a command to its request; a test checks that the contract lists the command. | Free text: no test could check it. |
| F7 | An input has `name`, `type` (`text`, `bool`, `int`, `number`, `list`), `help`, and optional `required`, `positional`, `values`, `default`. | RG1 D2: flags and the MCP input schema come from the inputs; their help comes from the input's help. A small type list keeps the generated parser simple. | A reference to a CUE schema (RG1 D1): no CUE tool in the build, and a hand writer cannot see the schema in the file. |
| F8 | A parameter has `key`, `type`, `default` (required), `help` and optional `values`. | ST1 resolves chat over project over default; the default must be in the manifest (`settings/all-defaults-from-manifests.yaml`). | A parameter without a default: ST1 would have no source "SE". |
| F9 | A guard has `name` (its setting key is `guard.<name>`), `help` (why it exists), `default` (`on` or `off`, default `on`), `refuses` (the actions it stops), `expectation` and `remedy`. | A guard is a guarded setting (story 3.1); the guard's verdict carries expectation and remedy (Q5, `guard/check` example). `help` is the "why" for `/se:help why was my push refused` (EX1). | Guards as plain parameters: no place for the refused actions and the remedy. |
| F10 | `help` lists the extra entries: glossary terms and guidance topics (`topic`, `kind`: `term` or `topic`, `text`, optional `see`). Each command, parameter and guard is an entry by itself. | EX1 D1: an element registers the help of each command, its terms and its topics beside its commands. Command help is not written twice. | A central help file (EX1 rejects it). |
| F11 | `see` names commands. The loader of all manifests refuses a `see` that names no command, a command in two manifests, a key in two manifests and an element twice. | MF1.2's test: "each command and parameter of the stories is in one manifest". | Checks per file only: clashes between elements stay hidden. |
| F12 | The item of a manifest: `path` is the file's path in the repository, `template` is `manifest/1`, `hash` is the first 12 hex digits of the SHA-256 of the file, `body` is empty. `fields` hold `element`, `commands`, `parameters`, `guards` and `help`. `help` holds every entry: one per command, parameter and guard, then the extra entries. The lists are never null. | The invariant of `registry/manifests` asks for lists `commands`, `help` and `parameters`. EX1 reads one list. | The extra entries only: each reader would have to build the command entries again. |
| F13 | The default fixture `item/manifests-built-into-se.yaml` is written by the test with `-update`. | Its hash changes with each edit of a manifest; MF1.2 must not edit it by hand. | A hand-written fixture. |

## Ports and message types

The registry module is the writer of `registry/manifests` (process instance, `out item`). This package gives the
value; the port binding comes with RG1. Message type: `item` (`se/internal/msg`). Errors are `*msg.Refusal`.

## Tests

In `se/internal/registry/manifest_test.go`:

- M1 `TestEveryManifestLoads` (card): every built-in manifest and `testdata/example.yaml` load.
- M2 `TestUnknownFieldIsRefused` (card): an unknown field at the top, in a command, in a place map, in an input, in
  a parameter, in a guard and in a help entry is refused; the refusal names the field and has a remedy.
- M3 `TestBrokenRuleIsRefused`: a table of broken rules (template, element, no places, unknown place, empty place,
  parameter without default, default not in values, guard without remedy, bad input type, two documents, a command
  twice in one file).
- M4 `TestClashIsRefused`: two manifests with one command, one key or one element; a `see` that names no command.
- M5 `TestItemCarriesTheManifest`: path, template, hash and fields; one help entry per command, parameter and guard.
- M6 `TestManifestsMatchContracts`: each `element` is an instance of `ports.yaml`; each `request` is a request of
  `contracts.json` that lists the command.

Contract tests of `registry/manifests` (`contracts.md`, process), with the kit:

- C1 `TestWritesExampleSeH`: the value holds a message that meets `then` (commands not empty) and the invariant.
- C2 `TestWritesTheDefault`: with only the built-in manifests, the value equals the fixture
  `item/manifests-built-into-se.yaml`.
- C3 `TestWritesWithinTheInvariant`: `kit.Sends` and the invariant for every item the module writes.

## Red

The tests ran first against stubs: the types of the format were in, `Parse`, `Load` and `Value` gave the error
"not built", and `Builtin` gave no file system. Each test failed:

- M1 `TestEveryManifestLoads`: `Builtin gives no manifests`.
- M2 `TestUnknownFieldIsRefused`: `top: got not built, want a refusal` (and one line for each of the 7 levels).
- M3 `TestBrokenRuleIsRefused`: `template: got not built, want a refusal` (24 cases), and `the minimal manifest does
  not load: not built`.
- M4 `TestClashIsRefused`: `command: got not built, want a refusal` (6 cases), and `a see across manifests: 0
  manifests, not built`.
- M5 `TestItemCarriesTheManifest`: `not built`.
- M6 `TestManifestsMatchContracts`: `not built`.
- C1 `TestWritesExampleSeH`, C2 `TestWritesTheDefault`, C3 `TestWritesWithinTheInvariant`: `Builtin gives no
  manifests`.

After the loader was in, C2 and C3 still failed for their own reason: `kit: no fixture
item/manifests-built-into-se.yaml`. `go test ./internal/registry -update` wrote it.

A mutation check after green: with the strict read off (`KnownFields`), M2 fails in 6 of 7 cases. The seventh (an
unknown place) is the place check of the format, not of `yaml.v3`.

## Design output

**Built.** In `se/internal/registry/`:

- `manifest.go`: the format (`Manifest`, `Command`, `Input`, `Parameter`, `Guard`, `Entry`), `Parse` (one file,
  strict), `Load` (all `*.yaml` of a folder, checked together), `Items` and `Value` (the value
  `registry/manifests`), and `Builtin` (the embedded `manifests/`).
- `manifests/settings.yaml`: the first manifest, of the element Settings (`cfg get`, `cfg set`, the term "source").
  It is a worked example for MF1.2, and it lets the contract tests run on real content.
- `testdata/example.yaml`: a sample manifest with every field. MF1.2 can copy it.
- `manifest_test.go` (M1 to M6) and `contract_test.go` (C1 to C3, with the kit).
- `se/internal/msg/kit/fixtures/item/manifests-built-into-se.yaml`: the default fixture, written by `-update`.

A refusal reads, for example: `refused: settings.yaml: the file: line 8: the field owner is not a field of
manifest/1. Expected: a manifest of template manifest/1 as se/internal/registry/manifest.go describes it. Remedy:
remove or correct the field the line names (see se/internal/registry/testdata/example.yaml).` One refusal lists every
broken rule of a file, with the path of each field (`commands[1].inputs[0].type`).

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass, the old tests included. `TestNoGlobalState` allows the
embedded `embed.FS` and the compiled patterns; the list of types is a function.

**Differences from the inputs.**

- RG1 D1 proposes one file per tool (`se/registry/<name>.yaml`, template `tool/2`). DEC-U21 is newer: one manifest
  per element. A command entry keeps RG1's fields: `purpose`, `replaces`, places, inputs, `needs`. `owner` is the
  manifest's `element`. `kind` and `group` of `component/1` are dropped.
- RG1 D1 names inputs as a CUE schema reference. Here the inputs are listed in the manifest (F7): no CUE tool is in
  the build, and a hand writer sees the flags in the file.
- The card names guards; the contract's `holds` and invariant name only commands, help and parameters. `fields` is
  open, so `guards` is an extra list. It does not break the invariant.
- The old TOML registry (`se/internal/app/registry/`) stays. RG1 replaces it and reads this package.

### Usage for MF1.2 and the readers

- Write `se/internal/registry/manifests/<element>.yaml`; `element` is the instance ID of `ports.yaml`. Copy
  `testdata/example.yaml`. Then run `go test ./internal/registry -update` once, and `go test ./...`.
- Readers (RG1, EX1, ST1) read the value `registry/manifests`: `registry.Value(registry.Builtin())` until the hub
  carries it. In each item, `fields.help` already has one entry per command (`kind: command`), parameter
  (`kind: parameter`) and guard (`kind: guard`, topic `guard.<name>`), then the terms and topics.
- ST1: the setting keys are each `parameters[].key` with its `default`, and `guard.<name>` with default `on` or
  `off` for each guard.

**Findings for later packages.**

- MF1.2: the contract example "se -h" asks for commands in every manifest (`[string]: fields: commands: [_, ...]`).
  An element with no command (clock, log, programs) breaks C1 if it gets a manifest. See Open 1.
- MF1.2: the default fixture holds the hash of each file. Every edit of a manifest needs `-update`; C2 says so.
- RG1: a reserved act is not in the manifest. The contracts own it (`act` of `cfg/set`). The registry asks the
  guard; it needs no field here.
- RG1: the agent tool's name is not in the manifest. Derive it from `name` (for example `cfg set` gives `se_cfg_set`).
- The guard check (`guard/check`): `refuses` holds the words of the actions, as `replaces` did in `component/1`.
  The matching rule (prefix of words, as `replacedCall` did) belongs to the package that builds the guard.
- RG1, IN1: the item's `path` is the path in SE's repository. A component's manifest outside SE needs a path rule
  when components are installed.

## Open

1. **A manifest without commands.** Provisional decision: the format allows a manifest with no command, and the
   contract test C1 asks for a command in each built-in manifest, as the example "se -h" reads. Question for the
   person: does an element with no command, parameter or help (clock, log) get a manifest at all? If yes, the
   example "se -h" of `registry/manifests` should read "some manifest has a command", which is a change of
   `contracts.cue`.
2. **Guards in the value.** Provisional decision: `fields.guards` is a fourth list beside the three the invariant
   names. Question for the person: add `guards` to `holds` and the invariant of `registry/manifests` in the next
   contract change?
3. **The worked manifest of Settings.** Provisional decision: MF1.1 ships `manifests/settings.yaml` so that "every
   element's manifest loads" tests real content. MF1.2 owns the content and may rewrite it.
