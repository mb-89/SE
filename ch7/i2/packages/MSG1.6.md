---
id: MSG1.6
title: Forge requests in the contracts
group: MSG1
kind: enabler
serves: [IF6.b, DEC-U75]
in: [IS1.1, VC3.1]
where: [ch6/i2/contracts/, se/internal/msg/, se/internal/io/forge/]
estimate_min: 90
---
# MSG1.6 Forge requests in the contracts

Outcome: an agent can publish the blessed plan to the package issues with one tool call, and SE's elements can set
an issue's state labels, add a comment, and write a body that is refused if it changed since the caller read it,
also after a hub restart.

## For the person

A contract change under DEC-U75: it only adds what IS1.1 and VC3.1 need. You see it as an output.

1. **New agent tool `plan publish`.** An agent asks the Work queue through the hub to publish the plan to the
   issues. It is a dry run unless the agent sets `write`. The tool is for agents only: no shell command.
2. **`host/issues` gets two operations:** `label` (add and remove labels in one ask) and `comment` (add a comment).
   Neither is blocked by a body change: only a body write is (VC3.1).
3. **A body write can name the hash of the body the caller read** (`hash`). If the body changed since, the write is
   refused, also after a hub restart. Without `hash`, the write keeps VC3.1's behaviour (the hub's memory). Rejected:
   a required `hash`; the existing example of Learn writes without it.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | `plan/publish`: asks `request`, answers `answer`; `assume: args: close({write?: bool, iter?: #Text, cut?: #Text})`; `commands: ["plan publish"]`. The instance `work` answers on port `publish`; `agent` calls on port `publish`. | IS1.1 F1 and its handler `issues.Publish`. | A reserved act with a person's proof: the plan is blessed before (plan/bless), and a write only mirrors it. |
