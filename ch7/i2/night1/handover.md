---
title: Handover
---
# Handover

> [!bluf]
> Three things wait for you: allow two pushes (the style's values and the obs push rule), decide who hosts the
> long-lived responders, and settle IT1.5 and IT1.2. Everything else is decided or in hand: a cleanup session removes
> the night's test defects, and a script prunes 62 of the 89 branches of mb-89/SE when you run it.


For the person, the morning after the night run. This vault is also published as a private artifact, "The first
night run of iteration 2"; the copy in the repository is the source.

Everything here is provisional. Accept or drop each branch as a whole; nothing went to `main`, and no pull request
is open.

## Check these first

1. **Two pushes wait for you.** Each session's own check refused them. Approve each one when it is shown to you.
   - The style's O7 values, commit `f272fef`, in the session "Night obs-html: O5 progress, O6 tree, O7 style
     tokens". The style then needs a release before pages use its values.
   - The obs push rule, in this session: a cloud session pushes its own `claude/*` branch with plain `git push`,
     and the public check runs before the merge into `main`. The rule now in obs names a tool a cloud session
     cannot run, so obs pushes stop at each session's check.
2. **Who hosts the long-lived responders and values.** Six packages raised it (HUB1.2, HUB1.3, LOG1.1, IT1.1,
   IT1.3, CL1). A value lives in its writer's process, and nothing starts Log, Items, the clock or help. HUB1.3
   proposes one `app.Serve(bus)` that starts every responder: each `se` call runs it with the hub off, the
   daemon runs it with the hub on.
3. **Design questions only you can settle.** No record answers these:
   - IT1.5: a broken link is now reported by Items and by Checks. One element must own it.
   - IT1.2: `items/changed` holds the last burst, not every item; a deleted item cannot be shown.
   The proof of a person (DEC-U22) and the private pattern scrub (DEC-10c) are settled. RG1.6 and PC1 follow them.
4. **The retro's changes.** Four, in [[retro|Retro]]: no wall-clock time in normal tests, contract tests only
   for ports a package calls, one repository per session with an allowed push, and forgiveness, not permission.

## Branches

| Repository | Branch | State |
|---|---|---|
| mb-89/SE | `claude/happy-tesla-va0d5i-night` | 28 planned and 15 extra packages merged, all suites green, with the hub off too |
| mb-89/SE | `claude/happy-tesla-va0d5i-night-<package>` | each worker's own branch, already merged into the night branch |
| mb-89/obs | `claude/se-ui-provisional` | O3 and O4 pushed |
| mb-89/obs-html | `claude/se-ui-provisional` | O1 to O6 and the O7 names pushed, last `44e5ae6` |
| mb-89/obs-html-style-generic | `claude/se-ui-provisional` | not pushed (see 1) |

## Open points by package

Each package file in `ch7/i2/packages/` has its full Open list. These are the ones that block other work or ask
for a decision.

| Package | Open point |
|---|---|
| HUB1.2 | Workspace naming; the lazy hub; no headers or chunks. |
| HUB1.3 | Is the variable `SE_HUB_OFF=1` enough, or also a setting? Does the hub-off benchmark need messages across processes? |
| MSG1.1 | `source` is used twice in `contracts.cue`. |
| MSG1.2 | The `yaml.v3` dependency; the fake hub given to HUB1.2. |
| MF1 | Elements without commands get no manifest, so Items has no help entries. |
| RG1.1 to RG1.3 | 40 old tools dropped, 40 old cases set to todo, old commands kept hidden and lost over MCP. |
| RG1.4 | A prefix needs two letters; command names are corrected only for letter case. |
| RG1.5 | `install` and `testsel` still report their first progress at 60 s. |
| RG1.6 | A fix, not a question: a `contracts.cue` example calls a shell command a typed command. DEC-U22 means a command caught before the model. The `reserved` manifest field copies `act`. |
| VC1.2 | A "not merged" error case in the contracts. |
| VC1.3 | Move the OS door's `git --version` probe into the Git port? Must real test suites stay behind the port? |
| VC2.1 | Who supplies a step's owned paths; keep the old `se checkpoint` until PS? |
| IT1.1 | What counts as an item; a cheap head id in `vc/read`. |
| IT1.3 | Merge or replace; two owner tables. |
| PR1 | The door exception list. |
| LOG1.2 | The hub stamp rule changed; a gap kind. |
| LOG1.3 | No list operation for notes. |
| DI1 | Every night package file fails the preliminary design-input shape. |
| SH1.1 | Go code moved to `se/internal/process/guards/shell/`; the pwsh version from the install record. |
| SH1.2 | The settings lines to install the shell hook are in `SH1.2.md`; nothing is installed. |
| ST1.1 | The `se.yaml` shape; a hand-edited guard without a reason is refused. |
| CK1.1 | The finding id form `<rule>@<path>[:line|#part]`; review the 17 expectation lines. |
| EX1.1 | The glossary's home; `se help` is still not hosted. |
| CL1 | One clock writer per hub? Many packages still read the wall clock directly. |
| SH1.2, AB1.2 | Nothing installed; the settings lines are in the package files. `se-hook` as its own program, failing open before PS3? |
| SP2 | Take CUE v0.15.4 in PS1 (+8.9 MB stripped)? May a derived template only narrow a field? Out of date by definition hash or by resolved hash? |

## Work only the person can do

- SP10's benchmark on the reference machine.
- SP11 on a real managed machine, and the reference task.
- SP12's `run.sh` on the person's machine and in a project thread.
- A Windows run of the whole suite.
- The bless rework; the person leads it.

## obs, obs-html and the style

[[obs-run|obs, obs-html and the style]] holds the decisions O1 to O7 and the Work table. Points from the obs-html
session for O1 and O2:

- The tabs ship inside the screens feature, not as a feature of their own.
- `--live` also works with `screens`; it takes the manifest and rebuilds with default options only.
- A page with unsaved edits shows a Reload key instead of reloading; only bless drafts survive a reload.
- A page that loads a build and connects after the next one gets no catch-up. The artifact should carry its
  build id.
- `obs-document --serve` does not pass `--live`; that is a core change.

Points from the obs-html session for O5 to O7:

- The tree is a treegrid, because each row's cells take focus. Cells keep their own Tab stops; no
  `aria-setsize` or `aria-posinset` yet.
- A cycle check reads every note with the parent property, also notes the view does not show.
- Progress shows in tables, trees and print, not in card metrics: that is a core change.
- The O7 names are flat under `color` (`progress-track`) and are aliases in obs-html; the style gives the values.
  Live is green, Reconnecting amber. The text forms are "4 of 10" and "40%".

Points from the obs-html session for O3 and O4:

- The core pin points at the obs branch `claude/se-ui-provisional`. It must go back to a tag before any release.
- An answered page keeps the vault's value in the editor and shows the sent value beside it. obs never writes the
  vault; the caller applies the edit.
- Send carries only the edited field, not its projection. Send shows on every page with a property editor, as O3
  says.
- The newer core brought a stricter style lint; two test vaults are on the diagnosed list instead of reworked.
- An editor embedded from another note still edits the host chapter's field. This was so before.
- An unsaved edit is lost on reload. A reopened saved copy sends its edits again, with the same value.

## What comes next

1. Decide 1 to 3 above.
2. Walk O1 to O7 out of "provisional", then the page packages PG1 to PG15 and IF4.e follow the UI direction.
3. Merge the night branch into `claude/happy-tesla-va0d5i` once the decisions hold.
