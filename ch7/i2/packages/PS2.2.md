---
id: PS2.2
title: Items checked against templates
group: PS2
serves: [F44.d, F8.f]
in: [PS2.1, IT1.3]
where: [se/internal/templates/check.go]
estimate_min: 180
---
# PS2.2 Items checked against templates

Outcome: When an item's front matter does not fit its template, or a finished step has no output, the person and
the agent see one finding per fault, with the field and a remedy.

Bottom line: SE checks every item that names a template against that template with CUE. A wrong value, an unknown
field and a missing required field each give their own error finding in `findings/items`. A finished step whose
outputs are missing gives a warning in `findings/process`.

## For the person

- **What SE does:** each item with `template:` in its front matter is checked against that template (PS2.1's
  merged template). One error finding per bad field: a wrong type or value, a field the template does not know, a
  required field that is missing. Each names the field, the line in the front matter, what the template allows,
  and a remedy.
- **The main choice: item findings go to `findings/items`, step findings to `findings/process`.** The contract
  says `findings/items` holds "items that cannot be read (… unknown template)" and that a bad form answer writes
  `findings/items`. So the Items module runs the check on its index, after each change. Process reports only the
  step outputs. Rejected: all template findings in `findings/process`, as the card's `names` reads. A bad form
  answer would then show twice, once in each value.
