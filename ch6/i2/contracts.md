# 6.3 Contracts between elements

Generated from the contracts that SE runs: `se/internal/msg/contracts.cue`, and the `examples.cue` and `module.yaml` of each module. Do not edit it: run `go run ./tests/contracts/write` in `se/`. A value has one writer and any number of readers; a request has any number of callers and one responder. Every message crosses the hub; no element names another. Each contract test runs in the element's own suite with the kit of MSG1, against the CUE contract of its name. No test needs judgement: each line below comes from a fixed rule per port direction (contract-language-research.md section 5).

Check: 0 errors, 16 known errors, 15 warnings. 27 values, 52 requests, 15 types, 19 instances, 17 outside things.

Counts: 124 examples, 25 error cases, 779 generated tests (187 responder, 293 caller, 58 writer, 241 reader), and 149 checks that are always on.

## Check

A known error stood there before this page read the contracts that SE runs. A new one is refused.

- known error: story-09-develop-and-release-se.md: the command "benchmark" reaches no name
- known error: story-16-use-a-tool-with-or-without-se.md: the page action "flow: open the file, give a token and the repository of the side project" reaches no name
- warning: the command "cfg renew" (cfg/renew) is in no story
- warning: the command "cfg reset" (cfg/reset) is in no story
- warning: the command "doc create" (doc/create) is in no story
- warning: the command "doc get" (doc/get) is in no story
- warning: the command "doc patch" (doc/patch) is in no story
- warning: the command "doc render" (doc/render) is in no story
- warning: the command "form" (pages/form) is in no story
- warning: the command "id" (ids/take) is in no story
- warning: the command "note done" (notes/done) is in no story
- warning: the command "note list" (notes/list) is in no story
- warning: the command "requirements" (items/requirements) is in no story
- warning: the command "retro answer" (retro/decide) is in no story
- warning: the command "services" (hub/services) is in no story
- warning: the command "snapshot" (pages/snapshot) is in no story
- warning: the command "trust" (doc/trust) is in no story
- known error: benchmark/history example "the history": from "se benchmark history" (story-09-develop-and-release-se) is no story line that reaches benchmark/history
- known error: benchmark/history example "the last three runs": from "se benchmark history --head 3" (story-09-develop-and-release-se) is no story line that reaches benchmark/history
- known error: benchmark/history example "a filter": from "se benchmark history status: released and model: opus*" (story-09-develop-and-release-se) is no story line that reaches benchmark/history
- known error: benchmark/run example "se benchmark run": from "se benchmark run" (story-09-develop-and-release-se) is no story line that reaches benchmark/run
- known error: benchmark/run example "se benchmark run --no-ask": from "se benchmark run --no-ask" (story-09-develop-and-release-se) is no story line that reaches benchmark/run
- known error: benchmark/run example "/se:benchmark": from "/se:benchmark" (story-09-develop-and-release-se) is no story line that reaches benchmark/run
- known error: checks/run example "a link to a file that is not there": the outside thing project-files is not in the io of checks
- known error: findings/se: no example
- known error: findings/settings: no example
- known error: log/read example "the overrides since the last retro": the outside thing state-folder is not in the io of log
- known error: notes/local example "a list of the kept notes": the outside thing state-folder is not in the io of log
- known error: notes/local example "a session without artifact tools": the outside thing state-folder is not in the io of log
- known error: push/package error case "the package branch moved": its ask meets assume, and its inputs equal an example
- known error: push/package error case "an open error finding": its ask meets assume, and its inputs equal an example

## The rules

- Responder, per request: one test per example; one per error case; one F64 test per example whose ask meets `act`; one for a newer major version.
- Caller, per caller instance: one test per example and one per error case. One proof test for a reserved act when the caller is not the agent. The check of every ask against `assume` is always on.
- Writer, per value: one test per example and one for the default. The check of every message against the invariant is always on.
- Reader, per reader instance: one test for the default, one per example, one for a newer major version. A reader of a family has the tests of the family, and each writer those of its member.
- The fake hub answers each call from the example's `calls` and fails the test on any other call. The one exception is `log/append`: the fake hub answers it for every caller, and a listed `log/append` call must happen.
- Where a scripted reply or a fake answer has a field that is only a constraint, the kit puts in a sample that meets it.
- An error case tests something no example tests: its ask breaks `assume`, or its inputs (given, outside, steps, calls, ask) differ from those of every example.
- Left out for now: the `rapid` test "answers any ask within assume" (open point 5 of the research).

## Choices

Choices between code that the contracts make (DEC-U34). No person reviews them.

- Errors and warnings: the agent writes each refusal in the Q5 form; where a story gives the refusal text, it is the cause.
- settings: `was` gives the value before a change (story 3.1, "was error").
- action: `proof` carries the proof of a person; guard/check refuses a reserved act without it.
- note: `op` (keep, return, delete, list, refresh) on an ask to a note store. list has the id and the session "*", refresh has none. notes/open and notes/mirror never carry `text`.
- finding: `id` and `step`; each findings value is a set keyed by `id`.
- package: `since` (the age in its state), `stream`, `reviewer`, `sync_points`, `green_points`; no estimate (DEC-U26).
- step: `changes` (the change requests placed in it) and `fixes`. A step is not started, in work, green, out of date or unknown. A gate is not ready, open, passed or failed.
- answer: `lines` holds a list, one line per entry (se help gate).
- Shapes: trace links and suspects per requirement, orphans and clipped as lists. result.duration is in seconds. state.values of release are phase, passes and fails. state.values of status are Q N S I W E C, project and step. item.fields of the manifests and the install record.
- Request args: as in each `assume`, from the story lines, names.yaml and the command line.
- Calls: the order in each example is the contract.
- items/put owners: learn writes docs/findings/ and .se/retros/. benchmark writes tools/benchmark/history/. process writes the rest of docs/. pages writes only the answer fields of a returned form.
- vc/read gives its result as an item: `fields` hold the log, the files or the remotes.
- An error case may end in an answer, not a refusal. This holds for main moved (fetch, merge, retest) and for a form answer the template does not allow (a finding).
- log/append: the fake hub answers it for every caller; a listed log/append call must happen.
- A chat setting from the shell is outside assume (a session setting needs a session), so the shell does not send it.
- benchmark/run without --no-ask answers with needs_person and the question "Run the benchmark on 0.4.0?".
- "Needs you:" at the end of each answer is the agent's prose, not a contract.
- Test data: the session/events example names its harness; fixture files are written by the owning packages.

## Names

