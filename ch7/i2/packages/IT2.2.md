---
id: IT2.2
title: Changes and guesses
group: IT2
serves: [F63.c, F63.d]
in: [IT2.1]
where: [se/internal/items/values/change.go]
estimate_min: 90
---
# IT2.2 Changes and guesses

Outcome: when a person changes a named value, every place that shows an item that uses it shows the new value,
open pages included; a value marked as a guess shows `~` at every use.

Bottom line: the value at each use is read fresh (IT2.1). This package adds the guess mark `~300 bar` and sends each
item whose shown values changed again on `items/changed`, so an open page updates. A change does not make any other
item out of date: the change ripple is a backlog item.

## For the person

- A guess shows as `~300 bar` at every use: as the link text, in `se.values` and in `se.shown`.
- When a value changes, every use shows the new value at the next read. An open page of a using item updates too:
  SE sends that item again on `items/changed`.
- A change does not make the using items out of date, and gives no finding. The change ripple is in the backlog.
- Turning a guess on or off counts as a change of what is shown: the using items are sent again too.

## Changes at bless

The person blessed it with changes: "1) guess can be ~ thats ok. 2) lets make change ripple a backlog feature. I
dont know how to do it witout creating toil".

- The guess mark is `~` before the value (`~300 bar`), not ` (guess)` after it.
- Dropped: the out-of-date state, the checkpoint through Git, the finding `values.changed`, the field
  `se.out_of_date` and the trailer `SE-Checked` (old C1 to C4, C8). The card now says: "a change does not make
  other items out of date". The ripple is a backlog item (the integrator writes it).
- Kept: the refresh of open pages through `items/changed` (old C7).

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| Mark a guess | person, agent | the defining item's file: front matter `values` (IT2.1, `values.cue` `#Measured`) | `values: {<name>: {value, unit, guess: true}}` | none; the index reads it |
| Read an item | pages, agents, other modules, through the hub | NATS request `items/get` (IT1.3) | `msg.Request{kind: items/get, args: {path}}` | `msg.Item{path, template, hash, fields, body}`; in `fields`, `se.values[].shown`, `se.shown` and `se.derived[].shown` carry `~` for a guess |
| Changed items | pages, process, trace, through the hub | hub value `items/changed` (IT1.2) | none | `msg.Item` for each file that changed on disk and, new, for each item whose shown values changed, with its derived fields |
| Render a body | other Go modules (pages) | Go call `values.Show(body, uses)` (IT2.1) | the body and the uses | the body with each value link as `[<shown>](<href> "<title>")`; `<shown>` starts with `~` for a guess |

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| G1 | The mark is `~` before the shown value: `Value.Marked()` in `values/change.go`. Every display of a value uses it: `Use.Markdown`, `Use.Fields` (`shown`) and `se.derived` (`shown`). `Value.Shown()` stays without the mark. | The bless. One place makes the mark; every use shows it (F63.d). `Shown` stays plain because IT2.3 compares kept results with it and keeps `guess` apart. | ` (guess)` after the value (the first proposal). A colour or an icon: not in plain Markdown. |
| G2 | After a burst, the watcher compares the shown values of each item that uses a value, before and after the burst. Each item whose shown values changed, and whose file did not, is written to `items/changed` again with its derived fields. `Burst.Shown` lists these paths. | An open page listens to `items/changed`; without this it keeps the old number. Comparing what is shown covers a guess toggle and a chain of derived values alike. | Find the users from the changed names: a derived value in between would be missed. Each page finds the users itself: the same logic in every page. |
| G3 | No out-of-date state, no finding, no stored mark. | The bless: the ripple is a backlog item. | The Git checkpoint of the first proposal. |
| G4 | No new parser and no new CUE. The guess flag comes from IT2.3's `values.Checker` (`#Measured.guess`). | The person's rule: CUE where CUE gives the logic. Putting `~` in front of a text is no logic CUE adds. | |

## Ports and message types

- Answers `items/get` (the mark in `se.values`, `se.shown`, `se.derived`).
- Writes `items/changed` (adds the items whose shown values changed).
- Types: `msg.Item`. No new contract row (the verification row has none). No new error (DEC-U81).

## Tests

`se/internal/items/values/change_test.go` (pure) and `se/internal/items/change_test.go` (the watcher rig, in
memory):

- C-1 `TestChangeReachesBothUses` (the card, F63.c): F12 names `max-pressure: 300 bar`, A and B use it. F12 changes
  to 350 bar. Both reads show `350 bar`; `items/changed` holds F12, A and B. No other item goes out of date: no
  finding on A or B, no file written, and no field but `se.values` and `se.shown` added.
