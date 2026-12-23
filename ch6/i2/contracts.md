# 6.3 Contracts between elements

A value has one writer and any number of readers; a request has any number of callers and one responder. Every message crosses the hub; no element names another. Each contract test runs in the element's own suite with the kit of MSG1, against the CUE contract of its name. No test needs judgement: each comes from a fixed rule per port direction (contract-language-research.md section 5).

The contracts are in `se/internal/msg/contracts.cue`, the examples in the `examples.cue` of each module, and who writes, reads, answers and calls a name in the `ports:` of its `module.yaml`. `go run ./tests/contracts/list` in `se/` lists the tests of each instance. This file holds only what no program can derive: the rules and the choices.

## The rules

- Responder, per request: one test per example; one per error case; one F64 test per example whose ask meets `act`; one for a newer major version.
- Caller, per caller instance: one test per example and one per error case. One proof test for a reserved act when the caller is not the agent. The check of every ask against `assume` is always on.
- Writer, per value: one test per example and one for the default. The check of every message against the invariant is always on.
- Reader, per reader instance: one test for the default, one per example, one for a newer major version.
- The fake hub answers each call from the example's `calls` and fails the test on any other call. The one exception is `log/append`: the fake hub answers it for every caller, and a listed `log/append` call must happen.
- Where a scripted reply or a fake answer has a field that is only a constraint, the kit puts in a sample that meets it.
- An error case tests something no example tests: its ask breaks `assume`, or its inputs (given, outside, steps, calls, ask) differ from those of every example.
- Left out for now: the `rapid` test "answers any ask within assume" (open point 5 of the research).

## Choices

Choices between code that the contracts make (DEC-U34). No person reviews them.

- Errors and warnings: the agent writes each refusal in the Q5 form; where a story gives the refusal text, it is the cause.
- settings: `was` gives the value before a change (story 3.1, "was error").
- action: `proof` carries the proof of a person; guard/check refuses a reserved act without it.
- note: `op` (keep, return, delete, list, refresh) on an ask to a note store; list and refresh carry no id; notes/open and notes/mirror never carry `text`.
- finding: `id` and `step`; each findings value is a set keyed by `id`.
- package: `since` (the age in its state), `stream`, `reviewer`, `sync_points`, `green_points`; no estimate (DEC-U26).
- step: `changes` (the change requests placed in it) and `fixes`. A step is not started, in work, green, out of date or unknown. A gate is not ready, open, passed or failed.
- answer: `lines` holds a list, one line per entry (se help gate).
- Shapes: trace links and suspects per requirement, orphans and clipped as lists. result.duration is in seconds. state.values of release are phase, passes and fails. state.values of status are Q N S I W E C, project and step. item.fields of the manifests and the install record.
- Request args: as in each `assume`, from the story lines, names.yaml and the command line.
- Calls: the order in each example is the contract.
- items/put owners: learn writes docs/findings/ and docs/retro/. benchmark writes tools/benchmark/history/. process writes the rest of docs/. pages writes only the answer fields of a returned form.
- vc/read gives its result as an item: `fields` hold the log, the files or the remotes.
- An error case may end in an answer, not a refusal. This holds for main moved (fetch, merge, retest) and for a form answer the template does not allow (a finding).
- log/append: the fake hub answers it for every caller; a listed log/append call must happen.
- A chat setting from the shell is outside assume (a session setting needs a session), so the shell does not send it.
- benchmark/run without --no-ask answers with needs_person and the question "Run the benchmark on 0.4.0?".
- "Needs you:" at the end of each answer is the agent's prose, not a contract.
- Test data: the session/events example names its harness; fixture files are written by the owning packages.