| Name | Kind | Type | Writer or responder | Readers or callers | Examples | Error cases |
|---|---|---|---|---|---|---|
| `benchmark/advice` | value | answer | benchmark | agent, pages, shell | 1 | 0 |
| `benchmark/history` | request | request → answer | benchmark | agent, shell | 3 | 0 |
| `benchmark/run` | request | request → answer | benchmark | agent, shell | 3 | 0 |
| `cfg/get` | request | request → settings | settings | agent, pages, process, shell | 2 | 0 |
| `cfg/renew` | request (act) | request → answer | settings | shell | 1 | 0 |
| `cfg/reset` | request (act) | request → settings | settings | agent, shell | 2 | 0 |
| `cfg/set` | request (act) | request → settings | settings | agent, pages, shell | 7 | 3 |
| `checks/run` | request | request → item | checks | shell | 1 | 1 |
| `clock/minute` | value | state | clock | checks, work | 1 | 0 |
| `doc/create` | request | request → answer | sedoc | agent, pages, settings, shell | 1 | 1 |
| `doc/get` | request | request → answer | sedoc | agent, pages, settings, shell | 1 | 1 |
| `doc/move` | request | request → answer | sedoc | settings | 1 | 0 |
| `doc/patch` | request | request → answer | sedoc | agent, pages, settings, shell | 1 | 1 |
| `doc/render` | request | request → answer | sedoc | agent, shell | 1 | 0 |
| `doc/trust` | request (act) | request → answer | sedoc | shell | 1 | 0 |
| `files/changed` | value | state | items | checks, settings, toolfile | 1 | 0 |
| `files/since` | request | request → item | items | checks | 1 | 0 |
| `findings/checks` | value | finding | checks | agent, checks, pages, shell, work | 1 | 0 |
| `findings/hub` | value | finding | hub | agent, checks, pages, shell, work | 1 | 0 |
| `findings/install` | value | finding | install | agent, checks, pages, shell, work | 1 | 0 |
| `findings/items` | value | finding | items | agent, checks, pages, shell, work | 1 | 0 |
| `findings/process` | value | finding | process | agent, checks, pages, shell, work | 1 | 0 |
| `findings/se` | value | finding | checks | agent, checks, pages, shell, work | 0 | 0 |
| `findings/settings` | value | finding | settings | agent, checks, pages, shell, work | 0 | 0 |
| `findings/toolfile` | value | finding | toolfile | agent, checks, pages, shell, work | 1 | 0 |
| `guard/check` | request | action → verdict | process | agent, checks, settings, shell, work | 2 | 2 |
| `help/ask` | request | request → answer | help | agent, shell | 6 | 0 |
| `host/issues` | request | request → item | vc | learn, work | 3 | 1 |
| `hub/services` | request | request → answer | hub | agent, process, shell | 1 | 0 |
| `ids/take` | request | request → answer | vc | agent, shell | 1 | 1 |
| `install/record` | value | item | install | agent, process, settings | 1 | 0 |
| `items/changed` | value | item | items | checks, pages, process, work | 1 | 0 |
| `items/get` | request | request → item | items | pages | 4 | 0 |
| `items/ids` | request | request → item | items | checks, vc | 2 | 0 |
| `items/put` | request | request → item | items | benchmark, learn, pages, process | 1 | 2 |
| `items/query` | request | request → item | items | benchmark, checks, help, pages, process, work | 1 | 0 |
| `items/requirements` | request | request → answer | items | shell | 1 | 0 |
| `joins/compared` | value | state | checks | checks | 1 | 0 |
| `log/append` | request | log → answer | log | agent, benchmark, checks, items, learn, pages, process, programs, settings, vc, work | 1 | 0 |
| `log/read` | request | request → log | log | benchmark, learn | 1 | 0 |
| `next/get` | request | request → answer | work | agent, shell | 3 | 0 |
| `notes/add` | request | request → answer | learn | agent, pages, shell | 2 | 0 |
| `notes/artifact` | request | note → note | agent | learn | 2 | 1 |
| `notes/collect` | request | request → answer | learn | process, work | 1 | 0 |
| `notes/done` | request | request → answer | learn | agent, shell | 1 | 0 |
| `notes/list` | request | request → note | learn | pages, shell | 1 | 0 |
| `notes/local` | request | note → note | log | learn | 2 | 0 |
| `notes/mirror` | value | note | agent | learn | 1 | 0 |
| `notes/open` | value | note | learn | agent, pages, process, work | 1 | 0 |
| `pages/form` | request | request → answer | pages | agent, shell | 1 | 1 |
| `pages/import` | request | request → answer | pages | agent, shell | 1 | 1 |
| `pages/open` | request | request → answer | pages | agent, shell | 2 | 0 |
| `pages/snapshot` | request | request → answer | pages | agent, shell | 1 | 1 |
| `person/ask` | request | request → answer | agent | learn | 1 | 0 |
| `plan/bless` | request (act) | request → verdict | work | pages | 1 | 0 |
| `plan/schedule` | value | package | work | pages | 2 | 0 |
| `programs/run` | request | request → answer | programs | checks, learn | 1 | 0 |
| `project/new` | request | request → answer | process | agent, shell | 2 | 1 |
| `push/package` | request | request → verdict | work | agent, shell | 1 | 2 |
| `registry/manifests` | value | item | toolfile | agent, help, settings, shell | 1 | 0 |
| `release/confirm` | request (act) | request → verdict | checks | pages, shell | 2 | 0 |
| `release/start` | request | request → answer | checks | agent, shell | 3 | 0 |
| `release/status` | value | state | checks | agent, benchmark, checks, pages, shell | 1 | 0 |
| `results/tests` | value | result | checks | pages, work | 1 | 0 |
| `retro/decide` | request | request → answer | learn | agent | 1 | 0 |
| `retro/run` | request | request → answer | learn | agent, shell | 1 | 0 |
| `session/events` | value | session | agent | learn, work | 1 | 0 |
| `session/start` | request | request → session | agent | work | 1 | 0 |
| `settings/effective` | value | settings | settings | agent, checks, help, hub, items, learn, pages, process, shell, toolfile, work | 1 | 0 |
| `steps/gates` | value | step | process | pages, work | 3 | 0 |
| `steps/resolved` | value | step | process | agent, items, pages, work | 2 | 0 |
| `tool/run` | request | request → answer | toolfile | agent, shell | 1 | 0 |
| `trace/current` | value | trace | checks | pages, work | 2 | 0 |
| `vc/read` | request | request → item | vc | checks, install, items, sedoc, work | 2 | 1 |
| `vc/write` | request | request → answer | vc | checks, process, work | 2 | 4 |
| `work/bless` | request (act) | request → verdict | work | pages | 6 | 0 |
| `work/packages` | value | package | work | pages, work | 2 | 0 |
| `work/send-back` | request | request → answer | work | pages | 1 | 0 |
| `work/state` | value | state | work | agent, pages, process, shell | 1 | 0 |

## Contract tests per instance

### agent (Agent binding): 112 tests

- `benchmark/advice`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "advice at the release of 0.4.0" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `benchmark/history`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "the history": the fake responder gives it; the caller does not fail
  - Takes the answer of example "the last three runs": the fake responder gives it; the caller does not fail
  - Takes the answer of example "a filter": the fake responder gives it; the caller does not fail
- `benchmark/run`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "se benchmark run": the fake responder gives it; the caller does not fail
  - Takes the answer of example "se benchmark run --no-ask": the fake responder gives it; the caller does not fail
  - Takes the answer of example "/se:benchmark": the fake responder gives it; the caller does not fail
- `cfg/get`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "one key": the fake responder gives it; the caller does not fail
  - Takes the answer of example "every key": the fake responder gives it; the caller does not fail
- `cfg/reset`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "a chat setting taken back": the fake responder gives it; the caller does not fail
  - Takes the answer of example "a project setting": the fake responder gives it; the caller does not fail
- `cfg/set`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "a chat setting": the fake responder gives it; the caller does not fail
  - Takes the answer of example "twelve chat settings in a batch": the fake responder gives it; the caller does not fail
  - Takes the answer of example "a project setting from the shell": the fake responder gives it; the caller does not fail
  - Takes the answer of example "every guard off for the chat": the fake responder gives it; the caller does not fail
  - Takes the answer of example "a guard off for the project": the fake responder gives it; the caller does not fail
  - Takes the answer of example "a component off for the project": the fake responder gives it; the caller does not fail
  - Takes the answer of example "the deadline": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "project scope from an agent": its cause, expectation and remedy reach the output unchanged (Q5)
  - Passes on the refusal of error case "two matches without --batch": its cause, expectation and remedy reach the output unchanged (Q5)
  - Passes on the refusal of error case "a chat setting from the shell": its cause, expectation and remedy reach the output unchanged (Q5)
- `doc/create`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "an agent creates the transport matrix": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "a mark the template does not allow": its cause, expectation and remedy reach the output unchanged (Q5)
- `doc/get`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "the agent reads the matrix": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "a home a person broke": its cause, expectation and remedy reach the output unchanged (Q5)
- `doc/patch`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "an agent fixes a mark on its base": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "a stale base": its cause, expectation and remedy reach the output unchanged (Q5)
- `doc/render`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "the person renders the matrix": the fake responder gives it; the caller does not fail
- `findings/*`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "a link that names no item" (MSG1 `Expects`)
  - Reads example "the port of the local door is taken" (MSG1 `Expects`)
  - Reads example "the project needs SE 0.10" (MSG1 `Expects`)
  - Reads example "bad YAML in F12" (MSG1 `Expects`)
  - Reads example "an output of step 6.3 is missing" (MSG1 `Expects`)
  - Reads example "a tool file with another hash" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `guard/check`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "a force push by the agent": the fake responder gives it; the caller does not fail
  - Takes the answer of example "a bless by the agent": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "an unknown actor or a missing proof": its cause, expectation and remedy reach the output unchanged (Q5)
  - Passes on the refusal of error case "a missing proof": its cause, expectation and remedy reach the output unchanged (Q5)
- `help/ask`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "the general help": the fake responder gives it; the caller does not fail
  - Takes the answer of example "how does a step work": the fake responder gives it; the caller does not fail
  - Takes the answer of example "what is DSM, in the chat": the fake responder gives it; the caller does not fail
  - Takes the answer of example "what is DSM, in the shell": the fake responder gives it; the caller does not fail
  - Takes the answer of example "gate has no exact entry": the fake responder gives it; the caller does not fail
  - Takes the answer of example "what do we do next": the fake responder gives it; the caller does not fail
- `hub/services`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "se services": the fake responder gives it; the caller does not fail
- `ids/take`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "two requirement IDs": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "an unknown prefix with no description": its cause, expectation and remedy reach the output unchanged (Q5)
- `install/record`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "an update is out" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `log/append`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "an operation": the fake responder gives it; the caller does not fail
- `next/get`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "/se:next in story 3": the fake responder gives it; the caller does not fail
  - Takes the answer of example "se next": the fake responder gives it; the caller does not fail
  - Takes the answer of example "/se:next with CR-4": the fake responder gives it; the caller does not fail
- `notes/add`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "a note on the climate chamber": the fake responder gives it; the caller does not fail
  - Takes the answer of example "a note on the examples": the fake responder gives it; the caller does not fail
- `notes/artifact`
  - Answers example "Learn asks for a refresh of the mirror": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Answers example "Learn stores a note": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses error case "the harness has no artifact tools": a refusal with Q5 that meets the case. Nothing is written
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `notes/done`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "a comment is worked in": the fake responder gives it; the caller does not fail
- `notes/mirror`
  - Writes example "two notes in the artifact": the value holds a message that meets then and the invariant
  - Writes the default: with only the inputs of the default, the value equals the default
  - Writes within the invariant: the kit checks every message the instance writes
- `notes/open`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "two open notes" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `pages/form`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "se form form-pugh.html --to docs/store.md": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "no file for a new document": its cause, expectation and remedy reach the output unchanged (Q5)
- `pages/import`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "se review import a.html b.html": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "no copy names its page": its cause, expectation and remedy reach the output unchanged (Q5)
- `pages/open`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "se cockpit": the fake responder gives it; the caller does not fail
  - Takes the answer of example "/se:cockpit": the fake responder gives it; the caller does not fail
