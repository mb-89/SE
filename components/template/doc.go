// Package template is SE's template engine: the shape of the text SE writes, kept as data, read,
// checked and written by one engine, the only one (work issue "go-template-engine-only").
//
// The commands that file issues (`work_tickets.py file`, `backlog file` and `route`) check with it
// where se.toml `[templates] enforce` is on (docs/templating.md), through its verbs (cli.go): this
// package owns that switch's reading (the verb `enforcement`), the refusal text (`report`) and the
// count of refusals behind `--hold` (`refusals`).
//
// **Template files.** One Markdown note per template, `templates/<name>.md` (docs/templates.md "The
// template"); `templates/terms.toml` is no template but the list of inside terms (below). A note
// opens with its front matter between `---` lines, then its skeleton.
//
// The front matter is YAML in the subset the verb `front` reads (yaml.go), so every YAML reader reads it alike:
// `key: value` lines and `- ` list items, nested by indenting with spaces; `#` starts a comment
// line; a value is JSON where it opens with `"`, `[` or `{` (a quoted string, a list, a mapping, on
// one line), a single-quoted string, `true`, `false`, a whole number or plain words. Plain words
// another reader takes for something else (`off`, `yes`, `null`, `1.5`), or that hold `: ` or ` #`,
// are refused until quoted. It declares:
//
//   - `name`, the file's; `version`, the template's semantic version (`1.2.0`), which its marker
//     writes; `kind` (templateKinds: `document`, `block`, `entry`, `interface` or `code`); `tags`, a list of
//     words, the template's one link to guidance, which `scripts/se_guidance.py` reads
//     (docs/guidance.md "Resolution"); `reader` (`owner` or `fleet`: who reads what it
//     shapes) and `says`, one line. `version`, `kind` and `tags` are every template's own, never
//     inherited;
//   - `applies.actions`, the actions it shapes (actions: `issue.create`, `issue.edit`, `pr.create`,
//     `pr.edit`, `pr.merge`, `comment.create`, `comment.edit`, `deck.build`, `file.write`,
//     `message.send`, a message one session sends another, `session.create`, the prompt a role's
//     session starts with): required,
//     so a template without it does not load, except that a block or an entry (partKinds) that only
//     a node checks leaves `applies` out and shapes no action of its own; `paths`, the globs of the files a `file.write` template claims,
//     relative to the project root (`*` and `?` within a folder, `**` across folders), which goes only
//     with `actions: ["file.write"]` and which `file.write` needs; `new` (a code template's: `file` or
//     `folder`, it claims new files only, Template.ClaimsNow); `order`, the conditions `marker`, `marker_pattern` (a regular
//     expression a whole line matches) and `title`, and the filters `labels` (every one present) and
//     `base: integration` (a pull request into the integration branch); `fallback` (selection,
//     below);
//   - `extends`, another template whose fields, rules, actors and `applies` it inherits; `remove` names
//     inherited fields it drops, a field of the same name replaces the inherited one, and `order`
//     lists its final field order (every field once) where the inherited order does not fit;
//   - `keep_unknown` (default true): whether `render` keeps the sections the template does not declare;
//   - `rules`, each writing rule it uses marked `refuse`, `warn` or `"off"`; a rule it does not name is
//     off. A warn-only rule marked `refuse` does not load;
//   - `actors`, the names a step or a check may name (rule `actor`), and `example`, a `title` and
//     `fields` that pass the template, which the tests render and parse back;
//   - `scope` (optional): `after`, a marker line, `section`, the heading under it, and `level`, the
//     heading level of its fields. Only that section is read; the text above the marker is data, never
//     checked or read into a field, and kept as it is;
//   - `fields`, a list of the fields (below), in order;
//   - `message` (an interface's alone, below): the one line its document is, or a snippet's lines;
//   - `imported` (an imported note's alone): `sha256:<hex>` of what scripts/template_import.py wrote it
//     from, which its adapter reads to tell whether the source changed.
//
// **Overlays** (docs/templates.md "Template repositories"): `templates/<name>.overlay.md`, beside the
// template note it adds to in the same `templates/`, holds what agents need that the template does
// not: `load` and `catalog` merge it into its template, so every reader, `check` and
// `fill` among them, gets the template with its overlay, and a template that `extends` it inherits
// what it adds. Where an earlier layer of `catalog` holds the name, this layer's overlay of it adds
// nothing; an overlay with no template beside it does not load.
//
//   - Its front matter holds `extends: <name>`, its template's, and only overlayKeys: `says`, added
//     after the template's; `tags`, added to its tags; `rules`, each set; `fields`, a field it adds
//     (appended after the template's), or one of the template's named again with the keys it tightens;
//     `example`, its title and fields merged into the template's.
//   - Its body has sections as a skeleton has: one per field it adds, under that field's heading, and
//     one per field of the template it adds an instruction to, under the template's heading, its
//     instruction added after the field's `says`. An interface's overlay has an empty body; a field it
//     adds keeps its `says` in the front matter.
//   - It only adds or tightens (refused with every loosening named): it changes none of
//     the template's own keys, takes away no field, tag or rule, reorders no field and
//     makes no rule milder (`off` < `warn` < `refuse`). Of a field it may turn on tighterOn, turn off
//     tighterOff (`none_ok`), set or lower tighterLimits, narrow `choices` and add to `says`; any
//     other change, such as its kind or its heading, is refused.
//
// **The skeleton**, the note's body, is the empty document: one section per field that has one (not
// the title, not a label line), in the order `fields` lists them, each its heading at the template's
// level (`##`, or the scope's) and one comment alone, `<!-- <field>: <instruction> -->`. The section
// owns the field's `heading` and its `says`, the instruction, so the front matter repeats neither; a
// title or label field keeps its `says` in the front matter. An inherited field's section stays in
// the note it is declared in. Outside the sections the body holds nothing but blank lines; an
// adapter's body, and an interface's, is empty.
//
// **Code templates** (`kind: code`, codeKind, docs/templates.md "Code templates"): adapters whose body is
// the files they scaffold; the Go engine owns their body and `se template scaffold`
// (components/template/scaffold.go); this engine checks the files they claim and reads no body.
//
// **Interfaces** (`kind: interface`, docs/templates.md "Nesting"): a text code sends and reads, whose
// document is data. Its body is empty and its fields are the whole template: each field keeps its
// `says`, and its `heading` where its document has sections, in the front matter. A
// message interface declares `message`, the one line it is, its fields as `{<field>}`, each field
// once, each a `line` or a `choice` (scripts/interfaces.py owns the line's format); `parse` reads that
// line, `render` writes it unmarked, `draft` gives it with one instruction comment per field. An
// interface with fields has a generated file beside the code that uses it,
// `scripts/interfaces/<name>.json` (which scripts/interfaces.py describes):
// `interfaces.py write` writes them from the working tree's `templates/` and removes those no
// template makes, `--check` writes nothing and names each that differs
// (`interfaces_drift`), exit 1. An interface without fields is an adapter, as `merge-message` is.
//
// **Adapters.** A template without `fields` is an adapter: a text SE already writes and already
// checks elsewhere. It names that check, `checker: <module>:<function>` (its port in Go, Checkers,
// under the name of the Python function it was), and the engine calls it instead of field rules of its own; `adapter` says how:
//
//   - what the checker gets: the body, or `extract` (`"<module>:<function>"`, called with the body and
//     `extract_with`), or `json_after` (the data of the last fenced block after the last line that is
//     that marker), or `sections = true` (the body's headings and `pugh` fences as the obs nodes
//     deck.py reads); `drop` maps `"."` (the data itself) or a key (its list's items) to the keys the
//     writer adds beside what the checker reads, left out; `missing` (`refuse`, `warn` or `pass`)
//     where there is none;
//   - how it is called: the value first, or as `text_as`; the title as `title_as`; `with`, constant
//     keyword arguments, and `none`, the ones passed as None; `when` (`"<module>:<function>"`), only
//     where that holds for the value;
//   - what it answers (`result`): `problems` (a list of texts, each a refusal), `raises` (its error is
//     the refusal) or `truth` (false refuses with `refusal`);
//   - besides or instead: `title_rule`, a `"<module>:<NAME>"` pattern the title must match from its
//     start, and `lines`, each a `pattern` a whole line (with `first`, the first line)
//     must match, and what it `says`.
//
// The engine never adds its template marker to an adapter's body: `render` gives it back as it
// stands, and its findings name the field `body`.
//
// **Fields**, the items of `fields`: `name`, `kind`, `heading`, `required`, `none_ok` (the value "None"
// fills it), `says` (what belongs there, the fix's wording and the draft's comment), `exact_heading`
// (only `## <heading>`, at the template's level, counts) and `verbatim` (the text is kept and written
// back as it stands). Besides: `source: title` (the field is the issue's title, never in the body),
// `label` (a `<label>: <value>` line before the first section), `choices` (kind `choice`),
// `numbered`, `continue_numbers` and `markers` (kind `list`), `lang` (kind `code`), `node`, `entries`,
// `items`, `since`, `carried` and `fence` (Nesting, below), `before_delivery` (rule `after-merge`: no
// item is checked only after the merge, `after_merge`: none of afterMerge's words, as the worker
// checks every item before delivery and the integrator checks the merge itself), `checkable` (rule
// `checkable`: each of the field's texts is one checkable statement, `uncheckable`: one sentence, and none of vague's words
// outside code), `max_words`,
// `first_sentence_chars` (rule `first-sentence`: the most characters the field's first sentence
// should have, 0 for none), `actor`, `one_sentence`, `not_picked`, `shape`, a title's (rule
// `title-shape`), and `quote` (rule `quote`: the value quotes the raw input word for word).
//
// A field may name code as `"<module>:<NAME>"`, as an adapter's keys do (its port in Go,
// references.go); loading resolves it and refuses one that does not resolve, naming the template file and the key.
// `shape` is `words` (plain words: no path, branch name or number) or such a reference: a pattern
// the whole title matches, or a function of the title whose answer, where not empty, is the warning.
// An entry of `choices` may be such a reference too: it stands for the items of that list or the
// keys of that mapping.
//
// **Field kinds** and their values: `line` and `choice` a string, its first line; `text` a string;
// `rows` and `case` a snippet's (scripts/interfaces.py "A snippet");
// `list` a list of strings, its items without their numbers or bullets (with `markers`, a line that
// is one whole HTML comment is an item of its own, kept as it is); `object` a mapping of `Key: value`
// lines; `issue` a list of entries, one per line (`#12`, a link, `None`); `checklist` a list of
// `{"done": bool, "text": str}`; `code` the text of its first fenced block; `node` and `register`
// (Nesting) their text as it stands.
//
// **Nesting** (docs/templates.md "Nesting"): a field may be a node, a part of the document that
// another template checks, which the field pins at its version, `<template>@<version>` (nodePin):
//
//   - `node: <template>@<version>` (kind `node`): the field's text is one document of that template,
//     a block or a document. With `fence: <info word>` the node has no section: its text is the
//     document's first fence of that info word, wherever it sits, and its `says` stays in the front
//     matter; it must come after the sections of the fields listed before it and before those listed
//     after it. Without `fence` it is a section like any other.
//   - `entries: <template>@<version>` (kind `register`): the field's section is a register, each of its
//     headings at the shallowest level it holds an entry (`entries`), its text up to the next one a
//     document of that template, an entry. A register without an entry refuses.
//   - `items: <template>@<version>` (kind `list`, with `numbered`, `continue_numbers` and `markers` as
//     any list): each item of the list, but a kept marker, is one document of that entry template. Its
//     lines up to the first that starts with one of the template's labels are its title, joined, where
//     the template has a title field, and the rest its body; `parse` reads its further
//     lines without the indentation they share and `render` indents them under the
//     item's marker. `carried: [<field>, ...]` names the item's fields the document carries elsewhere,
//     so an item is not refused for lacking one (the work issue's Acceptance carries the acceptance of
//     each of its requirement items).
//   - `since: <version>`, beside any of the three: the field's nested parts are checked only in a
//     document that records that version of its own template or a later one, or none, so a
//     minor version that nests a part leaves the documents filed before it as they were read.
//
// A template manifest's node names its slot's template in its own front matter (Template manifests).
//
// `load` refuses a node that names no template, pins another version than the template's, names a
// template of another kind (an entry for a register or a list's items, a block for a fence, a block or
// a document for any other node; never a file's or a scoped template), carries a field its template
// lacks, or nests in a cycle; each node field then holds its template as `nested`. `check` checks each
// node by its template, by that template's rules, so a document passes only where every nested part
// passes, and gives each finding under the node's field, its fix led by its path from the document
// down to the part, `<document> > <section> > <part>: <fix>`: the part is the
// template's name for a node, `<template> '<heading>'` for a register's entry and `<template> <n>` for
// a list's nth item, and a part nested in a part extends the path, `<document> > <section> > <part> >
// <section> > <part>: <fix>`. A node records no provenance of its own: the document's template digest
// covers its nodes' (Writing).
//
// **Reading.** `parse` skips front matter and accepts a field's heading at `#` to `####`, in any case
// and with a trailing colon, and `_No response_` as empty, except where a field sets `exact_heading`.
// A heading that names no field is a section of its own, unless it is deeper than the section it sits
// in. Emptiness is judged without HTML comments.
//
// **Files.** For a `file.write` template the text is a file: its front matter and its page title, the
// first `#` line above the first field, are its head. `parse` never reads the page title as a field,
// even where its text is a field's heading; `render` keeps the head as it stands and writes neither
// marker, its fields as `## ` headings below the title. Into the front matter it writes the two
// lines a file records its template by: `derived_from: {template: <name>,
// version: "<version>"}`, as obs reads a filled document (obs spec/design_input/input-model.md,
// Templates), and `overlay: <digest>`, the marker's digest; each in its place where the front matter
// holds it, a missing one after the last of them (a new block where the file has none).
// `derived_from` is read on its line, a flow mapping, or as the mapping indented below it
// (`derived_from`), and where it is no mapping of a nonempty `template` and `version` it names none.
//
// **Template manifests** (docs/templates.md "Template manifests"): a template may also be obs's
// template manifest, `templates/<name>/manifest.md`, with its template nodes beside it in that
// folder, a second source form that `manifest_data` reads into the data a note gives, so loading,
// overlays, `fill`, `check` and the digest are one path for both forms:
//
//   - the manifest's front matter carries `obs.template`: `name`, the folder's, `version`, one to three
//     whole numbers joined by dots (manifestVersion, compared as a semantic version whose missing
//     numbers are 0, `version_parts`), and optionally `source`; obs's other keys, `title` among them,
//     are obs's;
//   - its table of contents, one `- [[<note>]]` or `- [[<note>|<title>]]` line per chapter (tocLine),
//     lists the nodes in order; its other lines are the template's `says`, else its `title`;
//   - a chapter whose front matter carries `obs.guidance` is a template node and becomes one `text`
//     field: named after its note (hyphens as `_`), its heading the chapter's title, else the note's
//     name, `required` where `gate` is `mandatory` (else `judgment`), and its `says` the guidance, in
//     turn `contents`, `Why: <motivation>`, `Form: <form>` and `Sources: <sources>`, which the fill
//     hands the agent; its body is its fill slot alone, a paragraph of `{{slot}}` (slot). Any other
//     chapter is an ordinary one, such as a note on how to use the template, and no field;
//   - a template node whose front matter carries `template: <name>@<version>` (nodePin) names the
//     template its slot is filled by, resolved as a note's `node:` is (Nesting): an entry template makes
//     the slot a numbered list of its items (`items:`), a block or a document one node of it;
//   - the template is a `document` shaping no action of its own (fill it by name), `reader: owner`, no
//     tags, the rule `required` refusing; its document is a file, written as a `file.write` template's
//     : the front matter and the `##` sections, no marker and none of the guidance;
//   - its overlay is `templates/<name>.overlay.md`, beside the folder, as a note's; its digest covers the
//     manifest's text and each template node's, a NUL byte between;
//   - `templates/<name>.md` beside `templates/<name>/manifest.md` does not load: one name, one template.
//
// **Writing.** `render` writes SE's fleet marker once, then the template marker,
// `<!-- se:template <repository>/<name> <version> <digest> -->` (with a scope, the template marker
// alone, after the scope's marker), then `## ` headings. The marker says what the engine knows:
// the repository `se` for SE's own templates, a template repository's component name for its
// templates and `project` for any other `templates/` or `--templates` folder, the
// template's `version`, and
// `sha256:<hex>` of the template's file text, then its overlay's where it has one, then those of
// the templates it `extends` with theirs, each ended by a NUL byte (`Template.marker_line`,
// `_digest`); a template with nodes takes `sha256:<hex>` of that digest and then its nodes' digests,
// each so ended. The one digest so stands for docs/templates.md "The document"'s overlay
// digest: it names the template and the overlay the fill applied. Selection reads the name alone. A section the template does not
// declare, and a field whose value did not change, are written back byte for byte in their place;
// a `verbatim` field is never reflowed.
//
// **Selection** (`select(templates, action, body, title, labels=, base=, integration=, repo=, home=,
// path=)`), in this order; for `file.write` the order below it:
//
//  1. Free where `repo` is given and is not in `home`, the repositories SE writes to (origin and
//     se.toml `[outside]`, `home_repositories`).
//  2. The allowed templates: those that name the action, whose `labels` the text carries and, with
//     `base: integration`, whose pull request goes into the integration branch.
//  3. A marker only narrows the choice within the allowed set: a body's own
//     template marker naming an allowed template wins. Such a line naming a template outside the
//     allowed set, or an adapter's marker of an adapter outside it, is a refused finding (rule
//     `template`), and selection goes on without it. SE's other markers (`se:fleet`, `se:handled` in a
//     comment, `se:open-points`, `se:refs-*`) name no template and select nothing on their own.
//  4. By `applies.order` (then name), the first allowed template with conditions that all hold
//     (`marker`, `marker_pattern`: the body has that line; `title`: the title matches).
//  5. The first allowed template without conditions, or with `fallback = true`.
//  6. None: free. For a pull request into the integration branch this tries `landing` and
//     `housekeeping` before `field-report`; an unmarked comment, and a pull request into any other
//     branch, are free.
//
// For a file, `path` (relative to the project root) selects:
//
//  1. The allowed templates: the `file.write` templates whose `paths` match it; none, and the file is free.
//  2. The front matter's `derived_from` naming an allowed template (by `<name>`, or `<repository>/<name>`)
//     chooses it, as a body's template marker does; one naming another template is a refused finding
//     (rule `template`).
//  3. By `applies.order` (then name), the first allowed template whose conditions all hold, matched
//     against every line, the front matter's too.
//  4. None: a refused finding, `<path>: no template takes this file; name its template in the front matter,
//     derived_from: {template: <name>, version: <version>}`, or, where every template that claims it is a
//     code template, one naming the scaffold: the file carries no template marker.
//
// **Severities.** `check` returns every finding at once, each with its field, rule, severity and fix.
// Refuse rules: `required` (missing, empty or placeholder, or the field's own `says` pasted back),
// `choice`, `not-picked` (no `Not picked:` line), `duplicate` (the same text in two fields) and
// `dangling` (an SE command that does not exist, as scripts/references.py finds it); a node's place and a register without entries always
// refuse (nodeRule, never a template's to set); an adapter refuses with `checker`, `line` and `title`.
// A `quote` field always refuses (quoteRule, never a template's to set) a value that quotes nothing
// and, given the raw input (`check(raw=)`, as `fill` gives it), a quote the raw input does not hold
// word for word. A quote is a span in `"..."` or `“...”` on one line, or a run of `>`
// lines; whitespace and line breaks aside, case counts.
// A field whose text still holds the fill slot `{{slot}}` outside code (a fence, a code span) always
// refuses (slotRule, never a template's to set, `holds_slot`), naming the section, as obs refuses a
// filled note that holds one.
// Warn-only rules, never refused: `words`, `first-sentence` (the first sentence, taken as a
// work issue's goal summary takes it, runs past `first_sentence_chars`: a work issue's Goal's
// becomes its landing title), `actor`, `one-sentence`, `bare-number`, `board` (Status, Labels,
// Priority, Assignee or Milestone lines), `terms` (`templates/terms.toml`), `unnamed-entry` (a blocker
// without a name) and `title-shape`.
//
// Each rule carries its reason, why it holds, stated once in reasons: a finding gives it beside its
// fix, and every refusal line ends with it, `(why: <reason>)`.
//
// **Corrections** (corrections, docs/templates.md "Fill"): before it checks, `fill` corrects what
// cannot change the document's meaning, and nothing else, so a trivial deviation costs no round:
//
// - `line-ending`: `
// ` and `
// ` become `
// `; `whitespace`: a line's trailing spaces and tabs,
//
//		and a text's leading and trailing blank lines, go, and around a line, a choice, an entry of a
//		list or an object's value all spaces;
//	  - `heading`: a section heading that names a field but for its case or level (or a trailing colon)
//	    becomes the field's heading at the template's level, an `exact_heading` field's among them;
//	  - `list-marker`: a `*` or `+` bullet becomes `-` (a thematic break `* * *` stays), a `1)` number
//	    `1.`; `quote-marker`: `>text` becomes `> text`;
//	  - `none` and `not-in-input`: a whole text that spells None (`none`, `NONE.`) or notInInput in
//	    another case or spacing becomes `None` or `Not in input`, its closing period or colon kept.
//
// Lines inside a fence are code and stay; so do a title, a `verbatim` field, a code field, a fence node
// and a snippet's rows and cases, and a text holding a comment keeps its spelling.
// A node's, a register's and a list's items' text is corrected as any text, so the corrections apply
// inside a nested part as at the top; a heading inside one is its parent's place, at its parent's
// level, and the `heading` correction leaves it as written.
// `correct` corrects field values; `correct_body` a whole document a fill takes instead of fields
// (`fill(body=)`, `fill --body-file`), its headings and each correctable section's lines, before
// `parse` reads it into the values `correct` then takes. Each change is a `Correction`: its field, its
// kinds, the text before and after. `fill` answers them beside the findings, and the document records
// the kinds made: a file in its front matter, `corrected: ["<kind>", ...]` after
// `overlay`, any other document in the line `<!-- se:corrected <kinds> -->` after its template marker;
// a fill that corrects nothing records none, and a refill drops an earlier record. `check` corrects
// nothing: it judges a text as written.
//
// **Not in input** (notInInput, docs/templates.md "Fill"): every field takes the value `Not in input`
// where the raw input does not answer it, whatever its kind and rules: the text
// alone, or a list of that one item, a checklist of that one entry, an object of that one key without
// a value; case and a closing period aside. `check` applies none of the field's rules to it, so a
// required field so filled passes and shows the gap; `parse` reads the section back as that text and
// `render` writes it so, and the schema's `enum` of a choice holds it beside the choices. The fix of a
// `required` refusal names it.
//
// **Version** (rule `version`, `provenance`): `check` reads a document against the version it records,
// its template marker's or, for a file, the front matter's `version:` where its `template:` names the
// template. New documents record their effective fields and rules as portable inputs; checks and
// rendering keep those inputs even when the template moves. Older documents use the recorded
// version from local template history where available. With no saved or historical inputs, the
// legacy minor/patch warning and major-version refusal still explain the mismatch.
// `se templates renew <template> --body-file <file>` explicitly adopts the newest inputs; reopening
// an issue does the same. Filing reads the recorded inputs.
//
// **Interface** for the pieces that build on it: the verbs (cli.go, `se template <verb>`, and the
// component's verbs on the bus), which read the catalog of the checkout `--root` names
// (docs/templates.md "Template repositories"): its own `templates/` at `origin/<integration branch>`
// through kern's git door where that ref holds a template note, else from the working tree (`--tree`
// reads the working tree, `--at` a commit), then each template repository its se.toml `[templates]
// repositories` lists, then SE's, the first holding a name winning, each template's marker naming its
// repository (`project`, the component's name, `se`), and a listed repository not placed at its pin
// refusing the whole catalog. In Go: Load and CatalogAt read a catalog; Parse gives a Document;
// Render and RenderFields write one; Check and CheckText give Findings; Select gives a Selection, its
// template (nil: free) and its findings, and Verdict both at once; Draft, Show, Stamp and Answers
// serve the verbs of those names.
//
// **Commands** (commandline.go, `se templates <command>`). `se templates check <template> (--body-file FILE | --fields FILE | --body TEXT |
// --fields-json TEXT) [--title TEXT] [--render] [--tree]` prints at most 10 lines of findings and
// exits 0 when nothing refuses, 1 when something does, 2 on a usage error.
//
//   - `--fields-json` takes the object `--fields` reads (or `draft --json`'s answer) as text; both take
//     an object field as a mapping or as the schema's list of `{"key", "value"}` pairs.
//
//   - `--render`: where nothing refuses, stdout is only the Markdown `render` writes, its markers
//     included, and the warnings go to stderr.
//
//   - Without `<template>`, `--action <action>` with `--repo`, `--labels` (comma-separated), `--base` and
//     `--title` checks against the template `select` picks; where it picks none it prints
//     `free: no template applies (<action>)` and exits 0 (with `--render`, that line on stderr and the
//     body as given on stdout). A template and `--action` together are a usage error.
//
//   - `--path FILE`, without `<template>`: the template that claims the file (`file.write`), whose text it
//     checks unless `--body`, `--body-file`, `--fields` or `--fields-json` gives one; on a file no
//     template claims it prints `free: no template claims <path>` and exits 0. `--root DIR` is the project
//     root the globs are relative to: by default the git checkout holding the path, else the working
//     directory.
//
// `se templates draft (<template> | --path FILE [--root DIR]) [--json]` prints the empty template. Its JSON holds `template`, `says`, `fields`
// (each field's empty value) and `field_says`, then `field_shape`, each field's `kind` and, where
// the field sets them, its `heading`, `required`, `none_ok`, `choices` (resolved), `max_words`,
// `first_sentence_chars`, `numbered`, `label` and `source`, and `schema`, a JSON Schema 2020-12 of the
// fields written with the keywords alone strict tool use on the Claude API accepts
// (`schema`). `se templates schema (<template> | --path FILE [--root DIR])` prints that schema
// alone, the generated one: no template writes its schema by hand. `se templates stale --path DIR`
// lists each file document under DIR, outside hidden folders, whose `derived_from` names a template at
// an older version than the template's now, `<file>: derived from <template> <version>; the template
// is at <version>`, and warns on stderr of one whose template does not resolve; a version that is
// none of its template's form cannot be ordered and counts as older where it differs. Exit
// 0. `se templates documents --path DIR [--input FILE|DIR]` checks each file document under DIR,
// outside hidden folders, against the template its `derived_from` names and, with `--input`, the raw
// input: a line per finding, `<file>: <finding>`; a line per section its material did
// not fill, `<file>: <heading>: not in input` or `: empty`; then `<n> documents: pass` or
// `refused`, naming the count of those sections. A document whose template does not resolve, and a
// folder that holds none, refuse; exit 1 where anything refuses, else 0
// (docs/templates.md "Filling templates from material"). `se templates list` names every template
// with its actions, then the paths it claims and, for an
// adapter, its checker; `list --owned` names each owned glob, `<glob>: <template>`
// (`owned`). Each command resolves its template names by `catalog` for the project
// `--root` names, else the checkout holding `--path`, else SE's own checkout. `--tree` reads
// the working tree's `templates/`; `--templates DIR`, on each of them, reads
// the templates and `terms.toml` from that folder instead, for that run alone (`load(folder=)`). None but
// `fill` and `interfaces` (Interfaces, above) writes a file; none calls GitHub or starts a model.
//
// `se templates fill (<template> | --path FILE) [--prompt TEXT | --prompt-file FILE] [--input FILE |
// --input-text TEXT] [--fields FILE | --fields-json TEXT | --body-file FILE] [--title TEXT] [--out FILE]
// [--root DIR]` is
// docs/templates.md "Fill": one command takes the template, the prompt, the raw input and the agent's
// fields.
//
//   - First it brings every imported template up to date (`refresh`, scripts/template_import.py): those
//     the project's own `templates/imports.yaml` and each template repository's declare, or the
//     `--templates` folder's alone, each name it wrote on stderr; then it loads, and the overlays apply.
//     A project whose own `templates/` imports reads that folder from the working tree, where the
//     import writes. An import that fails exits 2 and writes nothing.
//
//   - Without fields it answers the instructions first: the template, the prompt, its
//     `says`, the rules of honest fields (Honest, and one per `quote` field), the guidance its tags
//     resolve in `--root`'s trees (through `scripts/se_guidance.py`), then the empty draft
//     as Markdown and `draft --json`'s fields, field_says, field_shape and schema. Exit 0.
//
//   - With fields it needs the raw input, `--input` a file or a folder of material (`raw_input`: each
//     text file under it, outside hidden folders, after a line naming it), and checks the document the
//     fields render against the template and that input (`fill`: `check(raw=)`, so a `quote` field's quotes must be in it).
//     `--body-file` gives the whole document in place of the fields (Corrections, above).
//     A refusal prints every finding, at most 10 lines, then each correction, then `se templates fill:
//     nothing was written; fix every finding and fill again`, exit 1, and writes nothing; warnings and
//     corrections go to stderr.
//
//   - Where nothing refuses, a file template (`file.write`) writes the file `--path` names, which its
//     `paths` must claim; a file that exists keeps its head and its undeclared sections, its fields
//     the values alone. `--path` without a template selects as `check --path` does, so a new file
//     names its template. Another template's document goes to `--out`, else to stdout as it stands; a
//     template manifest's document that exists at `--out` keeps its head and its undeclared sections, as
//     a file's does.
//     A write prints `wrote <path>: <template> <version>`, exit 0.
//
//   - `--repo OWNER/REPO` (with `--number N`, a comment; with `--label`, the issue's labels) files the
//     document instead: the call goes whole to `se templates fill --filing`, the door's tool action, which
//     checks it as above and files it through kern's GitHub component, so the engine
//     itself calls no GitHub. Not with `--path` or `--out`. A message is not filed (kern's door has
//     no tool that sends one). A usage error exits 2 and writes nothing.
//
//   - What kern files of a fill is the filled template SE's template component makes.
//
// # SE's commands and the gate
//
// SE's side of templates: the engine with the checks SE's filing commands add, as the command
// component `templates` that kern's MCP door serves as its tool `templates` (docs/templating.md
// "Templates"; component_templates.go, the filing modes in commandline_filing.go), and the template
// gate SE's PreToolUse hook runs on a write through the GitHub tools or `gh` (gate.go, gate_files.go,
// commandlayer.go).
//
// Of the component's four commands `list`, `draft` and `check` only read, and `fill` files only
// through its requests to SE's template component and kern's GitHub component; none calls GitHub
// itself or starts a model. `gate` is the hook's and not the door's; it writes only its count of refusals and its log.
//
//   - `se templates list [--tree]` prints what `se templates list` prints: every template of SE's with its
//     actions and, for an adapter, its checker.
//
//   - `se templates draft --guidance <template> [--markdown] [--worktree DIR] [--session ID] [--page N] [--tree]`
//     prints the template's guidance first, then the JSON `se templates draft --json` prints:
//     `template`, `says`, `fields`, `field_says`, `field_shape` and `schema`; `--markdown` the Markdown
//     draft `se templates draft` prints. An unknown template is answered with the list of templates, exit code 2.
//
//   - *Guidance first* (docs/guidance.md "Delivery"): `draft` and `fill` without fields print
//     the notes `--worktree`'s guidance trees resolve for the template, as `se_guidance.py collect
//     --template` delivers them, once per session (`--session`) and in pages (`--page` without one);
//     the template comes on the last page, under the line `## The template <name>`.
//
//   - `se templates check --filing` takes what `se templates check` takes: a template, or `--action` with `--repo`,
//     `--labels` and `--base` to select one as a write would; the text as one of `--body`,
//     `--body-file`, `--fields` and `--fields-json`; `--title`; `--render`; `--tree`. Besides,
//     `--worktree` names the project whose local list of private terms is read (default: the
//     directory it runs in). It checks the text and the title as a filing command would file them
//     (enforcing, a fields object always rendered):
//
//   - the template's own check;
//
//   - the private terms of the public check's lists (components/public-check `PrivateFindings`):
//     a finding names the field and the list, never the term;
//
//   - the name rule (`work_tickets:name_refusal`, references.go), where the template's
//     title field takes `work_tickets:name_refusal` as its shape (`ticket`, `work`) and a title is
//     given; it replaces the template's own warning of that shape;
//
//   - for a template of an issue, the SE commands that do not exist, as scripts/references.py finds
//     them, where the template's own check named none.
//
//   - `se templates fill --filing <template> [--prompt TEXT] [--input FILE | --input-text TEXT] [--fields FILE |
//     --fields-json TEXT | --body-file FILE] [--title TEXT] [--worktree DIR] [--session ID] [--page N]
//     [--templates DIR] [--tree]`
//     is the tool's
//     action `fill` (docs/templates.md "Fill"), `se templates fill` with `check`'s findings:
//
//   - without fields it prints the guidance first (Guidance first, above), then on the last page
//     the fill's instructions as JSON, its `guidance` the notes' names and paths alone, exit 0;
//
//   - with fields it needs the raw input and answers as `check --render` answers, `refused: <n>
//     findings` or `passes` then the document: `check`'s findings for the title
//     and the rendered text, and the `quote` findings against the raw input; a
//     refusal's last line names `se templates fill --filing <template>`. `--body-file` gives the whole
//     document instead of the fields; every correction the fill
//     made follows the findings, on stderr where it passes (Corrections, above).
//
//   - With `--repo OWNER/REPO` it files what passed instead of printing it (`filing`,
//     `file_document`): an issue, `--label` its labels, or with `--number N` a comment on N, where
//     the template serves that action and is a whole document; or, with `--head H --base B`, a pull
//     request's description (`pr.create`), or with `--pull N` that of N (`pr.edit`), an adapter's
//     whole body among them (the field report). A pull request's fill asks the port `open-pulls`
//     (the GitHub component's `pull-list`) beside the fill and updates the one open from H into B
//     through `update-pull`, else the one `--pull N` names (a list read before N opened lacks it),
//     else opens it through `open-pull` (`pull-update`, `pull-create`); it
//     answers `opened <repo>#<n>: <url>` or `updated ...`. An issue's or a comment's fill asks the
//     request port `fill-template`, which `wiring.toml` binds to the template
//     component's verb `fill`, for the filled template, then the port `file-issue` or
//     `file-comment`, bound to the GitHub component's verbs `issue-create` and
//     `issue-comment`, with that filled template, never a body; the GitHub component writes what the
//     template component's `accept` answers of it (kern's components/github README "Writes: filled
//     templates only"). It answers `passes` and `filed <repo>#<n>: <url>` (`commented on ...`); a
//     refusal of either is answered like a finding. Run directly, without kern, it files nothing
//     and exits 2 naming kern; `main` routes it through kern as a streamed call, so its relay step
//     runs in the background.
//
//   - Without `--repo` it writes nothing: the agent writes the file or files the document it
//     answers. `se templates fill` writes a file template's file itself. `--templates` reads the
//     templates from that folder.
//
// **Its answer.** `check` exits 0 whatever it finds, and 2 on a usage error only, as kern's door
// answers any other exit code as `command-failed` with a remedy about usage. Its first line is the
// verdict, `passes` or `refused: <n> findings` (n the refused ones). A refusal goes on with every
// finding as the verb `report` writes it, at most RefusalLines lines, ending with the line that names
// `se templates draft <template>`. A pass goes on with its warnings, one a line, or with `--render` with
// the Markdown to file (the warnings then on stderr). Where no template applies to `--action`, it passes
// and says `free: no template applies (<action>)` (on stderr with `--render`, the text as given after).
//
// **The gate.** `se templates gate` reads one PreToolUse payload on stdin (Claude Code's, or
// Copilot's with `toolName` and `toolArgs`) and answers on stdout one JSON object or nothing; it
// exits 0. The session hook (`se session-hook`, components/hook) runs it only for a guarded call (docs/templating.md "Templates"), with
// `--no-python-downloads`, and the hook prints its answer as its whole stdout; where it answers
// nothing, kern's answer to the same call is the hook's stdout, a guard's deny among them. The file tools are
// judged by their own rules (The file tools, below). The command layer comes first: the session
// hook runs it for every call before anything else (CommandLayer, commandlayer.go), and the gate
// runs it again; what a door's block list refuses (scripts/version_control.py), and inline code
// using an `error` door's forbid list, is denied before any template is read, and this template
// layer judges only what it lets pass.
//
//   - The tool table (GateTools): the tool is the last part of the name, after `__` (Claude Code,
//     `mcp__<server>__<tool>`, a plugin's `mcp__plugin_<plugin>_<server>__<tool>`), else after `/`
//     (VS Code) or `-` (Copilot CLI); the server part, or the payload's `mcp_server.name` where it
//     carries one, holds `github`. Each tool maps to an action and to the arguments that hold its
//     body, title, labels and base; `issue_write` is `issue.create` with method `create` and
//     `issue.edit` otherwise, its `issue_number` the issue edited, `update_issue_comment`'s
//     `comment_id` the comment, `merge_pull_request` `pr.merge` with `commit_message` its body,
//     `commit_title` its title and `pullNumber` the pull request (Merges, below). A create without a
//     body passes, and an edit that changes none of body, title and labels; a merge never passes so.
//     The repository is `owner`/`repo`.
//   - The shell reader (ShellKeys to shell_writes): a call of any other tool whose input holds a
//     string `command`, `input` or `script` naming `gh` as a word followed by a space (ghWord, the
//     filter the session hook runs in-process) is split by the command layer's shell reader
//     (scripts/version_control.py, The shell reader): at `&&`, `||`, `;`, `|`, `&` and line breaks,
//     each part's assignments and prefixes `env`, `command`, `timeout` and `nohup` dropped; in a
//     `powershell` tool's command a backslash escapes nothing, so a Windows path is read whole.
//     Each part that is one of these writes is judged as the GitHub tools' call of its action:
//   - `gh issue` with `create`, `edit` or `comment` (`--edit-last`: `comment.edit`): `issue.create`,
//     `issue.edit`, `comment.create`; `gh pr` with `create`, `edit`, `comment`, `review` or `merge`:
//     `pr.create`, `pr.edit`, `comment.create`, `pr.merge` (ghWrites). Their parts: `--title`/`-t`
//     (`gh pr merge`'s `--subject`),
//     `--body`/`-b`, `--body-file`/`-F` (`-` reads the part's stdin: a heredoc, a here-string or
//     `< <file>`), `--label`/`-l` (repeated or comma-separated), `gh issue edit`'s `--add-label` and
//     `--remove-label`, `--base`/`-B`, `-R`/`--repo` or an issue's URL, the number at its end the
//     issue edited; without them the repository is the project's origin, and `gh pr create`'s base
//     is the integration branch, as gh takes the default branch.
//   - `gh api` on ghAPIPaths (`repos/<owner>/<repo>/issues`, `.../issues/<n>`,
//     `.../issues/<n>/comments`, `.../issues/comments/<id>`, `.../pulls`, `.../pulls/<n>`, `{owner}`
//     and `{repo}` as origin's) with POST or PATCH, by `-X`/`--method` or, without one, a field:
//     `-f`/`-F`/`--field`/`--raw-field` `title=`, `body=`, `labels[]=`, `base=`, `-F body=@<file>`
//     read from the file, `--input <file>` read as JSON; `issues/<n>` names the issue edited,
//     `issues/comments/<id>` the comment. `.../pulls/<n>/merge` with PUT is `pr.merge`, its
//     `commit_message` the body and `commit_title` the title. A GET, another endpoint (`issues/<n>/labels` among them),
//     `gh api graphql` and every other command pass.
//   - A body it cannot read (unreadSaid): from `$(...)`, backticks or a variable, a pipe into
//     `--body-file -`, an unquoted heredoc holding `$` or a backtick, a file that does not exist yet,
//     or one gh writes itself (ghOwnBody: `--fill`, `--fill-first`, `--fill-verbose`, `--template`,
//     `--editor`). It is judged as an empty body: where that selects a template, the write is denied
//     (with `warn`, told) naming the remedy, `--body-file <file>` (`-F body=@<file>` for `gh api`);
//     where none applies, as for an unmarked comment, it passes and logs one line. The reader
//     never runs the command or any part of it.
//   - A command it cannot split (an unclosed quote) passes and logs. The first deny among the
//     command's writes is the answer.
//   - Merges (mergeAction, `merging`): a merge into the integration branch is judged against the template
//     `merge-message`, with or without a message, so nothing lands there without stating its release
//     kind (the work model's "Release kind"). The pull request it merges is read as it stands
//     (`pull_document`: one REST read of `pulls/<n>`):
//     its base decides whether the template applies; where the call carries no message, its
//     description is judged as the message GitHub takes, and where it carries no title, its title with
//     ` (#<n>)`. A description's own template marker is then no finding. Where the pull request cannot
//     be read, the base is the integration branch and the call is judged as it is, a missing message
//     as an empty one, so it is refused, naming the `Release-kind:` line to add.
//   - Which se.toml decides: the project's (the checkout holding the payload's `cwd`) where its home
//     repositories hold the target, else that of the SE checkout the gate reads (`--se`) where its home holds it, else the write is free. Its `[templates] gate` (read at
//     `origin/<integration branch>`, as the verb `enforcement` reads it) is `off` (the default), `warn` or `refuse`;
//     `SE_TEMPLATES_GATE=off` in the environment turns it off for the machine whatever se.toml says, and
//     `--gate`, for tests only, sets it for the run. The templates are SE's.
//   - Which template (docs/templates.md "Which template a write is judged by"): a write's template is
//     the one its document names, never a guess from the call.
//   - An edit (documentEdits: `issue.edit`, `comment.edit`) is judged as the document it leaves
//     behind: the issue or comment as it stands (`current_document`: one REST read through gh), with the call's body, title and labels in its place and gh's
//     `--add-label` and `--remove-label` applied.
//   - Its template is the one the new body names (a template marker of a
//     template of the action, else a template's own marker), else the one the current document
//     names. Where the new body drops the current marker, or the labels left lack the template's,
//     each is a refused finding beside the template's own.
//   - Where neither names one and a template would take the document as new (selection's guess), the edit is refused, naming `work_tickets.py stamp` with that
//     template and the fill; it is judged against none. Where none would, as for an unmarked
//     comment, it is free.
//   - Where the document cannot be read (no number, gh fails), the new body's marker alone decides
//     and an edit without one passes; GateLog names why.
//   - A new document, and a pull request's edit, is selected from the call: selection with
//     the call's labels and base; where the call carries no labels or no base, the body's own
//     template marker picks among the action's templates without that filter, and an unmarked body
//     is selected as if the call had no labels.
//   - The check is `check`'s: the same `filed` and `findings`, the private terms read from the
//     project's local list.
//   - The private terms (gate_private.go, work issue public-writes-check-private-terms): every
//     GitHub write's title and body, a free one too, against the public check's lists. A term
//     refuses the write to a public repository (unless the switch is `warn`) and is a warning in a
//     private one's, each naming the target, its visibility (GitHub's answer, `public` where it
//     gives none), the field and the list, never the term; a project without a local list gets a
//     warning that the gate cannot check it. A template's findings are judged after them, and its
//     report names the target's visibility.
//   - The answers: with `refuse` and a refused finding, a `deny` whose reason is the verb `report`'s, its
//     tail naming the templates tool (`gate=True`); with `warn` and any finding, `additionalContext` with
//     the findings; else nothing. Never an `allow`, which would skip the person's prompt.
//   - The cap and the hold: each refusal is counted (the verb `refusals`)
//     (template, repository, action, the issue's number or the title) in the payload's `session_id`. From
//     `[templates] refusals` on, the refusal offers the hold; an issue write labelled `off-template` and not
//     `ready` then passes. A private term is never held; comments and pull requests have no hold.
//   - The failure rule: a payload it cannot read, or any error before it knows that the target is at
//     home and a template applies, passes and appends one line, the error and never the body, to
//     `<project>/.se/.runtime/templates-gate.log` (GateLog). An error after that denies with
//     gateFailed, naming the command to use instead and `SE_TEMPLATES_GATE=off`. A run past
//     GateSeconds from the gate's start passes and logs, so a stuck git, uv or disk never holds a
//     tool call for the host's own hook timeout.
//
// **The file tools.** A path a `file.write` template claims holds only a document of it
// (docs/templates.md "Fill"): the gate judges the file a file tool's call (FileTools,
// GitHubFileTools) leaves behind, never the edit text, and denies one that breaks its template.
// The session hook (components/hook) runs it for one only
// where SE's start (`gate --runtime <project>`, scripts/se_bootstrap.py) found a template that claims a
// path and left the line `claimed` in `<project>/.se/.runtime/templates-files` (FilesRuntime), then
// each glob the templates own, one a line, as `se templates list --owned` lists them: the hook starts the gate
// for Claude Code's file tools only where the path, relative to the project, matches one of them as a
// bash pattern, a superset of the engine's match (a `*` there also crosses folders), and the gate decides.
//
//   - Claude Code's `Write`, `Edit` and `MultiEdit`, by their whole name: the project is the checkout
//     holding `file_path`; a path outside it is free.
//   - The GitHub tools `push_files` (each of its `files`) and `create_or_update_file`: each path
//     relative to the target repository's root, where the target is at home as for a GitHub write
//     (Which se.toml decides).
//   - The file left behind: `Write`'s content; for `Edit` and `MultiEdit` the file as
//     it is with each `old_string` replaced in turn (every one where `replace_all`); for the GitHub
//     tools each file's content as committed. Where the tool itself would fail (an `old_string` the file
//     lacks, no file to edit) nothing is written and the call passes.
//   - The templates: those check-files reads (Claimed files). A path no template claims passes; a
//     claimed one is parsed as the template that claims it, as the fill parses it, and checked as
//     check-files checks it. A result that refuses nothing passes, warnings unsaid; one
//     that refuses is denied, naming every refused finding and the fill that writes the file,
//     `se templates fill <template> --path <file>`, whose call without fields answers the template's
//     instructions.
//     The fill writes the file itself, through no file tool, so the gate never sees it. Each refusal is counted
//     ; there is no hold for a file. `[templates] gate` does not change it; `SE_TEMPLATES_GATE=off`
//     turns it off as it turns the gate off.
//   - The failure rule and the bound are the gate's: an error before it knows that a template claims the
//     file passes and logs, one after it denies with gateFailed.
//   - For tests only, `--templates` and `--root` set the templates' folder and the project root for the
//     run; the hook never passes them.
//
// **The session gate.** A call of the host's tool that starts a session (SessionTools,
// `create_session` of any server) is judged by its `prompt`, as the catch-up
// skill's sessions start from one template per role (docs/templates.md, Map): the templates whose
// action is `session.create`, such as `worker-prompt`.
//
//   - A call without a prompt passes. A prompt whose first line no such template's `marker_pattern`
//     matches is denied, naming those templates and the fill, `work_tickets.py message write
//     <template> --fields-json '<fields>'` (promptFill), which refuses a missing field by its name.
//   - A prompt that starts as one but is not it as a whole (a line
//     missing, out of order or extra) is denied the same way; a line the starter adds goes in the
//     template's `notes` rows.
//   - Its repository field and the call's `source_url` name one repository:
//     a call without `source_url`, or with another repository, is denied, so no role's session starts
//     without its checkout.
//   - `[templates] gate` does not change it; `SE_TEMPLATES_GATE=off` turns it off as it turns the gate
//     off, and the failure rule and the bound are the gate's.
//
// **Claimed files.** `se templates check-files [PATH ...] [--changed REF] [--root DIR] [--templates DIR]`
// checks the files a `file.write` template claims by its `[applies] paths`, each as `se templates check
// --path` checks one. It is neither the door's nor the gate's: `work_tickets.py stop-check`, `push`
// and CI's `check` job run it (docs/templating.md "Templates").
//
//   - Which files: the PATHs given; or, with `--changed REF`, every file that differs between REF's
//     merge base with HEAD and the working tree (committed, staged or not) and every untracked file
//     git does not ignore, where a template claims its path. A deleted file is not checked; where no
//     template claims a path outside `.se/` (LocalState, SE's local state, which no project commits:
//     SE's own claim, a work issue's body file, is the gate's alone), it says so in one line and reads
//     no git. `--root` is the project root the templates' paths are relative to (default: the git checkout holding the
//     working directory).
//   - Which templates: `--templates DIR`'s; else the root's `templates/` (at `origin/<integration branch>` where
//     it holds them); where the root has none, SE's own.
//   - Its answer: per file that breaks its template, one line a refused finding, `<path> (<template>):
//     <field>: <fix>`, at most CheckFilesLines lines in all with a count of the rest, then the line
//     that names `se templates draft --path`; exit code 1. Where nothing is claimed or nothing refuses, one
//     line, exit code 0; a usage error, exit code 2. `changed_refusal` gives stop-check and push the
//     same lines.
//
// **The backstop.** `se templates backstop --event-name NAME --event FILE [--backstop off|on]
// [--worktree DIR]` reads one GitHub event, as `.github/workflows/templates.yml` hands it over from
// `$GITHUB_EVENT_PATH`, and prints one JSON plan, `{"repo", "number", "add_labels", "summary",
// "failed"}`; it never calls GitHub and exits 0, 2 on a usage error (docs/templating.md "Templates").
//
//   - What it checks (backstopEvents): `issues` opened (`issue.create`), edited, reopened or labeled
//     (`issue.edit`), for an issue whose body carries the fleet marker or whose labels hold `work`,
//     its labels from the event; `issue_comment` created or edited (`comment.create`,
//     `comment.edit`), for a comment whose body carries a template's marker (`<!-- se:review -->`, a
//     `<!-- se:template <repository>/<name> <version> <digest> -->` line), as selection reads it. Every other event, an outside
//     reporter's issue and an unmarked comment among them, gives an empty plan.
//   - The check is `check`'s for the event's repository, through the gate's selection:
//     the template, the private terms of `--worktree`'s local list (default: the directory it runs in;
//     a finding names the field and the list, never the term), the name rule and SE's commands.
//   - The plan: an issue whose text refuses and that lacks `off-template` gets `add_labels: ["off-template"]`;
//     its summary is `refusal`'s, at most RefusalLines lines, and the `unhold` line. A comment whose
//     text refuses gets none and `failed: true`, as `unhold` reads the issue's body, never its
//     comments. The plan never removes a label and never holds a comment to write.
//   - The switch: se.toml `[templates] backstop` of `--worktree`'s checkout, `off` (the default) or `on`,
//     another value a usage error naming the file; `--backstop`, for tests, sets it for the run.
package template
