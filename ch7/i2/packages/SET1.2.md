---
id: SET1.2
title: "SE templates: the adapter host"
group: SET1
kind: feature
serves: [R3, R6]
in: [SET1.1]
where: [se/internal/sedoc/, se/std/]
estimate_min: 150
---
# SET1.2 SE templates: the adapter host

Outcome: every instance renders in every adapter. A part that an adapter cannot draw natively shows as a plain
field table, and the render's coverage report names each such part, so nothing disappears silently.

Bottom line: each adapter gets a manifest with its direction, its coverage per template and its fallback. The
adapter host picks the most specific native renderer, then walks the template's ancestry, then uses the field table,
which every adapter must draw. `doc/render` returns the coverage report. A pull through a push-only adapter is refused.

## For the person

1. **What you get:** a new widget never breaks a page. If the HTML or Markdown adapter does not know it, you see its
   fields as a table, and the render says "drawn as a field table".
2. **Main choice: three coverage levels** per template or ancestor pattern: `native`, `fallback` and `none`. The
   host ranks them like JSON Forms' testers: the most specific native entry wins. Rejected: one flag "supported",
   which cannot say what is drawn instead.
3. **Where the report shows:** in the answer of `doc/render` and as one line per fallback in the HTML page's footer.
   The Markdown home needs no report: it always holds the whole instance.
4. **No point needs you.** The design follows the report's step 3 with no open choice.

## What the package does

SET1.1 draws a Pugh matrix in HTML with one fixed renderer. This package makes the renderers pluggable. An adapter
declares what it covers in a CUE manifest. When `doc/render` runs, the host walks the instance's layout tree. For
each node that shows a widget instance, it picks a renderer: native for that template; else native for the nearest
ancestor (an issue card falls back to a card, then to a fragment); else the field table. The render answer lists
every node that did not get a native renderer, with the level used.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| A1 | An adapter manifest is CUE data checked by `se-std`'s `#Adapter`: `name`, `output` (`html`, `markdown`), `direction` (`push`, `pull`, `both`), `tokens` (the DTCG types it reads) and `coverage`: a list of `{match, level}`. `match` is a template ID or an ancestor pattern (`se-std/card/*`). | The report's manifest; CUE checks it like a template. | A Go table in each adapter: the coverage would not be data the reference can show. |
| A2 | Selection ranks entries: an exact template match 3, an ancestor match 2 minus its distance, the field table 0; `none` is −1 (not applicable). The highest wins; ties go to the first entry. | JSON Forms testers: "the highest rank wins". | First match: a broad pattern before an exact one would win. |
| A3 | A template declares its ancestry in its package (`ancestry: ["se-std/card", "se-std/fragment"]`). The Pugh template has none. | The report puts ancestry in the module's `custom` field; one place per template is enough until SET1.3 adds module manifests. | Ancestry from the CUE import graph: an import does not mean specialization. |
| A4 | The field table is part of the host, not of each adapter's code. The host turns any instance into rows `{pointer, label, value}`. Each adapter only draws a table of rows. | Every adapter must have it (R3); one walk keeps them equal. | Each adapter walks the instance itself. |
| A5 | `doc/render` answers `{out, coverage: [{pointer, template, level, by}]}`; a native render of every node gives an empty list. The HTML adapter also writes the list into the page footer. | "The coverage report names it" (the card). | A log line only: the agent would not see it. |
| A6 | A pull through an adapter whose direction is `push` is refused with `doc.pull.pushonly` and the remedy "edit the home file". | The report's R3 test. | Ignore the pull. |
| A7 | The Markdown adapter is the home and covers everything natively: it writes the instance as data. Its manifest says `native` for `*`. | The home holds the whole instance (R6). | |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Render | an agent; a person | `doc/render` (SET1.1), `se doc render` | {path, out, adapter} | {out, coverage: [{pointer, template, level, by}]} |
| Pull | an agent; a person | `doc/get --from <file>` (SET1.1) | {path, from} | the instance, or `doc.pull.pushonly` |
| Manifest | an adapter brings | CUE file `adapter.cue` beside the adapter | `#Adapter` | - |
| Ancestry | a template brings | field `ancestry` in its CUE package | list of template IDs | - |