- **The put-only check goes (DEC-U52).** IT1.3's `items.template` checked only the fields of a put. The index
  check covers every item, so it covers each put too. The put is still written; the finding follows (the
  contract's error case).
- **Step outputs (F8.f):** a step that is green and has no item under the paths it owns gives the warning
  `step.output-missing` (the contract says warning; the old row 8.12 said error). An output item with another
  template than the step names gives `step.output-template`. A step in work is not checked: its outputs may still
  come.
- **`template:` in the front matter** holds the template name, or `name@version` once PS2.3 freezes versions. A
  file without `template:` is not checked: it is not an item of a template.
- Risk taken: about 50,000 items cannot be checked again after each change in time. SE checks only items whose
  content or template version changed, from a cache the module may lose.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| C1 | `se/internal/templates/check.go`: `Check(t *Template, fields map[string]any) []Problem`. `Problem{Field, Kind, Got, Allowed}`; `Kind` is `value`, `unknown` or `missing`. It encodes the fields as a CUE value, unifies it with `t.Value` and validates with `cue.Concrete(true)`. It sorts CUE's errors by path into one problem per field. | The card's `where`. CUE is the template language (DEC-8a); PS2.1's finding: check against the merged `Template.Value`. | The JSON Schema of PS2.1 as the checker: a second evaluator that can disagree with CUE. |
| C2 | Missing: a `name!:` field that is absent, and a regular field with no default that is not concrete. Optional `name?:` never. | PS2.1's finding: its schema marks a regular field with no default as required; the check must agree. | Only `!` fields: the form and the check would disagree. |
| C3 | Unknown: a field a closed template does not declare. Value: a wrong type, or a value outside an enum, pattern or bound. One kind for both. | A person fixes both the same way: write an allowed value. The card's "wrong type" is one case of it. | A kind per CUE error: rules a person cannot tell apart. |
| C4 | The Items module runs the check on its index (IT1.5's `IndexFindings`), as the new part `template` of its `Reporter`. Rules, all `error`: `items.field-value`, `items.field-unknown`, `items.field-missing`, `items.template-unknown`. Id `<rule>@<path>:<field>`; `items.template-unknown@<path>`. | The contract's `findings/items` holds unreadable items and an unknown template; its error case writes `findings/items` for a bad answer. One writer per value (IT1.5 F4). | All in `findings/process` (the card's `names`): a bad answer twice. A finding per item with all fields in one cause: the card's test wants three errors. |
| C5 | Remove IT1.3's put check: the `Check` hook of `NewServer`, the rule `items.template` and its put part. The put is checked as an item of the index. | DEC-U52: a new path replaces the old. The index check sees the whole item after the merge, so a missing field shows too. | Keep both: the same fault twice. |
| C6 | The template comes from the front matter `template:`, as `name` or `name@version`. The name is looked up with `Set.Get`; the version is PS2.3's. A file with no `template:` is not checked. Fix the doc comment of `#Item.template` in `item.cue` to say so. | IT1.3 writes the name there; PS2.3 freezes the version in the same field. The comment says "version" only. | A second field for the version: two fields that can disagree. |
| C7 | The template set reaches Items as an option (`WatchOptions.Templates`, `Server.Templates`), loaded by the module with PS2.1's `Cache` from the template files the hub pushes. With no set, no template check runs. | DEC-U46: a module keeps no state and gets its inputs from the hub. | Items loads `templates.Default()` itself: a project's own templates would never count. |
| C8 | Cache: the template part keeps the problems per path, keyed by the item's content hash and the template version. A report checks only the entries whose key changed, and drops the removed paths. | IT1.4 measures 50,000 items; a full check per burst is far too slow. R23: a disposable cache is allowed; a restart checks all once. | Check all items each time; check only the changed files of a burst (a template change touches no file). |
| C9 | Line: the index keeps the front matter line of each top-level key. A finding gets the line of its top-level field; a nested field gets its outer field's line. | CK6.1 (language server) and the editor need a line. | No line (IT1.5 Open 3): fine for links, not for a field error in an editor. |
| C10 | Step outputs: `Outputs(uses []process.Use, states map[string]string, items map[string]string) []msg.Finding`; `items` maps each item path to its template name (Items imports `templates`, so `templates` cannot import `items`). For each use with state `green`: no index entry under any of its `owns` paths gives `step.output-missing@<id>`; an entry whose template name is not the use's `Template` gives `step.output-template@<id>:<path>`. Both `warning`, with `step` set. A use with an empty `Template` is checked only for presence. | The contract's example and severity. Row 8.12: the model names the outputs (`owns`) and their template. A step in work may not have its outputs yet. | Error severity (row 8.12): the contract says warning; a gate decides what a warning means (PS5). Check steps not started: nothing is due. |
| C11 | The states come in as a map from the caller. Today the caller reads them from `state.ReadStatus` (SE-Step trailers); later from `steps/resolved` (PS1.2). | PS1.2 is not built. The check stays pure and testable. | Read the trailers inside the check: a module holds no handle to a workspace (DEC-U46). |
| C12 | `findings/process` gets one writer, `ProcessReporter` in `se/internal/templates/outputs.go`, like IT1.5's `Reporter`: nothing before the first report (default `#Unknown`), then the whole set when it changed. | The contract's default; one writer per value. PS2.3 adds its out-of-date findings as a second part. | Write the empty set at start: "no findings" before any check. |
| C13 | Fix the doc comment of `#StepDef.template` in `step.cue`: it names a CUE template of the set, not `templates/<template>.md`. | DEC-8a; the old Markdown templates go (DEC-U52). | |

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| Check | another module (Items here; PG2.2 for a returned form; CK6.1) | Go call `templates.Check(t *Template, fields map[string]any)` | a template from `Set.Get`, the front matter fields | `[]Problem{Field string, Kind "value"\|"unknown"\|"missing", Got string, Allowed string}`, sorted by field |
| Item findings | the Items module | hub value `findings/items` (`HubPort.Write`), through IT1.5's `Reporter`, new part `template` | none; written after each index change | `finding` messages: `id`, `rule` (`items.field-value`, `items.field-unknown`, `items.field-missing`, `items.template-unknown`), `severity: error`, `path`, `line`, `cause`, `expectation`, `remedy`, `link: se help <rule>` |
| Template set in | the module that hosts Items | Go option `WatchOptions.Templates *templates.Set`, `Server.Templates(*templates.Set)` | a set from `templates.Cache.Load(fsys)` of the pushed template files | none |
| Step outputs | the process module (not built; the caller wires it) | Go call `templates.Outputs(uses, states, items)` | `[]process.Use`, step states by use id (`green`, `in work`, …), item path to template name | `[]msg.Finding` with rule `step.output-missing` or `step.output-template`, `severity: warning`, `step`, `path` for the second |
| Process findings | the process module | hub value `findings/process` (`HubPort.Write`), through `ProcessReporter.Set(part, findings)` | none | the whole set, keyed by `id` |
| Readers | agent, pages, work (wiring.yaml) | hub values `findings/items`, `findings/process` | read | `#Findings`; default `#Unknown` before the first report |
| Front matter | the person or an agent | item files: `template: <name>` or `template: <name>@<version>` | | read by the index |

No CLI command, MCP tool or HTTP route in this package. `se check` shows these findings once CK1 gathers the values.

## Ports and message types

Hub port `Write` for `findings/items` (existing) and `findings/process` (new writer). Message type `finding`
(`msg.Finding`). Contract rows: `findings/process` 3 (writer side: example, default, invariant). The `items/put`
error case "an answer the template does not allow" runs again with the real check.

## Tests

`se/internal/templates/check_test.go` (in memory, templates from an in-memory `fs.FS`):

- K-1 `TestThreeErrors` (the card, F44.d): an item with a wrong type, an unknown field and a missing required field
  gives three problems, one per field, with the right kind.
- K-2 `TestValidItemClean`: a valid `#Requirement` gives none; an item valid only under a child's widened field
  gives none against the child.
- K-3 `TestRegularFieldAgreesWithSchema` (C2): the missing fields equal the schema's `required` list for each
  template of the default set.
- K-4 `TestNestedFieldPath`: an empty `sipoc.outputs` in a `#StepItem` gives a problem on `sipoc.outputs`.

`se/internal/items/findings_test.go` (Items with a template set):

- K-5 `TestItemFindingsPerField`: K-1's item as a file gives three findings in `findings/items`, each with its rule,
  path, field id and the line of its field.
- K-6 `TestUnknownTemplate`: `template: nosuch` gives `items.template-unknown`; no `template:` gives nothing.
- K-7 `TestVersionedTemplateName`: `template: requirement@708ee71f` is checked against `requirement`.
- K-8 `TestFixedItemLosesFinding`: an edit that fixes the field removes its finding in the next write.
- K-9 `TestOnlyChangedChecked` (C8): after one edit among 1,000 items, one item is checked; a new template version
  checks every item of that template.
- K-10 contract `items/put` "an answer the template does not allow": now with the real check; the value holds a
  finding with path `docs/review/gate-6.md`.

`se/internal/templates/outputs_test.go`:

- K-11 contract `findings/process` "Writes example 'an output of step 6.3 is missing'": step 6.3 green, no item
  under `ch6/chapter6.md`, gives `step.output-missing@6.3`, warning, `step: 6.3`. Fixture
  `item/step-6.3-without-output.yaml` is added.
- K-12 contract `findings/process` "Writes the default": nothing before the first report.
- K-13 contract `findings/process` "Writes within the invariant": every message passes `Check` and `kit.Sends`.
- K-14 `TestOutputWrongTemplate`: an output item with another template gives `step.output-template`.
- K-15 `TestStepInWorkNotChecked`: a step in work with no output gives nothing; a folder `owns` with one item in it
  gives nothing.
