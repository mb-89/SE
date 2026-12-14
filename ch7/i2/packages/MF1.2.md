---
id: MF1.2
title: Manifests of the elements
group: MF1
serves: [Q17.c]
in: [MF1.1]
where: [se/internal/registry/manifests/]
---
# MF1.2 Manifests of the elements

## What the package does

It writes the manifest of each element that has a command, in the format of MF1.1 (`manifest/1`). Each command and
each setting key that a story uses is declared in exactly one manifest. The registry (RG1), Help (EX1) and Settings
(ST1) read these manifests through the value `registry/manifests`.

There is no design input for MF1. The inputs are the stories' usage blocks, the 6.3 ports and wiring
(`ports.yaml`, `wiring.yaml`), the requests of `contracts.json` with their `commands`, and MF1.1's format.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | The owner of a command is the instance that answers its request in `wiring.yaml` (for example `cfg set` to `settings`, `cockpit` to `pages`, `release` to `checks`). | One rule for every command; the registry dispatches to the responder. | The instance that calls it (agent, shell): it would put almost every command in two manifests. |
| D2 | A command with no request goes to the element whose data or tool it shows: `status` to `work` (it prints `work/status`), `tool undo` and `tool call-listener start/stop` to `shell` (`se tool` runs side tools and sends no request, `contracts.json` `not_commands`). | A manifest's `element` must be an instance of `ports.yaml` (MF1.1 M6). Undo and the call listener are no instances. | A manifest per side tool: no instance, so M6 refuses it. |
| D3 | An element with no command gets no manifest for now: `agent`, `vc`, `items`, `install`, `log`, `clock`, `programs`. | The integrator's provisional decision on MF1.1 Open 1; the example "se -h" asks for a command in each manifest. | Empty manifests (break C1); 18 manifests as the card says (there are 16 instances in `ports.yaml`, and 9 have a command). |
| D4 | Places follow the stories and the ports: a story line `se x` needs place `shell`, `/se:x` needs `session`. A command with a request has `shell` only if the `shell` instance calls that request, and `session` or `tool` only if the `agent` instance calls it. | The stories' rule on places and the 6.3 ports. `push` is a tool only (story 3: "the shell has no se push"). | Every command in every place. |
| D5 | Inputs carry the argument names of the contract examples (`query`, `key`, `value`, `question`, `text`, `name`, `head`, `filter`); flags use `-` (`no-ask` for `no_ask`); the scope is the flag `project`. | One name for the contract and the command line. | New names. |
| D6 | Setting keys: `finding.no-example` (checks), `guard.no-example` (a guard of checks), `plan.deadline` (work), `component.release-notes` (settings). A guard `git.force-push` (process) comes from the `guard/check` example and EX1. | They are the keys that the stories and the contracts name. | The 17 old rule levels of `checks/check.go` (`rule.<id>.level`): the new keys are `finding.<rule>`, and the rule names are not decided. |
| D7 | `se/RUNME setup ...` is no command of a manifest. | RUNME runs before the `se` binary exists; a manifest command becomes `se <name>` (RG1.2). | `setup install` in a manifest: it would make a wrong `se setup install`. |

## Ports and message types

None new. The manifests are content of the value `registry/manifests` (type `item`), written by the registry module.

## Tests

In `se/internal/registry/stories_test.go`:

- S1 `TestStoryCommandsAreInOneManifest` (card): every `se ...` line of a `shell` block and every `/se:...` line of
  a `session` block in the stories' usage sections names a command that exactly one manifest declares, in that
  place; each `--flag` of the line is an input of that command. `se -h` is the command line's own help;
  `se/RUNME setup` lines are listed apart.
- S2 `TestStoryParametersAreInOneManifest` (card): the key of each `cfg get` and `cfg set` line is a parameter or a
  guard of exactly one manifest; a key with `*` matches at least one.
- S3 `TestContractCommandsAreDeclared`: each command that `contracts.json` lists for a request is declared, with
  that request.
- S4 `TestPlacesMatchThePorts`: a place `shell` needs a `shell` port wired to the command's request; a place
  `session` or `tool` needs an `agent` port wired to it; and each such port has a command in that place.
- MF1.1's M1 to M6 and C1 to C3 run on the new manifests too.

## Red

The tests ran first with only MF1.1's `settings.yaml` in `manifests/`. Each failed because no manifest declared what
the stories and the contracts use:

- S1 `TestStoryCommandsAreInOneManifest`: `story-03-continue-a-project: shell: next: no manifest declares this
  command` (26 lines, one for each story line of `next`, `status`, `help`, `note`, `retro`, `release`, `cockpit`,
  `benchmark` and `tool`).
