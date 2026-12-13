---
title: SP2 CUE for the process model and the templates, spike note
---
# SP2 CUE for the process model and the templates (F43, F44.a, DEC-6a, DEC-8a)

Package SP2 of iteration 2. Design input: [`prelim/design-input/SP2.md`](../../../../prelim/design-input/SP2.md).
Package file: [`ch7/i2/packages/SP2.md`](../../../../ch7/i2/packages/SP2.md). Probe: `probe/`, a Go module of its own,
outside `se/`. Run `go run .` in `probe/`; the raw output is [`probe/results.txt`](probe/results.txt). The cost
numbers are in [`probe/cost.txt`](probe/cost.txt), from `probe/cost.sh`. The code can be thrown away.

## Claim

With the CUE Go API, SE can load a process model and templates written in CUE. It can check the YAML front matter
of an item against its template and give a finding with file, field, expectation and remedy. It can export each
template as JSON Schema. All of it is fast enough to run on every save.

## Verdict

**The claim held, with three corrections that PS1 and PS2 must take.**

1. **One `Validate` call does not give every error.** A conflict in a struct hides the unknown fields and the
   missing fields of that struct. SE must walk the fields itself and let CUE decide each value. With the walk,
   prediction 3 held: three errors, each with its line.
2. **`jsonschema.Generate` of CUE v0.15.4 is not usable for derived templates.** It writes each embedded part as
   an `allOf` branch with `additionalProperties: false`. A valid item then fails. This is the same fault that
   probe P2 found in hand-written JSON Schema (DEC-8a). It also drops the doc comments. A small walker of SE
   (about 110 lines) writes a correct schema with the help texts.
3. **Derive by embedding, not by `&`.** `#Requirement: #Item & {verification: ...}` fails, because `#Item` is
   closed. `#Requirement: {#Item, verification: ...}` works. A derived template can only narrow its parent. It
   cannot widen or replace a field.

The speed is far inside the budget: the model loads in 54 ms against 300 ms, and one item checks in 0.34 ms
against 5 ms. No cache is necessary (C11.d).

## The setup

- CUE `cuelang.org/go` v0.15.4, Go 1.24.7. This container, 4 cores. It is the reference machine of the push-time
  spike ([`../push-time/note.md`](../push-time/note.md)).
- `probe/model/`: a base template `#Item`, a derived `#Requirement`, a nested `#SIPOC` inside `#StepItem`. The
  steps `#Kickoff`, `#Gate` and `#DesignReview` (a gate that adds a tag), with four uses in two chapters.
- `probe/items/`: one good item and two bad items as Markdown with YAML front matter.
- `probe/quack5/`: the front matter halves of three quack5 schemas (`design_input`, `design_output`, `failure`).
- The real `ch6/i2/contracts/contracts.cue`, read only.
- The speed load is generated: 200 step definitions, each used twice (400 uses), and 50 templates. Every fifth
  template derives from `#Item`; the others derive from the template before, so chains are up to 5 deep. Each
  template nests a `#SIPOC`. That is 2,509 lines of CUE.

## Predictions

| # | Prediction | Measured | Verdict |
|---|---|---|---|
| 1 | A step defined once is used twice with other values; an undeclared parameter fails and the error names it and the use | `#Gate` used in `ch5` and `ch6` with other `reviewers` and `strict`. The undeclared `reviewer` gives path `uses."ch7/gate".with.reviewer`, "field not allowed", at `project/ch7/uses.cue:1:51` | held |
| 2 | `#Requirement: #Item & {...}` states only its differences; a nested template checks as one | The `&` form fails on each new field. Embedding works. The nested `#SIPOC` checks as part of `#StepItem` | held with embedding |
| 3 | Wrong type, missing field and unknown field give three errors, each with file, line and expectation | `Validate` gives 1 of 3. The field walk gives 3 of 3, each with its YAML line. A missing field gets the line of the opening `---` | held with the walk |
| 4 | SE writes cause, expectation and remedy without parsing English messages | Yes. The kind comes from structure: in the data but not allowed is unknown; in the template but not in the data is missing; in both is a wrong value. The expectation is the template value | held |
| 5 | Each template exports as JSON Schema that a standard validator accepts; help texts survive as `description` | `jsonschema.Generate`: the validator accepts the schema, but it refuses the valid item, and descriptions are lost. `openapi.Generate` refuses `!=""`. SE's own walker: correct, with descriptions | held with SE's own walker |
| 6 | 200 steps and 50 templates load in under 300 ms; one item checks in under 5 ms | Load 54 ms (51 to 63 ms over 9 runs). Check 0.34 ms median, 1.4 ms p95. First check in a new context 0.58 ms | held |