- `pages/snapshot`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "se snapshot status": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "a page with no rule": its cause, expectation and remedy reach the output unchanged (Q5)
- `person/ask`
  - Answers example "the retro asks before it builds a tool": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `project/new`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "brake-test-rig": the fake responder gives it; the caller does not fail
  - Takes the answer of example "a module": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "the folder is already a Git repository": its cause, expectation and remedy reach the output unchanged (Q5)
- `push/package`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "the agent pushes WP-12": the fake responder gives it; the caller does not fail
  - Takes the answer of error case "the package branch moved"
  - Takes the answer of error case "an open error finding"
- `registry/manifests`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "se -h" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `release/start`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "/se:release": the fake responder gives it; the caller does not fail
  - Takes the answer of example "se release": the fake responder gives it; the caller does not fail
  - Takes the answer of example "se release of SE 0.4.0": the fake responder gives it; the caller does not fail
- `release/status`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "a failing release" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `retro/decide`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "bless decision 2": the fake responder gives it; the caller does not fail
- `retro/run`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "/se:retro": the fake responder gives it; the caller does not fail
- `session/events`
  - Writes example "a compaction": the value holds a message that meets then and the invariant
  - Writes the default: with only the inputs of the default, the value equals the default
  - Writes within the invariant: the kit checks every message the instance writes
- `session/start`
  - Answers example "a worker for WP-12": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `settings/effective`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "a session setting" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `steps/resolved`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "step 6.3 in work" (MSG1 `Expects`)
  - Reads example "CR-4 at chapter 3" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `tool/run`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "a tool of the project, run by an agent": the fake responder gives it; the caller does not fail
- `work/state`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "se status" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5

### checks (Checks): 77 tests

- `checks/run`
  - Answers example "a link to a file that is not there": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses error case "the item index does not answer": a refusal with Q5 that meets the case. Nothing is written
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `clock/minute`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "09:12" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `files/changed`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "an edit of a.go" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `files/since`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "an item that another names goes": the fake responder gives it; the caller does not fail
- `findings/*`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "a link that names no item" (MSG1 `Expects`)
  - Reads example "the port of the local door is taken" (MSG1 `Expects`)
  - Reads example "the project needs SE 0.10" (MSG1 `Expects`)
  - Reads example "bad YAML in F12" (MSG1 `Expects`)
  - Reads example "an output of step 6.3 is missing" (MSG1 `Expects`)
  - Reads example "a tool file with another hash" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "a link that names no item" (MSG1 `Expects`)
  - Reads example "the port of the local door is taken" (MSG1 `Expects`)
  - Reads example "the project needs SE 0.10" (MSG1 `Expects`)
  - Reads example "bad YAML in F12" (MSG1 `Expects`)
  - Reads example "an output of step 6.3 is missing" (MSG1 `Expects`)
  - Reads example "a tool file with another hash" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `findings/checks`
  - Writes example "a link that names no item": the value holds a message that meets then and the invariant
  - Writes the default: with only the inputs of the default, the value equals the default
  - Writes within the invariant: the kit checks every message the instance writes
- `findings/se`
  - Writes the default: with only the inputs of the default, the value equals the default
  - Writes within the invariant: the kit checks every message the instance writes
- `guard/check`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "a force push by the agent": the fake responder gives it; the caller does not fail
  - Takes the answer of example "a bless by the agent": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "an unknown actor or a missing proof": its cause, expectation and remedy reach the output unchanged (Q5)
  - Passes on the refusal of error case "a missing proof": its cause, expectation and remedy reach the output unchanged (Q5)
- `items/changed`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "a hand edit of F12" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `items/ids`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "two items with one ID": the fake responder gives it; the caller does not fail
  - Takes the answer of example "new IDs of a prefix": the fake responder gives it; the caller does not fail
- `items/query`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "the interface requirements": the fake responder gives it; the caller does not fail
- `joins/compared`
  - Writes example "a push that brought one join": the value holds a message that meets then and the invariant
  - Writes the default: with only the inputs of the default, the value equals the default
  - Writes within the invariant: the kit checks every message the instance writes
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "a push that brought one join" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `log/append`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "an operation": the fake responder gives it; the caller does not fail
- `programs/run`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "vale on the changed prose": the fake responder gives it; the caller does not fail
- `release/confirm`
  - Answers example "press Release 1.2.0": the answer meets guarantee and the example; the calls are the scripted ones, in order; writes release/status
  - Answers example "y at the shell prompt": the answer meets guarantee and the example; the calls are the scripted ones, in order; writes release/status
  - Refuses an agent (F64): example "press Release 1.2.0" with actor agent and no proof. It gives a refusal with Q5. Its remedy names "press "Release". Nothing is written
  - Refuses an agent (F64): example "y at the shell prompt" with actor agent and no proof. It gives a refusal with Q5. Its remedy names "press "Release". Nothing is written
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `release/start`
  - Answers example "/se:release": the answer meets guarantee and the example; the calls are the scripted ones, in order; writes release/status
  - Answers example "se release": the answer meets guarantee and the example; the calls are the scripted ones, in order; writes release/status
  - Answers example "se release of SE 0.4.0": the answer meets guarantee and the example; the calls are the scripted ones, in order; writes release/status
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `release/status`
  - Writes example "a failing release": the value holds a message that meets then and the invariant
  - Writes the default: with only the inputs of the default, the value equals the default
  - Writes within the invariant: the kit checks every message the instance writes
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "a failing release" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `results/tests`
  - Writes example "row 4 of story 3 passes": the value holds a message that meets then and the invariant
  - Writes the default: with only the inputs of the default, the value equals the default
  - Writes within the invariant: the kit checks every message the instance writes
- `settings/effective`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "a session setting" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `trace/current`
  - Writes example "F12 has 2 suspects": the value holds a message that meets then and the invariant
  - Writes example "the trace after CR-4": the value holds a message that meets then and the invariant
  - Writes the default: with only the inputs of the default, the value equals the default
  - Writes within the invariant: the kit checks every message the instance writes
- `vc/read`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "the remotes": the fake responder gives it; the caller does not fail
  - Takes the answer of example "the newest commit": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "a ref with no commit": its cause, expectation and remedy reach the output unchanged (Q5)
- `vc/write`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "merge WP-12 onto main": the fake responder gives it; the caller does not fail
  - Takes the answer of example "a new sandbox project": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "a Git repository exists here": its cause, expectation and remedy reach the output unchanged (Q5)
  - Passes on the refusal of error case "no GitHub token": its cause, expectation and remedy reach the output unchanged (Q5)
  - Passes on the refusal of error case "the repository name is taken": its cause, expectation and remedy reach the output unchanged (Q5)
  - Passes on the refusal of error case "the remote moved": its cause, expectation and remedy reach the output unchanged (Q5)

### shell (Command line): 101 tests

- `benchmark/advice`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "advice at the release of 0.4.0" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `benchmark/history`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "the history": the fake responder gives it; the caller does not fail
  - Takes the answer of example "the last three runs": the fake responder gives it; the caller does not fail
  - Takes the answer of example "a filter": the fake responder gives it; the caller does not fail
- `benchmark/run`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "se benchmark run": the fake responder gives it; the caller does not fail
  - Takes the answer of example "se benchmark run --no-ask": the fake responder gives it; the caller does not fail
  - Takes the answer of example "/se:benchmark": the fake responder gives it; the caller does not fail
- `cfg/get`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "one key": the fake responder gives it; the caller does not fail
  - Takes the answer of example "every key": the fake responder gives it; the caller does not fail
- `cfg/renew`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Sends proof for an act: an ask that meets act carries proof (shell prompt, typed command)
  - Takes the answer of example "no old key": the fake responder gives it; the caller does not fail
- `cfg/reset`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Sends proof for an act: an ask that meets act carries proof (shell prompt, typed command)
  - Takes the answer of example "a chat setting taken back": the fake responder gives it; the caller does not fail
  - Takes the answer of example "a project setting": the fake responder gives it; the caller does not fail
- `cfg/set`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Sends proof for an act: an ask that meets act carries proof (shell prompt, typed command)
  - Takes the answer of example "a chat setting": the fake responder gives it; the caller does not fail
  - Takes the answer of example "twelve chat settings in a batch": the fake responder gives it; the caller does not fail
  - Takes the answer of example "a project setting from the shell": the fake responder gives it; the caller does not fail
  - Takes the answer of example "every guard off for the chat": the fake responder gives it; the caller does not fail
  - Takes the answer of example "a guard off for the project": the fake responder gives it; the caller does not fail
  - Takes the answer of example "a component off for the project": the fake responder gives it; the caller does not fail
  - Takes the answer of example "the deadline": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "project scope from an agent": its cause, expectation and remedy reach the output unchanged (Q5)
  - Passes on the refusal of error case "two matches without --batch": its cause, expectation and remedy reach the output unchanged (Q5)
  - Passes on the refusal of error case "a chat setting from the shell": its cause, expectation and remedy reach the output unchanged (Q5)
- `checks/run`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "a link to a file that is not there": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "the item index does not answer": its cause, expectation and remedy reach the output unchanged (Q5)
- `doc/create`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "an agent creates the transport matrix": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "a mark the template does not allow": its cause, expectation and remedy reach the output unchanged (Q5)
- `doc/get`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "the agent reads the matrix": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "a home a person broke": its cause, expectation and remedy reach the output unchanged (Q5)
- `doc/patch`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "an agent fixes a mark on its base": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "a stale base": its cause, expectation and remedy reach the output unchanged (Q5)
- `doc/render`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "the person renders the matrix": the fake responder gives it; the caller does not fail
- `doc/trust`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Sends proof for an act: an ask that meets act carries proof (shell prompt, typed command)
  - Takes the answer of example "the person asks for the hash of a company module": the fake responder gives it; the caller does not fail
