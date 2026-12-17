---
id: ST1.1
title: Resolve with the source
group: ST1
serves: [F11.e, DEC-7a, DEC-U13]
in: [MF1.2]
where: [se/internal/settings/resolve.go]
---
# ST1.1 Resolve with the source

## What the package does

It gives the value `settings/effective`: each registered parameter with its effective value and its source. The
session (chat) layer wins over the project layer (`se.yaml`), and the project layer wins over the registered
default (F11.e). The parameters come from the manifests (`registry/manifests`, MF1.1 F8 and F9) and from the
install record (one `component.<name>` key for each installed component). `se.yaml` is read at each resolve, so a
hand edit applies at the next read. A value that the resolver cannot take is not applied. It is reported with
cause, expectation and remedy (Q5).

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| R1 | Port the resolve order of old SE (`state/setting.go`, `Layers.Get`: chat, project, default; the first layer that sets the key wins) and quack5's nested lookup (`q/layers.go`, `Filed`: walk the dotted key one segment at a time). | The design input says "keep quack5's resolver". Its layer code is bound to its JSON `Ordered` type and its env and local layers; the order and the walk are what fit here. | Import quack5's `q` package: other module, other layers (environment, local file). |
| R2 | The registry of ST1 D1 is the manifests. A parameter is `parameters[]` of a manifest (key, type, default, values); a guard `g` is the key `guard.<g>`, type text, values `on` and `off`. There is no `Register` call. | MF1.1 F8 and F9 put every default in a manifest; the default fixture is "all defaults from manifests". | A Go `Register` call per element (ST1 D1): a second place for the same default. |
| R3 | The install record adds `component.<name>` (values `on`, `off`, default `on`) for each key of `fields.components`, unless a manifest declares the key. | The port `install` of `settings` in `ports.yaml`; MF1.2's finding: "a key per installed component must come from the install record". | No reader of `install/record`: the row asks three tests, and the component keys need it. |
| R4 | `se.yaml` is plain YAML (DEC-U13). A key is written nested (`rule:` then `links:` then `level:`) or dotted (`finding.no-example:`), at any level. A value is a scalar or a list, or the long form `{value, why, by}`. The top keys `steps` and `template` are skipped: they belong to later packages. | DEC-U13: key-value pairs. The long form carries the reason a guard needs. | Markdown front matter (the example of the design input): DEC-U13 is newer and says YAML. |
| R5 | Values are checked against the parameter: `text` takes a scalar (a YAML date becomes `YYYY-MM-DD`), `bool`, `int`, `number`, `list` and `any` as named; `values` limits the choice. A bad value or an unknown key is not applied and gives a refusal. The next layer down applies. | A typo in a hand edit must not switch a guard; old SE also skipped a layer it could not parse. | Fail the whole resolve: one typo would hide every setting. |
| R6 | A guard set above the default needs a reason (`why`). Without one it is not applied, and the guard stays at the lower layer. | The invariant of `settings/effective` (`why!` for `guard.*` not at the default). A guard fails safe. | Fill in a made-up reason: it breaks the point of the rule. |
| R7 | `by`: `se` for the default; the long form's `by` or `person` for the project; the override's `by` for the session. | DEC-7a: only a person writes project settings. | Leave `by` empty: the type needs it. |
| R8 | The session layer is an input: a list of overrides (key, value, by, why). Keeping it across compaction is ST1.3; writing it is ST1.2. | The card's scope. | A store for chat overrides here. |
| R9 | `source` is `session`, not `chat`. | `contracts.cue` (`#Settings.source`). | The card's word "chat". |

## Ports and message types

Instance `settings` of `ports.yaml`: writer of `settings/effective` (type `settings`), reader of
`registry/manifests` and `install/record` (type `item`), door `se-yaml`. Message types: `msg.Settings`, `msg.Item`,
`msg.Refusal`.

## Tests

In `se/internal/settings/resolve_test.go`:

- T1 `TestThreeLayersResolveInOrder` (card): one key at the default, in `se.yaml`, and in the session gives the
  session value; without the session the project value; without both the default. Each with its source.
- T2 `TestHandEditAppliesAtNextRead` (card): edit `se.yaml` between two writes; the second write has the new value.
- T3 `TestNestedAndDottedKeys`: both forms of R4 resolve; `steps` and `template` are skipped.
- T4 `TestBadValuesAreNotApplied`: an unknown key, a value outside `values`, a wrong type and broken YAML each give
  a Q5 refusal, and the lower layer applies.
- T5 `TestGuardNeedsAReason`: a guard off in `se.yaml` without `why` is not applied; with the long form it is.
- T6 `TestComponentsFromTheInstallRecord`: each component gets `component.<name>`; a manifest key wins.
- T7 `TestEveryManifestParameterIsResolved`: each parameter and guard of the built-in manifests is in the value.

Contract tests (`verification.md`, ST1.1: `install/record` 3, `registry/manifests` 3, `settings/effective` 3), in
`contract_test.go`, as the instance `settings`:

- C1 to C3: `install/record` reads the default, reads example "an update is out", refuses a newer major version.
- C4 to C6: `registry/manifests` reads the default, reads example "se -h", refuses a newer major version.
- C7 `settings/effective` writes example "a session setting"; C8 writes the default (the fixture
  `settings/all-defaults-from-manifests.yaml`, written with `-update`); C9 writes within the invariant.

## Red

