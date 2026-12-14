---
id: AB7
title: Notes artifact port
group: AB7
serves: [IF1.f]
in: [SP8, HUB1.2, MSG1.2]
where: [se/internal/agent/notes/]
estimate_min: 150
---
# AB7 Notes artifact port

Outcome: a note that SE keeps goes, with no person present, into the one private "SE notes" artifact, so a
collector in any later session on any machine reads it and deletes it.

For the person:

- SE writes notes into one private artifact "SE notes" for all projects. The agent makes the write, because only
  the agent's artifact tools reach it (SP8).
- SE gives the agent the ready write in a short hint, on the next tool step that the agent takes anyway. One tool
  call writes up to 50 notes; about 75 tokens a note. No note gets a model turn of its own.
- The integrator makes the artifact once, with your yes. SE finds it by its title "SE notes" and keeps the link
  in your user settings on each machine, never in a repository (the SE repository is public).
- On your own computer (desktop app, VS Code), add `ArtifactData` once to `permissions.allow` in
  `~/.claude/settings.json`. Then no write asks you again. Cloud workers start in auto mode, or get `ArtifactData`
  as an extra allowed tool.
- Risk taken: the allow rule lets the agent write any of your artifacts' databases with no prompt, not only the
  notes. Rejected: a prompt for each write (it stops unattended work).
- Accepted gap: a note typed after the last turn of a cloud session waits locally. If the container goes first,
  the note is lost (as DEC-U9 already accepts).

The other half: [LN1.2](LN1.2.md) decides, per note, whether it goes to the artifact or stays local, and moves
local notes later. This package is the port that LN1.2 calls.

## Changes at bless

The person blessed with one change: degrade properly where a harness has no artifact tools (Copilot, or any other).

- A10 and A11 are replaced by A14: SE finds out once per session whether the agent has artifact tools. Where it has
  none, notes stay local with no error, no hint the agent cannot act on, and no message to the person.
- A9: the person is told at most once per session, and only when the artifact tools work and the link is unclear.
- New test T12 `TestNoArtifactToolsDegrades` (Copilot, and Claude Code without artifact tools).
- Facts now true: the integrator made "SE notes" once; the cloud environment sets `SE_NOTES_ARTIFACT`. The link is
  never written into the repository; tests use a made-up link.

## What the package does