- `findings/*`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "a link that names no item" (MSG1 `Expects`)
  - Reads example "the port of the local door is taken" (MSG1 `Expects`)
  - Reads example "the project needs SE 0.10" (MSG1 `Expects`)
  - Reads example "bad YAML in F12" (MSG1 `Expects`)
  - Reads example "an output of step 6.3 is missing" (MSG1 `Expects`)
  - Reads example "a tool file with another hash" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `guard/check`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "a force push by the agent": the fake responder gives it; the caller does not fail
  - Takes the answer of example "a bless by the agent": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "an unknown actor or a missing proof": its cause, expectation and remedy reach the output unchanged (Q5)
  - Passes on the refusal of error case "a missing proof": its cause, expectation and remedy reach the output unchanged (Q5)
- `help/ask`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "the general help": the fake responder gives it; the caller does not fail
  - Takes the answer of example "how does a step work": the fake responder gives it; the caller does not fail
  - Takes the answer of example "what is DSM, in the chat": the fake responder gives it; the caller does not fail
  - Takes the answer of example "what is DSM, in the shell": the fake responder gives it; the caller does not fail
  - Takes the answer of example "gate has no exact entry": the fake responder gives it; the caller does not fail
  - Takes the answer of example "what do we do next": the fake responder gives it; the caller does not fail
- `hub/services`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "se services": the fake responder gives it; the caller does not fail
- `ids/take`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "two requirement IDs": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "an unknown prefix with no description": its cause, expectation and remedy reach the output unchanged (Q5)
- `items/requirements`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "the interface requirements as a list": the fake responder gives it; the caller does not fail
- `next/get`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "/se:next in story 3": the fake responder gives it; the caller does not fail
  - Takes the answer of example "se next": the fake responder gives it; the caller does not fail
  - Takes the answer of example "/se:next with CR-4": the fake responder gives it; the caller does not fail
- `notes/add`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "a note on the climate chamber": the fake responder gives it; the caller does not fail
  - Takes the answer of example "a note on the examples": the fake responder gives it; the caller does not fail
- `notes/done`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "a comment is worked in": the fake responder gives it; the caller does not fail
- `notes/list`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "a click on N": the fake responder gives it; the caller does not fail
- `pages/form`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "se form form-pugh.html --to docs/store.md": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "no file for a new document": its cause, expectation and remedy reach the output unchanged (Q5)
- `pages/import`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "se review import a.html b.html": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "no copy names its page": its cause, expectation and remedy reach the output unchanged (Q5)
- `pages/open`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "se cockpit": the fake responder gives it; the caller does not fail
  - Takes the answer of example "/se:cockpit": the fake responder gives it; the caller does not fail
- `pages/snapshot`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "se snapshot status": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "a page with no rule": its cause, expectation and remedy reach the output unchanged (Q5)
- `project/new`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "brake-test-rig": the fake responder gives it; the caller does not fail
  - Takes the answer of example "a module": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "the folder is already a Git repository": its cause, expectation and remedy reach the output unchanged (Q5)
- `push/package`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "the agent pushes WP-12": the fake responder gives it; the caller does not fail
  - Takes the answer of error case "the package branch moved"
  - Takes the answer of error case "an open error finding"
- `registry/manifests`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "se -h" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `release/confirm`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Sends proof for an act: an ask that meets act carries proof (shell prompt, typed command)
  - Takes the answer of example "press Release 1.2.0": the fake responder gives it; the caller does not fail
  - Takes the answer of example "y at the shell prompt": the fake responder gives it; the caller does not fail
- `release/start`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "/se:release": the fake responder gives it; the caller does not fail
  - Takes the answer of example "se release": the fake responder gives it; the caller does not fail
  - Takes the answer of example "se release of SE 0.4.0": the fake responder gives it; the caller does not fail
- `release/status`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "a failing release" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `retro/run`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "/se:retro": the fake responder gives it; the caller does not fail
- `settings/effective`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "a session setting" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `tool/run`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "a tool of the project, run by an agent": the fake responder gives it; the caller does not fail
- `work/state`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "se status" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5

### help (Help): 14 tests

- `help/ask`
  - Answers example "the general help": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Answers example "how does a step work": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Answers example "what is DSM, in the chat": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Answers example "what is DSM, in the shell": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Answers example "gate has no exact entry": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Answers example "what do we do next": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `items/query`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "the interface requirements": the fake responder gives it; the caller does not fail
- `registry/manifests`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "se -h" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `settings/effective`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "a session setting" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5

### hub (Hub): 7 tests

- `findings/hub`
  - Writes example "the port of the local door is taken": the value holds a message that meets then and the invariant
  - Writes the default: with only the inputs of the default, the value equals the default
  - Writes within the invariant: the kit checks every message the instance writes
- `hub/services`
  - Answers example "se services": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `settings/effective`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "a session setting" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5

### install (Installation): 7 tests

- `findings/install`
  - Writes example "the project needs SE 0.10": the value holds a message that meets then and the invariant
  - Writes the default: with only the inputs of the default, the value equals the default
  - Writes within the invariant: the kit checks every message the instance writes
- `install/record`
  - Writes example "an update is out": the value holds a message that meets then and the invariant
  - Writes the default: with only the inputs of the default, the value equals the default
  - Writes within the invariant: the kit checks every message the instance writes
- `vc/read`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "the remotes": the fake responder gives it; the caller does not fail
  - Takes the answer of example "the newest commit": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "a ref with no commit": its cause, expectation and remedy reach the output unchanged (Q5)

### items (Items): 35 tests

- `files/changed`
  - Writes example "an edit of a.go": the value holds a message that meets then and the invariant
  - Writes the default: with only the inputs of the default, the value equals the default
  - Writes within the invariant: the kit checks every message the instance writes
- `files/since`
  - Answers example "an item that another names goes": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `findings/items`
  - Writes example "bad YAML in F12": the value holds a message that meets then and the invariant
  - Writes the default: with only the inputs of the default, the value equals the default
  - Writes within the invariant: the kit checks every message the instance writes
- `items/changed`
  - Writes example "a hand edit of F12": the value holds a message that meets then and the invariant
  - Writes the default: with only the inputs of the default, the value equals the default
  - Writes within the invariant: the kit checks every message the instance writes
- `items/get`
  - Answers example "open WP-12": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Answers example "the design input of WP-12": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Answers example "open WP-14": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Answers example "the review of gate 6": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `items/ids`
  - Answers example "two items with one ID": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Answers example "new IDs of a prefix": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `items/put`
  - Answers example "a field report without an issue": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses error case "a path the caller does not own": a refusal with Q5 that meets the case. Nothing is written
  - Answers error case "an answer the template does not allow": the answer meets guarantee and the case; writes findings/items
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `items/query`
  - Answers example "the interface requirements": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `items/requirements`
  - Answers example "the interface requirements as a list": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `log/append`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "an operation": the fake responder gives it; the caller does not fail
- `settings/effective`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "a session setting" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `steps/resolved`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "step 6.3 in work" (MSG1 `Expects`)
  - Reads example "CR-4 at chapter 3" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `vc/read`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "the remotes": the fake responder gives it; the caller does not fail
  - Takes the answer of example "the newest commit": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "a ref with no commit": its cause, expectation and remedy reach the output unchanged (Q5)

### learn (Learn): 40 tests

- `host/issues`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "the field report on the package issue": the fake responder gives it; the caller does not fail
  - Takes the answer of example "the worker sets its state label": the fake responder gives it; the caller does not fail
  - Takes the answer of example "the dispatcher comments": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "the body changed since it was read": its cause, expectation and remedy reach the output unchanged (Q5)
- `items/put`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "a field report without an issue": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "a path the caller does not own": its cause, expectation and remedy reach the output unchanged (Q5)
  - Takes the answer of error case "an answer the template does not allow"
- `log/append`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "an operation": the fake responder gives it; the caller does not fail
- `log/read`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "the overrides since the last retro": the fake responder gives it; the caller does not fail
- `notes/add`
  - Answers example "a note on the climate chamber": the answer meets guarantee and the example; the calls are the scripted ones, in order; writes notes/open
  - Answers example "a note on the examples": the answer meets guarantee and the example; the calls are the scripted ones, in order; writes notes/open
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `notes/artifact`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "Learn asks for a refresh of the mirror": the fake responder gives it; the caller does not fail
  - Takes the answer of example "Learn stores a note": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "the harness has no artifact tools": its cause, expectation and remedy reach the output unchanged (Q5)
- `notes/collect`
  - Answers example "a worker finishes WP-12": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `notes/done`
  - Answers example "a comment is worked in": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `notes/list`
  - Answers example "a click on N": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `notes/local`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "a list of the kept notes": the fake responder gives it; the caller does not fail
  - Takes the answer of example "a session without artifact tools": the fake responder gives it; the caller does not fail
- `notes/mirror`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "two notes in the artifact" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `notes/open`
  - Writes example "two open notes": the value holds a message that meets then and the invariant
  - Writes the default: with only the inputs of the default, the value equals the default
  - Writes within the invariant: the kit checks every message the instance writes
- `person/ask`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "the retro asks before it builds a tool": the fake responder gives it; the caller does not fail
- `programs/run`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "vale on the changed prose": the fake responder gives it; the caller does not fail
- `retro/decide`
  - Answers example "bless decision 2": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `retro/run`
  - Answers example "/se:retro": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `session/events`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "a compaction" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `settings/effective`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "a session setting" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5

