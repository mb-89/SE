---
id: PS2.6
title: Work item template
group: PS2
serves: [F56.b, F56.c]
in: [PS2.1]
where: [se/process/templates/work-item/]
estimate_min: 120
---
# PS2.6 Work item template

Outcome: An agent or a check can ask CUE whether a plan card, a design input or a design output has the right shape,
and gets each missing or wrong part by name.

Bottom line: three CUE templates, `#Card`, `#DesignInput` and `#DesignOutput`, fix the shapes of a work item. They
fix today's shape (the night brief, DEC-U53, DEC-U68, DEC-U71), not the preliminary shape the card names.

## Versions

| Version | Event | What changed |
|---|---|---|
| v1 | Initial version | Design input written. |
| v2 | Initial version | The templates can move to se-templates unchanged (W11). |
| v3 | Blessed with changes | The output part starts at `## Design output` (DEC-U80). |
| v4 | Design implemented | Built; the design output is new. |

## For the person

- **The main choice: the templates fix today's shape, so the card's test changes.** The card says "the preliminary
  design inputs check clean". They cannot: they have no `Outcome:` (DEC-U53) and no `estimate_min` (DEC-U68).
  Proposed test: a design input in today's shape checks clean, and each preliminary input gives findings that
  name the missing parts. Rejected: a second template for the preliminary shape (DEC-U52, DEC-U66).
- **CUE checks the Markdown body too, not only the front matter.** A small Go reader splits the body at its
  headings into parts. CUE then checks that `## For the person`, `## Decisions`, `## Interfaces` and `## Tests`
  exist, that "Outcome:" comes first, and that a design output has `### For the person` and `### Time`. Rejected: section
  lists written in Go, as DI1.1 and DI1.2 have them (your rule: where CUE gives the logic, use CUE).
- **Two checks of the same shape for a while.** DI1.1 and DI1.2 still check the preliminary shape in Go. Proposed:
  PS2.2 removes their section lists when it checks items against templates (DEC-U52 names the package). Rejected:
  remove them here; PS2.2's checker does not exist yet, so nothing would replace them.
- **Where the templates live:** in `se/process/templates/work-item/` until a later card moves SE's generic templates to
  `mb-89/se-templates`. The files name no path and no Go code knows them, so they move unchanged (W11).
- **The output part starts at `## Design output`** (DEC-U80, changed at bless). This answers DI1.2's open point 1;
  DI1.2 chose `# Design output` at level 1.
- A card without `estimate_min` is an error. Today 238 of 254 cards in `ch6/i2/packages.yaml` have none; CS1 brings
  them into shape (DEC-U68). Four cards lose part of their title to a stray key, such as `push and tag`; `#Card` names them.

## Changes at bless

The person blessed with one change: "i like design input and design output more. why not that? (everywhere)". It
is DEC-U80. The output part of a package file now starts at `## Design output`. The template's section is
`"Design output"`. This package also moves every file in `ch7/i2/packages/` and the brief from `## Output` to
`## Design output`, and the cockpit test `tools/cockpit/test/run.cjs` with them. The cockpit itself changes in
CP1.3; both merge together.

## The draft of the templates

DEC-U65: the design input shows a draft of the template. The file goes to `se/process/templates/work-item/`. The
build may change details; the design output names each change.

