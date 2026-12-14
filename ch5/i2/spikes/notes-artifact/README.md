---
title: SP8 Notes artifact through the agent, spike note
---
# SP8 Notes artifact through the agent (RAID A28, IF1.f)

Outcome: you know whether your notes can live in a private notes artifact, or must stay in the local store.
**Reached.** Notes can live in a private notes artifact, but only as a copy that the agent writes. The local store
stays the first place a note goes.

Design input: [`ch7/i2/packages/SP8.md`](../../../../ch7/i2/packages/SP8.md). Run log: `results/run-log.md`.
Read-only page of the artifact: `page.html`. Test artifact: `https://claude.ai/artifact/GthmUaWyWkYo2FfYxYUMKm`
(private, made-up notes, kept until the person deletes it).

## Verdict

- **Main session, cloud: held.** Write, batch write, list, query by session and pinned delete all work through
  `ArtifactData`. A write shows in a list in the same model step (0.39 s for write plus list).
- **No collision: held.** A write to an existing note without `if_version` is refused. A stale pin is refused.
  Nothing is overwritten in silence.
- **Private: held.** With the rule `notes` read and write `admin`, a non-editor reads nothing.
- **Worker session, cloud: failed for writes.** Failed: "Waiting on permission: ArtifactData" (Approve or deny
  ArtifactData). The worker ran in permission mode `default`. Its read worked with no prompt.
- **Tripwire, "each note needs its own model turn": not tripped.** A note costs one tool call. That call can share
  a model step with other calls. Five notes in one `batch` cost one call.
- **New limit: SE's own process cannot reach the artifact.** Only the agent's tools reach it. A note caught by
  SP7's typed command (no model turn) cannot go to the artifact directly.

## Answers to the design input's questions

1. **Write, list, query and delete, main and worker.** Main: all held. Worker: list held. Write failed on a
   permission prompt in mode `default`. Delete was not run in the worker, because the write blocked the session.
   The main session runs in mode `auto` and saw no prompt. So the result depends on the worker's permission mode.
   A worker in mode `auto` was not run (one child session only, D5).
2. **Cost.** One note: one tool call, about 60 output tokens for the call and about 70 input tokens for the answer.
   Five notes in one batch: one call, about 250 output tokens and 120 input tokens, so about 75 tokens per note.
   These are estimates from the character count (4 characters a token). The worker's step after a 4-note list
   added 600 cache-write tokens, which agrees. No note needs a model turn of its own. SP7's typed command costs
   0 turns and 0 tokens, but it cannot write to the artifact (see the verdict).
3. **Worker sees the main session's notes: yes.** It listed the same 4 notes. **May it delete them:** not shown.
   In mode `default` the first write waited for a person. The worker's delete was not reached.
4. **Harness without artifact tools.** It falls back to the local store (DEC-U9). SE cannot see the agent's tool
   list from its Go process. So detection is by the plugin: SE's Claude Code plugin says "artifact notes on" at
   session start. With no plugin, or a failed flush, the notes stay local and stay open for the next flush.

## Places

| Place | Result | Source |
|---|---|---|
| Claude, cloud, main session (mode auto) | Held | This run |
| Claude, cloud, worker child session (mode default) | Read held. Write failed: "Waiting on permission: ArtifactData" | This run |
| Claude, local session | From documentation, not run. Claude Code 2.1.346 documents `/artifacts` in the terminal and the same `Artifact` and `ArtifactData` tools, so a signed-in local session is expected to behave like the cloud main session. The permission mode decides the prompt, as in the cloud. | Tool descriptions of Claude Code 2.1.346 |
| Copilot (Story 13, backlogged) | From documentation, not run. It has no claude.ai artifact tools. Notes stay in the local store. | No artifact tool is documented for it |

## What an artifact `Store` needs (for AB7.1 and LN1.2)

LN1.1 keeps `Store` with `Keep(note) (kept, error)` and `Where()`. The artifact cannot sit behind `Keep` alone,
because the Go process cannot call `ArtifactData`. The proposal:

- `Keep` always writes to the local store, as today. The local store is the source.
- A new marker on a kept note: `synced` with the artifact document `version`. A note with no marker is pending.
- The agent binding (AB7.1) flushes the pending notes in one `ArtifactData batch` (at most 50 writes) in a step the
  agent takes anyway, for example at the end of a work step. Then it calls SE to mark them synced with the
  versions. One flush per step, not one call per note.
- A collector deletes with `if_version` from the marker. A `version_mismatch` means another session changed the
  note: re-read, then decide. Never delete without a pin.
- `Where()` gives "in the notes artifact" only for synced notes. Else "locally".
- The document id is the note id, collection `notes`, fields of `#Note`. The page rule is read and write `admin`.

## Findings for later packages

- **Workers need a permission mode that lets `ArtifactData` writes through**, or they must leave the flush to the
  main session. The main session in mode `auto` saw no prompt. Open: does `auto` let a worker's write through, and
  can `extra_allowed_tools` grant `ArtifactData` to a child? Not tested here (one child only).
- **The flush must not depend on a person.** A blocked flush leaves notes pending in the local store, so nothing
  is lost. AB7.1 must time out and report "notes stay local", not wait.
- **The artifact must exist before the first flush.** Publishing it is one `Artifact` call with the `db` rule.
  It needs no prompt in mode `auto`. Who makes it, and when, is AB7.1's choice.
- **The artifact URL is per project.** SE must keep it in the project settings, not in the note.
- **The database holds at most 25,000 documents per artifact.** Delete the notes a collector took, to stay far below it.
