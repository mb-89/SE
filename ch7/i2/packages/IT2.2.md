---
id: IT2.2
title: Changes and guesses
group: IT2
serves: [F63.c, F63.d]
in: [IT2.1]
where: [se/internal/items/values/change.go]
estimate_min: 150
---
# IT2.2 Changes and guesses

Outcome: when a person changes a named value, every item that uses it shows the new value at once, and SE names
each of those items as out of date until someone checks it; a value marked as a guess carries the mark at every use.

Bottom line: a using item is out of date when the value now differs from the value at the item's last commit. A
commit of the item clears it, or an empty commit that names it. A guess shows as `300 bar (guess)` at each use.

## For the person

- Out of date means: the value changed after the using item was last committed. SE compares the value today with
  the value at that commit, through Git. Nothing is stored in any file.
- You see it in two places: a warning finding `values.changed` on each using item ("F12#max-pressure changed from
  300 bar to 350 bar after docs/A.md was last committed"), and the field `se.out_of_date` when an item is read.
- To clear it: edit and commit the using item. When it needs no edit, make an empty commit with the trailer
  `SE-Checked: docs/A.md`. Rejected: clear on any edit without a commit (an unsaved typo fix would hide the change),
  and a "seen value" written into the using file (a golden copy, C11).
- Only the number and the unit count as a change. Marking a value as a guess, or no longer a guess, does not make
  its users out of date.
- A guess shows as `300 bar (guess)`, as the link text, at every use. Rejected: `~300 bar` (reads as "about") and
  `300 bar?` (easy to miss).
- An open page of a using item updates when the value changes: SE sends the using item again on `items/changed`.

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| Mark a guess | person, agent | the defining item's file: front matter `values` (IT2.1) | `values: {<name>: {value, unit, guess: true}}` | none; the index reads it |
| Read an item | pages, agents, other modules, through the hub | NATS request `items/get` (IT1.3) | `msg.Request{kind: items/get, args: {path}}` | `msg.Item{path, template, hash, fields, body}`; `fields` has `se.values` and `se.shown` (IT2.1, now with the guess mark) and new `se.out_of_date` |
| Changed items | pages, process, trace, through the hub | hub value `items/changed` (IT1.2) | none | `msg.Item` for each file that changed on disk and, new, for each item whose shown value changed; with the derived fields |
| Findings | the status bar, the cockpit, the check | hub value `findings/items` (IT1.5) | none | `[]msg.Finding{id, rule, severity, path, line, cause, expectation, remedy, link}`, new rule `values.changed` (warning) |
| History | the items module | NATS request `vc/read` (VC1) | `msg.Request{kind: vc/read, args: {op: log, ref: HEAD}}` and `{op: show, ref: <commit>, path: <defining item>}` | `msg.Item` with `fields.log` (commits with `id`, `files`, `trailers`), or the file at that commit in `body` |
| Check without an edit | person, agent | a Git commit, through the vcs door | an empty commit with the trailer `SE-Checked: <path of the using item>` | none; the next read sees it |
| Render a body | other Go modules (pages) | Go call `values.Show(body, uses)` (IT2.1) | the body and the uses | the body with each value link as `[<shown>](<href> "<title>")`; `<shown>` ends with ` (guess)` for a guess |

`se.out_of_date` is a list, absent when it would be empty (DEC-U62). Each entry has `link` (as written), `item` (the
defining item), `name`, `was` (the shown value at the checkpoint), `now` (the shown value today) and `since` (the id
of the using item's last commit or check).

## What the package does

It closes F63: a changed value reaches every use (F63.c), and a guess is visible at every use (F63.d). The value
at each use is already read fresh (IT2.1). This package adds the out-of-date state of the using items, the finding
that names it, the refresh of open pages, and the guess mark.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| C1 | The checkpoint of a using item U is the newest commit on HEAD that changes U's file or carries the trailer `SE-Checked: <U's path>`. U with no commit has no checkpoint and is not out of date. | F7: out of date means the inputs changed since the last checkpoint. A commit is what SE already uses as a checkpoint (`SE-Step`, `SE-Inputs`). A new item is written against today's value. | A stamp in U's front matter: a copy that goes stale (C11), and an edit SE makes in the person's file. A state kept in the index: lost at a rebuild, and blind to changes made while SE was off. |
| C2 | U is out of date for a use when the defining item D, read at U's checkpoint (`vc/read show`), had the value and its number or unit differs from today's. D missing at that commit, or the name missing in it, gives no mark. | Compare values, not commits: an edit of D that leaves the value alone must not flag U. A missing old value is a rename or a broken link, which `values.missing` already reports. | Compare D's commit dates with U's: every typo fix in D would flag every user. |
| C3 | The guess flag is not part of the compare. | Confirming a guess with the same number changes nothing U says. | Compare the guess too: a confirmation would flag every user for no new number. |
| C4 | Out of date shows as a warning finding `values.changed`, one per using item and use, with cause "<D>#<name> changed from <was> to <now> after <U> was last committed", expectation "an item that uses a value was checked against its current value", remedy "check <U> against <now>; commit it, or make an empty commit with the trailer SE-Checked: <U>". `items/get` gives the same as `se.out_of_date`. | The status bar and the cockpit already count item findings (IT1.5). A warning: work to do, not a broken item. | An error: it would block a gate for a number that may be fine. A new hub value: a second channel for one fact. |
| C5 | The pure part lives in `se/internal/items/values/change.go`: `Checkpoint(log, path)`, `Changed(uses, then)` and the guess mark in `Value.Shown`. The Git asks live in the items package (`se/internal/items/changes.go`), beside IT2.1's `values.go`. | The card's `where`. `values` must not import `items` (a cycle, IT2.1 output). | All in `items`: the pure compare would need the hub to test. |
| C6 | The guess mark is ` (guess)` after the value, in `Value.Shown`. So `se.values[].shown`, `se.shown` and `values.Show` carry it alike. The link title also ends with ` (guess)`. | One place makes the mark; every use shows it (F63.d). Plain text reads the same in Markdown, Obsidian and a page. | `~` or `?` (see For the person). A colour or an icon: not in plain Markdown; a page may style the `guess` field later. |
| C7 | When a burst changes the value of D, each item that uses that value is written to `items/changed` again, with its derived fields. | An open page of U listens to `items/changed`; without this it keeps the old number. | Each page looks up which items link to a changed path: the same logic in every page. |
| C8 | The findings are derived at start and after each burst, as IT1.5 does; `items/get` derives `se.out_of_date` on each read. Each read asks `vc/read log` once, and only for an item that uses a value. `show` answers are kept in memory by commit and path (a commit never changes). | Derived, never stored (C11). Items without value uses pay nothing. | Keep the log between reads: SE sees no commit (the watcher skips `.git/`), so a kept log would go stale. |
| C9 | No new CUE and no new parser. The definitions come from IT2.1's `values.Parse`; the compare is of two parsed values. | The person's rule: CUE where CUE gives the logic. The compare of two numbers and two unit texts is no logic CUE adds. | A CUE unification of the old and the new value: the same compare, through a second runtime. |

## Ports and message types

- Answers `items/get` (adds `se.out_of_date`; the guess mark in `se.values` and `se.shown`).
- Writes `items/changed` (adds the using items of a changed value) and `findings/items` (adds `values.changed`).
- Asks `vc/read` `log` and `show` (existing ops; the items module already asks both).
- Types: `msg.Item`, `msg.Finding`, `msg.Request`. No new contract row (the verification row has none).

## Tests

`se/internal/items/values/change_test.go` (pure) and `se/internal/items/changes_test.go` (with the Git fake and the
hub fake, in memory):

- C-1 `TestChangeReachesBothUsesAndMarksBothOutOfDate` (the card, F63.c): F12 names `max-pressure: 300 bar`, A and B
  use it, all committed. F12 changes to 350 bar. Both `items/get` give `350 bar`; both have `se.out_of_date` with
  `was: 300 bar`, `now: 350 bar`; `findings/items` has one `values.changed` on each.
- C-2 `TestGuessShowsItsMarkAtEachUse` (the card, F63.d): `guess: true`; both uses show `300 bar (guess)` in
  `se.values` and `se.shown`, and the title ends with `(guess)`.
- C-3 `TestCommitOfTheUserClearsIt`: A is edited and committed after the change; A has no mark, B keeps it.
- C-4 `TestEmptyCommitWithCheckedClearsIt`: an empty commit with `SE-Checked: docs/B.md` clears B only.
- C-5 `TestOtherEditOfTheDefinerMarksNothing`: F12's body changes, the value stays; no mark.
- C-6 `TestGuessFlagAloneMarksNothing`: `guess` goes from true to false; no mark, the `(guess)` goes.
- C-7 `TestNewUserIsNotOutOfDate`: an uncommitted new item that uses the value has no mark.
- C-8 `TestOpenPageGetsTheUser`: a burst that changes F12's value writes A and B to `items/changed`, with the new
  `se.shown`; a burst that changes only F12's body writes F12 alone.
- C-9 `TestCheckpointAndChanged` (pure): `Checkpoint` picks the newest commit with the file or the trailer;
  `Changed` compares number and unit and skips a missing old value.

## Open

Nothing for the person.

Findings for the integrator, not blocking:

- `items/changed` "holds each item that changed on disk". C7 also sends items whose shown value changed. The
  `holds` text of `contracts.cue` should say so (a small contract change, DEC-U75).
- A commit changes no working file, so the findings refresh at the next burst or start, not at the commit.
  `items/get` is always fresh. A hub value for the head commit (VC) would close the gap.
- `vc/read log` reads the whole history. A `path` filter (the contract already allows `path`) would keep C8 cheap
  in a long history.
- IT2.1 parses the value shape (`{value, unit, guess}`) by hand in Go. Under the person's rule, that shape belongs
  in a CUE definition checked by CUE; IT2.3, which brings CUE expressions to values, is the natural place to move
  it (DEC-U52).