### log (Log): 7 tests

- `log/append`
  - Answers example "an operation": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `log/read`
  - Answers example "the overrides since the last retro": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `notes/local`
  - Answers example "a list of the kept notes": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Answers example "a session without artifact tools": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)

### pages (Pages): 106 tests

- `benchmark/advice`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "advice at the release of 0.4.0" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `cfg/get`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "one key": the fake responder gives it; the caller does not fail
  - Takes the answer of example "every key": the fake responder gives it; the caller does not fail
- `cfg/set`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Sends proof for an act: an ask that meets act carries proof (page button)
  - Takes the answer of example "a chat setting": the fake responder gives it; the caller does not fail
  - Takes the answer of example "twelve chat settings in a batch": the fake responder gives it; the caller does not fail
  - Takes the answer of example "a project setting from the shell": the fake responder gives it; the caller does not fail
  - Takes the answer of example "every guard off for the chat": the fake responder gives it; the caller does not fail
  - Takes the answer of example "a guard off for the project": the fake responder gives it; the caller does not fail
  - Takes the answer of example "a component off for the project": the fake responder gives it; the caller does not fail
  - Takes the answer of example "the deadline": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "project scope from an agent": its cause, expectation and remedy reach the output unchanged (Q5)
  - Passes on the refusal of error case "two matches without --batch": its cause, expectation and remedy reach the output unchanged (Q5)
  - Passes on the refusal of error case "a chat setting from the shell": its cause, expectation and remedy reach the output unchanged (Q5)
- `doc/create`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "an agent creates the transport matrix": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "a mark the template does not allow": its cause, expectation and remedy reach the output unchanged (Q5)
- `doc/get`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "the agent reads the matrix": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "a home a person broke": its cause, expectation and remedy reach the output unchanged (Q5)
- `doc/patch`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "an agent fixes a mark on its base": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "a stale base": its cause, expectation and remedy reach the output unchanged (Q5)
- `findings/*`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "a link that names no item" (MSG1 `Expects`)
  - Reads example "the port of the local door is taken" (MSG1 `Expects`)
  - Reads example "the project needs SE 0.10" (MSG1 `Expects`)
  - Reads example "bad YAML in F12" (MSG1 `Expects`)
  - Reads example "an output of step 6.3 is missing" (MSG1 `Expects`)
  - Reads example "a tool file with another hash" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `items/changed`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "a hand edit of F12" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `items/get`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "open WP-12": the fake responder gives it; the caller does not fail
  - Takes the answer of example "the design input of WP-12": the fake responder gives it; the caller does not fail
  - Takes the answer of example "open WP-14": the fake responder gives it; the caller does not fail
  - Takes the answer of example "the review of gate 6": the fake responder gives it; the caller does not fail
- `items/put`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "a field report without an issue": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "a path the caller does not own": its cause, expectation and remedy reach the output unchanged (Q5)
  - Takes the answer of error case "an answer the template does not allow"
- `items/query`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "the interface requirements": the fake responder gives it; the caller does not fail
- `log/append`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "an operation": the fake responder gives it; the caller does not fail
- `notes/add`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "a note on the climate chamber": the fake responder gives it; the caller does not fail
  - Takes the answer of example "a note on the examples": the fake responder gives it; the caller does not fail
- `notes/list`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "a click on N": the fake responder gives it; the caller does not fail
- `notes/open`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "two open notes" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `pages/form`
  - Answers example "se form form-pugh.html --to docs/store.md": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses error case "no file for a new document": a refusal with Q5 that meets the case. Nothing is written
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `pages/import`
  - Answers example "se review import a.html b.html": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses error case "no copy names its page": a refusal with Q5 that meets the case. Nothing is written
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `pages/open`
  - Answers example "se cockpit": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Answers example "/se:cockpit": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `pages/snapshot`
  - Answers example "se snapshot status": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses error case "a page with no rule": a refusal with Q5 that meets the case. Nothing is written
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `plan/bless`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Sends proof for an act: an ask that meets act carries proof (page button)
  - Takes the answer of example "bless the plan": the fake responder gives it; the caller does not fail
- `plan/schedule`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "the progress map" (MSG1 `Expects`)
  - Reads example "the progress map of the streams" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `release/confirm`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Sends proof for an act: an ask that meets act carries proof (page button)
  - Takes the answer of example "press Release 1.2.0": the fake responder gives it; the caller does not fail
  - Takes the answer of example "y at the shell prompt": the fake responder gives it; the caller does not fail
- `release/status`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "a failing release" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `results/tests`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "row 4 of story 3 passes" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `settings/effective`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "a session setting" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `steps/gates`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "gate 6 open" (MSG1 `Expects`)
  - Reads example "the process view with CR-4" (MSG1 `Expects`)
  - Reads example "the process view at gate 6" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `steps/resolved`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "step 6.3 in work" (MSG1 `Expects`)
  - Reads example "CR-4 at chapter 3" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `trace/current`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "F12 has 2 suspects" (MSG1 `Expects`)
  - Reads example "the trace after CR-4" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `work/bless`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Sends proof for an act: an ask that meets act carries proof (page button)
  - Takes the answer of example "the design input of WP-12": the fake responder gives it; the caller does not fail
  - Takes the answer of example "the output of WP-12": the fake responder gives it; the caller does not fail
  - Takes the answer of example "the issue that puts F12 into the backlog": the fake responder gives it; the caller does not fail
  - Takes the answer of example "the issue of gate 6": the fake responder gives it; the caller does not fail
  - Takes the answer of example "the architecture": the fake responder gives it; the caller does not fail
  - Takes the answer of example "the inputs of WP-15 to WP-19": the fake responder gives it; the caller does not fail
- `work/packages`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "WP-12 output waiting" (MSG1 `Expects`)
  - Reads example "the queue" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `work/send-back`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "the cold start case is missing": the fake responder gives it; the caller does not fail
- `work/state`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "se status" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5

### process (Process steps): 48 tests

- `cfg/get`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "one key": the fake responder gives it; the caller does not fail
  - Takes the answer of example "every key": the fake responder gives it; the caller does not fail
- `findings/process`
  - Writes example "an output of step 6.3 is missing": the value holds a message that meets then and the invariant
  - Writes the default: with only the inputs of the default, the value equals the default
  - Writes within the invariant: the kit checks every message the instance writes
- `guard/check`
  - Answers example "a force push by the agent": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Answers example "a bless by the agent": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses error case "an unknown actor or a missing proof": a refusal with Q5 that meets the case. Nothing is written
  - Refuses error case "a missing proof": a refusal with Q5 that meets the case. Nothing is written
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `hub/services`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "se services": the fake responder gives it; the caller does not fail
- `install/record`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "an update is out" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `items/changed`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "a hand edit of F12" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `items/put`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "a field report without an issue": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "a path the caller does not own": its cause, expectation and remedy reach the output unchanged (Q5)
  - Takes the answer of error case "an answer the template does not allow"
- `items/query`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "the interface requirements": the fake responder gives it; the caller does not fail
- `log/append`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "an operation": the fake responder gives it; the caller does not fail
- `notes/collect`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "a worker finishes WP-12": the fake responder gives it; the caller does not fail
- `notes/open`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "two open notes" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `project/new`
  - Answers example "brake-test-rig": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Answers example "a module": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses error case "the folder is already a Git repository": a refusal with Q5 that meets the case. Nothing is written
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `settings/effective`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "a session setting" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `steps/gates`
  - Writes example "gate 6 open": the value holds a message that meets then and the invariant
  - Writes example "the process view with CR-4": the value holds a message that meets then and the invariant
  - Writes example "the process view at gate 6": the value holds a message that meets then and the invariant
  - Writes the default: with only the inputs of the default, the value equals the default
  - Writes within the invariant: the kit checks every message the instance writes
- `steps/resolved`
  - Writes example "step 6.3 in work": the value holds a message that meets then and the invariant
  - Writes example "CR-4 at chapter 3": the value holds a message that meets then and the invariant
  - Writes the default: with only the inputs of the default, the value equals the default
  - Writes within the invariant: the kit checks every message the instance writes
- `vc/write`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "merge WP-12 onto main": the fake responder gives it; the caller does not fail
  - Takes the answer of example "a new sandbox project": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "a Git repository exists here": its cause, expectation and remedy reach the output unchanged (Q5)
  - Passes on the refusal of error case "no GitHub token": its cause, expectation and remedy reach the output unchanged (Q5)
  - Passes on the refusal of error case "the repository name is taken": its cause, expectation and remedy reach the output unchanged (Q5)
  - Passes on the refusal of error case "the remote moved": its cause, expectation and remedy reach the output unchanged (Q5)
- `work/state`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "se status" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5

### sedoc (Documents): 19 tests

- `doc/create`
  - Answers example "an agent creates the transport matrix": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses error case "a mark the template does not allow": a refusal with Q5 that meets the case. Nothing is written
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `doc/get`
  - Answers example "the agent reads the matrix": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses error case "a home a person broke": a refusal with Q5 that meets the case. Nothing is written
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `doc/move`
  - Answers example "a project whose documents fit": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `doc/patch`
  - Answers example "an agent fixes a mark on its base": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses error case "a stale base": a refusal with Q5 that meets the case. Nothing is written
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `doc/render`
  - Answers example "the person renders the matrix": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `doc/trust`
  - Answers example "the person asks for the hash of a company module": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses an agent (F64): example "the person asks for the hash of a company module" with actor agent and no proof. It gives a refusal with Q5. Its remedy names `se trust`. Nothing is written
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `vc/read`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "the remotes": the fake responder gives it; the caller does not fail
  - Takes the answer of example "the newest commit": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "a ref with no commit": its cause, expectation and remedy reach the output unchanged (Q5)