- C-2 `TestGuessShowsTildeAtEachUse` (the card, F63.d): `guess: true`; both uses show `~300 bar` in `se.values` and
  `se.shown`.
- C-3 `TestOtherEditOfTheDefinerSendsNoUser`: F12's body changes, the value stays; `items/changed` holds F12 alone.
- C-4 `TestGuessToggleReachesTheUses`: `guess` turns on; A and B are sent again, with `~`.
- C-5 `TestDerivedChainReachesTheUse`: A uses a derived value of F12 computed from `max-pressure`; a change of
  `max-pressure` sends A again with the new result.
- C-6 `TestMarked` (pure): `Marked` gives `~300 bar` for a guess and `300 bar` else; `Use.Markdown` and
  `Use.Fields` carry it; `Shown` has no mark.

## Open

Nothing for the person.

Findings for the integrator, not blocking:

- `items/changed` "holds each item that changed on disk". G2 also sends items whose shown values changed. The
  `holds` text of `contracts.cue` should say so (a small contract change, DEC-U75).

## Red

Each test failed first for the right reason, against a stub with the final API (`Marked` gave `Shown`; the watcher
did not fill `Burst.Shown`):

- C-1 `TestChangeReachesBothUses`: `items/changed holds [docs/F12.md], want F12, then A and B`;
  `Burst.Shown [], want A and B`. The parts "no file written, no other field, no finding" passed, as they must.
- C-2 `TestGuessShowsTildeAtEachUse`: `docs/A.md: the use shows "300 bar", want ~300 bar`.
- C-3 `TestOtherEditOfTheDefinerSendsNoUser`: passed on the stub, as it must. It is a guard against sending too
  much.
- C-4 `TestGuessToggleReachesTheUses`: `Burst.Shown [], want A and B`; `B shows "300 bar", want ~300 bar`.
- C-5 `TestDerivedChainReachesTheUse`: `Burst.Shown [], want A`; `items/changed holds [docs/F12.md], want F12 and A`.
- C-6 `TestMarked`: `Marked of a guess: "300 bar", want ~300 bar`; the Markdown and the fields without `~`.

## Design output

Outcome reached: when a person changes a named value, every use shows the new value, and an open page of a using
item gets the item again on `items/changed`. A guess shows `~300 bar` at every use. No item goes out of date.

### For the person

- A guess shows as `~300 bar` at every use, in the link text and in `se.values`, `se.shown` and `se.derived`.
- A changed value reaches every use. Items whose shown values changed are sent again on `items/changed`, so an open
  page updates. This also happens for a guess turned on or off, and for a derived value whose input changed.
- A change makes no item out of date and gives no finding. The ripple waits in the backlog.

### What was built, and where

- `se/internal/items/values/change.go`: `GuessMark` (`~`), `Value.Marked` (the shown value with the mark) and `View`
  (what a list of uses shows, to compare).
- `se/internal/items/values/name.go`: `Use.Markdown` and `Use.Fields` (`shown`) use `Marked`.
- `se/internal/items/derive.go`: `se.derived[].shown` uses `Marked`.
- `se/internal/items/values.go`: `Index.views`, the view of each item with a value link.
- `se/internal/items/watch.go`: a burst that changes the index compares the views before and after. It sends each
  item whose view changed, and whose file did not, again on `items/changed` with its derived fields.
  `Burst.Shown` lists them.
- Tests: `se/internal/items/values/change_test.go` (C-6) and `se/internal/items/change_test.go` (C-1 to C-5).

### How it differs from the design input

- Nothing beyond the design input as changed at the bless. `Value.Shown` stays without the mark, so IT2.3's kept
  results compare as before.

### Findings for later packages

- `items/changed` "holds each item that changed on disk". It now also holds items whose shown values changed. The
  `holds` text in `contracts.cue` should say so (a small contract change, DEC-U75).
- The change ripple (backlog): the view compare in the watcher (`Index.views`) already finds every item whose shown
  values changed. A later ripple can start there.
- Each burst that changes the index builds the views of the items with a value link twice. The budget tests at
  fifty thousand items still pass; a project with very many value links may want the views kept between bursts.

### Open

Nothing for the person.

### Time

- **Work:** 45 minutes: the first design input, its change at the bless, the tests and the build.
- **Overhead:** 35 minutes: reading the brief, the card, the records, IT2.1, the contracts and the code; merging the
  base; reports.
- **Lost:** 15 minutes: the out-of-date design of the first proposal, dropped at the bless.
