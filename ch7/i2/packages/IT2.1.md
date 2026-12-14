---
id: IT2.1
title: Name a value and use it
group: IT2
serves: [F63.a, F63.b, F63.e]
in: [IT1.4]
where: [se/internal/items/values/name.go]
---
# IT2.1 Name a value and use it

For the person:

- Any item can name a value once: a number, a text or a date, with a unit where it has one. You write it in the
  item's properties, under `values`, for example `max-pressure: 300 bar`.
- Any other document uses it through a link with the item and the name, `[[F12#max-pressure]]`. Wherever the link
  is shown, SE shows the current value beside it. The value is never copied into the using document.
- A link to a name that does not exist is an error finding, with what to do.
- A value name must differ from the item's headings, so a link means one thing. Obsidian still opens the link as a
  link to the item.
- Left out: changes reaching every use and guess marks (IT2.2), and computed values (IT2.3).

## What the package does

It lets an item name values and other items use them by link (F63.a, b, e). Items finds the values when it reads
an item, resolves every value link through the link index of IT1.4, gives the reader the current values with the
item, and reports each link to a missing name as an error.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| N1 | Package `se/internal/items/values`, `name.go`: `Parse(front matter) (Values, []Fault)`, `Resolve(index, links) (Uses, []msg.Finding)`. Items' index calls `Parse` when it reads an entry and keeps the values in the entry. | The card's `where`. The index already reads every item once (IT1.1). | A separate store of values: a second home. |
| N2 | Definition: front matter key `values`, a map from name to a value. A value is a scalar (`300`), a text with a unit (`300 bar`: a number, a space and a unit), a date (`2026-03-01`), or a map with `value`, `unit` and `guess`. Names are lower case, digits and `-`. | F63.a. Properties stay plain for Obsidian and for a person. `guess` is read here; its mark at the uses is IT2.2. | Values in the body: they would need a second parser. A global value file: F63.a says any item may name a value. |
| N3 | Use: a wiki link `[[<item>#<name>]]` in a body or a field. The item part resolves as every link does (IT1.4, `linkName`); the part after `#` resolves against that item's values. | DITA key references (row 8.18): defined once, used by reference. The link index already keeps the anchor. | A new syntax such as `{{F12.max-pressure}}`: Obsidian would not see a link, and the link index would not find the use. |
| N4 | A name that equals a heading of the same item (as a heading anchor) is a finding `values.clash` (error). A `#part` that names no value and no heading is `values.missing` (error), with cause "<item> has no value <name>", expectation "a value link names a value of the item", remedy "name the value in <item>'s values, or fix the link". | F63.e: a broken link is an error. One meaning per link. | Let values win over headings silently: a renamed heading would turn a heading link into an error elsewhere. |
| N5 | The reader sees the values: `items/get` gives the item with a field `se.values`: each value link of the item and its current value (value, unit, guess). It is derived on read and never written. A put with a field that starts with `se.` is refused. | F63.b: the reader sees the current value with the link. C11 and IT1 D5: derived values are never stored. | Write the value into the using document's text: a golden copy that goes stale (C11). |
| N6 | The findings go through the item findings of IT1.5 (`findings/items`), in the same part as the link findings. | One writer per value; the link check already lives there. | A new finding writer. |
| N7 | A bad definition (a name with other characters, a map with an unknown key, a unit with no number) is a finding `values.bad` (error) on the defining item. The other values of that item still count. | A slip in one value must not hide the others. | Refuse the item: it would vanish from the index. |

## Ports and message types

- Answers `items/get` (adds `se.values`) and `items/put` (refuses `se.` fields), both IT1.3's.
- Writes `findings/items` (IT1.5's writer).
- Types: `msg.Item`, `msg.Finding`, `msg.Refusal`. No new contract row (the verification row has none).

## Tests

`se/internal/items/values/name_test.go` and cases in `se/internal/items/`:

- V-1 `TestValueShowsInTwoDocuments` (the card): F12 names `max-pressure: 300 bar`; two documents link it; `items/get`
  of each gives `se.values` with 300 and `bar`.
- V-2 `TestLinkToMissingNameIsAnError` (the card): one `values.missing` finding with its line.
- V-3 `TestValueForms`: number, text with unit, date, map with `guess`.
- V-4 `TestClashWithHeading`.
- V-5 `TestBadDefinitionKeepsOthers`.
- V-6 `TestPutRefusesDerivedField`.
- V-7 `TestHeadingLinksStillWork`: `[[F12#Context]]` to a heading gives no finding.