### settings (Settings): 50 tests

- `cfg/get`
  - Answers example "one key": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Answers example "every key": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `cfg/renew`
  - Answers example "no old key": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses an agent (F64): example "no old key" with actor agent and no proof. It gives a refusal with Q5. Its remedy names `se cfg renew`. Nothing is written
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `cfg/reset`
  - Answers example "a chat setting taken back": the answer meets guarantee and the example; the calls are the scripted ones, in order; writes settings/effective
  - Answers example "a project setting": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses an agent (F64): example "a project setting" with actor agent and no proof. It gives a refusal with Q5. Its remedy names `se cfg reset`. Nothing is written
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `cfg/set`
  - Answers example "a chat setting": the answer meets guarantee and the example; the calls are the scripted ones, in order; writes settings/effective
  - Answers example "twelve chat settings in a batch": the answer meets guarantee and the example; the calls are the scripted ones, in order; writes settings/effective
  - Answers example "a project setting from the shell": the answer meets guarantee and the example; the calls are the scripted ones, in order; writes settings/effective
  - Answers example "every guard off for the chat": the answer meets guarantee and the example; the calls are the scripted ones, in order; writes settings/effective
  - Answers example "a guard off for the project": the answer meets guarantee and the example; the calls are the scripted ones, in order; writes settings/effective
  - Answers example "a component off for the project": the answer meets guarantee and the example; the calls are the scripted ones, in order; writes settings/effective
  - Answers example "the deadline": the answer meets guarantee and the example; the calls are the scripted ones, in order; writes settings/effective
  - Refuses error case "project scope from an agent": a refusal with Q5 that meets the case. Nothing is written
  - Refuses error case "two matches without --batch": a refusal with Q5 that meets the case. Nothing is written
  - Refuses error case "a chat setting from the shell": a refusal with Q5 that meets the case. Nothing is written
  - Refuses an agent (F64): example "a project setting from the shell" with actor agent and no proof. It gives a refusal with Q5. Its remedy names `se cfg set`. Nothing is written
  - Refuses an agent (F64): example "every guard off for the chat" with actor agent and no proof. It gives a refusal with Q5. Its remedy names `se cfg set`. Nothing is written
  - Refuses an agent (F64): example "a guard off for the project" with actor agent and no proof. It gives a refusal with Q5. Its remedy names `se cfg set`. Nothing is written
  - Refuses an agent (F64): example "a component off for the project" with actor agent and no proof. It gives a refusal with Q5. Its remedy names `se cfg set`. Nothing is written
  - Refuses an agent (F64): example "the deadline" with actor agent and no proof. It gives a refusal with Q5. Its remedy names `se cfg set`. Nothing is written
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `doc/create`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "an agent creates the transport matrix": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "a mark the template does not allow": its cause, expectation and remedy reach the output unchanged (Q5)
- `doc/get`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "the agent reads the matrix": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "a home a person broke": its cause, expectation and remedy reach the output unchanged (Q5)
- `doc/move`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "a project whose documents fit": the fake responder gives it; the caller does not fail
- `doc/patch`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "an agent fixes a mark on its base": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "a stale base": its cause, expectation and remedy reach the output unchanged (Q5)
- `files/changed`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "an edit of a.go" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `findings/settings`
  - Writes the default: with only the inputs of the default, the value equals the default
  - Writes within the invariant: the kit checks every message the instance writes
- `guard/check`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "a force push by the agent": the fake responder gives it; the caller does not fail
  - Takes the answer of example "a bless by the agent": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "an unknown actor or a missing proof": its cause, expectation and remedy reach the output unchanged (Q5)
  - Passes on the refusal of error case "a missing proof": its cause, expectation and remedy reach the output unchanged (Q5)
- `install/record`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "an update is out" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `log/append`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "an operation": the fake responder gives it; the caller does not fail
- `registry/manifests`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "se -h" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `settings/effective`
  - Writes example "a session setting": the value holds a message that meets then and the invariant
  - Writes the default: with only the inputs of the default, the value equals the default
  - Writes within the invariant: the kit checks every message the instance writes

### toolfile (Tool files): 12 tests

- `files/changed`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "an edit of a.go" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `findings/toolfile`
  - Writes example "a tool file with another hash": the value holds a message that meets then and the invariant
  - Writes the default: with only the inputs of the default, the value equals the default
  - Writes within the invariant: the kit checks every message the instance writes
- `registry/manifests`
  - Writes example "se -h": the value holds a message that meets then and the invariant
  - Writes the default: with only the inputs of the default, the value equals the default
  - Writes within the invariant: the kit checks every message the instance writes
- `settings/effective`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "a session setting" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `tool/run`
  - Answers example "a tool of the project, run by an agent": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)

### vc (Version control): 22 tests

- `host/issues`
  - Answers example "the field report on the package issue": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Answers example "the worker sets its state label": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Answers example "the dispatcher comments": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses error case "the body changed since it was read": a refusal with Q5 that meets the case. Nothing is written
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `ids/take`
  - Answers example "two requirement IDs": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses error case "an unknown prefix with no description": a refusal with Q5 that meets the case. Nothing is written
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `items/ids`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "two items with one ID": the fake responder gives it; the caller does not fail
  - Takes the answer of example "new IDs of a prefix": the fake responder gives it; the caller does not fail
- `log/append`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "an operation": the fake responder gives it; the caller does not fail
- `vc/read`
  - Answers example "the remotes": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Answers example "the newest commit": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses error case "a ref with no commit": a refusal with Q5 that meets the case. Nothing is written
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `vc/write`
  - Answers example "merge WP-12 onto main": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Answers example "a new sandbox project": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses error case "a Git repository exists here": a refusal with Q5 that meets the case. Nothing is written
  - Refuses error case "no GitHub token": a refusal with Q5 that meets the case. Nothing is written
  - Refuses error case "the repository name is taken": a refusal with Q5 that meets the case. Nothing is written
  - Refuses error case "the remote moved": a refusal with Q5 that meets the case. Nothing is written
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)

### work (Work queue): 98 tests

- `clock/minute`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "09:12" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `findings/*`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "a link that names no item" (MSG1 `Expects`)
  - Reads example "the port of the local door is taken" (MSG1 `Expects`)
  - Reads example "the project needs SE 0.10" (MSG1 `Expects`)
  - Reads example "bad YAML in F12" (MSG1 `Expects`)
  - Reads example "an output of step 6.3 is missing" (MSG1 `Expects`)
  - Reads example "a tool file with another hash" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `guard/check`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "a force push by the agent": the fake responder gives it; the caller does not fail
  - Takes the answer of example "a bless by the agent": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "an unknown actor or a missing proof": its cause, expectation and remedy reach the output unchanged (Q5)
  - Passes on the refusal of error case "a missing proof": its cause, expectation and remedy reach the output unchanged (Q5)
- `host/issues`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "the field report on the package issue": the fake responder gives it; the caller does not fail
  - Takes the answer of example "the worker sets its state label": the fake responder gives it; the caller does not fail
  - Takes the answer of example "the dispatcher comments": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "the body changed since it was read": its cause, expectation and remedy reach the output unchanged (Q5)
- `items/changed`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "a hand edit of F12" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `items/query`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "the interface requirements": the fake responder gives it; the caller does not fail
- `log/append`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "an operation": the fake responder gives it; the caller does not fail
- `next/get`
  - Answers example "/se:next in story 3": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Answers example "se next": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Answers example "/se:next with CR-4": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `notes/collect`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "a worker finishes WP-12": the fake responder gives it; the caller does not fail
- `notes/open`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "two open notes" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `plan/bless`
  - Answers example "bless the plan": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses an agent (F64): example "bless the plan" with actor agent and no proof. It gives a refusal with Q5. Its remedy names "on the plan, press "Bless"". Nothing is written
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `plan/schedule`
  - Writes example "the progress map": the value holds a message that meets then and the invariant
  - Writes example "the progress map of the streams": the value holds a message that meets then and the invariant
  - Writes the default: with only the inputs of the default, the value equals the default
  - Writes within the invariant: the kit checks every message the instance writes
- `push/package`
  - Answers example "the agent pushes WP-12": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Answers error case "the package branch moved": the answer meets guarantee and the case
  - Answers error case "an open error finding": the answer meets guarantee and the case
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `results/tests`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "row 4 of story 3 passes" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `session/events`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "a compaction" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `session/start`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "a worker for WP-12": the fake responder gives it; the caller does not fail
- `settings/effective`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "a session setting" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `steps/gates`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "gate 6 open" (MSG1 `Expects`)
  - Reads example "the process view with CR-4" (MSG1 `Expects`)
  - Reads example "the process view at gate 6" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `steps/resolved`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "step 6.3 in work" (MSG1 `Expects`)
  - Reads example "CR-4 at chapter 3" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `trace/current`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "F12 has 2 suspects" (MSG1 `Expects`)
  - Reads example "the trace after CR-4" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `vc/read`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "the remotes": the fake responder gives it; the caller does not fail
  - Takes the answer of example "the newest commit": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "a ref with no commit": its cause, expectation and remedy reach the output unchanged (Q5)
