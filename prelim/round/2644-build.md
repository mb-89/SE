# The build of #2644: a wrong entry in the list of risks is an error

**State: paused.** The code and its tests are finished. Built ahead of the yes, on `provisional/2644-now` from the package `33c1ed365`. A no drops the branch.

**What a person sees.** Somebody types a wrong line into `docs/raid.md`. `se check` then names the entry, the line and what to do:

```
docs/raid.md:95: chk-100 error (the entry R90: the column impact is "high"); remedy: write a whole number from 1 to 5 into the column impact
```

A new wrong entry stops a push. One that stood there at the last push is a warning there. A release stops for both. `se raid` works as before, with the same words.

**On the day it goes in, nothing changes for SE itself.** SE has no `docs/raid.md`, on no branch. Its risks are the table in `board-export/work.md`, which this rule does not read. That comes with #2636.

## The trial on a clone of SE

I turned the table of the board export into a `docs/raid.md` (86 entries), pushed it to a remote on this machine, and ran `se check docs/raid.md`: **37 findings**, all warnings, for they stood there at the last push.

| Findings | Why |
| --- | --- |
| 29 | 28 decisions and 1 debt: `docs/raid.md` has four types; the other two are for the files of #2636 |
| 6 | dependencies with IDs such as `DEP1`: the list gives a dependency the letter `D` |
| 2 | R1 and R2: impact 4 or more and no tripwire, as the Design says |

So only two of the 37 are faults of the risks themselves. A wrong entry added after that was an error at once. The check of the 86 entries took 1.2 seconds, 0.9 of it without them.

`se push` could not be tried in the clone. It refused with: "chk-056: you are on more: se-flow manages this project, and it takes the work of a card from the branch work/<id>; only the merge of the flow writes main". I stopped there. The push is proved by a test, and so is the release.

## Tests

`se test` by impact against `33c1ed365`, in three runs of at most 385 tests: chosen 773, passed 756, failed 1, not run 16. The commit tested is `6d29a35d3`; after it came this report alone.

- The one failure is `TestNoStartHidesARule` under load. Run alone, it passes. It fails so on the package too.
- Not run: tests that need `SE_REAL=1` or `SE_SUITE=1`, measurements, and cases that are not built yet.

- The proofs: `TestPushAndAWrongRisk` and `TestReleaseAndAWrongRisk` (new, in `se/internal/land/raid_test.go`), `TestStoredFileOldPlaces`, `TestRaidRowsEditedByHand` and `TestRaidFrameEditedByHand` (typed by hand).
- Three planted faults, each caught: the rule finds nothing (4 tests fail), no old entries (2), a tripwire only from impact 5 on (4).

## Differences from the trial build `7dd8acc29`

- The number is chk-100, not chk-116.
- `se/internal/learn` asks the template itself, as the Design says. The trial handed a gate in from outside. So `Raid` and `RaidProblems(b)` keep their short form, `TestRaid` is unchanged, and the new error lrn-022 is not needed.
- `TestCameTrueBesideAWrongRow` runs the whole retro, with one session log missing. The trial asked one function only.
- The files in `raid/` that the trial also read are left out: that is #2636.
- The template and its examples are byte for byte those of the trial, and of `provisional/dev-next`.

## Differences from the Design

- **A format line that SE does not read** is a finding of the new rule: `raid/2`, `"raid/1"` in quotes, or a line above the front matter. The Design leaves such a file to `format.missing`, but that rule says nothing there, and the whole list went unchecked. With no format line at all, `format.missing` speaks alone.
- **What stands around the rows** is checked too: a closed entry that is not below `## Closed`, a head with its columns in another order, a missing `|` at the start or end. SE read less than the person wrote, or read it wrongly, and said nothing.
- **Eight cells are right only in an older list**, one whose head has eight columns. Else a forgotten cell shifts the others, and the plan counts as the tripwire.
- A small table of another kind is no list of risks. The reason of a closed entry may go on in the next line, when that line is indented.

## Choices

- The test `TestEveryTemplateHasWidgets` has a list of places with no widget. The place `body/sections` of this template is on it now, as in the trial. In the trial the list also let such places through in the examples of all templates. Here that holds for this one place only. No other test that was there changed what it asks.
- Free text below `## Closed` is an error, as the Design says.

## The second reader

It found the format line, the heading, the head row, the forgotten cell, the missing `|` and the table of another kind. All are repaired. Left as they are:

- Somebody corrects only a broken format line: the wrong entries below are then new errors at the push, though nobody touched them. SE read none of them before.
- `R1` and `R01` count as two IDs. An entry may be closed twice, or on a day in the future.
- An example in a code fence or an HTML comment counts as a row. `se raid` reads it as one too.

## Not checked

- `SE_REAL=1`, the check in the hook after a save in a real session, an editor, and Windows.
- `se push` and `se release` of the real program; both are tested on fakes.

## Conflicts with the other branches (git merge-tree)

| Branch | Files | What to take |
| --- | --- | --- |
| `2524-on-package`, `2620-now` | `checks/module.yaml`, `errid/ids_gen.go`, `all-defaults-from-manifests.yaml`, `same-values.json` | both rules, one with a new number; make the other files again |
| `2903-on-package`, `2916-on-package` | `checks/module.yaml`, `errid/ids_gen.go` | the same |
| `3030-on-package-2` | `learn/raid.go` | both imports, `keep` and `sedoc` |

None with `main`, #2610, #2618, #2627, #2862, #2907, #2917, #2864, the settings and the merge test. The new number also stands in `se/internal/land/raid_test.go`, `check_test.go`, `olds_test.go` and `formats.go`.

## What #2636 still needs (one file per entry)

- The files: 86 entries from `board-export/work.md` into `raid/<ID>.md`, with "Tripwire: ...; fallback: ..." as fields. The trial has them (`955f5e00d`). R1 and R2 need a tripwire; the trial wrote both, and the person did not see them yet.
- A reader of `raid/` in `learn`, so that the release report, the retro and the next free number count the files (trial: `15504db6d`). `se raid close` has to handle an entry that is a file.
- The rules over all entries: one ID once, and "merged into" an ID that exists.
- A decision on the letters: the list gives a dependency `D`; the board has `DEP1` for a dependency and `D1` for the debt.
- Who may write `raid/` through SE: its design has this as an open point.
- What becomes of `docs/raid.md` and of the table on the board, so that there is one list.
- The form is ready. The files name the template as `se-std/item/raid`; the short name `raid` in the design of #2636 works only with #2768.

## Message for provisional/all

It stands for itself; no other issue has to go in before it.

Provisional PS2.8 #2644

What the person sees: a wrong line in the list of risks is named with its place and what to do, also when somebody typed it by hand.

Provisional decisions:
- an entry has a type, a text, how likely, how bad, the sign that it comes true, a plan, a source, a test and a state; instead of the longer draft with title, owner and dates; why: nothing reads more than these; if no: you name the fields, and only the form changes
- a risk that is bad (4 or 5) needs the sign that it comes true, also when you accepted it; instead of a warning; why: the release names such risks; if no: the sign may be missing
- a wrong entry from before is only a warning at a push, and it stops a release; instead of stopping both; why: a new check must not stop work that nobody touched; if no: the old entries stop the next push too
- a list whose first lines are damaged is an error as well; instead of silence; why: the list was then not read at all; if no: such a list goes unchecked again