```cue
package templates

// #Card is a work package as the plan cuts it (ch6/i2/packages.yaml), with its group's values filled in.
#Card: {
	@extends(Item)
	// The kind of work.
	kind!: "spike" | "enabler" | "feature" | "port" | "tool" | "page" | "content"
	// The requirement facets and decisions it delivers.
	serves!: [...string] & [_, ...]
	// The work packages whose output it uses.
	in!: [...string]
	// One process sentence, about 10 words.
	do!: string & !=""
	// What it delivers, in a few words.
	out!: string & !=""
	// The files or folders it owns.
	where!: [...string] & [_, ...]
	// The checks that show it, as short phrases.
	test!: string & !=""
	// The standard names it writes or answers.
	names?: [...string]
	// A source and what to look for in it.
	refs?: [...string]
	// Inherited open points.
	open?: [...string]
	// Boilerplate that merges under the plan bless (F56.g).
	trivial?: bool
	// The element, reviewer and phase, from the group unless the card sets them.
	element?: string
	review?: "person" | "agent"
	phase?: string
	// The agent's own guess of the build minutes (DEC-U50). A card without it is an error (DEC-U68).
	estimate_min!: int & >0
}

// #Part is a piece of a Markdown body: the text before its first heading, its headings in order, and one part per
// heading. The parts of a body are its "## " headings; the parts of a "## " part are its "### " headings.
#Part: {
	// The text before the first heading of this level.
	lead: string
	// The headings of this level, one per line, in order.
	outline: string
	// One part per heading, by its heading text.
	sections: {...}
}

// #DesignInput is the design input of a work package (worker brief, step 1).
#DesignInput: {
	@extends(Item)
	// The group of the package.
	group?: string
	serves!: [...string] & [_, ...]
	in!: [...string]
	where!: [...string] & [_, ...]
	// The agent's own guess of the build minutes (DEC-U50, DEC-U68).
	estimate_min!: int & >0
	// The Markdown body.
	body!: {
		// The title and the line "Outcome:" (DEC-U53).
		lead: =~"(?m)^Outcome: \\S"
		// "For the person" comes first; only the version list may stand before it (DEC-U51).
		outline: =~"^(Versions\n)?For the person(\n|$)"
		sections: {
			Versions?: #Part
			// The executive summary the person blesses.
			"For the person"!: #Part & {lead: !=""}
			Decisions!:  #Part
			Interfaces!: #Part
			Tests!:      #Part
			Red?:        #Part
			Open?:       #Part
			"Design output"?: #DesignOutput
			...
		}
	}
}

// #DesignOutput is the design output part of a work package, written after the build.
#DesignOutput: {
	// The line "Outcome:" again, and whether it was reached (DEC-U53).
	lead: =~"(?m)^Outcome: \\S"
	// "For the person" first and "Time" last (DEC-U71).
	outline: =~"^For the person(\n|$)" & =~"(^|\n)Time$"
	sections: {
		"For the person"!: #Part & {lead: !=""}
		Time!: #Part & {lead: =~"\\*\\*Work:\\*\\*" & =~"\\*\\*Overhead:\\*\\*" & =~"\\*\\*Lost:\\*\\*"}
		...
	}
}
```

## What the package does

It writes the three shapes of a work item as CUE templates on PS2.1's `#Item`. It adds the reader that turns a
Markdown body into the parts the templates check. The tests check real night files and planted faults against the
templates. Checking items in the running system, with findings, stays with PS2.2.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| W1 | The templates fix today's shape: the night brief, the cockpit's body rules, DEC-U51, DEC-U53, DEC-U68, DEC-U71. | The records are newer than the card. A template that passes a shape the records forbid hides errors. | The preliminary shape of `prelim/README.md`: it has no outcome and no estimate. Both shapes: two rules for one thing (DEC-U52, DEC-U66). |
| W2 | Three templates and one helper: `#Card`, `#DesignInput`, `#DesignOutput`, and `#Part` for a body part. `#DesignOutput` is nested in `#DesignInput` as the optional `Design output` section. | One page holds input and output (DEC-U30). An input without an output is legal until the build. Nesting is PS2.1's T7. | One template with a state field: the files carry no state; the state is a label on the issue. |
| W3 | CUE checks the body. A Go reader, `templates.Parts(body)`, splits Markdown at its `## ` and `### ` headings into `#Part` values. It skips headings inside code fences. It does nothing else. | Your rule: CUE gives the logic. The reader only extracts; presence, order and content rules are all CUE. | Section lists in Go (DI1.1, DI1.2). A Markdown parser library: a heading split needs none (DEC-U57). |
| W4 | Order is checked on `outline`, the headings joined by line breaks, with a CUE pattern. | PS2.1's schema walker writes patterns. Lists with a fixed first element are outside its subset. | A list of headings with a prefix pattern: the schema would be wrong. |
| W5 | The item value for a check is the front matter fields plus `body`. A front matter key named `body` is not allowed. | One value per item; the template names both halves. | A separate body template: two checks per item, and no rule across them. |
| W6 | Required sections: For the person, Decisions, Interfaces, Tests. Other sections are free (`...`). A design output needs `### For the person` first and `### Time` last, with Work, Overhead and Lost. | The brief's step 1 and step 4; DEC-U71. Free sections keep the shape about content, not form. | Required `Red` and `Open`: Red exists only after step 2; Open is often empty. |
| W7 | `#Card` is closed. A key the plan does not define, such as `push and tag`, is an error. | Four cards in `ch6/i2/packages.yaml` hold such keys: YAML reads a comma in an unquoted flow title as the end of the value. | An open card: the broken keys stay hidden. |
| W8 | The files go to `se/process/templates/work-item/`. The embed line in `embed.go` grows to `*.cue work-item/*.cue`. | The card's `where`; PS2.1's finding. Load already reads sub-folders. | All templates in one folder: the card names the sub-folder. |
| W11 | The template files can move to the repository `mb-89/se-templates` unchanged. They name no path, import nothing and refer only to `#Item` by name. No Go code knows a work item template: `Parts` is generic, and the tests get the templates through `Load`. Until the move card is built, they live in `se/process/templates/work-item/` and are embedded as SE's default set. | The person, through the integrator: generic templates live in se-templates, every project loads them, others overlay them by name. | A Go list of the built-in work item templates: it would have to change at the move. |
| W9 | DI1.1 and DI1.2 keep their Go checks until PS2.2 checks items against templates; PS2.2 then removes them. | DEC-U52 asks to remove the old or name the package that does. PS2.2 builds the checker that replaces them. | Remove them here: no checker would replace them. |
| W10 | If PS2.1's schema walker refuses the open struct `{...}` as a pattern constraint, the walker grows to accept it. An open struct writes no `additionalProperties: false`. | `...` is not a pattern on names; JSON Schema has the same meaning by default. | Close every `sections` struct: each new section in a file would be an error. |