- `vc/write`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "merge WP-12 onto main": the fake responder gives it; the caller does not fail
  - Takes the answer of example "a new sandbox project": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "a Git repository exists here": its cause, expectation and remedy reach the output unchanged (Q5)
  - Passes on the refusal of error case "no GitHub token": its cause, expectation and remedy reach the output unchanged (Q5)
  - Passes on the refusal of error case "the repository name is taken": its cause, expectation and remedy reach the output unchanged (Q5)
  - Passes on the refusal of error case "the remote moved": its cause, expectation and remedy reach the output unchanged (Q5)
- `work/bless`
  - Answers example "the design input of WP-12": the answer meets guarantee and the example; the calls are the scripted ones, in order; writes work/packages
  - Answers example "the output of WP-12": the answer meets guarantee and the example; the calls are the scripted ones, in order; writes work/packages
  - Answers example "the issue that puts F12 into the backlog": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Answers example "the issue of gate 6": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Answers example "the architecture": the answer meets guarantee and the example; the calls are the scripted ones, in order; writes work/packages
  - Answers example "the inputs of WP-15 to WP-19": the answer meets guarantee and the example; the calls are the scripted ones, in order; writes work/packages
  - Refuses an agent (F64): example "the design input of WP-12" with actor agent and no proof. It gives a refusal with Q5. Its remedy names "press "Bless"", "press "Backlog"", "keep each switch at its proposal", "press "Bless input"", "on the architecture, press "Bless"". Nothing is written
  - Refuses an agent (F64): example "the output of WP-12" with actor agent and no proof. It gives a refusal with Q5. Its remedy names "press "Bless"", "press "Backlog"", "keep each switch at its proposal", "press "Bless input"", "on the architecture, press "Bless"". Nothing is written
  - Refuses an agent (F64): example "the issue that puts F12 into the backlog" with actor agent and no proof. It gives a refusal with Q5. Its remedy names "press "Bless"", "press "Backlog"", "keep each switch at its proposal", "press "Bless input"", "on the architecture, press "Bless"". Nothing is written
  - Refuses an agent (F64): example "the issue of gate 6" with actor agent and no proof. It gives a refusal with Q5. Its remedy names "press "Bless"", "press "Backlog"", "keep each switch at its proposal", "press "Bless input"", "on the architecture, press "Bless"". Nothing is written
  - Refuses an agent (F64): example "the architecture" with actor agent and no proof. It gives a refusal with Q5. Its remedy names "press "Bless"", "press "Backlog"", "keep each switch at its proposal", "press "Bless input"", "on the architecture, press "Bless"". Nothing is written
  - Refuses an agent (F64): example "the inputs of WP-15 to WP-19" with actor agent and no proof. It gives a refusal with Q5. Its remedy names "press "Bless"", "press "Backlog"", "keep each switch at its proposal", "press "Bless input"", "on the architecture, press "Bless"". Nothing is written
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `work/packages`
  - Writes example "WP-12 output waiting": the value holds a message that meets then and the invariant
  - Writes example "the queue": the value holds a message that meets then and the invariant
  - Writes the default: with only the inputs of the default, the value equals the default
  - Writes within the invariant: the kit checks every message the instance writes
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "WP-12 output waiting" (MSG1 `Expects`)
  - Reads example "the queue" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5
- `work/send-back`
  - Answers example "the cold start case is missing": the answer meets guarantee and the example; the calls are the scripted ones, in order; writes work/packages
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `work/state`
  - Writes example "se status": the value holds a message that meets then and the invariant
  - Writes the default: with only the inputs of the default, the value equals the default
  - Writes within the invariant: the kit checks every message the instance writes

### clock (Clock): 2 tests

- `clock/minute`
  - Writes example "09:12": the value holds a message that meets then and the invariant
  - Writes the default: with only the inputs of the default, the value equals the default
  - Writes within the invariant: the kit checks every message the instance writes

### programs (Programs): 3 tests

- `log/append`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "an operation": the fake responder gives it; the caller does not fail
- `programs/run`
  - Answers example "vale on the changed prose": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)

### benchmark (Benchmark): 19 tests

- `benchmark/advice`
  - Writes example "advice at the release of 0.4.0": the value holds a message that meets then and the invariant
  - Writes the default: with only the inputs of the default, the value equals the default
  - Writes within the invariant: the kit checks every message the instance writes
- `benchmark/history`
  - Answers example "the history": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Answers example "the last three runs": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Answers example "a filter": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `benchmark/run`
  - Answers example "se benchmark run": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Answers example "se benchmark run --no-ask": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Answers example "/se:benchmark": the answer meets guarantee and the example; the calls are the scripted ones, in order
  - Refuses a newer major version: the first example's ask with v: 2; a refusal with Q5 (MSG1 G2)
- `items/put`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "a field report without an issue": the fake responder gives it; the caller does not fail
  - Passes on the refusal of error case "a path the caller does not own": its cause, expectation and remedy reach the output unchanged (Q5)
  - Takes the answer of error case "an answer the template does not allow"
- `items/query`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "the interface requirements": the fake responder gives it; the caller does not fail
- `log/append`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "an operation": the fake responder gives it; the caller does not fail
- `log/read`
  - Sends within assume: the kit checks every ask the instance sends against assume
  - Takes the answer of example "the overrides since the last retro": the fake responder gives it; the caller does not fail
- `release/status`
  - Reads the default: no writer answers; the reader gets the default, marked not provided, and does not fail
  - Reads example "a failing release" (MSG1 `Expects`)
  - Refuses a newer major version: the example message with v: 2; a refusal with Q5

## Fixtures

The examples name 34 fixture files (MSG1 D4). They are written with the kit.

- `finding/i2-w1.yaml`
- `item/clean-tree.yaml`
- `item/f12-with-two-suspects.yaml`
- `item/install-record-of-the-running-binary.yaml`
- `item/manifests-built-into-se.yaml`
- `item/plan-links-f99.yaml`
- `item/project-at-gate-6.yaml`
- `item/project-at-step-6.3.yaml`
- `item/project-with-an-open-warning.yaml`
- `item/project-with-cr-4-at-chapter-3.yaml`
- `item/registry-12-finding-parameters.yaml`
- `item/registry-component-release-notes.yaml`
- `item/registry-finding-no-example.yaml`
- `item/registry-guards.yaml`
- `item/registry-help-entries.yaml`
- `item/registry-plan-deadline.yaml`
- `item/se-0.4.0-clean.yaml`
- `item/step-6.3-without-output.yaml`
- `item/story-03-row-4-inputs.yaml`
- `note/two-open.yaml`
- `package/three-waiting.yaml`
- `settings/all-defaults-from-manifests.yaml`
- `step/architecture-waiting.yaml`
- `step/blessed-plan-two-fronts.yaml`
- `step/blessed-plan-two-streams.yaml`
- `step/brake-test-rig-iteration-2-step-3.2.yaml`
- `step/cr-4-at-chapter-3.yaml`
- `step/plan-two-fronts.yaml`
- `step/plan-with-wp-12-input-waiting.yaml`
- `step/plan-with-wp-12-output-waiting.yaml`
- `step/plan-with-wp-12.yaml`
- `step/plan-with-wp-15-to-wp-19-input-waiting.yaml`
- `trace/cr-4-suspects.yaml`
- `trace/four-issues.yaml`

## Element pairs against 5.5

A row: a message goes from the first element to the second, as in 5.5. A request goes both ways: the call to the responder, its answer back (marked). 5.5 gave an upper bound.

