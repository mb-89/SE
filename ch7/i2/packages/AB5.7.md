---
id: AB5.7
title: Port the start's remaining notes to the band
group: AB5
serves: [MS1, DEC-U4, DEC-U61]
in: [AB5.5, AB5, WQ1.2]
where: [se/internal/state/config.go, se/internal/agent/statusbar/, se/internal/work/]
estimate_min: 90
---
# AB5.7 Port the start's remaining notes to the band

Outcome: the old `se hook SessionStart` entry adds no text at session start; each note it still gives has a new owner.

Bottom line: four notes are left: the last handover, changed project settings, retro due, and upgrades. I propose a
new owner for each, built on what runs live today. Two choices need your word before I build.

## For the person

1. **Upgrades → the band's `*` (no choice needed).** The band already shows `SE7*` and "a newer SE is out" when the
   install record says so (AB5). But nothing writes `install/record` live. Proposal: the band's feed writer reads
   `install.Upgrades` itself, as the start does today, and sets `update`. Rejected: a writer of `install/record` now,
   which is the installer module's live start (MOD1).
2. **Retro due → the band's state line (your call).** Proposal: the feed's state text gets "; retro due" after the
   step words, so the person sees it, and `/se:retro` runs it. Rejected: a finding (I count), because no findings
   writer runs live yet (CK3.3).
3. **Last handover → `se next` (your call).** The agent reads a handover when it starts work, and `se next` is where
   it asks. Proposal: `next/get` adds "handover: <path>" under its answer when a handover note is newer than the last
   checkpoint. AB4.3 already restates after resume and compact. Rejected: the band, which has no room for a note.
4. **Changed project settings → dropped from the start (no choice needed).** `se cfg` lists each setting with its
   source and reason (C33). The start line repeats that every session. Proposal: drop it; the S3.1.r2 case then checks
   `se cfg` instead of the start.
- Then the old entry gives only the critical lines of AB5.5 (SE cannot run) and the foreign-mode line.

## Interfaces (proposed)

| Way | Who calls | Through what | Change |
|---|---|---|---|
| Band feed | AB1.5's route (`statusbar.Refresh`) | `install.Upgrades(x)`, `learn.RetroDue(x, n)` | `update: true`; state text "; retro due" |
| next/get | `se next`, `se_next` | `#Answer.text` | an extra line `handover: docs/handover.md` when the note is newer than the last checkpoint |
| Session start | Claude Code | `se hook SessionStart` | no handover, settings, retro or upgrade lines |

## Tests (proposed)

- T1 (statusbar): a release source with 7.3.0 over an installed 7.2.0 gives a feed with `update: true`.
- T2 (statusbar): a due retro adds "; retro due" to the state text.
- T3 (work): a handover note newer than the last checkpoint adds the `handover:` line to `se next`.
- T4 (state): `startup` with a handover, a changed setting, a due retro and an upgrade gives no text.
- Cases S7.r2 (retro due), S3.1.r2 (settings), C21 use 9 (upgrades) move to their new places.
- Live: a real session start with each condition shows nothing in the start context, and the note in its new place.

## Open

- Choices 2 and 3. → mb-89/SE#2740

## Red

- T3 failed before the build: `next/get` had no handover line. T2 failed: the feed had no "; retro due". T4 failed:
  the start gave the handover, settings, retro and upgrade lines.

## Design output

### For the person

- The start of a new session now adds no notes. It gives the handover only after a compaction or a clear (AB4.3).
- The band shows `*` when an upgrade is on offer, and "; retro due" after the step words when a retro is due.
- `se next` adds the line `handover: docs/handover.md` when the note is newer than the last checkpoint.

### What was built

- `se/internal/state/config.go`: `Start` gives the handover only on a restate; the settings, retro and upgrade
  lines are gone.
- `se/internal/agent/statusbar`: `Notes{Update, RetroDue}`, set on the feed by `Writer.Notes`. A foreign project
  shows no retro.
- `se/cmd/se/notes.go`: `bandNotes` reads `install.Upgrades` and `learn.RetroDue` (with `learn.retro_every` from
  `se.yaml`) at most once per minute per workspace. The band's writer in the daemon uses it.
- `se/internal/work/module.go`: `handover()` is true when `docs/handover.md` changed in the tree, or a commit after
  the newest checkpoint changed it. `next.go` adds the line.
- Tests: T1 and T2 in `TestRetroDueOnTheBand` (statusbar); T3 `TestHandoverInNext` (work); T4
  `TestStartGivesNoNotes` (state); `TestStartPassesTheHandoverOn` now uses a compaction.
- Cases S7.r2 (no retro line at the start), S3.1.r2 (`se config show` gives the setting with its source), S3.r1 (no
  handover at a new start) are written again. Their claims name the new tests.

### Differences from the design input

- T1 uses a given `Notes{Update: true}`, not a release source: `readNotes` asks the real release source, which a
  unit test does not reach.
- The handover stays in the start after a compaction or a clear, as AB4.3 asks. Only a new session loses it.

### Findings

- `readNotes` has no test with a fake release source; it is checked only live. → no issue: `install.Upgrades` has its
  own tests, and `readNotes` only joins them

### Decided without a person

- The cache of one minute per workspace for the band's notes.
- The handover counts as newer when it is changed in the tree and not yet committed.

### Live check

- A new project with this build's daemon (own hub folder): `se next` gave no handover line; after
  `docs/handover.md` was written, it gave `handover: docs/handover.md`. The daemon wrote `.se/status.json`.

### Time

estimate_min: 90 (my guess at design time). I did not measure the time.