## Tests

- T1 `TestUnknownWidgetFieldTable` (card): a document with a widget that no adapter covers renders in HTML and in
  Markdown; HTML shows a table of its fields; the coverage report names it with level `fallback` and `by: field-table`.
- T2 `TestAncestorFallback`: a template `test/card/special` with ancestry `test/card` renders with the `test/card`
  renderer; the report names the ancestor.
- T3 `TestExactBeatsPattern`: an exact `native` entry wins over a `native` pattern.
- T4 `TestNoneIsNotApplicable`: a `none` entry falls through to the next rank.
- T5 `TestPullPushOnlyRefused`: a pull through a push-only adapter gives `doc.pull.pushonly`.
- T6 `TestFieldTableRoundTrip`: home → HTML (with a fallback) → home is byte for byte the same; the data block still
  carries the whole instance.
- T7 `TestManifestChecked`: a manifest with an unknown level or direction is refused at load with its path.

## Open

- Ancestry moves into the module manifest when SET1.3 brings manifests. → mb-89/SE#2744

## Red

- T1 to T7 do not compile on SET1.1's code: there is no `Adapter`, `RenderWith`, `LoadManifest`, widget node or
  coverage report.
- On SET1.1's renderer, a layout node it does not know draws nothing, and the answer says nothing about it.

## Design output

### For the person

1. A part that an adapter cannot draw now shows as a table of its fields. The answer of `doc render` and the
   page's footer say "/gizmo (test/gizmo): drawn as a field table".
2. Two adapters: `html` (push and pull) and `markdown` (push only; it writes the document as the home does). A pull of
   a Markdown render is refused: "edit the home file".
3. No point needed you.

### What was built

- `se/std/structure/adapter.cue`: `#Adapter` (A1). `structure.cue` adds the node `widget` (a template at a pointer).
  `pugh/content.cue` names `ancestry: []` (A3).
- `se/internal/sedoc/adapter.go`: the host.
  - `LoadManifest` checks a manifest against `#Adapter` and names its path.
  - `pick` ranks the entries (A2): exact 3, a pattern of the template 2, the parent 1.9 and the next 1.8, the
    field table 0; `none` is skipped; a tie goes to the first entry.
  - `RenderWith` walks the layout, `Rows` gives the field table (A4), and the report lists each node that was not
    drawn by its own native renderer (A5).
  - The Markdown adapter (A7).
- `se/internal/sedoc/adapters/html.cue`, `markdown.cue`: the manifests, beside the adapters' code.
- `html.go`: the HTML adapter draws `se-std/structure/*` natively, draws the field table, and writes the report in
  the footer.
- `doc/render` takes `adapter` (`html` or `markdown`) and answers the report in `lines`. `doc/get --from` refuses a
  file of a push-only adapter with `doc.pull.pushonly` (A6). The contract in both copies, the manifest
  input `adapter`, and the generated files follow.
- Tests T1 to T7 in `se/internal/sedoc/adapter_test.go`, on a test data module with a template `memo`.

### Differences from the design input

- A2's "ancestor match 2 minus its distance" is 2 minus a tenth of the distance, and a pattern of the template
  itself ranks 2. With whole steps, a grandparent would tie the field table.
- The layout vocabulary's nodes have the IDs `se-std/structure/<node>`, so the HTML manifest covers them with one
  pattern.
- A Markdown render goes to `<home>.render.md`, never over the home.
- The report is `answer.lines`, one text line per node, not a structured field: `answer` has no such field, and
  the contract keeps `answer` (SET1.1's choice).
- A widget's ancestry is read from `<ID without its module>/content.cue` of the data module.

### Findings

- No template of se-std has a widget yet, so the live Pugh page shows no fallback. T1 checks the fallback on a
  test template. → no issue: SET1.4 and later templates bring widgets
- Ancestry belongs in the module manifest. → mb-89/SE#2744 (SET1.3), as the design input says

### Decided without a person

- The rank formula above, and the IDs of the layout vocabulary.
- The Markdown adapter only pushes; the home is the one file a person edits.

### Time

estimate_min: 150 (my guess at design time). I did not measure the time.