| From | To | Names |
|---|---|---|
| Agent binding | Benchmark | benchmark/history, benchmark/run |
| Agent binding | Checks | release/start |
| Agent binding | Documents | doc/create, doc/get, doc/patch, doc/render |
| Agent binding | Help | help/ask |
| Agent binding | Hub | hub/services |
| Agent binding | Learn | notes/add, notes/artifact (answer), notes/done, notes/mirror, person/ask (answer), retro/decide, retro/run, session/events |
| Agent binding | Log | log/append |
| Agent binding | Pages | pages/form, pages/import, pages/open, pages/snapshot |
| Agent binding | Process steps | guard/check, project/new |
| Agent binding | Settings | cfg/get, cfg/reset, cfg/set |
| Agent binding | Tool files | tool/run |
| Agent binding | Version control | ids/take |
| Agent binding | Work queue | next/get, push/package, session/events, session/start (answer) |
| Benchmark | Agent binding | benchmark/advice, benchmark/history (answer), benchmark/run (answer) |
| Benchmark | Command line | benchmark/advice, benchmark/history (answer), benchmark/run (answer) |
| Benchmark | Items | items/put, items/query |
| Benchmark | Log | log/append, log/read |
| Benchmark | Pages | benchmark/advice |
| Checks | Agent binding | findings/checks, findings/se, release/start (answer), release/status |
| Checks | Benchmark | release/status |
| Checks | Command line | checks/run (answer), findings/checks, findings/se, release/confirm (answer), release/start (answer), release/status |
| Checks | Items | files/since, items/ids, items/query |
| Checks | Log | log/append |
| Checks | Pages | findings/checks, findings/se, release/confirm (answer), release/status, results/tests, trace/current |
| Checks | Process steps | guard/check |
| Checks | Programs | programs/run |
| Checks | Version control | vc/read, vc/write |
| Checks | Work queue | findings/checks, findings/se, results/tests, trace/current |
| Clock | Checks | clock/minute |
| Clock | Work queue | clock/minute |
| Command line | Benchmark | benchmark/history, benchmark/run |
| Command line | Checks | checks/run, release/confirm, release/start |
| Command line | Documents | doc/create, doc/get, doc/patch, doc/render, doc/trust |
| Command line | Help | help/ask |
| Command line | Hub | hub/services |
| Command line | Items | items/requirements |
| Command line | Learn | notes/add, notes/done, notes/list, retro/run |
| Command line | Pages | pages/form, pages/import, pages/open, pages/snapshot |
| Command line | Process steps | guard/check, project/new |
| Command line | Settings | cfg/get, cfg/renew, cfg/reset, cfg/set |
| Command line | Tool files | tool/run |
| Command line | Version control | ids/take |
| Command line | Work queue | next/get, push/package |
| Documents | Agent binding | doc/create (answer), doc/get (answer), doc/patch (answer), doc/render (answer) |
| Documents | Command line | doc/create (answer), doc/get (answer), doc/patch (answer), doc/render (answer), doc/trust (answer) |
| Documents | Pages | doc/create (answer), doc/get (answer), doc/patch (answer) |
| Documents | Settings | doc/create (answer), doc/get (answer), doc/move (answer), doc/patch (answer) |
| Documents | Version control | vc/read |
| Help | Agent binding | help/ask (answer) |
| Help | Command line | help/ask (answer) |
| Help | Items | items/query |
| Hub | Agent binding | findings/hub, hub/services (answer) |
| Hub | Checks | findings/hub |
| Hub | Command line | findings/hub, hub/services (answer) |
| Hub | Pages | findings/hub |
| Hub | Process steps | hub/services (answer) |
| Hub | Work queue | findings/hub |
| Installation | Agent binding | findings/install, install/record |
| Installation | Checks | findings/install |
| Installation | Command line | findings/install |
| Installation | Pages | findings/install |
| Installation | Process steps | install/record |
| Installation | Settings | install/record |
| Installation | Version control | vc/read |
| Installation | Work queue | findings/install |
| Items | Agent binding | findings/items |
| Items | Benchmark | items/put (answer), items/query (answer) |
| Items | Checks | files/changed, files/since (answer), findings/items, items/changed, items/ids (answer), items/query (answer) |
| Items | Command line | findings/items, items/requirements (answer) |
| Items | Help | items/query (answer) |
| Items | Learn | items/put (answer) |
| Items | Log | log/append |
| Items | Pages | findings/items, items/changed, items/get (answer), items/put (answer), items/query (answer) |
| Items | Process steps | items/changed, items/put (answer), items/query (answer) |
| Items | Settings | files/changed |
| Items | Tool files | files/changed |
| Items | Version control | items/ids (answer), vc/read |
| Items | Work queue | findings/items, items/changed, items/query (answer) |
| Learn | Agent binding | notes/add (answer), notes/artifact, notes/done (answer), notes/open, person/ask, retro/decide (answer), retro/run (answer) |
| Learn | Command line | notes/add (answer), notes/done (answer), notes/list (answer), retro/run (answer) |
| Learn | Items | items/put |
| Learn | Log | log/append, log/read, notes/local |
| Learn | Pages | notes/add (answer), notes/list (answer), notes/open |
| Learn | Process steps | notes/collect (answer), notes/open |
| Learn | Programs | programs/run |
| Learn | Version control | host/issues |
| Learn | Work queue | notes/collect (answer), notes/open |
| Log | Agent binding | log/append (answer) |
| Log | Benchmark | log/append (answer), log/read (answer) |
| Log | Checks | log/append (answer) |
| Log | Items | log/append (answer) |
| Log | Learn | log/append (answer), log/read (answer), notes/local (answer) |
| Log | Pages | log/append (answer) |
| Log | Process steps | log/append (answer) |
| Log | Programs | log/append (answer) |
| Log | Settings | log/append (answer) |
| Log | Version control | log/append (answer) |
| Log | Work queue | log/append (answer) |
| Pages | Agent binding | pages/form (answer), pages/import (answer), pages/open (answer), pages/snapshot (answer) |
| Pages | Checks | release/confirm |
| Pages | Command line | pages/form (answer), pages/import (answer), pages/open (answer), pages/snapshot (answer) |
| Pages | Documents | doc/create, doc/get, doc/patch |
| Pages | Items | items/get, items/put, items/query |
| Pages | Learn | notes/add, notes/list |
| Pages | Log | log/append |
| Pages | Settings | cfg/get, cfg/set |
| Pages | Work queue | plan/bless, work/bless, work/send-back |
| Process steps | Agent binding | findings/process, guard/check (answer), project/new (answer), steps/resolved |
| Process steps | Checks | findings/process, guard/check (answer) |
| Process steps | Command line | findings/process, guard/check (answer), project/new (answer) |
| Process steps | Hub | hub/services |
| Process steps | Items | items/put, items/query, steps/resolved |
| Process steps | Learn | notes/collect |
| Process steps | Log | log/append |
| Process steps | Pages | findings/process, steps/gates, steps/resolved |
| Process steps | Settings | cfg/get, guard/check (answer) |
| Process steps | Version control | vc/write |
| Process steps | Work queue | findings/process, guard/check (answer), steps/gates, steps/resolved |
| Programs | Checks | programs/run (answer) |
| Programs | Learn | programs/run (answer) |
| Programs | Log | log/append |
| Settings | Agent binding | cfg/get (answer), cfg/reset (answer), cfg/set (answer), findings/settings, settings/effective |
| Settings | Checks | findings/settings, settings/effective |
| Settings | Command line | cfg/get (answer), cfg/renew (answer), cfg/reset (answer), cfg/set (answer), findings/settings, settings/effective |
| Settings | Documents | doc/create, doc/get, doc/move, doc/patch |
| Settings | Help | settings/effective |
| Settings | Hub | settings/effective |
| Settings | Items | settings/effective |
| Settings | Learn | settings/effective |
| Settings | Log | log/append |
| Settings | Pages | cfg/get (answer), cfg/set (answer), findings/settings, settings/effective |
| Settings | Process steps | cfg/get (answer), guard/check, settings/effective |
| Settings | Tool files | settings/effective |
| Settings | Work queue | findings/settings, settings/effective |
| Tool files | Agent binding | findings/toolfile, registry/manifests, tool/run (answer) |
| Tool files | Checks | findings/toolfile |
| Tool files | Command line | findings/toolfile, registry/manifests, tool/run (answer) |
| Tool files | Help | registry/manifests |
| Tool files | Pages | findings/toolfile |
| Tool files | Settings | registry/manifests |
| Tool files | Work queue | findings/toolfile |
| Version control | Agent binding | ids/take (answer) |
| Version control | Checks | vc/read (answer), vc/write (answer) |
| Version control | Command line | ids/take (answer) |
| Version control | Documents | vc/read (answer) |
| Version control | Installation | vc/read (answer) |
| Version control | Items | items/ids, vc/read (answer) |
| Version control | Learn | host/issues (answer) |
| Version control | Log | log/append |
| Version control | Process steps | vc/write (answer) |
| Version control | Work queue | host/issues (answer), vc/read (answer), vc/write (answer) |
| Work queue | Agent binding | next/get (answer), push/package (answer), session/start, work/state |
| Work queue | Command line | next/get (answer), push/package (answer), work/state |
| Work queue | Items | items/query |
| Work queue | Learn | notes/collect |
| Work queue | Log | log/append |
| Work queue | Pages | plan/bless (answer), plan/schedule, work/bless (answer), work/packages, work/send-back (answer), work/state |
| Work queue | Process steps | guard/check, work/state |
| Work queue | Version control | host/issues, vc/read, vc/write |

New against 5.5 (80), from each element to the elements listed:

- Agent binding to Documents, Hub, Tool files
- Benchmark to Command line, Items
- Checks to Benchmark, Command line, Log, Programs
- Clock to Checks, Work queue
- Command line to Benchmark, Checks, Documents, Help, Hub, Items, Learn, Pages, Process steps, Settings, Tool files, Version control, Work queue
- Documents to Agent binding, Command line, Pages, Settings, Version control
- Help to Command line, Items
- Hub to Agent binding, Checks, Command line, Pages, Process steps, Work queue
- Installation to Command line, Settings, Version control
- Items to Benchmark, Command line, Learn, Log, Settings, Tool files
- Learn to Command line, Log, Programs
- Log to Programs, Settings
- Pages to Command line, Documents
- Process steps to Command line, Hub, Items, Version control
- Programs to Checks, Learn, Log
- Settings to Command line, Documents, Hub, Learn, Log, Tool files
- Tool files to Agent binding, Checks, Command line, Help, Pages, Settings, Work queue
- Version control to Agent binding, Command line, Documents, Installation, Learn, Log
- Work queue to Command line

Dropped against 5.5 (40), from each element to the elements listed:

- Agent binding to Installation, Items, Undo
- Benchmark to Learn, Work queue
- Checks to Help, Undo
- Help to Pages, Work queue
- Items to Undo
- Learn to Checks, Help, Undo
- Log to Help, Undo
- Pages to Benchmark, Help, Installation, Process steps, Undo, Version control
- Process steps to Benchmark
- Settings to Undo, Version control
- Undo to Checks, Help, Items, Pages, Process steps, Version control, Work queue
- Version control to Help, Pages, Undo
- Work queue to Benchmark, Checks, Help, Installation, Settings, Undo
