---
id: PG3.3
title: Comments brought back
group: PG3
kind: feature
serves: [F59.c, F59.d]
in: [PG3.2]
do: "Put each returned comment at its place, from several copies; comments.Checker.Read gives the whole island, so split it by author before Intake.Take (PG3.2 finding)."
out: comment import
where: [se/internal/pages/review/import.go]
test: "two copies merge at their places; a lost place names the nearest"
estimate_min: 140
---
# PG3.3 Comments brought back

Outcome: when colleagues return their saved copies of an SE page, the person gets every comment from all copies on
today's page at the place it was made, once each, and a comment whose place is gone is still shown, next to the
nearest place that is left.

## For the person

Open the mockup first: [`PG3.3.mockup.html`](PG3.3.mockup.html). It is drawn by hand with made-up data.

1. `se review import <file>...` takes one or more saved copies of one page. SE splits each copy's comments by
   author, merges all copies, and stores each colleague's comments as their own set. A comment that is in several
   copies (a colleague opened another's copy) counts once.
2. Each comment sits on the paragraph it was made on, on today's page. If that paragraph moved, the comment moves
   with it; SE finds it by the quoted text.
3. **A lost place names the nearest.** When the paragraph is gone, the comment is kept and listed as "place gone",
   with its quoted text and the nearest place that is still on the page: the closest earlier paragraph of the
   snapshot that survives, else the closest later one, else the page's top. Rejected: drop the comment (a lost
   comment) and attach it silently elsewhere (it would read as said about other text).
4. A copy of another page, or a copy SE cannot read, is refused with the reason; the other copies are still taken.
5. Each new comment or reply also becomes a note (PG3.1's path), so an agent is told. Risk: the quoted-text search
   finds the first match only; a sentence that appears twice can put a comment on the wrong one of the two.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| I1 | `Import(page, copies [][]byte) (Report, error)` in `import.go`: per copy `Checker.Read`, check it is of this page (its `files` name the page's file), split the island by author into one model per author, then `Intake.Take` per author. | PG3.2 finding; `Intake.Take` keeps one principal's set. | Take a whole island as one principal: every author's comments would be one set. |
| I2 | Across copies, entries with the same id are one entry. When two copies hold different versions of one id (a later edit), the one with the later `created` or state time wins, and the report counts it as changed. | F59.c: several copies. Ids are unique per author in obs. | Refuse a difference: a normal edit would fail the import. |
| I3 | Place: a comment's target names a node of the snapshot. When today's page has the node, it stays. Else the quoted text (`target.quote`, or the node's text in the copy) is searched in today's page; a match moves the comment there and the report says "moved". | F59.c: "at its place". | Node ids only: a light edit of the page loses every comment. |
| I4 | No node and no quote match: "place gone". Nearest place = the closest earlier node in the snapshot's order that today's page still has, else the closest later one, else the page top. The comment keeps its quote and gets `place: {gone: true, nearest: <node>}` in SE's overlay. | F59.d. The snapshot in the returned copy gives the old order. | Nearest by text likeness: slower, and harder to explain. |
| I5 | A reply goes with its comment; a state or decision names its target by id and needs no place. | obs's model. | |
| I6 | Refusals per copy (Q5): another page; more than one island (PG3.2); not obs's format (the CUE check). The import goes on with the other copies; the answer lists each refusal. | One bad file must not block a colleague's good one. | All or nothing. |
| I7 | `se review import [--page <page>] <file>...`. Default page: the page each copy names, when all name the same one. | One command for the person. | A drop folder that SE watches: a second way in. |
| I8 | The page shows a "place gone" comment in a box at its nearest place (mockup state 3). obs-html draws it from the overlay field; until obs-html reads that field, the comment shows at the nearest node with its quote. | Show it, never lose it. | |

## Interfaces

- **Person → Pages.** Command `se review import [--page <page>] <file>...`. Answer: copies taken and refused (each
  with cause, expectation, remedy), authors, `added`, `changed`, `same`, and each `moved` and `place gone` with the
  nearest place.
- **Go call.** `review.Import(p Page, copies [][]byte) (Report, error)`; `Report{Copies []CopyResult, Added,
  Changed, Same int, Moved, Gone []Placed}`; `Placed{ID, Author, Quote, From, To string, Gone bool}`.
- **Pages → store.** One overlay file per author, `comments.<author>.json` (PG3.1), with the new `place` field.
- **Pages → Learn.** `notes/add` per new or changed comment, on the wire `pages.note` (PG3.1).

## Tests

In memory with fixtures of saved copies (made-up names); one real-browser run with `SE_REAL=1` as PG3.2's.

- P-T1 `two copies merge at their places` (card, F59.c): Ana's copy and Ben's copy (which also holds Ana's comment);
  three entries stored in two sets; Ana's comment once; each at its node.
- P-T2 `a lost place names the nearest` (card, F59.d): today's page lacks the node; the comment is kept with
  `gone` and the nearest earlier node.
- P-T3 `a moved paragraph keeps its comment` through the quote.
- P-T4 `no earlier node: the nearest later one`; no node at all: the page top.
- P-T5 `a copy of another page is refused, the other is taken`.
- P-T6 `a later version of one id wins and counts as changed`.
- P-T7 `each new entry is one note`.
- Real: two copies saved in Chromium (PG3.2's `browser.cjs`), imported; the served page shows both.

## Open

1. **obs-html and the `place` field.** Showing "place gone" in a box (I8) needs obs-html to read it. Finding for
   obs-html; until then the comment shows at the nearest node with its quote.