### 1. Parameters per use (F43)

A step closes its own parameters: `#params: close({chapter: string, reviewers: int & >=1 | *1, strict: bool |
*false})` and `with: #params`. A use writes `#Gate & {with: {chapter: "ch5", reviewers: 2}}`.

- The error for an undeclared parameter has the path of the use and the parameter. Its input position is the
  file and line of the use. CUE adds two follow-up errors ("invalid interpolation") at the same path. SE keeps one
  finding per path.
- A child must name `with: #params` again. CUE references are lexical, so a field that a child gets from an
  embedded parent is not in the child's scope.
- **A change reaches every use.** Two hashes per use answer F43 and DEC-6b. The definition hash is a hash of the
  expanded definition. It changes for every use of a changed step, also for a step derived from it
  (`#DesignReview`). The resolved hash is a hash of the use's concrete JSON. It changes only where the value
  changed. When the gate's default for `reviewers` moved from 1 to 2, the use that sets `reviewers: 2` kept its
  resolved hash. F43 asks that each use be out of date, so out of date follows the definition hash.
- A hash of the raw syntax is wrong. It missed the change in `#DesignReview`, which refers to `#Gate` by name.
  Hash the expanded definition (`Syntax(cue.Final())`).

### 2. Derived and nested templates (F44.a)

| Child of `#Item` | Result |
|---|---|
| Narrow `status` to `"draft" \| "done"` | accepted |
| Add a field with `#Item & {due: string}` | refused: "field not allowed" |
| Add a field by embedding, `{#Item, due: string}` | accepted |
| Widen `status` to `"archived"` | refused, also with embedding |
| Change the type of `title` to `int` | refused |
| Widen through a base that leaves the field out | accepted |

F44.a test (a): "a child that changes one field resolves to the parent with that change." In CUE that holds only
for a change that narrows. quack5's `$ref` lets keys beside it replace the parent's keys. CUE has no replace. PS2
must say this to the person: a template that must widen a field derives from a base without that field.

A required field needs care. `kind!: string` in the parent means "the item must write it". A child that writes
`kind: "failure"` satisfies it itself, so the item need not write it. The child must write `kind!: "failure"`.

### 3 and 4. Item checks and findings (F44.d, Q5)

`v.Validate(cue.Concrete(true), cue.All())` on the item unified with its template reports a conflict and stops
there for that struct. In a small test, a wrong type hid both an unknown field and a missing field. An unknown
field hid a missing field. So a person would fix one error, save, and see the next.

The walk in `probe/main.go` (`walk`, about 60 lines) does it field by field:

- Each data field: `tmpl.Allows(sel)` false gives an unknown field. Its remedy names the nearest allowed field
  (edit distance under 3), for example "rename it to verification".
- Each template field that the data lacks, is not optional, and has no default gives a missing field.
- Each other field: `tv.Unify(dv).Validate(cue.Concrete(true))`. An error gives a wrong value; a struct recurses.
- The line comes from the data value (`Pos().Line()`), which `encoding/yaml` keeps, plus the offset of the front
  matter. No message text is read.