| D2 | `work` lists `git-host` in its `io` in `ports.yaml`. The responder calls the forge door directly through `issues.Host`. | DEC-U63: modules reach the world through doors. The run needs create, link and label calls that `host/issues` does not have. | Routing every call of the run through `host/issues`: about ten new ops for one caller. |
| D3 | `host/issues` ops: `read`, `write`, `label` (`number`, `add?`, `remove?`, at least one label), `comment` (`number`, `body`). Each answers the item of the issue after the change. | Card. CP1 swaps a state label: remove one, add one. One ask keeps the swap together. | A `set` op that replaces all labels: it drops a label another writer added in between. |
| D4 | `write` takes `hash?`, the SHA-256 of the body the caller read (the item's `hash`). With `hash`, the body on the forge must have it; else the hash of the last read in the hub's memory, as before. | DEC-U73: the hub keeps no value across a restart, so only the caller can carry the hash. | Required `hash`: breaks Learn's example; the integrator can tighten it later. |
| D5 | The port `issues.Host` gets `RemoveLabel(repo, number, label)`. The forge door sends `DELETE /repos/{o}/{r}/issues/{n}/labels/{name}`. `Once.Label` removes only labels the issue has, so a 404 means no issue. | The port had no way to remove a label. | `PUT .../labels` with the full set (as D3). |
| D6 | `label` and `comment` are not blocked by a body change. A comment is checked against the 65,536 character limit. | VC3.1: only the body blocks. GitHub's comment limit is the same as the body's. | |
| D7 | Bindings: `vc.Issues{Once, Repo}.Serve(port)` answers `host/issues`; `issues.Publisher{Deps, Repos}.Serve(port)` answers `plan/publish`. Both use `HubPort.Answer`, as Items and Log do. | Card: "bind the responders". HUB1.4 starts them. | A binding in the daemon now: HUB1.4 activates elements. |
| D8 | The manifest of `work` gets the command `plan publish` (tool only) with inputs `write`, `iter`, `cut`, and the parameter `plan.repos` (list, default empty). | IS1.1 F1. | |

## Interfaces

**In: `plan/publish`** (new).

- Who calls: an agent, through the MCP tool `se_plan_publish` (instance `agent`, port `publish`).
- Through: the hub; `work` answers on port `publish`.
- Request: `{type: request, kind: plan/publish, v: 1, args: {write?: bool, iter?: text, cut?: text}, actor, session}`.
- Answer: `answer {text, needs_person}`: the counts of the run, then "For the person" lines. `needs_person` is true
  when a line is for the person.
- Refusal (Q5): an arg outside `assume`; a newer major version; the run's own refusals (IS1.1), such as no cut.

**In: `host/issues`** (changed).

- Who calls: Work (`work.issues`), Learn (`learn.issues`). `vc` answers on `vc.issues`.
- Request args: `{op: read | write | label | comment, number?: int > 0, body?: text, hash?: text, add?: [text],
  remove?: [text]}`. `write`: number, body, hash optional. `label`: number and `add` or `remove`. `comment`: number,
  body.
- Answer: one `item` per issue (VC3.1 D9), after the change.
- Refusal: as VC3.1, and "a label ask without labels", "a comment without its number or its body".

**Out: the forge door** (`se/internal/io/forge`): `DELETE /repos/{o}/{r}/issues/{n}/labels/{name}` (new), and the
calls `POST .../labels` and `POST .../comments` that IS1.1 built.

## Tests

- C1 `cue export` of `contracts.cue` equals `contracts.json`; the hub copies equal the sources.
- H11 (forge contract suite, fake and real over loopback): `RemoveLabel` removes one label and keeps the others.
- H12: a write with a stale `hash` through a new `Once` (a restart) is refused and writes nothing; with the right
  hash it writes.
- V12 example "the worker sets its state label": `label` with add and remove; the item has the new labels.
- V13 example "the dispatcher comments": the comment count goes up; the body is unchanged.
- V14 error "the body changed since it was read": a stale `hash` after a restart is refused with Q5.
- V15 outside `assume`: a label ask without labels, a comment without a body, a hash on a read, a list of numbers.
- V16 binding: `vc.Issues.Serve` on the fake hub answers a call from `work`.
- P1 binding: `issues.Publisher.Serve` on the fake hub answers an agent's dry run; claims the `plan/publish` rows.
- P2: an unknown arg of `plan/publish` is refused, nothing is written.
- M8 (existing): the agent tool's request is one the agent calls in the wiring.

## Red

The tests ran first against stubs: `RemoveLabel` on both adapters, `vc.Issues` and `issues.Publisher` answered
"not implemented", and `Once.Write` took the hash but ignored it.

- H11 `TestRemoveLabel` (fake and real): `contract_test.go:304: not implemented`.
- H12 `TestWriteWithHashAfterRestart` (fake and real): `contract_test.go:325: want Changed, got <nil>`.
- V12 `TestIssuesSetLabel`: `refused: host/issues takes no arg add.`
- V13 `TestIssuesComment`: `refused: host/issues has no op "comment".`
- V14 `TestIssuesStaleHashAfterRestart`: `got refused: host/issues takes no arg hash.`
- V16 `TestIssuesBoundOnTheHub`: `issues_test.go:247: not implemented`.
- P1 `TestPublishBoundOnTheHub`: `publish_test.go:30: not implemented`.
- P2 `TestPublishOutsideAssume`: `kit: want a refusal with cause, expectation and remedy (Q5), got the plain error
  not implemented`, then `map[write:yes] passed`, one line per ask.

V15 `TestIssuesNewArgsOutsideAssume` passed before the build: the old check refused every new arg and op. It now
guards the new check, which accepts them only in the right op.

## Output

### For the person

1. **Outcome reached:** an agent can publish the plan to the package issues through the hub, and SE's elements can
   set state labels, add a comment, and write a body that is refused when it changed since the caller read it, also
   after a hub restart. Shown in tests on the fake hub; nothing was written to GitHub.
2. **As designed:** the tool `plan publish` is for agents only and runs dry unless `write` is set. `host/issues`
   has the ops `label` and `comment`, and a write takes `hash`.
3. **One choice taken alone:** `hash` is optional. Without it, a write keeps VC3.1's check, which a hub restart
   empties. Rejected: a required hash, which breaks Learn's example. The integrator can make it required later.
4. **Not yet running:** the hub does not start these responders. HUB1.4 starts elements; it calls the two `Serve`
   methods below. Until then the tool answers "no hub" or no responder.

### What was built

- Contracts: `ch6/i2/contracts/contracts.cue` (`plan/publish`; `host/issues` with `label`, `comment`, `hash`, two
  examples and the error case "the body changed since it was read"), `contracts.json` (`cue export`, v0.13.2),
  `ports.yaml` (`agent.publish`, `work.publish`, `work` io `git-host`), `wiring.yaml`. The hub copies in
  `se/internal/hub/contracts/` equal them. `ch6/i2/contracts.md`: the names table and the generated test list.
  `se/tests/contracts/cases.json` regenerated: 570 cases.
- `se/internal/issues/host.go`: `Host.RemoveLabel`. `fake.go`: `Fake.RemoveLabel`. `once.go`: `Once.Write(repo,
  number, body, hash)`, `Once.Label`, `Once.Comment`. `tool.go`: `Publisher` with `Serve`, `Raw` and `Ask`.
- `se/internal/io/forge/plan.go`: `Real.RemoveLabel`, `DELETE /repos/{o}/{r}/issues/{n}/labels/{name}`.
- `se/internal/vc/issues.go`: the new args and ops; `vc.Issues` with `Serve` and `Raw`.
- `se/internal/registry/manifests/work.yaml`: the command `plan publish` (tool only) and the parameter
  `plan.repos`. The fixtures `item/manifests-built-into-se.yaml` and `settings/all-defaults-from-manifests.yaml` are
  rewritten by their `-update` flags. `se/internal/msg/wiring_test.go`: 58 names.
- Tests: H11, H12 in `se/internal/io/forge/contract_test.go`; V12 to V16 in `se/internal/vc/issues_test.go`; P1, P2
  in `se/internal/issues/publish_test.go`. They claim the contract rows `CT.vc.host/issues.1` to `.5` and
  `CT.work.plan/publish.1` and `.2`: the first claimed rows of any element.

`gofmt`, `go vet ./...`, `GOOS=windows go vet ./...` and `go test ./...` in `se/` pass. With `SE_REAL=1`, the
read-only probe R1 passed (200, then 304, the rate count unchanged). The sandbox write test was not run.

### Differences from the design input

- C1 is not a Go test: no test runs `cue`. I ran `cue export` by hand and copied the result. The existing test
  `TestListEqualsContracts63` and `TestTableIsCurrent` caught the generated files.
- `Once.Label` gives the issue from its own read with the labels changed; it does not read the issue again.
- The plan/publish example names `outside: "git-host"` as the host/issues examples do.

### Findings for later packages

1. **HUB1.4:** bind `vc.Issues{Once, Repo}.Serve` and `issues.Publisher{Deps, Repos}.Serve` when `vc` and `work`
   start. `Repos` comes from the setting `plan.repos`.
2. **Contract owner:** `ports.yaml` says an outside thing is touched by one instance. `git-host` is now in the io
   of `vc` and of `work` (D2). Either the rule allows two writers of a forge, or the run of plan/publish moves to
   `vc`.
3. **Contract owner:** no test checks that `contracts.json` is the `cue export` of `contracts.cue`. A check with
   the CUE Go API would catch a hand edit.
4. **LN1, WQ2:** pass the item's `hash` on every body write. Without it, a hub restart between read and write hides
   a change.
5. **AT1.5:** IS1.1 F7 stays: `se/internal/io/forge` imports `se/internal/issues` for its types.

### Time

- Work: 50 min (design, contract edits, tests, build, write-up).
- Overhead: 25 min (reading the brief, records, IS1.1 and VC3.1; installing `cue`; merging the base; the full suite).
- Lost: 5 min (a wrong splice of the generated section of contracts.md; a name clash and a package-level variable
  caught by vet and `TestNoGlobalState`).