- S2 `TestStoryParametersAreInOneManifest`: `the key "finding.no-example" is declared by [], want one manifest`, and
  `the pattern "guard.*" matches no parameter or guard of a manifest` (9 lines).
- S3 `TestContractCommandsAreDeclared`: `request next/get: command "next" is declared 0 times, want 1` (11 lines).
- S4 `TestPlacesMatchThePorts`: `agent calls next/get, and no command of it declares a place there` (one line for each request that the shell or the agent calls).

A mutation check after green: an input renamed from `no-ask` makes S1 fail (`the command "benchmark run" has no flag
--no-ask`); the place `session` removed from `next` makes S1 and S4 fail.

## Design output

**Built.** In `se/internal/registry/manifests/`, nine manifests: `benchmark`, `checks`, `help`, `learn`, `pages`,
`process`, `settings` (rewritten from MF1.1), `shell` and `work`. They declare 18 commands, 3 parameters
(`finding.no-example`, `plan.deadline`, `component.release-notes`), 2 guards (`guard.no-example`,
`guard.git.force-push`) and 14 help entries of their own. `se/internal/registry/stories_test.go` holds S1 to S4. The
default fixture `item/manifests-built-into-se.yaml` is written again with `-update`.

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass, the old tests included.

| Element | Commands | Settings |
|---|---|---|
| work | `next`, `push` (tool only), `status` (shell only) | `plan.deadline` |
| settings | `cfg get`, `cfg set` | `component.release-notes` |
| help | `help` | |
| learn | `note`, `retro` | |
| checks | `release` | `finding.no-example`, guard `no-example` |
| pages | `cockpit` | |
| process | `new` | guard `git.force-push` |
| benchmark | `benchmark` (session), `benchmark run`, `benchmark history` | |
| shell | `tool undo`, `tool call-listener start`, `tool call-listener stop` | |

**Differences from the design input.** None in the decisions. The card says 18 manifests; there are 9 (D3).

**Findings for later packages.**

- ST1: the batch example "twelve chat settings" (`finding.*`) needs 12 `finding.<rule>` parameters. Only
  `finding.no-example` is in a manifest. The rules of the checks (CK packages) add theirs. The 17 old rules of
  `checks/check.go` have IDs like `doc-001` and the key `rule.<id>.level`; the new keys are `finding.<rule>`.
- ST1, CK1: the story writes the level `warn`; the finding's `severity` in `contracts.cue` is `warning`. The
  parameter takes `off`, `info`, `warn`, `error`, `critical`. A reader must map `warn` to `warning`.
- ST1.6: `component.release-notes` is one fixed key in the Settings manifest. A key per installed component must
  come from the install record, not from a manifest.
- RG1.2: `status` and the `tool ...` commands have no request. The command line must run them itself: `status`
  prints `work/state`; `se tool` starts the side tool.
- RG1.2: `se -h` is the command line's own help, not a command of a manifest. S1 skips it.
- RG1.3: `benchmark` (session) and `benchmark run` share the request `benchmark/run`; the session form sends
  `no_ask: true` after the person's yes.
- EX1: `se help gate` must find no exact entry. The entry `gate review` matches the word; no entry has the topic
  `gate`.

## Open

1. **Elements without a command get no manifest** (the integrator's provisional decision). `agent`, `vc`, `items`,
   `install`, `log`, `clock` and `programs` have none. The contract example "se -h" holds without a contract change.
   Question for the person: do these elements get a manifest later, for their help terms and parameters? If yes,
   the example "se -h" of `registry/manifests` should read "some manifest has a command" (a change of
   `contracts.cue`).
2. **`se/RUNME setup` is in no manifest.** Provisional decision: RUNME runs before the binary, so its commands are
   not `se` commands. S1 only checks that each RUNME line is `setup ...`. Question for the person: does RUNME get
   its own manifest form, or does Installation declare `setup` with a fourth place `runme`?
3. **The owner of `guard.no-example`.** Provisional decision: Checks, beside `finding.no-example`; it refuses
   `push`. `guard/check` is answered by Process, so `git.force-push` is in Process. Question for the person: do all
   guards belong to Process, which answers `guard/check`?
4. **The owner of `component.<name>`.** Provisional decision: Settings declares `component.release-notes`, because
   Installation has no command and so no manifest (Open 1). Question for the person: should each component's own
   manifest declare its on/off key?
5. **The owner of `status`.** Provisional decision: Work queue, which writes `work/state`. Question for the person:
   should `status` be a request (`work/status`) so that the agent has it as a tool too?