On the bad items and on `contracts.cue` the walk found every error that was seeded:

- `F44-bad.md`: `status` wrong value (line 4), `verfication` unknown with the remedy to rename it (line 5),
  `verification` missing (line 1).
- `S1-bad.md`: `sipoc.process` wrong value (line 8), `sipoc.outputs` wrong value (line 9), `sipoc.owner` unknown
  (line 11).
- A `#Finding` message against the real `contracts.cue`: `severity` wrong value, `colour` unknown, `remedy`
  missing. `Validate` gave only the `severity` error, in five lines.

The expectation is CUE syntax, for example `!=""` or `[string, ...string]`. That is fine for an agent. For a
person, PS2 should render the expectation from the same walk that writes the JSON Schema: "text, not empty", "a
list with one entry at least".

### 5. JSON Schema (MCP tool inputs, forms)

Validator: `github.com/santhosh-tekuri/jsonschema/v6`, draft 2020-12. Files: `probe/out/<mode>/`.

| Mode | Good `F43.md` | Bad `F44-bad.md` (3 seeded) | Bad `S1-bad.md` (3 seeded) | Descriptions |
|---|---|---|---|---|
| `jsonschema.Generate` | 2 errors, refused | 5 errors, 2 spurious | 4 errors, 2 spurious | none |
| Flatten with `cue.Final()`, then `Generate` | accepted | 3 | 3, but wrong: open lists became `const: []`, and the nested struct lost its closedness | added by SE |
| SE's own walker (`ownSchema`) | accepted | 3, the same as CUE | 3, the same as CUE | all |

`openapi.Generate` refuses the template with "unsupported op != for string type". The own walker covers the
subset that templates use: structs, closedness, required and optional fields, defaults, enums, string patterns,
`!=""`, integer bounds and lists with a minimum length. It took 0.1 to 0.3 ms per template.

### 6. Speed

| What | Time |
|---|---|
| Load `probe/model/` with `cue/load` | 3 ms |
| Compile the generated model (200 steps, 400 uses, 50 templates) and check every use is concrete | 54 ms median |
| Evaluate all 50 templates once | 0.2 ms |
| Check one item against a template 3 deep, with YAML parse and findings | 0.34 ms median, 1.4 ms p95 |
| The same, with 4 findings | 0.40 ms median |
| The first check in a new CUE context | 0.58 ms |
| Compile and validate `contracts.cue` (1,660 lines) | 58 ms |
| Heap after 5,000 checks in one context | no growth (1.1 MB after GC) |

## What refutes the claim: what happened

- **Errors that cannot be mapped to field and line without message text.** Did not happen. Paths and positions
  are enough. But one `Validate` call does not give all errors (correction 1).
- **No JSON Schema export, or one that loses the help texts.** CUE's own export did both: wrong schemas for
  derived templates and no descriptions. SE's own walker avoids it. This is a partial refutation of the library,
  not of CUE as the language.
- **Load times that force a cache.** Did not happen. 54 ms for the full model is 1 % of the 5 s that the Q2
  budgets give Process steps ([`../../fit/budgets.md`](../../fit/budgets.md)).

## Cost of the dependency for `se`

Measured on a copy of `se/` with one file that imports `cue`, `cuecontext` and `encoding/yaml`.

| What | Without CUE | With CUE | Change |
|---|---|---|---|
| `se` binary, not stripped | 26.4 MB | 39.5 MB | +13.1 MB |
| `se` binary, stripped (`-s -w`) | 18.3 MB | 27.2 MB | +8.9 MB |
| Cold build of `se` (empty build cache) | 22.7 s | 25.7 s | +3.0 s |
| Start, `se --help`, mean of 50 | 9.4 ms | 11.3 ms | +1.8 ms |
| Modules in `go.mod` | | | +1 direct, +10 indirect |