## Interfaces

| Way | Who calls | Through | Request | Answer |
|---|---|---|---|---|
| Templates | another module: PS2.2's check, PG11's page, WQ2.2's issue body writer | Go call `templates.Load(templates.Default())`, then `Set.Get("DesignInput")`, `Set.Get("DesignOutput")`, `Set.Get("Card")` | a template name | `*Template{Name, Parents, Version, Value, Schema}` (PS2.1) |
| Parts | another module: PS2.2's check, WQ2.2 before it writes (DEC-U68) | Go call `templates.Parts(body string) map[string]any` | the Markdown body after the front matter | the `#Part` value: `lead`, `outline`, `sections` (each a `#Part`) |
| Template files | the person or an agent | files `se/process/templates/work-item/*.cue`, embedded | CUE source with `@extends(Item)` | read by `Load` |
| Schema | PG11, later the cockpit | `Template.Schema` (JSON Schema draft 2020-12) | none | the schema with help texts |

No CLI command, NATS subject, MCP tool or HTTP route in this package. Findings in the running system come from
PS2.2 (`findings/process`).

## Ports and message types

None of the hub. No contract row for PS2.6. The item value is built from `msg.Item` (`Fields`, `Body`).

## Tests

In `se/internal/templates/workitem_test.go`, in memory. The fixtures are copies in `testdata/`, so the tests do not
depend on files other packages add. A small test helper unifies an item value with a template and lists CUE's
errors by path; the real check with findings is PS2.2's.

- T-1 `TestWorkItemTemplatesLoad`: the embedded set holds `Card`, `DesignInput`, `DesignOutput` and `Part`, with no
  finding and a schema each.
- T-2 `TestTodaysInputChecksClean` (the card, as blessed in W1): two night files in today's shape, one with a
  design output and one without, check clean against `#DesignInput`.
- T-3 `TestPreliminaryInputsNameWhatIsMissing` (the card, as blessed in W1): each file of `prelim/design-input/`
  gives errors, and each error names `estimate_min`, `body.lead` or a required section.
- T-4 `TestMissingEstimateIsAnError` (DEC-U68): a design input and a card without `estimate_min` each give one
  error at `estimate_min`.
- T-5 `TestOutcomeFirst` (DEC-U53): an input without the "Outcome:" line gives one error at `body.lead`.
- T-6 `TestForThePersonFirst`: "For the person" after "Decisions" gives one error at `body.outline`; a version list
  before it gives none.
- T-7 `TestOutputShape` (DEC-U71): a design output without `### For the person`, without `### Time`, with Time not last,
  or with Time missing "Lost" each give one error.
- T-8 `TestCardShape`: a sample card checks clean; an unknown key, a wrong `kind` and an empty `serves` each give
  one error.
- T-9 `TestPartsSkipCodeFences`: a `## ` line inside a fenced block is no heading; `lead`, `outline` and
  `sections` of a sample body are as expected.
- T-10 `TestSchemaOfOpenSections` (W10): the schema of `#DesignInput` has no `additionalProperties: false` on
  `body.sections`.

## Red

Run against a stub `Parts` that gives nil and no `work-item/` files (`go test ./internal/templates/`):

- T-1 `TestWorkItemTemplatesLoad`: `template Card not in the set [Item Requirement SIPOC StepItem]` (and the same for
  `DesignInput`, `DesignOutput`, `Part`).
