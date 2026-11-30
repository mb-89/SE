# Templates: design

Reader: SE, filing the implementation packages, and each worker on one of them. This note owns the
design of the one template system for everything an agent writes in SE, obs and kern. The work
issues own the work; once a part is built, the code's docstring that the part names owns its
detail, and this note links to it.

The person decided on 22 Nov, in the decision deck "Templates across SE, obs and kern": one nested
template system for everything agents write; the names template, schema and document; and a
separate guidance system that templates use. The guidance system has its own design; this note
states only the one call a template makes to it ([Tags and guidance](#tags-and-guidance)).

Until the packages land, ["Templates"](templating.md#templates) describes the engine as it
runs today; the [Map](#map) says where each of its parts goes.

## Names

Inputs are frozen for each piece of work: input, processing, output. The engine records the
template version, effective fields, nested templates and rules when it writes a draft or document.
Checks keep those inputs until closure, rather than imposing new acceptance criteria mid-work.

Reopening starts with the newest inputs. Work may also opt in during processing:
`se templates renew <template> --body-file <file>` records the newest inputs without inventing
answers; raising the document's recorded version to the current template version also opts in.
The next check applies that version, including any newly required fields.

| word | meaning |
|---|---|
| **template** | the definition a person or an agent writes and keeps: its fields, its skeleton, its rules, its tags |
| **schema** | generated from a template, never written by hand: the shape code and tools read |
| **document** | a filled template: a file, an issue, a comment, a message, recording the template and version it implements |
| **overlay** | the agent-only additions a template repository keeps beside an imported template |
| **import adapter** | the code that brings a template from its source tool into the template repository |
| **template repository** | a repository that holds templates and their overlays, found and pinned like a plugin |

"Form" is retired: the word, the folder `forms/`, the engine `scripts/forms.py`, the tool `forms`
and the se.toml table `[forms]` each take the name template. No alias keeps the old names.

obs already uses "overlay" for the JSON files beside a manifest (comments and sync records); its
word stays its own, and SE's texts say "template overlay" wherever both could be meant.

## The template

A template is one Markdown note in a template repository, `templates/<name>.md`:

- Its front matter declares what the engine reads: `name`, `version` (semantic, `1.2.0`), `kind`
  (`document`, `block`, `entry`, `interface` or `code`), `reader`, `says`, `tags`, what it applies to
  (actions and claimed paths), its `fields` with their kinds and rules, and `extends`.
- Its body is the skeleton a filled document follows: the `##` sections in order, each with an
  instruction in a comment that the fill hands the agent and the document never shows.
- A template whose document is data only (an interface) has an empty body; its fields are the
  whole template.
- A template imported as obs's note types is a folder instead, a template manifest with its
  template nodes ([Template manifests](#template-manifests)).
- `templates/README.md` says what the folder is for and is no template: neither engine reads it.

The field kinds, the rules with their severities, `extends` and the selection order carried over
from the TOML files the notes replaced, as they were; the engine's docstring owns them, and the
front matter's YAML subset with them.

### The engine's version

Every template carries its `version`, and the catalog refuses one without (SE#1988). The engine
is the `se` binary, and an older one may not load a newer checkout's templates: an action, a kind
or a field key a later release added.

- **At start**, where the session's binary is older than the one the checkout pins, the start's
  battery asks it to load the checkout's templates ([The battery](boot.md#the-battery)). Where it
  cannot, the report names the template it refused with its version, both binaries' versions and
  the update (`EngineLine` in [components/start](../components/start/engine.go)).
- **At each gate**, the door names the same and runs the checkout's own engine, or refuses where
  the checkout has none to build; it never skips the check (`call` in
  [scripts/go_door.py](../scripts/go_door.py)).

## The schema

The engine generates each template's schema: a JSON Schema of its fields, the shape a strict tool
call takes as it stands, and for a document template the headings and front matter its check
reads. Nothing writes a schema by hand.

- Where code reads a template's shape (kern's Go types, SE's scripts, obs's build), the schema is a
  generated file beside that code, and a test fails where it differs from the template, as
  `tests/test_se_plugin.py` holds the plugin layout to its sources.
- The engine's `schema <template>` action prints it; `draft --json` keeps giving it with the
  fields.

## The document

A document is a filled template. Where it is a file it records, in its front matter, the template
it derives from, as obs reads a filled document, and the digest:

```yaml
derived_from: {template: <name>, version: "1.2.0"}
overlay: sha256:<digest of the template and the overlay the fill applied>
```

An issue, a comment or a message records the same in its marker line,
`<!-- se:template <repository>/<name> 1.2.0 sha256:<digest> -->`. The digest covers the template
and the overlay the fill applied (components/template's package doc, Writing, owns it).

The check reads a document against the template and version it records. Where the template has
moved since, a new minor or patch version warns and a new major version refuses, naming both
versions and the fill that brings the document up.

When a template's version moves, `se templates stale --path <folder>` lists each document in that
folder whose `derived_from` names an older version, with both versions: the documents to review and
fill again. It lists nothing while every document is at its template's version.

## Template manifests

The person decided on 24 Nov, in the templates deck, that an imported template becomes a template
manifest with template nodes, obs's note types (obs `spec/design_input/input-model.md`,
Templates). The engine reads such a template as a second source form, beside the note, and loads
it into the same template, so resolution, overlays, the fill, the check and the gate are one code
path for both.

- **The folder.** `templates/<name>/manifest.md` is the manifest; its front matter carries
  `obs.template`, the template's `name` (the folder's) and `version`, and its table of contents
  lists the nodes, one note each beside it, in reading order.
- **The nodes.** A chapter whose front matter carries `obs.guidance` is a template node: one
  section of the document, under the chapter's title. Its guidance (`contents`, `motivation`,
  `form`, `sources`) is the instruction the fill hands the agent, and `gate: mandatory` makes the
  section required. Any other chapter, such as a note on how to use the template, is no section.
- **The slot.** A node's body is its fill slot, `{{slot}}`, alone: where the agent writes. A filled
  section that still holds it outside code is refused, naming the section, as obs refuses it.
- **A slot filled by a template.** A node whose front matter carries `template: <name>@<version>`
  is filled by that template, resolved as a note's `node:` is ([Nesting](#nesting)). An entry
  template makes the section a numbered list of its entries, such as a requirements specification's
  requirements; a block or a document makes it one part of that template.
- **The document.** One note: its front matter `derived_from` and the digest, then one `##`
  section per node in the template's order, and none of the guidance. obs builds it as a filled
  document.
- **Resolution and overlays.** A manifest resolves by its folder's name in the order of
  [Template repositories](#template-repositories), and its overlay is `templates/<name>.overlay.md`
  beside the folder, adding or tightening as a note's does. One name is one template: a note and a
  manifest of the same name in one `templates/` do not load.

Not picked: converting a manifest into a note on import, as it loses each node's guidance fields.
The package doc of `components/template` (Template manifests) owns the details.

## Nesting

Every template is one of four kinds, and the kinds nest.

- **block**: a small output inside a document: a decision's Pugh matrix, later a morphological
  box. Its document is a fence or a section, not a file.
- **document**: a manifest whose nodes name templates. Each `##` section of its skeleton is either
  free prose under its instruction or a node, `node: <template>`, filled by that template. An issue
  is a document of sections; a decision note is a document whose options node is the Pugh block;
  obs's manifest is a document whose chapter nodes are documents.
- **entry**: one entry of a register. A register is a document whose register node names its entry
  template; every entry of it is a document of that template. A RAID register is the example: its
  entry template has a `type` field with the choices risk, assumption, issue and dependency, and
  fields for owner, status and the text; the register's view lists them.
- **interface**: a message or a contract whose schema code uses: a delivery notice from a worker
  to its integrator, an escalation, kern's component declaration, a message on
  kern's bus. Its schema is generated into the code that sends and reads it, so the code and the
  agent both follow one template.

The check of a document checks each node by its own template, so a document is valid only where
every node in it is. A node records no provenance of its own: the document's names the template,
which names its nodes' templates at their versions.

- **Both source forms.** A note's field names its part's template; a template manifest's node
  names it in its own front matter ([Template manifests](#template-manifests)). Both load into the
  same nested field, so the fill, the check and the gate are one code path for both.
- **The path of a finding.** A finding inside a part names its path from the document down to
  the part, `work > Requirements > requirement 2: …`, and a part nested in a part extends it. The
  agent so finds the part to fix without reading the whole document.
- **Corrections inside.** The fill's trivial corrections ([Fill](#fill)) apply inside a part as at
  the top, but for its headings, whose level is its parent's place.
- **Parts filed before.** A field may say from which version of its template its part is checked
  (`since`), so a minor version that nests a part leaves the documents filed before it as they were.

A list's items may each be a part: the work issue's Requirements are `requirement` items. A
requirement is one checkable statement, its acceptance and its source; in a work issue its first
line is the statement, and the issue's Acceptance and User requirement carry the other two.

A field names its node `node: <template>@<version>`, a register its entries `entries:
<template>@<version>`, and a list its items `items: <template>@<version>`; a block that is a fence, such as the Pugh block, takes the fence's word
too. The package doc of `components/template` (Nesting) owns the rest. SE ships the RAID register
and its entry as `templates/raid-register.md` and `templates/raid-entry.md`.

## Fill

One command and one tool fill a template: `se templates fill`, and the action `fill` of the MCP
door's tool `templates_write`. The package doc of `components/template` (`fill`, "Not in input", the
rule `quote`, the filing mode) owns what is built.

- **Filing.** With `--repo`, a fill files an issue, or with `--number` a comment, through kern's
  GitHub component, after the same checks as any fill. It asks the template component's `fill`
  for the filled template and hands that value to the component's write verbs, never a body or
  fields. `se templates fill --repo` hands its call to the tool's `fill`, so one place files.
- **A pull request's description.** With `--head` and `--base`, a fill of a template that serves
  `pr.create` updates the pull request open from head into base, else the one `--pull` names,
  else opens it; with `--pull` alone it updates that one (`pr.edit`). An adapter, such as the field report, fills from its
  whole body (`--body-file`), which its checker decides; `deliver` opens its pull request so.
- **What kern files is what was checked.** The write verbs ask the template component's `accept`
  through the port `github.template-accept`, which `wiring.toml` binds to `template.accept`, and
  write the title and document it answers as they stand; free text is refused before GitHub.
- **Not yet.** A message has no writing tool in kern's door, and the tool's `fill` writes no
  claimed file: `se templates fill --path` writes it, until kern's files module takes only filled
  templates (The filled template is a type).
- **The marker.** Every fill and every filing writes the template's marker into the document it
  makes: `se templates fill`, the tool's `fill`, and `file`, `backlog file` and `route`, whose
  body filed as given (`[templates] enforce = "off"`, or `--hold`) gets the marker line where
  the fill writes it (`templates.stamped`). A document so always says which template it is a
  value of ([Which template a write is judged by](#which-template-a-write-is-judged-by)).

- It takes the template, the prompt, the raw input and the agent's fields; it resolves the template
  ([Template repositories](#template-repositories)), applies the overlay, checks the fields against
  the result, renders the document and writes it to its path, or files it where its action is an
  issue, a comment or a message.
- A refusal names each finding and writes nothing; the agent fixes its fields and calls again,
  capped as the filing commands' refusals are today.
- The fill hands the agent the template's instructions and its guidance first
  ([Tags and guidance](#tags-and-guidance)); a call with no fields answers with those and the
  empty draft.

A refusal names, for each finding, the field, what fails, the fix and why the rule holds: each
rule states its reason once, beside it in the engine (`Reasons` in
`components/template`), so an agent refused learns the cause and not only the symptom.

**The correction pass.** Before it checks, a fill corrects what cannot change the document's
meaning, so a trivial deviation costs the agent no round; everything else is refused, never
guessed. The fill takes the agent's fields, or the whole document it wrote at once (`fill
--body-file`, the verb `fill`'s `body`), which the pass corrects and then reads into the fields.

- **What it corrects.** Line endings and trailing whitespace; a section heading that names a field
  but for its case or level; `*` and `+` bullets and `1)` numbers; `>text` quote markers; and the
  spellings of `None` and `Not in input`, their closing period kept.
- **Its limits.** It changes no word of content: code and fences, a `verbatim` field, a node, a
  title and a text that holds a comment stay as written, and `check` and the gate correct nothing,
  as they judge a text as written.
- **Reported and recorded.** The fill's answer lists each correction, its field, what it was and
  what it became; the document records the kinds made, a file in its front matter's `corrected`,
  any other document in a line `<!-- se:corrected <kinds> -->` after its template marker.

The package doc of `components/template` (Corrections) owns the details.

Fields stay honest about their source:

- Every field allows the value "Not in input", whatever its other rules; a required field so
  filled passes and shows the gap instead of an invented value.
- A field may declare `quote = true`: its value then carries at least one quote of the raw input,
  and the fill refuses a quote the raw input does not hold word for word.

The gate refuses writes that break a template. A template that claims paths owns them: a write, an
edit or a write through the tracker's tools of a claimed path is judged by the file it leaves,
never by its edit text, parsed as the fill parses it. One that parses passes; one that does not is
refused before it runs, naming every finding and the fill to use. The gate is on wherever a
template claims a path, with no se.toml switch to keep it off.

## Code templates

The person decided on 24 Nov, in the templates deck (code templates, option C): one templater does
everything, so code has templates of the same engine and no scaffolder of its own.

- **The kind.** A code template (`kind: code`) is an adapter: no fields, its shape the adapter's
  `lines`, each a line the file must hold (its template marker, and for a script the uv entry, the
  shared library, the help and the entry), and its body the files it scaffolds, each a
  `## <path>` heading and one fenced block. Placeholders `{{name}}`, `{{ident}}`, `{{package}}`,
  `{{folder}}`, `{{says}}`, `{{template}}` and `{{version}}` fill its paths and texts; the rest is the slots the
  author fills.
- **The scaffold.** `se template scaffold`, its request on stdin (`{"template": "<template>",
  "path": "<file or folder>", "says": "<one line>"}`), writes a new script or module, its marker
  recording the template and version it derives from (`# se:template se/python-script 1.0.0`),
  checks each file against the template that claims it, and refuses a file that exists. It reads
  the checkout's templates from its working tree, the tree the push gate reads, so a branch that
  changes a template scaffolds with the change. A
  generator that emits code renders it through a code template: `se component add` through
  `python-component`.
- **The claim.** A code template claims what it shapes: `python-script` and `python-module`
  `scripts/*.py`, `go-module` every `go.mod`. The gate of [Fill](#fill) therefore refuses a script
  or a `go.mod` written any other way, naming the scaffold call, and lets an edit pass that keeps
  the shape; the check of claimed files refuses one that lost it. Scratch work outside the
  repository is not claimed.
- **New files only.** Where a template's paths already hold files written before it, its
  `applies.new` claims what a change adds: `file`, a path whose file did not stand before
  (`python-test` the test files `tests/test_*.py`, `python-component` a component's
  `__init__.py`), or `folder`, the first file of a folder of its own (`go-package`, a Go package
  under `components/`). A file that carries the template's marker stays claimed. The gate reads
  what stood on disk, the check of claimed files what stood at its ref.
- **The shared part.** A script's shape is thin because `scripts/se_script.py` carries what every
  script shares: `se_script.parser` gives argparse's help with the logging line, and
  `se_script.run(main)`, the entry, sets up logging (`SE_LOG_LEVEL`) and logs the start and exit.
- **The guidance.** The code templates' tags (`code`, `python` or `go`) reach the guidance notes
  `python-script-shape` and `go-module-shape` ([Tags and guidance](#tags-and-guidance)).

SE's code templates, each with what it shapes:

| Template | What it shapes |
|---|---|
| `templates/go-module.md` | A Go module: its go.mod, its package with the entry Run, a test, and slots for its own content. |
| `templates/go-package.md` | A Go package under components/: its file with the package doc, its test, and slots for its own content. |
| `templates/python-component.md` | A Python component: its component.toml with one command, and its __init__.py answering it. |
| `templates/python-module.md` | A Python module other scripts import: its template marker, its docstring, and a slot for its code. |
| `templates/python-script.md` | A Python script: the uv entry, argparse help and logging through se_script, and slots for its own part. |
| `templates/python-test.md` | A Python test file: its template marker, its docstring naming what it holds, and a test that calls its code in-process. |
| `templates/enum.md` | An enum note: `type: enum`, its name and description, and the query that lists its entry notes by referring to itself. |
| `templates/enum-entry.md` | An enum's entry note: the link to its enum, the enum's property set to its own name, and its description. |
| `templates/software.md` | What every repository SE serves holds: its agent guide, documentation, ignore list, release and branch cleanup. |
| `templates/software-python-library.md` | A Python library: its README, se.toml, package with its command line, tests, check and hot workflows, and its templates folder. |
| `templates/software-go-library.md` | A Go library: its README, se.toml, Go module with one package and its test, check and hot workflows, and its templates folder. |
| `templates/software-templates.md` | A template repository: its README, se.toml, templates folder with the test of its shape, and its check and hot workflows. |

The Go engine loads a code template, checks a claimed file by its lines and scaffolds:
`components/template/scaffold.go` owns the format.

## The filled template is a type

The person decided on 22 Nov, in the deck "Files, templates and agent tools", that typed templates
are blessed: a filled template is a type that only the template component constructs, after
checking, and every templated target accepts only that type. Parse, don't validate
([parse-dont-validate](../guidance/parse-dont-validate.md)): the fill checks a document once, and
a target relies on its type and checks nothing again.

- **The type.** `template.Filled` in SE's Go components carries its template, version, digest,
  fields, title and document. Its fields are unexported, so only `template.Fill`, which makes one
  where nothing refuses, constructs it; the zero value is none. Across the bus its JSON carries a
  seal that decoding verifies, so JSON of its shape written by hand is no filled template.
- **The constructor.** The template component's verb `fill` answers it (components/README.md
  [The template engine in Go](../components/README.md#the-template-engine-in-go)), by the fields or
  by the whole document; a refused fill answers every finding and makes nothing, for a note's
  template and a template manifest's alike, and a filled template carries the fill's corrections.
- **The targets.** A Go verb that takes a `template.Filled` is never handed a text: kern's index
  refuses a request of another type. A target that reads JSON calls `template.Accept`, which
  refuses free text, a body, field values and a value whose seal does not hold, naming the
  template to fill.
- **The gate across the bus.** A target in another component, kern's among them, cannot import
  SE's package, so it asks the template component's verb `accept`: it answers the document and
  title of the filled template it was handed, of the template required or of the one that claims
  the path written, refuses anything else, and answers a path no template claims as free.

The two targets the decision names are kern's, both released in kern 2.0.0:

- **The GitHub door's writing tools** (kern 2.0.0): `issue-create` and `issue-comment` take a filled
  template instead of a template's name and its fields, pass it to `accept` through a request port
  the wiring binds to the template component, and write the document and title it answers as they
  stand; a refusal reaches GitHub not at all.
- **The files module's template-only paths**: a `write` asks `accept` with its path; a path a
  template claims takes only a filled template of that template, and every other path stays free.

SE's wiring binds the GitHub door's port (`github.template-accept`); it places no files module,
so its gate keeps checking claimed paths after the fact, as [Fill](#fill) says.

### Which template a write is judged by

A document's template is a fact the document records, its marker line (a file's `derived_from`),
never a guess from one call. The gate (components/template's package doc, Which template)
judges each GitHub write by it:

- **An edit** of an issue or a comment is judged as the document it leaves behind: the issue or
  comment as it stands, read from kern's snapshot where a fresh one stands, else by one REST read,
  with the call's body, title and labels in place. A label change alone is judged too.
- **Its template** is the one the new body's marker names, else the one the current document's
  marker names (a template's own marker, such as `<!-- se:review -->`, names it too). An edit that
  drops the marker line, or leaves the document without the labels its template needs, is refused.
- **A document that names no template** is refused for an issue edit, naming the stamp below and
  the fill, and judged against no other template. A comment that names none stays free, as no
  template takes an unmarked comment.
- **A new document** with no marker is the one case labels and the templates' order decide
  (`templates.select`), as the filing commands choose its template.
- **Not read.** Where the document cannot be read, the new body's marker alone decides, and an
  edit without one passes and is logged. A pull request's edit is still selected from the call.

### Stamp an issue filed without a marker

An issue filed over raw REST, past the fill, names no template, so the gate refuses its edits.
`work_tickets.py stamp <issue> --worktree <checkout>` gives it the marker of the template it
derives from: `--template <name>`, else the one a new issue with its labels would take, the one
the gate's refusal names. It writes only where the stamped body passes that template's check with
the checks a filing runs, and it changes nothing but the marker line; without gh it prints the
edit as a step for the GitHub tools.

## Enums

The person decided on 29 Nov (work issue enums-as-notes) that a front matter field's allowed
values are an enum: a note, and one note per value, so no list of them is kept by hand.

- **The notes.** An enum's folder, `templates/enums/<enum>/`, holds its note `<enum>.md` (the code
  template `enum`) and one entry note per value (`enum-entry`). The enum's query lists the entry
  notes that link it, referring to the note itself; each entry carries the enum's property with
  its own name, so Obsidian suggests it wherever that property is filled.
- **The check.** `scripts/enums.py check`, hygiene's check `enums`, refuses an enum off its shape and
  a front matter field named like an enum whose value is none of its entries, naming them.
- **In a template.** A choice field names an enum as `choices: ["enums:<enum>"]`; its fill refuses
  a value outside the enum. The Go engine holds the same entries in its References, which the
  shared cases hold to the Python engine's.
- **SE's own.** The template note's `kind` and `reader`, and the RAID entry's `status`, are enums;
  `tests/test_enums.py` holds the engines' own lists of kinds and readers to them.
- **obs's part.** obs's parse and language server take the same check for every vault; its ticket
  is filed with obs.

## Template repositories

A template repository is a plugin: public or private, found and pinned as plugins are, through
se.toml.

- se.toml lists them by name, `[templates] repositories = ["<name>", ...]`, each a component
  `[components.<name>]` pinned by `ref` or `version` as any other and placed by `se_modules.py
  sync` ([docs/modules.md "Modules"](modules.md#modules)); its templates are its `templates/`, under its
  `path` where it sets one.
- The engine resolves a template name in order: the project's own `templates/`, then each pinned
  template repository in the order se.toml lists them, then SE's own.
- A repository that does not resolve, or whose pin cannot be fetched, refuses the fill with the
  name and the remedy; it never falls back to another repository's template of the same name.
- The Go component `template` (`CatalogAt`) owns the resolution, the list and its pins
  ([components/README.md](../components/README.md#the-template-engine-in-go)).

Each imported template lives with its overlay in its template repository:

- `templates/<name>.md` holds the template as the import adapter brought it, Markdown, never
  edited by hand.
- `templates/<name>.overlay.md` holds the overlay: the explanations and rules for agents the
  outside template does not contain. It `extends` the template and only adds or tightens: it may
  add instructions, fields, tags and rules and make a rule stricter, never remove or loosen one.
- A template written in the repository itself, with no source tool, has no import adapter; it
  may still have an overlay.

Before every fill the engine brings an imported template up to date:

1. It asks the template's import adapter whether the template changed in its source tool.
2. Where it did, the adapter writes the change into the repository's Markdown.
3. Only then the overlay applies, and the agent fills the document from the result.

An import adapter is a component that reads one source tool's templates and writes the template
note: headings to sections, the source's instructions to comments, its fields to front matter.
Each source tool gets one adapter; a source with headings only gives sections without
instructions, which the overlay supplies.

A template owns the paths its `applies.paths` globs claim, in whichever repository it resolves
from; `se templates list --owned` is the one listing of them, each glob with its template, and
SE's start publishes those globs for its hook, which refuses a write that leaves an owned file off
its template before it runs ([Fill](#fill)). SE's own templates own a work issue's body file (`work-file`) and, through the code templates,
its scripts, its ad hoc components and every `go.mod` ([Code templates](#code-templates)).

The docs own the rest: components/template's package doc (Overlays) what an overlay may say and what
refuses as a loosening, `scripts/template_import.py` the declaration `templates/imports.yaml`, the
adapters' interface and the first adapter, which reads a Markdown template note.

## Filling templates from material

The skill [fill-templates](../src/skills/fill-templates/SKILL.md) gives anyone using SE one
capability: hand the agent templates, raw material and maybe a prompt, and get the finished
documents back in a small repository of their own. The skill owns the steps; this section owns
the worked example, which `components/template/example_test.go` fills again and checks as it stands.

The engine adds two things to the fill and the check above:

- `se templates fill --input <folder>` takes a folder of material as its raw input: each text file
  under it, outside hidden folders, after a line naming the file.
- `se templates documents --path <folder>` checks every document under the folder against the
  template its `derived_from` names, then lists each section the material did not fill, by its
  heading. It refuses where a document does not pass, or where the folder holds none.

A section the material cannot fill holds `Not in input` ([Fill](#fill)), which passes the check,
so `documents` names it for the person; a slot left in a document refuses.

### The worked example

The request: "write me a label spec and a test plan for Pump X, the templates are label-spec and
test-plan, my raw data is in `material/`". The repository the agent sets up is
[examples/fill-templates/pump-x](../examples/fill-templates/pump-x/README.md), whole:

- `templates/`: the single note [label-spec](../examples/fill-templates/pump-x/templates/label-spec.md),
  which writes a file, and the template manifest
  [test-plan](../examples/fill-templates/pump-x/templates/test-plan/manifest.md) with two template nodes
  ([Template manifests](#template-manifests));
- `material/`: three raw notes, a [brief](../examples/fill-templates/pump-x/material/pump-brief.md), a
  [safety review](../examples/fill-templates/pump-x/material/safety-review.md) and a
  [test log](../examples/fill-templates/pump-x/material/test-log.md);
- `documents/`: [label-pump](../examples/fill-templates/pump-x/documents/label-pump.md) and
  [test-plan-pump](../examples/fill-templates/pump-x/documents/test-plan-pump.md), each recording its template in
  `derived_from` and linking the notes it comes from rather than repeating them;
- the README, naming each template and version, the material and the prompt.

The agent asks each fill for its instructions first, then fills it with its fields, run from the
repository's root with `<se>` SE's checkout; `--root .` resolves the names there first:

```sh
se templates fill label-spec --root . --path documents/label-pump.md --input material
se templates fill label-spec --root . --path documents/label-pump.md --input material \
  --fields-json '{"product": "...", "warnings": "...", "languages": "Not in input"}'
se templates fill test-plan --root . --out documents/test-plan-pump.md \
  --input material --fields-json '{"scope": "...", "cases": "..."}'
```

The material names no language, so that section holds `Not in input`. The check passes both
documents and names the gap, which the agent reports to the person:

```sh
se templates documents --root . --path documents --input material
```

```text
label-pump.md: Languages: not in input
2 documents: pass; 1 section the material did not fill, named above: tell the person each
```

## Tags and guidance

A template carries tags in its front matter, and makes one call to the guidance system: "collect
the guidance for this template". The fill makes it before it hands the agent the template; the
guidance system owns what that answers, in what order and how much at a time.

A template's tags are its only link to guidance: no template names a guidance note, and no
guidance note names a template.

## Map

Each of SE's template files, obs's note kinds and kern's contracts becomes a template, owned by the
repository named here.

### SE's templates

SE's templates are notes; the term list stays a TOML list until the guidance packages land.

| File | Template | Kind | Owner |
|---|---|---|---|
| `templates/ticket.md` | `ticket` | document | SE |
| `templates/work.md` | `work`, `extends` ticket, whose Requirements are `requirement` items | document | SE |
| `templates/work-file.md` | `work-file`, `extends` work: a work issue's body file, `.se/issues/<name>.md` | document | SE |
| `templates/decision.md` | `decision`, whose options node is the `pugh` block | document | SE |
| `templates/pugh.md` | `pugh`: what SE asks of obs's `pugh` fence | block | SE, until obs's block templates |
| `templates/raid-register.md` | `raid-register`, whose entries node names `raid-entry` | document | SE |
| `templates/raid-entry.md` | `raid-entry` | entry | SE |
| `templates/requirement.md` | `requirement`: one checkable statement, its acceptance and its source | entry | SE |
| `templates/field-report.md` | `field-report` | document | SE |
| `templates/landing.md` | `landing` | document | SE |
| `templates/housekeeping.md` | `housekeeping` | document | SE |
| `templates/merge-message.md` | `merge-message` | interface | SE |
| `templates/delivery-notice.md` | `delivery-notice`: a worker's message to its integrator | interface | SE |
| `templates/session-report.md` | `session-report`: a session's field report on an issue (`se report`) | interface | SE |
| `templates/report-request.md` | `report-request`: a retro's request to a live session for a report | interface | SE |
| `templates/escalation.md` | `escalation`: an integrator's message to SE | interface | SE |
| `templates/handover.md` | `handover`: the local file `.se/handover.md` | document | SE |
| `templates/boot-report.md` | `boot-report`: SE's start report, a snippet | interface | SE |
| `templates/boot-details.md` | `boot-details`: the details of SE's start, a snippet | interface | SE |
| `templates/skills-page.md` | `skills-page`: the page `docs/skills.md`, a snippet | interface | SE |
| `templates/rules-page.md` | `rules-page`: the page `docs/rules.md`, a snippet | interface | SE |
| `templates/sub-agents-page.md` | `sub-agents-page`: the page `docs/sub-agents.md`, a snippet | interface | SE |
| `templates/generated-marker.md` | `generated-marker`: the words of a generated file's marker | interface | SE |
| `templates/review.md` | `review`: prose, then its data node | document | SE |
| `templates/python-script.md` | `python-script`: a script, `scripts/*.py` with a `__main__` entry | code | SE |
| `templates/python-module.md` | `python-module`: a module other scripts import, `scripts/*.py` | code | SE |
| `templates/python-component.md` | `python-component`: a Python component, what `se component add` writes | code | SE |
| `templates/go-module.md` | `go-module`: a Go module, its `go.mod`, package and test | code | SE |
| `templates/go-package.md` | `go-package`: a new Go package under `components/`, its file and test | code | SE |
| `templates/python-test.md` | `python-test`: a new test file, `tests/test_*.py` | code | SE |
| `templates/enum.md` | `enum`: an enum note, `templates/enums/<enum>/<enum>.md` | code | SE |
| `templates/enum-entry.md` | `enum-entry`: an enum's entry note, `templates/enums/<enum>/<value>.md` | code | SE |
| `templates/software.md` | `software`: what every repository holds, its release, what `se new repo` writes | code | SE |
| `templates/software-python-library.md` | `software-python-library`: a Python library's own files beside `software` | code | SE |
| `templates/software-go-library.md` | `software-go-library`: a Go library's own files beside `software` | code | SE |
| `templates/software-templates.md` | `software-templates`: a template repository's own files beside `software` | code | SE |
| `templates/retro.md` | `retro`: the five steps, whose answers node is the `standing-questions` block | document | SE |
| `templates/retro-judgment.md` | `retro-judgment`: the retro draft's judged block, checked by `judgment_problems` | block | SE |
| `templates/retro-deck.md` | `retro-deck`: a retro's or an overhaul's one report, a deck: the title page's lines, the steps, then the decisions | document | SE |
| `templates/overhaul.md` | `overhaul`, whose question nodes are the `standing-questions` and `overhaul-questions` blocks | document | SE |
| `templates/overhaul-judgment.md` | `overhaul-judgment`: the overhaul draft's judged block, checked by `judgment_problems` | block | SE |
| `templates/routed.md` | `routed`: the routing section of an outside issue | block | SE |
| `templates/standing-questions.md` | `standing-questions`: the questions the retro, the overhaul and the field report all ask | block | SE |
| `templates/overhaul-questions.md` | `overhaul-questions`: the overhaul's own questions | block | SE |
| `templates/retro-due.md` | `retro-due`: what `retro.py due` prints, a snippet | interface | SE |
| `templates/retro-part.md` | `retro-part`: the label of each part of a split retro report | interface | SE |
| `templates/retro-doc.md` | `retro-doc`: a retro report's link to its committed retro doc | interface | SE |
| `templates/finding-ref.md` | `finding-ref`: how a work issue names a retro's or an overhaul's finding | interface | SE |
| `templates/started-comment.md` | `started-comment`: the Started comment that claims a work issue, which `claim` or `start` posts | interface | SE |
| `templates/claim-undone.md` | `claim-undone`: `unclaim`'s answer to a Started comment | interface | SE |
| `templates/review-declined.md` | `review-declined`: the comment a declined review writes on the work issue | interface | SE |
| `templates/limit-restart.md` | `limit-restart`: the comment that says a worker session was resumed after a usage limit | interface | SE |
| `templates/release-trailer.md` | `release-trailer`: the one trailer of an integration merge, its release kind | interface | SE |
| `templates/section-moved.md` | `section-moved`: a release's comment on an open major pull request whose head lacks the next major's upgrade section | interface | SE |
| `templates/review-done.md` | `review-done`: a cold reviewer's end message to SE | interface | SE |
| `templates/run-closed.md` | `run-closed`: a retro's or an overhaul's hand-back to SE | interface | SE |
| `templates/worker-prompt.md` | `worker-prompt`: a worker session's prompt | interface | SE |
| `templates/integrator-prompt.md` | `integrator-prompt`: an integrator session's prompt | interface | SE |
| `templates/reviewer-prompt.md` | `reviewer-prompt`: a cold reviewer session's prompt | interface | SE |
| `templates/retro-prompt.md` | `retro-prompt`: a retro or overhaul session's prompt | interface | SE |
| `templates/researcher-prompt.md` | `researcher-prompt`: a researcher session's prompt | interface | SE |
| `templates/landing-report.md` | `landing-report`: an integrator's report of a landing to SE | interface | SE |
| `templates/stop-report.md` | `stop-report`: an integrator's report of a stopped step to SE | interface | SE |
| `templates/scope-order.md` | `scope-order`: SE's order to an integrator that changes what it runs | interface | SE |
| `templates/scope-change.md` | `scope-change`: SE's comment that changes a filed work issue's scope | interface | SE |
| `templates/planned-split.md` | `planned-split`: SE's comment that splits a filed work issue | interface | SE |
| `templates/re-scope.md` | `re-scope`: SE's comment that re-scopes a work issue | interface | SE |
| `templates/reopen.md` | `reopen`: SE's comment that reopens a work issue for one follow-up | interface | SE |
| `templates/research-done.md` | `research-done`: a researcher's relay to SE | interface | SE |
| `templates/research-report.md` | `research-report`: a researcher's one report, built as a deck, its recommendation a decision note | document | SE |
| `templates/terms.toml` | the term list, no template: guidance notes tagged with the rule's tag | guidance | SE |

An adapter (`checker` and `adapter`) stays one: its template names the check its code already
owns.

SE's free texts are interface templates: the worker's delivery notice, an escalation, the start
report, the three pages of what the layout loads (`scripts/se_plugin.py`
`pages`) and the generated-file marker's words (`scripts/generated.py` `line`); a design note's
outline is still to come.

The fleet's fixed lines are too: the Started comment and its Claim-undone answer, a declined
review's comment, the comment of a restart after a usage limit, every merge's `Release-kind:`
trailer, and the reviewer's and the retro's end messages.

So are the texts the fleet's sessions pass each other, each written with `work_tickets.py message
write <template>` and read with `message read <template>`:

- **Session prompts**: every session SE's roles start takes its prompt from its role's template,
  `templates/<role>-prompt.md`, filled; a prompt without its repository or its session to report
  to is refused at the fill, and the session gate refuses a `create_session` whose prompt is no
  such template or whose `source_url` names another repository (components/template's package doc, The
  session gate). Their action is `session.create`.
- **Fleet messages**: the landing report, the stop report, the escalation, SE's scope order and
  the researcher's relay, each a report that names the person's decisions as the person's (the
  work model's [Session messages](../src/skills/work-model/references/sessions.md#session-messages)).
- **Change comments**: SE changes a filed work issue only through a scope change, a planned
  split, a re-scope or a reopen; `work_tickets.py refresh` reads each as fields
  (`CHANGE_TEMPLATES`).

Fixed text SE shows the person comes from a template, short snippets included (the person's
decision of 23 Nov 2026). A snippet is a message of several lines: a `rows` field writes one line
per row, as a table's, and a `case` field one of its lines, such as "everything is current". Each one's schema is generated into
`scripts/interfaces/`, beside `scripts/work_tickets.py`, which writes the two messages through it;
the docstring of `scripts/interfaces.py` and components/template's package doc (Interfaces) own the rest.

### obs's note kinds

| Kind today | Template | Kind | Owner |
|---|---|---|---|
| the manifest and its cover metadata | `manifest`, whose chapter nodes are documents | document | obs |
| `kind: glossary` | `glossary` | entry | obs |
| `kind: quantity` | `quantity` | entry | obs |
| `kind: capability`, `kind: adapter-behavior` | `capability`, `adapter-behavior` | document | obs |
| a register, a `.base` view | `register`, whose entries name their entry template | document | obs |
| a `figure` fence by its kind (`pugh`, `timeline`, `plot` and the rest) | one block template each | block | obs |

obs owns the structure check of a document as it builds: headings, front matter, nodes and fences.
SE's engine calls it for every document template rather than repeating it. obs's build also checks
a document's recorded `template`, `version` and `overlay`, which replace the cover's free-text
`template` field.

### kern's contracts

| Contract today | Template | Kind | Owner |
|---|---|---|---|
| a component's declaration (`component.toml`, `contract = 1`), `contract/declarations.json` | `component` | interface | kern |
| the attach and write messages on the bus | `attach`, `writes` | interface | kern |
| the JSON types an application's components share (`kern/template/types/`) | one per type | interface | the application |
| `contract/cases.json`, `contract/subjects.json` | stay test tables: they test the templates' schemas, they are none | — | kern |

kern generates its Go and Python types from these templates' schemas; the contract suite holds both
to them.

## Ownership

| Part | Owner |
|---|---|
| the template format, the engine, `fill`, the gate, resolution, overlays, the import adapters' interface | SE |
| the structure check of a document, the provenance check at build, obs's note kinds and block templates | obs |
| the contract templates and the types generated from them | kern |
| what a template's guidance call answers | the guidance system |