The 10 indirect modules: `apd`, `emicklei/proto`, `google/uuid`, `go-wordwrap`, `go-toml/v2`, `txtpbfmt`,
`go.yaml.in/yaml/v3`, `x/net`, `x/text`, `protobuf`. `x/crypto` and `x/sys` move up one minor version.

**Recommendation: `se` should take the dependency** in PS1, pinned at v0.15.4. The size is the largest cost.
Together with the NATS server (+12.8 MB stripped, SP1) a stripped `se` is about 27 MB. The cold build adds 3 s
to the 65 s worst push run of the push-time spike, inside its share.

## Answers for PS1 and PS2

**Guidance tags (DEC-6e).** Write tags as a set, `tags: [string]: true`, not as a list. CUE unifies lists element
by element, so a child cannot add to a parent's list. With a set, `#DesignReview: #Gate & {tags: {design: true}}`
resolves to `design`, `gate` and `review`. The step model in `probe/model/steps.cue` shows it.

**Pinned resolution per use (DEC-6b).** CUE does not record where a value came from after unification, as the
DEC-6b record warns. So SE pins outside CUE. A lock entry per use keeps the definition hash, the resolved hash and
the resolved tags and tools. A use is out of date when the definition hash of its step changes (F43). The resolved
hash says whether the use's values changed. SE re-resolves only on a person's move.

**Template versions (F44.b).** Use a content hash of the expanded definition, as for steps. The item keeps it,
for example `template: Requirement@708ee71f`. Rejected: a version field that a person must raise; people forget.
Rejected: a CUE module version; it needs a registry and is too coarse, one number for all templates. Open: to check
against an old version, SE needs the old text. Git has it, but SE must find the commit by the hash. PS2 should
record the commit beside the hash.

**CUE version and Q6.** Pin v0.15.4. It is the last release that builds with Go 1.24, the version in `se/go.mod`.
v0.16 and v0.17 need Go 1.25; v0.18 needs Go 1.26. CUE is still v0, and its Go API changes between minor
versions (`jsonschema.Generate` is new). SE embeds the library, so a project gets its CUE version with SE. A later
SE version with a newer CUE must load the model and templates of fixture projects in its release test. A model
that no longer loads is a breaking change for the release notes. `contracts63.py` runs the `cue` command; its
version should equal the library version.

**quack5 comparison.** quack5's checker (`src/modules/check/schema.go`, `mapFaults`) is a field walk over a YAML
form of JSON Schema. It finds missing, unknown and wrong fields, the same three kinds as SE's walk. The three
front matter schemas take 42 lines in CUE (`probe/quack5/quack5.cue`) and 133 lines in quack5's YAML. The YAML
lines also hold the body grammar and comments, so this comparison is not exact. The CUE form gave the seeded
errors with lines. Two differences:

- quack5's `x-link` becomes a CUE attribute, `@link()`. SE reads it with `Attribute("link")`; unification ignores
  it.
- quack5 schemas also have a body half: sections, heading levels, order, grammar. CUE has no form for it. PS2
  needs a body layer beside CUE, as quack5 has (`schema-body.go`). Port it.

## What PS1 and PS2 should take

- PS1: steps close their parameters, `with: #params` in each step, and tags as a set. Out of date follows the
  definition hash of the expanded definition; the lock keeps it and the resolved hash.
- PS2: derive templates by embedding. Mark fields the item must write with `!`, also in children. Check items
  with the field walk, not one `Validate` call. Write JSON Schema with SE's own walker from the evaluated template,
  with the doc comments as `description`. Port quack5's body checker for the Markdown half.
- Both: one finding per path; CUE's follow-up errors at the same path are noise.

## Open

- Windows was not measured. The CUE library is pure Go, so no difference is expected, but the start time is not
  known there.
- The own JSON Schema walker covers only the subset that the probe's templates use. A template with a
  disjunction of structs, or a pattern constraint on field names, needs more work.
- The old template text for F44.b (finding it in Git by its hash) is not probed.