- T-2 `TestTodaysInputChecksClean`: `template DesignInput not in the set [Item Requirement SIPOC StepItem]`.
- T-3 `TestPreliminaryInputsNameWhatIsMissing`: `template DesignInput not in the set [...]`.
- T-4 `TestMissingEstimateIsAnError`: `template DesignInput not in the set [...]`.
- T-5 `TestOutcomeFirst`: `template DesignInput not in the set [...]`.
- T-6 `TestForThePersonFirst`: `template DesignInput not in the set [...]`.
- T-7 `TestOutputShape`: `template DesignInput not in the set [...]`.
- T-8 `TestCardShape`: `template Card not in the set [...]`.
- T-9 `TestPartsSkipCodeFences`: `parts: null`.
- T-10 `TestSchemaOfOpenSections`: `DesignInput has no schema`.

With the templates in place, the first run gave a second red, as W10 foresaw: `field body.sections uses a pattern
constraint on field names, which SE does not write as JSON Schema` for `#Part`, `#DesignInput` and `#DesignOutput`.

## Design output

Outcome: An agent or a check can ask CUE whether a plan card, a design input or a design output has the right shape,
and gets each missing or wrong part by name. **Reached** for the templates and the reader. The running check with
findings is PS2.2's; the tests stand in for it.

### For the person

- `#Card`, `#DesignInput` and `#DesignOutput` exist in CUE and fix today's shape. The design output starts at
  `## Design output` (DEC-U80).
- Every package file in `ch7/i2/packages/`, the brief and the cockpit test now say `## Design output`. The cockpit
  itself changes in CP1.3; until both are merged, the cockpit test fails on the heading.
- Each preliminary design input now gives errors that name what is missing: `estimate_min`, `where`, the
  "Outcome:" line, "For the person" and the other required sections, and the old fields `element` and `review`.
- Finding for PS2.2: CUE reports only the first conflict of an item. A check that names every missing part must walk
  the fields, as the test helper does.
- No deviation that changes what a later package gets, except the one line in PS2.1's schema walker (W10).

### What was built

- `se/process/templates/work-item/work-item.cue`: `#Card`, `#Part`, `#DesignInput`, `#DesignOutput`, with a help
  text on every field. The file names no path and refers only to `#Item` (W11).
- `se/process/templates/embed.go`: the embed line is `*.cue work-item/*.cue`.
- `se/internal/templates/body.go`: `Parts(body)`, the heading split. It skips headings in code fences and gives a
  repeated heading " (2)".
- `se/internal/templates/schema.go`: an open struct `{...}` is no longer refused; a pattern with a value of its own
  (`[string]: int`) still is (W10).
- `se/internal/templates/workitem_test.go` with fixtures in `testdata/workitem/`: T-1 to T-10.
- The move to `## Design output` (DEC-U80): 79 files in `ch7/i2/packages/`, `ch7/i2/night1/brief.md`,
  `tools/cockpit/test/run.cjs`.

### How it differs from the design input

- The CUE draft is unchanged except the section name `"Design output"` (the bless) and `string &` before each
  pattern on `lead` and `outline`.
- The fixtures: `input.md` is this file's design input as blessed; `output.md` is the same with a short design
  output. No night file had a `### Time` section yet, so none could serve as the output fixture.
- The test helper walks the item field by field and asks the template, not the unified value, whether a field is
  allowed. CUE's `Validate` stops at the first conflict, and a unified value loses its closedness there.
- Text in older package files that tells the history of the heading (DI1.2's O1, CP1's D6) stays as written: it
  is the record of what was decided then.

### Findings for later packages

- PS2.2: CUE gives only the first conflict. Walk the fields; check closedness and required fields against the
  template value (`Allows`, the constraint type of each selector), as `walk` in `workitem_test.go` does.
- PS2.2: `designinput.Parse` turns numbers into float64 through JSON. Build the CUE value from JSON bytes
  (`CompileBytes`), not with `Encode`, so `estimate_min: 120` stays an int.
- PS2.2: remove DI1.1's and DI1.2's section lists and `ReadAt` once the template check runs (W9, DEC-U52). DI1.2
  still looks for `# Design output` at level 1; DEC-U80 settles its open point 1.
- CS1: 238 of 254 cards have no `estimate_min`. PG1.2, PG1.4, CK5.4 and WQ4.2 lose part of their title to a stray
  key; quote those titles.
- CP1.3: the cockpit test now expects `## Design output` in the help text and as the first section of an output.
- The move card to se-templates (DEC-U78): `work-item/work-item.cue` moves as it is; only the embed line goes.

### Time

- **Work:** 95 min: design input, templates, reader, tests, the heading move, this write-up.
- **Overhead:** 30 min: reading the brief, records and earlier packages, merging the base, two reports, waiting
  for the full test run.
- **Lost:** 20 min: CUE stops at the first conflict (three tries to walk it), `BottomKind` is zero, quoted paths in
  CUE errors.