The package was a stub: `Params`, `ParseProject` and `Resolve` gave nothing, `Write` wrote nothing, `ReadItemRaw`
refused nothing.

- T1 `TestThreeLayersResolveInOrder`: `all three: 0 settings, want 5` (and the three other rows).
- T2 `TestHandEditAppliesAtNextRead`, T7, C7, C8, C9: `settings/effective is not provided after Write`.
- T3 `TestNestedAndDottedKeys`: `no setting rule.links.level in 0 settings`.
- T4 `TestBadValuesAreNotApplied`: `unknown key: 0 problems, want 1: []` (and the value outside the list, the wrong
  type, broken YAML).
- T5 `TestGuardNeedsAReason`: `no setting guard.no-example in 0 settings`.
- T6 `TestComponentsFromTheInstallRecord`: `Params: map[]; want component.release-notes off (the manifest's) and
  component.vale on`.
- C2: `Params: [] <nil>; want a component key per installed component`. C4: `Params on the default: 0 <nil>; want
  the built-in parameters`.
- C3, C6: `kit: want a refusal with cause, expectation and remedy (Q5), got no refusal`.
- C1 and C5 passed on the stub: a reader that only checks the type has nothing to fail before it is built.

After the resolver was in, two tests still failed for their own reason: C8 `5 settings, the default has 1; run go
test ./internal/settings -update` (PC1's one-setting fixture), and T7 `private.list is not registered`.

A mutation check after green: the reason rule for guards off fails T5; the session layer off fails four tests.

## Design output

**Built.** In `se/internal/settings/`:

- `resolve.go`: `Param`, `Override`, `Entry`; `Params` (reader of `registry/manifests` and `install/record`),
  `ParseProject` and `ReadProject` (the door `se-yaml`, read on each call), `Resolve` (session over project over
  default, with the source and the setter), `Writer.Write` (writes `settings/effective` on the hub port),
  `ReadItemRaw`.
- `resolve_test.go` (T1 to T7), `contract_test.go` (C1 to C9, as the instance `settings`).
- Fixtures: `settings/all-defaults-from-manifests.yaml` written again with `-update` (14 settings, was 1), and
  `item/registry-finding-no-example.yaml` (the given of the example "a session setting"; it was named in
  `contracts.cue` but not recorded).
- Manifests: `private.list` (text, default `~/.se/private.local`) in `learn.yaml`, for PC1; the eight guards
  `shell.nested`, `shell.inline-code`, `shell.ps-expanding`, `shell.here-string`, `shell.long-text`,
  `shell.wrong-shell`, `shell.old-shell` and `shell.unparsed` in `process.yaml`, for SH1.1. Their expectation and
  remedy are the texts of `process/guards/shell`. `item/manifests-built-into-se.yaml` written again with `-update`.

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass, the old tests included.

**Reused.** From old SE (`state/setting.go`): the order of the layers (`Layers.Get`), the skip of a layer value
that does not parse, and the closest-key remedy (`Schema.closest` with `cli.Closest`). From quack5 (`q/layers.go`):
the walk of a dotted key through nested maps (`Filed`) and "the first layer that sets the key wins, else the
built-in" (`Settled`). Nothing was imported: quack5's code is bound to its `Ordered` JSON type and its environment
and local layers.

**Differences from the design input.** D1's `Register` call is not built (R2): the manifests are the registry. The
example's Markdown front matter is not the format (R4, DEC-U13). Reserved parameters (D4) and the change record are
ST1.4.

**Findings for later packages.**

- ST1.2 (`cfg set`): put a session value into the session layer (`Override`) and call `Writer.Write`. A project
  value is a line in `se.yaml`; a guard needs the long form with `why`. `Resolve` gives the refusal texts for a bad
  value; `cfg set` can check a value with the same rule before it writes.
- ST1.3: the session layer is `Writer.Session`; keep the overrides per session there.
- ST1.4: `by` of a project value is `person` unless the long form names another. The record of who changed it is
  the log, not `se.yaml`.
- ST1.5: write `se.yaml` in the nested or the dotted form; both resolve.
- PC1: `private.list` is now registered; `FromSettings` reads it from the default too.
- The `guard/check` responder: read `guard.shell.<rule>` and `guard.<name>` from `settings/effective`. The
  `refuses` lists of the shell guards are words for people, not patterns: the rules in `process/guards/shell` decide.
- `install/record`: each key of `fields.components` becomes `component.<name>`. SH1.1's fixture lists `pwsh` and
  `git` as components, so they get `component.pwsh` and `component.git`. If tools are no components, the install
  record should keep them apart.
- CK packages: the twelve `finding.<rule>` keys of the batch example are still missing; each rule registers its own.

## Open

1. **No `Register` call (R2).** Provisional decision: a parameter exists only in a manifest. Question for the
   person: does any parameter need to be registered at run time, outside a manifest?
2. **A guard switched in `se.yaml` without a reason (R6).** Provisional decision: it is not applied and the guard
   stays on, with a refusal. Question: should a hand edit of a guard without `why` be taken with a finding instead?
3. **Tools in `install/record` (R3).** Provisional decision: every component key gets an on/off setting. Question:
   are `pwsh` and `git` components that a person can switch off?
4. **The shell guards in Process (SH1.1).** Provisional decision: the eight guards are in `process.yaml`, beside
   `git.force-push`, as MF1.2 Open 3 proposes. Question: as MF1.2 Open 3.
