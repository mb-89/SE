---
id: AB5.5
title: Remove the old start report of se hook SessionStart
group: AB5
serves: [MS1, DEC-U4, DEC-U61]
in: [AB5, MS1.3, WQ1.6]
where: [se/internal/state/config.go, se/internal/app/app.go, se/tests/cases/]
estimate_min: 40
---
# AB5.5 Remove the old start report of se hook SessionStart

Outcome: a session start shows SE's identity once, in the status band, and no start report in the agent's context.

Bottom line: the old `se hook SessionStart` no longer says who SE is, its mode or the state at a new or resumed
session. It still says what only it can say, and only when there is something to say. In this repository a real
session now gets no SE text at its start.

## For the person

- **Gone at startup and resume:** "SE 7.2.0, a systematic engineering agent. Docs: …", "mode: SE" and the state
  line ("no steps done; out of date: kickoff …; next: kickoff"). The band shows the version and the state (DEC-U4).
- **Kept, because nothing else says it yet:** a critical line where SE cannot run; the state again after a
  compaction or a clear (F6); the last handover note (F6); changed project settings (C33); "retro due" (F7); upgrades
  on offer (C21 use 9); the mode line in a foreign project (F13, F14). Each shows only when it applies.
- **Choice:** the card says "keep only the notice for SE is not running". I read that as the critical lines. A
  hub-down notice stays the band's job (PS3.7 S10, AB5.4). Rejected: remove all text, because handover, retro due,
  settings and upgrades would then have no surface at all.
- **Risk:** 14 cases of iteration 1 in `se/tests/cases/` asserted the old identity or state text. I changed only those
  asserts, after DEC-U4 ("the status bar replaces the start report"). Their other asserts stay.

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Session start | Claude Code, the plugin's `SessionStart` command hook | `se hook SessionStart`, the event on standard input | `source`: `startup`, `resume`, `compact`, `clear` | exit 0; standard output as above, empty when nothing applies |
| Settings schema | `se hook`, `se config` | Go: `app.schema()` | - | old element defaults, plus every parameter of the built-in manifests |

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| S1 | No identity, no mode line and no state at `startup` and `resume`. | DEC-U4, DEC-U61: the band is the identity and shows the state. MS1.3 already removed the notice. | Keep the identity in a foreign project: the band shows SE there too (MS1.3). |
| S2 | The state again after `compact` and `clear`. | F6: the agent lost its context. AB4.3 restates after `resume` and `compact` over the hub; `clear` has no other path. | Drop it: F6.vb and F6.vc would lose their only path. |
| S3 | Keep the lines that apply only sometimes: critical, handover, changed settings, retro due, upgrades, foreign mode. | No other surface carries them yet. DEC-U52 asks to port before removing. | Remove them now: features lost with no replacement. |
| S4 | `project.name` and `project.iteration` are not "changed settings". | They name the project; the band and `se status` show them. Else this repository got the line at every start. | Report them: a start report every session. |
| S5 | `app.schema()` takes every parameter of the built-in manifests; the old defaults win on a clash. | Seen live: WQ1.6's keys gave "no setting project.iteration" at the start. `plan.repos` had the same gap. | A `work.Settings()` list by hand: a second list of the same keys. |

## Tests

- `TestStartAddsNoReport` (state): `startup` and `resume` give done, no text, no warning; the start is logged.
- `TestStartRestatesAfterCompactAndClear` (state): `compact` and `clear` give the state line only.
- `TestStartInAForeignProject` (state, changed): the mode and `se new` lines, no identity.
- `TestStartSaysWhenSECannotRun` (state): a broken installation gives only its critical line.
- `TestStartLeavesOutTheProjectsName` (state): `project.*` in `se.yaml` gives no text.
- `TestSchemaKnowsTheManifestParameters` (app): the schema has `project.name`, `project.iteration`, `plan.repos`.
- `TestStartLeavesOutAHandoverThatRepeatsTheState` now runs at `compact`; `TestStartPassesTheHandoverOn` expects the
  handover as the first line.
- Cases changed (only the old identity or state asserts; each now asserts the identity is absent): C25.u1q, C25.u3f,
  C25.u3g, F10.vc, F40.vb, F40.vc, Q17.vd, Q6.v, Q6.vb, S1.r4, S1.r4c, S2.r1, S3.r1, S7.r2c. Q6.v and Q6.vb now check
  the installed version in `apm.lock` instead of the identity line.

## Red

- `TestStartAddsNoReport`: `startup: got {… Result:SE 7.2.0, a systematic engineering agent. Docs: …}; want done with no text` (and `resume`).
- `TestStartRestatesAfterCompactAndClear`: `compact: got {… Result:SE 7.2.0, a systematic engineering agent …}; want the state line only`.
- `TestStartInAForeignProject`: `got {… Result:SE 7.2.0, a systematic engineering agent …}`.
- `TestStartSaysWhenSECannotRun`: `got "critical: …; remedy: RUNME setup repair\nSE 7.2.0, a systematic engineering agent …"`.
- `TestSchemaKnowsTheManifestParameters`: `the settings schema has no project.name` (and the other two).
- `TestStartLeavesOutTheProjectsName`: `got "project settings changed: project.iteration = 2 (default 0); project.name = SE (default )"; want no text`.

## Design output

### For the person

- **Outcome reached on the live path.** After `RUNME setup install`, a real `claude -p` session in this repository:
  both SessionStart hooks exit 0 with empty output. With a changed installed file, `se hook SessionStart` gives
  `critical: installed SE differs from its lockfile (README.md); remedy: RUNME setup repair`.
- Built as the decisions above. The first build removed every line; the case run showed the features it would lose,
  so I narrowed it (S3).

### What was built

- `se/internal/state/config.go`: `Start` drops the identity, the mode line and the state at `startup` and `resume`;
  `lost(ev)` reads the event's `source`; the `project.*` filter. `Docs`, `Identity`, `identityTail` and
  `installedVersion` are removed (no caller left).
- `se/internal/app/app.go`: `manifestSettings`, used by `schema`.
- Tests and cases as listed.

### Differences from the design input

- No design input was written before the build (the card was clear); this file holds both.

### Findings

1. Handover, changed settings, retro due and upgrades still reach the agent from the old start entry. They need a
   new place (the band's dashboard, or a hub value) before the old entry can go. → new card: Port the start's
   remaining notes to the band
2. The old entry still prints "se does not run in the agent's shell" when `CLAUDE_ENV_FILE` is missing, for example
   when run by hand. → no issue: correct where it applies; a real session sets the file.
3. The iteration 1 cases still name C25 use 1 ("first line names SE") in their text. Their asserts now follow
   DEC-U4. → no issue: the case text is the source's words; DEC-U4 is the record.

### Decided without a person

- S3, keep the sometimes-lines. Sure: medium. The card asked for less; the cases showed the cost.
- S4, `project.*` not reported as changed. Sure: high.
- Changing 14 iteration 1 cases. Sure: medium. DEC-U4 answers it, but the person may want to see the list.

### Time

- **Work:** 40 min (tests, `Start`, schema, cases, live checks).
- **Overhead:** 15 min (merge of night, reading the old start, full runs, this file).
- **Lost:** 15 min (a first build that removed too much and was redone; a JSON rewrite that changed the files' format).
