---
id: WQ1.2
title: What next
group: WQ1
kind: port
serves: [F7.a, F7.f]
in: [WQ1.1]
do: "Answer the earliest out-of-date step, or done, without changing state; run WQ1.1's state Writer in the Work module and build its hub adapter (vc/read, items/changed) (WQ1.1 finding)."
out: next answer
where: [se/internal/work/next.go]
names: [next/get]
estimate_min: 120
---
# WQ1.2 What next

Outcome: the person or an agent asks `se next` (or `/se:next`) and gets the earliest out-of-date step, or "done",
or the name of what SE cannot place; asking twice gives the same answer and changes nothing.

## For the person

1. `se next` and `/se:next` answer with one step: the earliest out-of-date step, why it is out of date, and the
   steps that stay unknown until it is green. With nothing out of date, the answer is "done".
2. A state that SE cannot place is named, never guessed: a checkpoint for a step the process does not know, a step
   definition that is missing, or a step that reads from itself. The answer says what is broken and the remedy,
   and gives no next step.
3. The answer writes nothing: no file, no commit, no value. Two calls give the same text.
4. The Work module now keeps `work/state` (the status summary behind the band and `se status`) up to date by
   itself, after each changed item, commit or step definition. Today only `se state` computes it on demand.
5. Main choice: `next/get` reads `work/state` and `steps/resolved` from the hub, not Git. Rejected: derive the
   states again at each ask; that doubles the work and two answers could differ from the band.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| N1 | `work.Next(st state.States, steps []state.Step) Answer` is a pure function. It gives `Next` (id, label, reason: the changed files or the changed inputs), `Then` (the unknown steps that read from it) or `Done`, or `Broken`. | One rule, tested without a hub (R6.22: next is computed from the position each time). | Next stored in a value: a stored "next" goes stale. |
| N2 | Broken (F7.f) is any of: a `Strange` trailer (a checkpoint names no step, also after `renamed_from`); `steps/resolved` unknown (no writer); a step whose `inputs` name no step; a cycle in `inputs`. Each gives a line with cause and remedy; a broken state gives no next step. | F7.f: "a state it cannot place is said out loud". A next step on a broken model can send the agent to the wrong work. | Skip the strange trailer and answer anyway: today's `se state` does that silently. |
| N3 | The Work module answers `next/get`: it reads `work/state` (its own value) and `steps/resolved`, and calls `Next`. The text is `#Answer.text`. | The contract (`next/get`, "computed, nothing written"). Reading its own value keeps the band and `se next` equal. | Read Git in the answer: slower, and can differ from the band. |
| N4 | The Work module runs WQ1.1's `Writer`. It watches `items/changed` and `steps/resolved`, and checks the head commit through `vc/read` (`head`) at each change; on any change it calls `state.Read` and writes `work/state`. | The WQ1.1 finding. A commit changes the checkpoints; an item change changes the files. | A timer: work with no change, and a late band. |
| N5 | The hub adapter for `state.Read`: `sio.VersionControl` over `vc/read` (the log with trailers, `show`); `sio.Files` over the working tree, read only, as `items` uses it. | The card. The Work module owns no Git door; the files are read as items reads them. | Read the files through `items/get`: one hub round trip per input file. |
| N6 | `se next` is a new command in the shell; `/se:next` is the typed command of the harness. Both go to `next/get`; the hook only forwards (DEC-U84). | The contract's `commands: ["next"]`. | Extend `se state`: the contract names `next`. |
| N7 | No role yet: the answer is for whoever asks. WQ1.3 adds roles, WQ1.4 the closing line. | Card split. | |

## Interfaces

- **Person or agent → Work (new).** Who: the person (`se next`), an agent (`/se:next`, typed command through the
  hook and the daemon). Through: hub request `next/get`.
  - Request `#request{args: {}, actor, proof, session}`.
  - Answer `#Answer{text}`. Text lines: `next: <id> <label>: out of date (<reason>)`, `then: <ids> unknown until
    <id> is green`; or `done: every step is green`; or `broken: <cause>` and `remedy: <remedy>`, one pair per fault.
- **Work → hub (new reads and writes).** Who: the Work module. Through: its ports in `wiring.yaml`.
  - Watch `items/changed` (`work.items`) and `steps/resolved` (`work.steps`).
  - Call `vc/read` (`work.vc-read`): `{op: "head"}`, `{op: "log"}`, `{op: "show", ref, path}`.
  - Write `work/state` (`work.status`), the WQ1.1 `state` message.
- **Removed.** Nothing. `se state` keeps its output.

## Tests

In memory, on the fake hub and fake Git. The contract cases `next/get` (4, `verification.md`) are claimed.

- N-T1 `two calls give the same answer` (F7.a): two `next/get` calls; equal text; the fake files, refs and values
  are unchanged.
- N-T2 `the earliest out-of-date step` (F7.a): a changed step 3.1; the answer names 3.1 and lists 3.2 and 3.3 as
  unknown; the rest green.
- N-T3 `done`: every step green gives `done`.
- N-T4 `a broken state is named` (F7.f): a checkpoint for step `9.9`; the answer is `broken`, names `9.9`, and has
  no `next:` line. Also a cycle and a missing `steps/resolved`, one case each.
- N-T5 `the writer follows a change`: an `items/changed` write makes the Work module write `work/state` again with
  the new state.
- N-T6 `nothing is written by next/get`: the value revisions of the bucket are unchanged after the ask.
- Contract cases: "/se:next in story 3", "se next", "/se:next with CR-4".

## Open

1. **The story case with CR-4** expects `trace/current` as a given. I read it only to name suspects in `then:`;
   if the case needs more, I write a finding.
