---
id: IT2.1
title: Name a value and use it
group: IT2
serves: [F63.a, F63.b, F63.e]
in: [IT1.4]
where: [se/internal/items/values/name.go]
---
# IT2.1 Name a value and use it

Bottom line: an item names a value once in its properties; other documents link to it. Where a use is shown, the
reader sees the number (with its unit) as the link text, and the link goes to the named value.

For the person:

- Any item can name a value once: a number, a text or a date, with a unit where it has one. You write it in the
  item's properties, under `values`, for example `max-pressure: 300 bar`.
- Any other document uses it through a link with the item and the name, `[[F12#max-pressure]]`. Where the link is
  shown, the reader sees `300 bar` as the link text. The link goes to the value in F12. The name is the tooltip.
- The value is never copied into the using document. The file keeps `[[F12#max-pressure]]`; SE shows the number.
- A link to a name that does not exist is an error finding, with what to do.
- A value name must differ from the item's headings, so a link means one thing. Obsidian still opens the link as a
  link to the item.
- Left out: changes reaching every use and guess marks (IT2.2), and computed values (IT2.3).

## Changes at bless

The person blessed it with changes: "when the link is shown, show the number as a link to the value, in general,
the number is more important to the reader."

- N5 changes. The reader does not see the value beside the link. The reader sees the value as the link text: the
  number with its unit (`300 bar`). The link goes to where the value is named (`F12.md#max-pressure`). The name
  (`F12#max-pressure`) is the title of the link, a tooltip. It is not the link text.
- New: `values.Show` renders a body with each value link shown in this way. `items/get` gives the rendered body as
  the derived field `se.shown`. Pages use the same function later.
- New test V-8 `TestShownUseIsTheNumberAsLink`.

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| Define a value | person, agent | the item's file: front matter key `values` | `values: {<name>: <value>}`; a value is a scalar, `<number> <unit>`, a date, or a map `{value, unit, guess}` | none; the index reads it |
| Use a value | person, agent | a wiki link in a body or a field: `[[<item>#<name>]]` | the link text | none; the index reads it |
| Read an item with its values | pages, agents, other modules, through the hub | NATS request `items/get` (IT1.3) | `msg.Request{kind: items/get, args: {path}}` | `msg.Item{path, template, hash, fields, body}`; `fields` adds `se.values` and `se.shown` (below) |
| Write an item | learn, process, benchmark, pages | NATS request `items/put` (IT1.3) | `msg.Request{kind: items/put, args: {path, template, fields, body}}` | `msg.Item`, or `msg.Refusal{cause, expectation, remedy}` for a field that starts with `se.` |
| Findings | pages, the check | hub value `findings/items` (IT1.5) | none | `[]msg.Finding{id, rule, severity, path, line, cause, expectation, remedy, link}` with rules `values.missing`, `values.clash`, `values.bad` |
| Render a body | other Go modules (pages) | Go call `values.Show(body, uses)` | the body text and the uses | the body text with each value link as `[<shown>](<href> "<title>")` |

`se.values` is a list. Each use has the fields `link` (the target as written), `item` (the path of the defining
item), `name`, `value` (a number, a text or a date text), `unit`, `guess`, `shown` (the link text, for example
`300 bar`), `href` (`<item path>#<name>`) and `title` (`<item>#<name>`). `se.shown` is the body with each value link
rendered. Both are derived on read and never written.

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
| N5 | The reader sees the value as the link: `items/get` gives `se.values` (each use with its value, unit, guess, shown text and target) and `se.shown` (the body with each value link rendered as the number linking to the value; the name is the title). Derived on read and never written. A put with a field that starts with `se.` is refused. (Changed at bless.) | F63.b and the bless text: the number matters most to the reader. C11 and IT1 D5: derived values are never stored. | The value beside the name: the name stays the main text. Write the value into the using document's text: a golden copy that goes stale (C11). |
| N6 | The findings go through the item findings of IT1.5 (`findings/items`), in the same part as the link findings. | One writer per value; the link check already lives there. | A new finding writer. |
| N7 | A bad definition (a name with other characters, a map with an unknown key, a unit with no number) is a finding `values.bad` (error) on the defining item. The other values of that item still count. | A slip in one value must not hide the others. | Refuse the item: it would vanish from the index. |

## Ports and message types

- Answers `items/get` (adds `se.values` and `se.shown`) and `items/put` (refuses `se.` fields), both IT1.3's.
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
- V-8 `TestShownUseIsTheNumberAsLink` (bless): a rendered use has `300 bar` as the link text, `F12.md#max-pressure`
  as the target, and the name only as the title.