It builds the Agent binding's answer to `notes/artifact` (ops `keep`, `return`, `delete`). SE's Go processes cannot
call the artifact. So the answer does not write: it puts the job into an outbox of the Agent binding. The hook
client (AB1.2) gives the agent the outbox as one ready `ArtifactData batch` call, in a hint on a hook event that
happens anyway. The agent sends the call. The hook client reads the result on `PostToolUse` and records which notes
are in the artifact, with their versions. A mirror of the stored notes answers `return`. A `delete` goes into the
outbox, pinned to the version that the mirror holds.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| A1 | The agent writes, through the `ArtifactData` tool. SE prepares the exact call (collection, document ids, fields, pins) and the agent sends it unchanged. | SP8: only the agent's tools reach the artifact. A ready call costs the agent no thought and makes the write the same each time. | SE's program calls a web API: none is open to programs, and it needs a credential in SE. A headless `claude -p` run per flush: a full session start, about 160,000 cache tokens (SP8 worker cost). A skill that the agent calls with free text: more tokens, and the ids and pins drift. |
| A2 | The hint rides on hook events that come anyway: `SessionStart`, `UserPromptSubmit` and `PostToolUse`, as `additionalContext`. At most one hint per model step, and only when the outbox is not empty. | A note caught with no model turn (a typed `/se:note`, a hook) goes out on the next step of the same session. No person is needed, and no turn is added. | A `Stop` hook that blocks to force a flush: a model turn of its own. A hint on every event: tokens with no use. |
| A3 | One hint carries one `batch` of at most 50 writes. Each write is a `set` of a new document with no `if_version`. | SP8: five notes in one call cost about 75 tokens a note. `set` with no `if_version` only creates, so it can never overwrite. | One call per note: five times the calls. `update`: it can merge into a note of another session. |
| A4 | The document: collection `notes`, document id = the note id of LN1.1 (`n-` and 12 hex digits). Fields: `project`, `session`, `step`, `path`, `text`, `disposition`. The project is the workspace name. | DEC-U59: each note carries its project. One id in both stores makes a duplicate visible. The hub's `#Note` has no project field (Open 1), so the binding adds it. | A random document id: a retry writes a second copy. A project per artifact: DEC-U59 replaced it. |
| A5 | The hook client reads the result of each `ArtifactData` call on `PostToolUse`. "committed" marks every write of the batch as stored, version 1. A `version_mismatch` "already exists" marks that one note as stored, version unknown. The other notes stay in the outbox. | SP8 steps 3 and 8: a batch is atomic, and a create of an existing id is refused with its id named. So a retry finds the duplicate and nothing is written twice. | A `query` before each write: one more call per flush. Trust the agent's word: the tool result is the proof. |
| A6 | A `delete` is a batch `delete` pinned with `if_version` from the mirror. With no known version, the hint first asks for a `get` of that note. A stale pin is passed back as a Q5 refusal. | SP8 steps 6 and 9: a pin protects a note that another session changed. | A delete with no pin: it can remove a note that another collector just gave a disposition. |
| A7 | The mirror: the notes the hook client saw in the artifact (from writes, and from `list`, `query` and `get` results). It lives in the Agent binding's state set, in the hub's memory, never on disk. `return` answers from it; a note not in it is refused "not seen in the notes artifact yet". | Notes stay private (DEC-U9). The local store stays the source until a write is proven (LN1.2), so a lost mirror loses nothing. | A file cache of the artifact: one more private copy on disk. |
| A8 | Which artifact: the hook client reads the link from `SE_NOTES_ARTIFACT` (cloud environment), else the user setting `notes.artifact` (user scope, outside every repository). With neither, the first hint asks for one `Artifact list`. The hook client takes the one artifact titled "SE notes" and saves it with `cfg/set`. | The SE repository is public. A user setting reaches every project on a machine. The variable spares a fresh cloud container the list call. | The link in a repository file: public. A per-project setting: DEC-U59 has one artifact. |
| A9 | Two artifacts titled "SE notes", or none: notes stay local and the start hint tells the agent to tell the person once. SE never makes an artifact itself. | Only the integrator makes it, once, with the person's yes (DEC-U59). A guess can write notes to the wrong artifact. | Make the artifact on first use: an artifact per machine or per session. |
| A10 | `notes/artifact` refuses "no artifacts here" (the contract's error) in three cases: the harness is not Claude Code, no artifact is known, or the session is marked local. | The contract's error example; LN1.2 then keeps the note local. | Accept the note and wait: the person would believe it is in the artifact. |
| A11 | A session is marked local when the agent did not act on two hints in a row, or after three failed writes. The hint stops for the rest of that session. | A harness without artifact tools cannot be seen from Go (SP8 answer 4). The agent ignores the hint, and the cost stops after two hints. | Ask the agent "do you have artifact tools?": a turn of its own. |
| A12 | The hint for a session holds only notes of the session's own project. | The hint puts note text into this session's context. Text of project A must not appear in a session of project B. | Move every local note on the machine in any session. |
| A14 | Detection, once per session (bless). A dialect other than `claude`: local at once, no hint. Claude Code: the first hint is the probe. When three tool results pass with no `ArtifactData` or `Artifact` result, the session is local, with no further hint and no message. A Claude Code session with no link and no `Artifact` result is local too. | The person: "this will not work in Copilot, so it needs to degrade properly". The Go process cannot see the tool list (SP8 answer 4), so one ignored hint is the cheapest proof. | Two hints (the first design): one more hint the agent cannot act on. An error for the person: nothing is wrong, the notes are safe locally. |
| A13 | The artifact page: a small read-only page (`page.html`, from SP8) with the `db` capability and the rule `notes` read and write `admin`. It ships in this package; the integrator publishes it once as "SE notes". | SP8 step 5: with this rule, a person who is not the editor reads nothing. | A page with an edit form: one more way to write notes. |

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| In: store | Learn (LN1.2, port `store-best`) | hub request `notes/artifact`, answered by the instance `agent` | `note`: `op` (`keep`, `return`, `delete`), `id`, `session`, `text` (on `keep`) | `keep`: `note` with `id` (queued in the outbox). `return`: `note` with `id`, `session`, `text`, from the mirror. `delete`: `note` with `id` (queued). Refusal (Q5): "no artifacts here", "not seen in the notes artifact yet", or a stale pin. |
| Out: hint | the hook client (`se-hook`, AB1.2) to the agent | hook answer to `SessionStart`, `UserPromptSubmit`, `PostToolUse`: `hookSpecificOutput.additionalContext` | | Text: one line of reason, then the exact `ArtifactData` call (`action: batch`, `url`, `writes`). |
| In: result | the harness to the hook client | `PostToolUse` event with `tool_name` `ArtifactData` or `Artifact`; `tool_input` and `tool_response` | | The hook passes; the outbox and the mirror change. |
| Inside the element | the hook client to the Agent binding module | element-internal hub requests `agent/notes-hint` (session, project) and `agent/notes-seen` (the tool input and result) | see Open 2 | hint text, or empty |
| Out: setting | the Agent binding | hub request `cfg/set` (port `cfg-set`), user scope | `notes.artifact`: the link | `settings` |
| In: setting | settings | hub value `settings/effective` (port `settings`) | | `notes.artifact`, `notes.store` |
| Out: trace | the Agent binding | hub request `log/append` | `log`: `kind: note`, `text: "<n> notes written to the notes artifact"`, never the note text | `answer` |

The artifact (made once by the integrator): collection `notes`, one document per note, fields of A4, rule `notes`
read and write `admin`. At most 25,000 documents; the collectors delete what they took (LN1.4).

## Tests

All in memory. The agent and the artifact are fakes: a fake agent sends each hinted call to a fake database that
keeps versions and refuses as SP8 recorded.

- T1 `TestANoteOutlivesItsSession` (card): a note kept in session `s-41` on machine A goes into the fake artifact.
  Session `s-41` ends. A retro on machine B (a second hub on the same fake artifact) lists it and deletes it.
- T2 `TestOneHintOneBatch`: seven queued notes give one hint with one batch of seven `set` writes, and no second
  hint in the same model step.
- T3 `TestCommittedMarksStored`: a "committed" result puts each note into the mirror at version 1; `return` gives
  its text.
- T4 `TestADuplicateIsNotWrittenTwice`: the fake holds `n-1`; a batch of `n-1` and `n-2` is refused. `n-1` is
  marked stored, and the next hint holds only `n-2`.
- T5 `TestDeleteIsPinned`: a delete carries the mirror's version; a stale pin gives a Q5 refusal and the note stays.
- T6 `TestNoArtifactRefuses`: no link, or a harness that is not Claude Code: `keep` is refused "no artifacts here".
- T7 `TestIgnoredHintsMarkLocal`: two hints with no `ArtifactData` result mark the session local; no third hint.
- T8 `TestFindTheArtifactByTitle`: an `Artifact list` result with one "SE notes" saves its link with `cfg/set`;
  with two, nothing is saved and the hint says so.
- T9 `TestAHintHoldsOneProject`: queued notes of two projects; a session of project A gets only A's notes.
- T10 `TestHintCost`: the hint for five notes of 80 characters is at most 450 tokens (characters / 4).
- T12 `TestNoArtifactToolsDegrades` (bless): a Copilot session gets no hint and `keep` is refused "no artifacts here";
  a Claude Code session that ignores the probe is local after three tool results, with no second hint.
- T11 `TestNoTextOnDisk`: after T1, no file that the package wrote holds a note text (the files and state ports of
  the fake hub record every write).

Contract tests (`verification.md`, AB7: `notes/artifact` 3), as the instance `agent`:

- C1 answers the example "Learn stores a note" (`answer: id: "n-1"`).
- C2 refuses the error "the harness has no artifact tools" with its cause, expectation and remedy.
- C3 refuses an ask outside `assume` (a `keep` with no text).

## Red

Run on a stub with the same API that did nothing. Each line is the first failure of the test.

- `TestANoteOutlivesItsSession`: `notes_test.go:148: the artifact holds map[]; want the note`
- `TestOneHintOneBatch`: `notes_test.go:185: no call in the hint "": unexpected end of JSON input`
- `TestCommittedMarksStored`: `notes_test.go:206: return of a queued note answered; want the refusal "not seen in the notes artifact yet"`
- `TestADuplicateIsNotWrittenTwice`: `notes_test.go:228: the next hint ""; want only n-000000000002`
- `TestDeleteIsPinned`: `notes_test.go:247: the delete ""; want it pinned to version 1`
- `TestNoArtifactRefuses`: `notes_test.go:269: keep with no link found: <nil>; want the contract's refusal`
- `TestIgnoredHintsMarkLocal`: `notes_test.go:278: no probe at the start`
- `TestFindTheArtifactByTitle`: `notes_test.go:298: the first hint ""; want an Artifact list`
- `TestAHintHoldsOneProject`: `notes_test.go:331: the hint ""; want only project p`
- `TestHintCost`: `notes_test.go:343: the hint costs about 0 tokens; want 1 to 450`
- `TestNoTextOnDisk`: passed on the stub (a guard: the stub imports no door either).
- `TestNoArtifactToolsDegrades`: `notes_test.go:377: keep in a Copilot session: <nil>; want "no artifacts here"`
- `TestLinkFrom`: `notes_test.go:408: env and setting: ""; want the env`

Written after the code, so no red run: the contract tests C1 to C3, and `TestALocalNoteMovesThroughAnotherSession`.
That test came with a fix found while writing LN1.2's Output (see "Differs from the design input").

## Output

Outcome: a note that SE keeps goes, with no person present, into the one private "SE notes" artifact, so a
collector in any later session on any machine reads it and deletes it. **Reached in memory, not yet in a real
session.** The port, its outbox, its hints and its reading of tool results work against a fake agent and a fake
artifact. The hook client does not call it yet (see Open 2 and the finding for HUB1.4).

What was built, in `se/internal/agent/notes/`:

- `notes.go`: `Binding` with `New(project, link)`, `Serve(port)` (answers `notes/artifact`), `Answer(ask)`,
  `Hint(event)`, `Seen(event)`, `Refresh()`, `Link()`, the callback `OnLink`, and `LinkFrom(env, settings)`.
- `notes_test.go`: T1 to T12, `TestALocalNoteMovesThroughAnotherSession` and `TestLinkFrom`. The fake agent sends
  each hinted call to a fake database that refuses as SP8 recorded.
- `contract_test.go`: C1 to C3 as the instance `agent` on the fake hub.

Differs from the design input:

- A11 and A14 are one rule: one hint that is not acted on within three tool results makes a session local, when no
  artifact result was seen in it before. Three failed writes also make it local.
- A `keep` is refused only when the note's session is local and no other session of the binding can take a hint.
  So a Copilot note moves later through a Claude Code session of the same project (LN1.2 S4).
- `return` and `delete` of a note that the mirror does not hold are refused "not seen in the notes artifact yet".
  A `delete` of a note whose pin failed is refused "changed in the notes artifact"; the collector reads again first.
- The hint priority: a message for the person (once), the search for the link, the writes, a `get` for an unknown
  version, a `query` for `Refresh`.

Findings for later packages:

- **HUB1.4 and AB1.2 (`se-hook`).** `se-hook` runs once per event and keeps no state. The outbox and the mirror
  live in the Agent binding module. The hook client needs two requests to it (`agent/notes-hint`, `agent/notes-seen`);
  the hub refuses names that are not in `contracts.json`. Until a contract row exists, `Hint` and `Seen` are Go
  calls only. Wire them on `SessionStart`, `UserPromptSubmit` and `PostToolUse` (Seen first, then Hint).
- **The real result texts are not measured.** The batch and mismatch texts follow SP8's run log. The shape of a
  `query` result (`documents` with `doc_id`, `version`, `data`) and of an `Artifact list` result (one line per
  artifact with its title and link) are assumptions. The parsers accept JSON and plain lines. The first real
  session must check both.
- **LN1.4.** Call `Refresh()` before a collection, so the mirror holds the notes of other machines. A `delete` needs
  the mirror's version; after a failed pin, read again before the next delete.
- **The hub checks `#Note` on every ask:** `session` is needed, also on `return` and `delete`.

## Open

1. `#Note` has no `project` field. The binding adds the project in the artifact document only. If a collector must
   filter by project on the hub, `#Note` needs the field (a contract change for the integrator).
2. The hook client and the Agent binding module need two element-internal requests (`agent/notes-hint`,
   `agent/notes-seen`). `wiring.yaml` lists no element-internal subjects. I take them as internal to the element;
   the integrator decides whether they need a row.
3. Local sessions are not measured (SP8 used documentation only). The allow rule is the documented way to stop the
   prompt; the first real local session shows whether the artifact tools exist there.
