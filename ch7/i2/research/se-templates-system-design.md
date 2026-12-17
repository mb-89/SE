# Build SE templates on CUE, borrow the rest

**Build SE templates as a small Go component on CUE v0.18.1, and take patterns, not platforms, from prior art.** In SE templates, everything is a template: a content schema plus a layout. An instance is the data that fills one template. An adapter turns an instance into an output, such as an HTML file, and can read edits back. No reviewed system refuses a wrong instance at write time. None lets an adapter declare what it covers and what it does instead. These two abilities define SE templates, so SE must build them. CUE, the schema language SE already uses, gives closed schemas, defaults, layers that tighten but never contradict, and errors that point at the data. Five parts are new: a write gate that checks every write, a layout vocabulary, an adapter host, an instance history and a reference generator. For text fields, the gate also blocks long sentences, banned words and wrong terms, and a separate review agent only advises. One Git repository is one module, and SE splits its parts by trust. Data loads from any known remote, and code only after the person trusts it. A company keeps one repository, mostly with its own new templates, widgets and styles. Each template starts from an HTML mock that the person approves, and that mock becomes its test. The first slice serves issue cards, package cards and a Pugh matrix as standalone HTML and Markdown. An application lifecycle management (ALM) tool is a first-class adapter case, but it comes later. SE templates are written new, and the old Markdown tool retires at the end of the iteration. The first step stands alone and can start now. It moves SE's CUE library from v0.15.4 to v0.18.1 and all of SE's CUE files to language v0.18.0.

## Define the terms and the eleven requirements first

This section defines every term and requirement before the rest of the report uses them. Later sections use only these meanings.

### Terms

| Term | Definition |
|---|---|
| CUE | A schema and data language with a Go API. Values combine by unification, which adds constraints and fails on any contradiction. |
| SE | The agent-driven systems-engineering tool, written in Go. Its message contracts are in CUE, and SE generates Go types from them. |
| Module | One Git repository that SE can load. A manifest lists its parts, and the module brings everything it needs. |
| Hub | SE's system that discovers and loads modules. The SE core names no module. |
| Remote | A place where modules or outputs live. Module remotes are Git organizations plus extra remotes listed in `se.yaml`. |
| Template | A content schema plus a layout. The schema states what data is allowed. The layout states order, grouping, and which widget, table or list shows each part. |
| Instance | The data that fills one template. It names its template and the template's version. |
| Home | The form that holds an instance as the source of truth: a Markdown file that Obsidian can open. |
| Widget | A template used inside another template, such as a Pugh matrix inside a document. Widgets and documents are the same concept. |
| Guidance | Method knowledge on how to fill a part. A template names only the kind of guidance; SE supplies the text by that name. |
| Ancestry | The chain of more general templates that a template specializes. An issue card's ancestry is card, then fragment. |
| Style token | A named design value, such as a colour or a font size, in the DTCG format. A token carries no meaning about content. |
| Style | A set of style tokens. It holds colours, fonts and spacing, and nothing else. |
| Adapter | Code that renders template, instance and style into an output (push), or reads an edited output back (pull). Its configured output places are also remotes. |
| Core component | Go code that extends SE itself, such as the SE templates component. |
| Data part | A template, widget or style in a module. SE only evaluates data parts; it never runs them. |
| Code part | An adapter or core component in a module. SE runs a code part only after the person trusts its module. |
| Trust | A person's approval of one module version, as with an install. It pins the version and the content hash. |
| se-std | The proposed name of SE's generic data module. It holds all generic templates, widgets and styles. |
| Company module | A company's own module in one repository. It adds new templates, widgets and styles, may tighten SE's, and may hold an ALM tool adapter. |
| Layer | One of three concerns. Content is the schema plus method knowledge. Structure is the layout. Presentation is the style plus the adapter's drawing. |
| Coverage | An adapter's declared list of templates that it renders natively, renders through a fallback, or cannot render. |
| Fallback | The simpler rendering an adapter uses for a template it does not cover: the nearest covered ancestor, or a plain field table. |
| Projection | Any output made from an instance. The instance stays the only source of truth. |
| Owned region | A part of a pushed output that belongs to one field. Pull accepts edits only inside owned regions. |
| Snapshot | One stored version of an instance, named by the hash of its canonical JSON. |
| Write gate | The single checkpoint that validates every write and refuses a wrong one with cause and remedy. |
| Structure checks | The write gate's checks on data: the CUE schema of the template and the link rules between instances. |
| Prose field | A field that holds Markdown sentences, such as a rationale. Its type is `#Prose`. |
| Open question | A typed value, `#Open`, that holds a question in place of a missing fact. Only a draft may contain one. |
| Writing-style profile | A CUE package with the sentence word limit, banned words with replacements, and a map of approved project terms. It is content, not presentation. |
| Prose stage | The write gate's checks on prose fields. Its deterministic rules come from the writing-style profile and block a wrong write. |
| Prose-review agent | SE's existing agent that reads prose after a write is accepted. Its findings advise and never block. |
| Authorship mark | A record per field of who wrote it (agent, person or mixed) and whether a person accepted it. |
| Layout vocabulary | The fixed set of semantic layout nodes, such as section, field, table and matrix, that layouts use and adapters render. |
| Template registry | The part that loads modules from remotes, reads their manifests, applies trust and resolves versions. |
| Adapter host | The part that selects an adapter for each instance part, applies fallbacks, and runs push and pull. |
| Instance history | The small Git-like record of every accepted write to an instance, kept as snapshots with parent links. |
| Reference generator | The part that turns template sources into one reference for people and agents. |
| HTML mock | A static HTML page that shows one filled template the way the person wants it to look. |
| Integrator | The developer or agent who turns an approved HTML mock into a template. |
| Golden test | A test that renders a template's example and compares the result with the approved HTML mock. |
| OBS | SE's current tool. It renders semantic Markdown with typed fenced blocks, such as a Pugh matrix in YAML, to standalone HTML. It retires at the end of the iteration. |
| ALM tool | An application lifecycle management tool. It holds typed work items with custom fields and links, plus live documents, behind a REST API. |
| A2UI | An open protocol in which an agent sends UI component trees to a renderer. This report uses it only as prior art for catalogs. |
| STE | ASD-STE100 Simplified Technical English, a controlled language for technical text. SE writes "in STE style" and claims no compliance. |
| Companion report | The second report of this research, "Agent spec writing and STE". It proposes the prose checks that this report adds to the write gate. |

### Requirements

| ID | Name | Definition |
|---|---|---|
| R1 | One concept | Everything is a template, from a whole document to a widget inside it. Rendering is always template plus instance plus style, through an adapter. |
| R2 | Modular | Templates, widgets, styles and adapters come in modules that SE discovers from remotes. A company module can add new ones, not only tighten SE's. |
| R3 | Coverage and fallback | Each adapter declares its direction (push, pull or both), its coverage and its fallback. No part of an instance disappears silently. |
| R4 | No wrong instance | The agent can never store a wrong instance. Each write is validated, and a wrong write is refused with cause and remedy. |
| R5 | One reference | One reference tells people and agents which templates exist and how to fill them. |
| R6 | Lossless round trip | No semantic information is lost on a round trip that starts and ends at the home. Home to any adapter and back, with no edits, gives exactly the same instance. |
| R7 | Documents first | SE templates produces documents. Interactive UIs are out of scope until there is a consumer for them. |
| R8 | Standalone HTML first | The first output is one HTML file. Own code is inline; third-party libraries load from public CDNs at pinned versions. |
| R9 | Styles without semantics | Styles hold values only. Meaning comes from templates, never from a style. |
| R10 | Versioned templates | Every template has a version, and every instance names the version it follows. |
| R11 | History | Each instance has a small Git-like history of its changes. |

R6 has two explicit limits. First, a round trip that starts in an adapter may lose presentation or detail. Examples are Word to home to Word, or HTML to Word to HTML. Second, a person may edit in a weaker adapter, such as Word, and pull back. An edit that the adapter cannot carry may then fail. That failure is acceptable, but SE must report or refuse it. SE must never lose or corrupt such an edit silently.

## No prior system meets R3 or R4, so SE must build them

The research scored about twenty public systems in five families. Headless content management systems (CMSs) store typed content and leave rendering to others. Docs-as-code tools build documents from text files in Git. The other families are engineering-document tools, form renderers and agent UI catalogs. **Each family solves a different part, and none solves the core.** The table merges two scoring passes. M means meets, P means partly, F means fails, and "?" means not verified.

| System (version) | R1 | R2 | R3 | R4 | R5 | R6 | R7 | R8 | R9 | R10 | R11 | Best part to borrow |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| DITA 1.3 (OASIS) | P | P | P | P | P | F | M | P | M | P | F | Specialize, constrain, fall back to an ancestor |
| ISO/IEC/IEEE 15289 | P | F | F | F | P | n/a | M | n/a | M | P | F | Seven generic document types as root templates |
| StrictDoc 0.33.1 | P | P | F | F | P | P | M | P | F | F | P | Markdown writer rules and stable node IDs |
| sphinx-needs 9.4.0 | P | P | F | F | P | F | M | P | P | F | F | Rules over links (local, outgoing, incoming) |
| Doorstop 3.2 | F | F | F | P | F | F | M | P | F | F | P | One file per item in Git |
| Markdoc | P | P | F | P | P | P | M | P | M | F | F | `check --json` for CI and agents |
| MyST (mystmd) | P | P | F | F | P | P | M | ? | M | F | F | Executable plugins in any language |
| Quarto | F | M | P | F | P | P | M | M | M | M | F | Versioned extension manifest, project-local copies |
| Pandoc 3.15 | F | P | P | F | P | P | M | M | P | F | F | Writer `Extensions` table, `custom-style` |
| Sanity | P | P | F | F | P | F | F | F | M | ? | ? | Plugins add types like built-in ones |
| Contentful | P | F | F | F | P | F | F | F | P | P | ? | Rich text as a semantic JSON tree |
| Payload 3.x | P | P | F | F | P | F | F | F | M | F | M | Draft and published states with versions |
| Obsidian Meta Bind | P | P | F | F | F | P | P | F | P | F | F | Widgets bound to note data |
| JSON Forms 3.9.0 | M | P | P | F | P | F | F | F | M | F | F | Schema plus UI schema, ranked renderers |
| RJSF 6.11.1 | M | P | P | F | P | F | F | F | M | F | F | Widget and template registries |
| DTCG 2025.10 + Style Dictionary 5.8.1 | n/a | P | P | P | M | P | n/a | M | M | P | n/a | Tokens hold values only |
| A2UI v1.0 | P | M | P | P | M | F | F | F | P | P | F | One catalog drives prompt and validation |

The DITA row rests on its constraint and generalization chapters ([DITA 1.3 constraints](https://docs.oasis-open.org/dita/dita/v1.3/errata02/os/complete/part3-all-inclusive/archSpec/base/constraints-overview.html); [DITA 1.3 generalization](https://docs.oasis-open.org/dita/dita/v1.3/os/part1-base/archSpec/base/generalization-overview.html)). Other rows rest on StrictDoc ([Markdown spec](https://strictdoc.readthedocs.io/en/latest/latest/spec/Markdown.md.html)), sphinx-needs ([schema docs](https://sphinx-needs.readthedocs.io/en/latest/schema/index.html)) and Markdoc ([validation](https://markdoc.dev/docs/validation)). Further sources are Quarto ([managing extensions](https://quarto.org/docs/extensions/managing.html)) and Pandoc ([manual](https://pandoc.org/MANUAL.html); [releases](https://github.com/jgm/pandoc/releases)). The last are JSON Forms ([custom renderers](https://jsonforms.io/docs/tutorial/custom-renderers/)), DTCG ([Format Module 2025.10](https://www.w3.org/community/reports/design-tokens/CG-FINAL-format-20251028/)) and A2UI ([catalogs](https://a2ui.org/concepts/catalogs/)). The scores are judgments derived from the cited facts, not vendor claims. The R6 column used a broader test: any round trip between Markdown, HTML and Word. Under this report's narrower R6, no score rises above P, because no system embeds the full instance in every output.

**R4 is the clearest gap.** Sanity says "schema validation rules only run in Sanity Studio", so API writes skip them ([Sanity validation](https://www.sanity.io/docs/studio/validation)). Contentful enforces required fields only at publish ([Contentful CMA change](https://www.contentful.com/developers/api-changes/enforcement-of-required-fields-in-cma/)). Payload skips required fields on drafts unless you opt in ([Payload drafts](https://payloadcms.com/docs/versions/drafts)). StrictDoc defers schema validation "to the build stage" ([StrictDoc Markdown spec](https://strictdoc.readthedocs.io/en/latest/latest/spec/Markdown.md.html)). The industry separates "storable" from "publishable". SE wants a stricter rule, so SE must own the only write path.

**R3 and R1 are new in this space.** Pandoc's custom writers declare an `Extensions` table of supported features ([Pandoc custom writers](https://pandoc.org/custom-writers.html)). DITA lets content fall back to "any ancestor type" through its `@class` ancestry ([DITA 1.3 generalization](https://docs.oasis-open.org/dita/dita/v1.3/os/part1-base/archSpec/base/generalization-overview.html)). Nobody combines the two into a coverage declaration with fallback. In the same way, CMS blocks and MyST directives are widgets inside documents. No system treats a whole document and a widget as one concept with its own layout.

**R6 needs one technique that prior art uses only in pieces.** Every pushed output must carry enough data to rebuild the instance exactly. Pandoc warns that conversions from richer formats "can be expected to be lossy" ([Pandoc manual](https://pandoc.org/MANUAL.html)). So Pandoc's reader cannot carry the instance. The working carriers exist separately: HTML data blocks, Word Custom XML parts and typed fenced blocks in Markdown. The research found no tool that uses them together for one typed instance.

## Adopt CUE and open standards, and build five parts

The decision follows from the scores. **Adopt a dependency only where it is a standard or already part of SE.** Copy patterns from the rest. Build the parts that nobody has.

| Element | Decision | Source or reason |
|---|---|---|
| CUE v0.18.1 (Go library) | Adopt as the schema language and validator | SE already uses CUE; unification refuses contradictions |
| DTCG 2025.10 token format | Adopt for style tokens | Stable Community Group format; values only |
| JSON Pointer and JSON Patch (RFC 6901, RFC 6902) | Adopt for paths and partial writes | Atomic patches with a `test` operation |
| HTML data block (`<script type="application/json">`) | Adopt to carry the instance in HTML | WHATWG data block; TiddlyWiki proves it |
| Pinned public CDN libraries, own code inline | Keep from OBS | Already agreed |
| Pandoc 3.15 | Adopt later, optional, for Word prose | Lossy reader; never carries the instance |
| DITA rules and ISO 15289 types | Copy as patterns | Safe specialization; standard root types |
| StrictDoc writer rules | Copy for the Markdown home | Fixed field order, explicit type, stable IDs |
| JSON Forms ranked testers | Copy for adapter selection | Most specific renderer wins |
| A2UI catalog, Agent Skills, llms.txt | Copy for the reference | One source, loaded in stages |
| Protected regions with hashes | Copy as owned regions | Detects edits outside owned regions |
| Write gate, layout vocabulary, adapter host, instance history, reference generator | Build | No prior art meets R3, R4 and R5 together |
| Headless CMS, MyST core, KCL, JSON Schema as master, Automerge | Do not adopt | Reasons below |

**CUE fits R2 and R4 better than any alternative.** Unification "is commutative, associative, and idempotent", and two different concrete values conflict instead of one overriding the other ([CUE spec](https://cuelang.org/docs/reference/spec/)). So a company module can add new templates freely, and can tighten SE's without contradicting them. No precedence rules are needed. Closed definitions reject unknown fields, `!` marks required fields, and `*` marks defaults ([CUE spec](https://cuelang.org/docs/reference/spec/)). The Go API returns each error with `Path()`, `Msg()` and `Position()` ([cue/errors](https://pkg.go.dev/cuelang.org/go/cue/errors)). Since v0.18.0, "missing required fields point at the data omitting them" ([v0.18.0 release](https://github.com/cue-lang/cue/releases/tag/v0.18.0)). KCL is the main rival, but its Go SDK wraps a native library ([kcl-go module](https://proxy.golang.org/kcl-lang.io/kcl-go/@v/v0.13.4.mod)). Its inheritance also lets a layer replace values.

**CUE has one design cost that tightening must absorb.** A layer cannot replace a value, and one critic says "it's not easy to compose your own specialisations with stock configurations" ([squaremo: Timoni talk](https://squaremo.dev/talks/timoni/)). The rule for base templates is simple. Never hard-code a value that a layer may change; make it a default (`*x | ...`).

**Do not adopt the other candidates as the core.** A headless CMS validates too late and owns no documents. MyST plugins can "add or overwrite" directives, so a later remote could silently redefine a widget ([mystmd plugins](https://mystmd.org/guide/plugins)). The MyST syntax tree "is in development" and may change without notice ([MyST spec](https://mystmd.org/spec)). JSON Schema cannot be the master, because CUE's export renders unsupported constraints "as permissively as possible" ([encoding/jsonschema v0.18.1](https://pkg.go.dev/cuelang.org/go/encoding/jsonschema)). Automerge gives good rich-text merges but adds a binary history and a runtime ([Automerge 3.0](https://automerge.org/blog/automerge-3/)). SE does not need real-time co-editing now.

## Keep the instance at home and treat every output as a projection

The architecture has one rule at its centre. **The instance in its Markdown home is the source of truth, and every other output is a projection of it.** Model-driven code generation proves this pattern, and its failure modes are known ([Aurora Catalyst preservation regions](https://avvale.github.io/aurora-catalyst-docs/en/concepts/frontend/preservation-regions/)). The diagram shows the parts and how they connect.

<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1000 650" width="100%" style="max-width:1000px;font-family:Helvetica,Arial,sans-serif" role="img" aria-label="SE templates system diagram">
<title>SE templates system diagram</title>
<defs>
<marker id="arr" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse"><path d="M0,0 L10,5 L0,10 z" fill="#4a4a4a"/></marker>
</defs>
<rect x="0" y="0" width="1000" height="650" fill="#fcfcfb"/>
<rect x="400" y="20" width="200" height="52" rx="8" fill="#ffffff" stroke="#8a8a8a"/>
<text x="500" y="42" text-anchor="middle" font-size="15" font-weight="bold" fill="#222">Agent</text>
<text x="500" y="61" text-anchor="middle" font-size="12" fill="#444">uses SE tools</text>
<rect x="760" y="20" width="200" height="52" rx="8" fill="#ffffff" stroke="#8a8a8a"/>
<text x="860" y="42" text-anchor="middle" font-size="15" font-weight="bold" fill="#222">Person</text>
<text x="860" y="61" text-anchor="middle" font-size="12" fill="#444">asks, reads, edits</text>
<line x1="758" y1="46" x2="604" y2="46" stroke="#4a4a4a" stroke-width="1.5" marker-end="url(#arr)"/>
<text x="681" y="39" text-anchor="middle" font-size="12" fill="#333">asks</text>
<rect x="300" y="112" width="400" height="68" rx="8" fill="#eaf2fb" stroke="#6f95c4"/>
<text x="500" y="139" text-anchor="middle" font-size="15" font-weight="bold" fill="#222">SE core and hub</text>
<text x="500" y="160" text-anchor="middle" font-size="12" fill="#444">contracts in CUE; generic adapters built in</text>
<line x1="500" y1="72" x2="500" y2="110" stroke="#4a4a4a" stroke-width="1.5" marker-end="url(#arr)"/>
<text x="510" y="96" font-size="12" fill="#333">calls SE tools</text>
<rect x="20" y="112" width="232" height="318" rx="10" fill="#fdf6e8" stroke="#c9a35f"/>
<text x="136" y="137" text-anchor="middle" font-size="15" font-weight="bold" fill="#222">Modules on remotes</text>
<text x="136" y="155" text-anchor="middle" font-size="12" fill="#444">one Git repository each</text>
<rect x="36" y="168" width="200" height="104" rx="6" fill="#ffffff" stroke="#c9a35f"/>
<text x="136" y="189" text-anchor="middle" font-size="13" font-weight="bold" fill="#222">se-std</text>
<text x="136" y="207" text-anchor="middle" font-size="11" fill="#444">in SE's own repository</text>
<text x="136" y="225" text-anchor="middle" font-size="11" fill="#444">generic templates,</text>
<text x="136" y="241" text-anchor="middle" font-size="11" fill="#444">widgets and styles</text>
<text x="136" y="261" text-anchor="middle" font-size="11" font-style="italic" fill="#7a5a1e">data only, loads freely</text>
<rect x="36" y="286" width="200" height="132" rx="6" fill="#ffffff" stroke="#c9a35f"/>
<text x="136" y="307" text-anchor="middle" font-size="13" font-weight="bold" fill="#222">Company module</text>
<text x="136" y="325" text-anchor="middle" font-size="11" fill="#444">the company's own repository</text>
<text x="136" y="343" text-anchor="middle" font-size="11" fill="#444">new templates, widgets, styles</text>
<text x="136" y="359" text-anchor="middle" font-size="11" fill="#444">and tightened se-std ones</text>
<text x="136" y="381" text-anchor="middle" font-size="11" fill="#444">optional ALM tool adapter</text>
<text x="136" y="401" text-anchor="middle" font-size="11" font-style="italic" fill="#7a5a1e">code loads only if trusted</text>
<line x1="252" y1="146" x2="298" y2="146" stroke="#4a4a4a" stroke-width="1.5" marker-end="url(#arr)"/>
<text x="275" y="139" text-anchor="middle" font-size="11" fill="#333">found</text>
<line x1="500" y1="180" x2="500" y2="220" stroke="#4a4a4a" stroke-width="1.5" marker-end="url(#arr)"/>
<text x="510" y="205" font-size="12" fill="#333">contract operations</text>
<rect x="300" y="222" width="400" height="236" rx="10" fill="#eef7ea" stroke="#7fa968"/>
<text x="500" y="245" text-anchor="middle" font-size="15" font-weight="bold" fill="#222">SE templates component</text>
<rect x="318" y="258" width="177" height="52" rx="6" fill="#ffffff" stroke="#7fa968"/>
<text x="406" y="280" text-anchor="middle" font-size="13" font-weight="bold" fill="#222">Template registry</text>
<text x="406" y="298" text-anchor="middle" font-size="11" fill="#444">loads modules, applies trust</text>
<line x1="252" y1="283" x2="316" y2="283" stroke="#4a4a4a" stroke-width="1.5" marker-end="url(#arr)"/>
<rect x="262" y="265" width="40" height="13" fill="#fcfcfb"/>
<text x="282" y="276" text-anchor="middle" font-size="11" fill="#333">loads</text>
<rect x="505" y="258" width="177" height="52" rx="6" fill="#ffffff" stroke="#7fa968"/>
<text x="593" y="280" text-anchor="middle" font-size="13" font-weight="bold" fill="#222">Reference generator</text>
<text x="593" y="298" text-anchor="middle" font-size="11" fill="#444">one reference, two readers</text>
<rect x="318" y="324" width="177" height="52" rx="6" fill="#ffffff" stroke="#7fa968"/>
<text x="406" y="346" text-anchor="middle" font-size="13" font-weight="bold" fill="#222">Write gate</text>
<text x="406" y="364" text-anchor="middle" font-size="11" fill="#444">structure and prose checks</text>
<rect x="505" y="324" width="177" height="52" rx="6" fill="#ffffff" stroke="#7fa968"/>
<text x="593" y="346" text-anchor="middle" font-size="13" font-weight="bold" fill="#222">Instance history</text>
<text x="593" y="364" text-anchor="middle" font-size="11" fill="#444">snapshots, diff, revert</text>
<rect x="318" y="390" width="177" height="52" rx="6" fill="#ffffff" stroke="#7fa968"/>
<text x="406" y="412" text-anchor="middle" font-size="13" font-weight="bold" fill="#222">Layout vocabulary</text>
<text x="406" y="430" text-anchor="middle" font-size="11" fill="#444">section, field, table, matrix</text>
<rect x="505" y="390" width="177" height="52" rx="6" fill="#ffffff" stroke="#7fa968"/>
<text x="593" y="412" text-anchor="middle" font-size="13" font-weight="bold" fill="#222">Adapter host</text>
<text x="593" y="430" text-anchor="middle" font-size="11" fill="#444">select, fall back, push, pull</text>
<rect x="740" y="258" width="220" height="118" rx="8" fill="#f3f3f3" stroke="#9a9a9a"/>
<text x="850" y="282" text-anchor="middle" font-size="14" font-weight="bold" fill="#222">Project in Git</text>
<text x="850" y="304" text-anchor="middle" font-size="12" fill="#444">Markdown home files</text>
<text x="850" y="322" text-anchor="middle" font-size="12" fill="#444">hold the instances</text>
<text x="850" y="346" text-anchor="middle" font-size="12" fill="#444">snapshots of each write</text>
<line x1="684" y1="350" x2="738" y2="350" stroke="#4a4a4a" stroke-width="1.5" marker-start="url(#arr)" marker-end="url(#arr)"/>
<text x="711" y="343" text-anchor="middle" font-size="11" fill="#333">reads, stores</text>
<line x1="593" y1="442" x2="593" y2="492" stroke="#4a4a4a" stroke-width="1.5"/>
<text x="603" y="474" font-size="12" fill="#333">push and pull</text>
<line x1="103" y1="492" x2="867" y2="492" stroke="#4a4a4a" stroke-width="1.5"/>
<rect x="25" y="530" width="200" height="62" rx="8" fill="#f5eefa" stroke="#a487c0"/>
<text x="125" y="556" text-anchor="middle" font-size="14" font-weight="bold" fill="#222">Standalone HTML</text>
<text x="125" y="576" text-anchor="middle" font-size="12" fill="#444">push only; built into SE</text>
<rect x="265" y="530" width="200" height="62" rx="8" fill="#f5eefa" stroke="#a487c0"/>
<text x="365" y="556" text-anchor="middle" font-size="14" font-weight="bold" fill="#222">Markdown, Obsidian</text>
<text x="365" y="576" text-anchor="middle" font-size="12" fill="#444">the home; built into SE</text>
<rect x="505" y="530" width="200" height="62" rx="8" fill="#f5eefa" stroke="#a487c0"/>
<text x="605" y="556" text-anchor="middle" font-size="14" font-weight="bold" fill="#222">Word (later)</text>
<text x="605" y="576" text-anchor="middle" font-size="12" fill="#444">built into SE</text>
<rect x="745" y="530" width="200" height="62" rx="8" fill="#f5eefa" stroke="#a487c0"/>
<text x="845" y="556" text-anchor="middle" font-size="14" font-weight="bold" fill="#222">ALM tool (later)</text>
<text x="845" y="576" text-anchor="middle" font-size="12" fill="#444">from a company module</text>
<line x1="103" y1="492" x2="103" y2="528" stroke="#4a4a4a" stroke-width="1.5" marker-end="url(#arr)"/>
<text x="97" y="515" text-anchor="end" font-size="11" fill="#333">push</text>
<line x1="343" y1="492" x2="343" y2="528" stroke="#4a4a4a" stroke-width="1.5" marker-end="url(#arr)"/>
<text x="337" y="515" text-anchor="end" font-size="11" fill="#333">push</text>
<line x1="387" y1="530" x2="387" y2="494" stroke="#4a4a4a" stroke-width="1.5" marker-end="url(#arr)"/>
<text x="393" y="515" font-size="11" fill="#333">pull</text>
<line x1="583" y1="492" x2="583" y2="528" stroke="#4a4a4a" stroke-width="1.5" marker-end="url(#arr)"/>
<text x="577" y="515" text-anchor="end" font-size="11" fill="#333">push</text>
<line x1="627" y1="530" x2="627" y2="494" stroke="#4a4a4a" stroke-width="1.5" marker-end="url(#arr)"/>
<text x="633" y="515" font-size="11" fill="#333">pull</text>
<line x1="823" y1="492" x2="823" y2="528" stroke="#4a4a4a" stroke-width="1.5" marker-end="url(#arr)"/>
<text x="817" y="515" text-anchor="end" font-size="11" fill="#333">push</text>
<line x1="867" y1="530" x2="867" y2="494" stroke="#4a4a4a" stroke-width="1.5" marker-end="url(#arr)"/>
<text x="873" y="515" font-size="11" fill="#333">pull</text>
<path d="M960,46 H984 V620 H125" fill="none" stroke="#8a8a8a" stroke-width="1.5" stroke-dasharray="5,4"/>
<line x1="125" y1="620" x2="125" y2="594" stroke="#8a8a8a" stroke-width="1.5" stroke-dasharray="5,4" marker-end="url(#arr)"/>
<line x1="365" y1="620" x2="365" y2="594" stroke="#8a8a8a" stroke-width="1.5" stroke-dasharray="5,4" marker-end="url(#arr)"/>
<line x1="605" y1="620" x2="605" y2="594" stroke="#8a8a8a" stroke-width="1.5" stroke-dasharray="5,4" marker-end="url(#arr)"/>
<line x1="845" y1="620" x2="845" y2="594" stroke="#8a8a8a" stroke-width="1.5" stroke-dasharray="5,4" marker-end="url(#arr)"/>
<text x="485" y="640" text-anchor="middle" font-size="12" fill="#333">the person reads and edits the outputs</text>
</svg>

The person asks the agent for work, and the agent calls SE's tools. SE's core and hub forward template operations to the SE templates component. The hub finds modules on remotes. The template registry loads their data parts, and loads code parts only from trusted modules. Every write passes the write gate, and the instance history records each accepted write as a snapshot. The adapter host pushes instances to outputs and pulls edits back. Each pull goes through the same write gate. The person reads and edits the outputs directly. The Markdown home is both an adapter output and the place the instance lives.

### One repository is one module, and trust splits data from code

**One Git repository is one SE module.** Its manifest lists what it contains: templates, widgets and styles, and optionally adapters and core components. SE does not split modules by part, so nobody needs five repositories for one purpose. SE splits by trust instead. Data parts load from any known remote, because SE only evaluates them. Code parts load only after the person trusts the module, as with an install. Quarto gives the reason: extensions "may execute code when documents are rendered" ([Quarto managing extensions](https://quarto.org/docs/extensions/managing.html)).

**SE's own repository holds the core, the generic adapters and one generic data module.** The generic adapters for HTML, Markdown and Word are code built into SE, so they need no separate trust. The data module holds all generic templates, widgets and styles. This report proposes the name **`se-std`**. The name says "the standard set that every SE project gets". It also follows Go's habit of calling the standard library `std`, which SE's Go developers already know.

**A company keeps one repository of its own.** It holds the company's templates, widgets and styles, and optionally its ALM tool adapter. The main case is new content. A company module adds completely new templates, widgets and styles under its own module path, so its names cannot clash with `se-std`. A new template may build on an `se-std` root type, or on none. Tightening an `se-std` template is the special case. The company template then unifies with the `se-std` template and adds stricter rules. CUE refuses any contradiction, so a tightened template still accepts only instances that the original also accepts.

### A template carries content, layout and guidance

Each template is one CUE package with three parts. The **content** part is a closed definition, such as `#Pugh`. The **layout** part is a tree, written as CUE data and checked against the `#Layout` schema in `se-std`. Layout nodes refer to content by JSON Pointer, as JSON Forms controls refer to data by `scope` ([JSON Forms UI schema](https://jsonforms.io/docs/uischema/)). The package also holds at least one valid example and a set of invalid examples with expected errors. Tests and the reference both use these examples.

Keep the layout in a parallel definition, not in field attributes. A company template can then reuse a content schema with a different layout. CUE attributes "do not influence the evaluation" and are readable from Go through `Value.Attribute(key)` ([CUE spec](https://cuelang.org/docs/reference/spec/); [cue v0.18.1](https://pkg.go.dev/cuelang.org/go/cue)). Use them only to name guidance kinds, as the next subsection explains.

Every template declares its ancestry in the module's `custom` field, which CUE reserves "for third-party tools" ([CUE modules reference](https://cuelang.org/docs/reference/modules/)). An issue card declares `se/card/issue`, then `se/card`, then `se/fragment`. Root document templates come from the seven generic types of ISO/IEC/IEEE 15289: description, plan, policy, procedure, report, request and specification ([IEC preview ed4.0](https://www.vde-verlag.de/iec-normen/preview-pdf/info_isoiecieee15289{ed4.0}en.pdf)). A specialization follows DITA: it may make optional parts required, but it "cannot make required elements optional" ([DITA 1.3 constraints](https://docs.oasis-open.org/dita/dita/v1.3/errata02/os/complete/part3-all-inclusive/archSpec/base/constraints-overview.html)).

`se-std` also holds the shared vocabulary. Its `structure` package defines the layout vocabulary: document, section, text, field, table, list, card, matrix and figure. Each node can be open or collapsed. Its `types` package defines shared field types such as ID, person, date, reference and Markdown text. Its `doc` package defines the 15289 roots. SE's own core names none of these, as the hub rule requires.

### Where 'how to fill' goes

**Templates do contain fill instructions, and the short ones live in CUE.** Per-field instructions are CUE doc comments directly above the field. CUE's JSON Schema export copies doc comments into `description` by default ([encoding/jsonschema](https://pkg.go.dev/cuelang.org/go/encoding/jsonschema)). Example values live in the template's example files. The research found no CUE export of examples. So the reference generator adds them to the `describe` output and the human page. It also adds them to the exported JSON Schema as `examples`.

**Longer method guidance stays in SE's guidance catalog.** The template names only the kind of guidance a field takes, with an attribute such as `@guide(kind=decision-question)`. SE resolves that kind by name when it builds the reference. So the template does not know which guidance exists. SE can add or change guidance without a new template version. If SE has no guidance for a kind, the reference says so and stays valid.

```cue
// The question this decision answers, as one sentence that ends in "?".
// Example: "Which bus protocol should the payload use?"
title!: string @guide(kind=decision-question)
```

### The write gate refuses wrong data with an actionable remedy

**Every write goes through one gate, whoever the writer is.** Writers are the agent, a person through a CLI, and adapters that pull edits back. A person who edits a Markdown home file directly in Obsidian also writes. SE treats each changed home file as a pull and sends it through the gate. If the gate refuses it, SE reports the errors and keeps the last valid snapshot as the truth.

The gate accepts a whole instance or a JSON Patch with a `test` operation on the base hash. RFC 6902 applies a patch all or nothing, so a refusal leaves the stored instance untouched ([RFC 6902](https://www.rfc-editor.org/rfc/rfc6902)). The gate then runs five steps in order. It unifies the candidate with the cached template value and calls `Validate`. It runs link rules across instances, such as "an issue refers to an existing package". This copies sphinx-needs, which validates a need's own fields, its outgoing links and its incoming links ([sphinx-needs schema](https://sphinx-needs.readthedocs.io/en/latest/schema/index.html)). These two steps are the structure checks. The third step is the prose stage, which runs on every prose field. Next the gate writes canonical JSON and computes its hash. Last, it appends a snapshot.

A refusal returns a list of errors. Each error holds a JSON Pointer path, the failed rule, the observed value, **the allowed values**, a minimal valid example and a one-line remedy. The allowed values matter most. A paired study tested feedback with location, observed value and admissible alternatives. Success rose from 14/50 to 36/50 for one model and from 8/50 to 29/50 for another ([arXiv 2607.14167](https://arxiv.org/abs/2607.14167)). Location and value alone stayed near the baseline. CUE gives the path and message; the gate must compute the allowed values from the schema at that path. The MCP specification puts such errors in the tool result with `isError: true`, so the model can "self-correct and retry" ([MCP 2025-11-25 Tools](https://modelcontextprotocol.io/specification/2025-11-25/server/tools)).

The gate must also handle two practical details. First, use lowercase machine IDs for enum values and match them case-insensitively. Claude's structured outputs do not guarantee enum capitalization ([Claude structured outputs](https://platform.claude.com/docs/en/build-with-claude/structured-outputs)). Second, decide what an incomplete instance is. **This report proposes two states.** A `draft` must be structurally valid: closed, correctly typed and free of unknown fields, but it may miss required values. A `complete` instance must also pass `Validate(cue.Concrete(true))` and all link rules ([CUE Go API how-to](https://cuelang.org/docs/howto/validate-json-using-go-api/)). It must also hold no open question. Neither state can hold a wrong value. When a required value is missing, the remedy says "write an open question", never "give a value". This follows the companion report. A KIT system drops validator feedback such as "a specific value is required", so the model does not invent one ([KIT publication](https://publikationen.bibliothek.kit.edu/1000194588/183886163)).

### The prose stage blocks on rules and leaves judgement to a separate reviewer

**The companion report extends the write gate to prose, and this design adopts that proposal.** Models break form rules and miss content errors. The best off-the-shelf model found a median 47% of expert-identified requirement issues ([arXiv 2609.03230](https://arxiv.org/abs/2609.03230)). So the gate keeps prose short, typed and checked by code. Templates split statements into typed slots where they can, and each prose field carries a word budget.

The prose stage splits Markdown into sentences and skips code. It applies five blocking rules from the writing-style profile: sentence length, banned words, project terms, open questions in a complete instance, and field word budgets. Likely passive voice and paragraphs over six sentences give warnings only. SE ports its existing sentence-length script into this Go stage, so the gate and the scripts count words the same way. A refusal adds the field path, the sentence index and the quoted sentence to the usual error. Its allowed values are the profile's replacements or the nearest approved terms.

The writing agent gets three attempts at one patch: the first write and two rewrites. Each rewrite fixes only the listed findings. After the third refusal the agent stops and reports the open findings to the person. Agents cannot suppress a blocking rule. Only a person can grant a waiver, through a CLI command that records the reason in the instance history.

The prose-review agent runs after an accepted write, outside the gate, so the gate stays fast and free of model calls. It must not be the writing agent. In one study, an accurate external critic lifted instruction accuracy from 60.1 to 80.4, while self-critique dropped it to 59.5 ([DeCRIM](https://arxiv.org/html/2410.06458v1)). The reviewer asks one narrow question per rule, quotes the sentence, names the rule and proposes a fix. Its findings are review notes in the instance history, and the writer gets one rewrite pass. Judge-human agreement was only 0.82 to 0.83, against 0.94 between people ([arXiv 2601.18554](https://arxiv.org/html/2601.18554v1)). So no judge rule blocks until it agrees with the person on a measured sample.

### Every field records who wrote it and who accepted it

Each field carries an authorship mark in the instance metadata, not inline in the prose. The mark holds the author kind, the model ID and session for agent writes, and a review state. The review state is `unreviewed` or `accepted`. Only a person can set `accepted`, through a CLI or editor action, never through an agent tool. An acceptance records the person and the hash of the accepted text. Any later change resets the state, and a person's edit to an agent field makes the author `mixed`.

A summary per document counts unreviewed agent fields, so a baseline step can refuse such documents. Every adapter manifest declares how the adapter shows the mark. The HTML adapter adds a visible label and a data attribute. The Markdown home keeps the record in the typed block or the front matter. An adapter that cannot carry the mark says so in its coverage report.

### History stays small, content-addressed and Git-friendly

Each accepted write creates a snapshot. A snapshot holds the hash of the canonical JSON, the parent hash, the template version and a time. It also records the actor (agent, person or adapter) and the cause (write, patch, pull or migrate). SE stores snapshots as files in the project, so the project's Git keeps them durable. The first slice offers log, show, diff and revert. Diff returns a JSON Patch between two snapshots, and revert creates a new snapshot.

Merges come later, but the data model must allow them from day one. Each push records its base snapshot. A later pull is a three-way merge at field level against that base, like Dolt's key-level JSON merge ([Dolt JSON merge](https://www.dolthub.com/blog/2024-01-16-announcing-json-merge/)). Dolt's own caveat shows that arrays without IDs merge badly ([Understanding JSON merging](https://dolthub.com/blog/2025-11-17-understanding-json-merging)). So **every repeating item in every template carries a stable ID**, and every projection emits it.

### Adapters declare direction, coverage and fallback in a manifest

An adapter is a code part with a CUE manifest. The manifest states the output kind, the direction, the supported token types and a coverage list. Each coverage entry pairs a template or ancestor pattern with one level: native, fallback or none. The adapter's output places, such as a folder or an Obsidian vault, are its remotes, configured in `se.yaml`.

Selection works like JSON Forms testers, where "the highest rank wins" and `NOT_APPLICABLE` is -1 ([JSON Forms custom renderers](https://jsonforms.io/docs/tutorial/custom-renderers/)). The adapter host picks the most specific native renderer. If none exists, it walks the template ancestry. If no ancestor matches, it uses the core field table, which every adapter must implement. So every instance always renders, and every render returns a **coverage report** that lists each fallback. A2UI does the opposite: with no matching catalog the agent "sends no UI" ([A2UI catalogs](https://a2ui.org/concepts/catalogs/)). SE templates should never fail that way.

The generic adapters are built into SE and run in-process in Go. A company adapter runs as a subprocess that exchanges JSON on standard input and output. MyST already loads "executable plugins" in any language ([mystmd plugins](https://mystmd.org/guide/plugins)). SE starts a company adapter only from a trusted module, at the trusted version and hash.

**Every pushed output carries the instance, so an unedited pull is an identity.** Each push records the base snapshot and a map from field path to owned region, with a hash of each region's pushed content. On pull, an unchanged region hash means no edit, and the field keeps its exact home value. A changed hash means the adapter parses the region into a proposed patch, which goes through the gate. A missing or duplicated region is a structural error. A change outside all regions is refused and reported. Acceleo does the same when it writes a `.lost` file rather than drop text ([Acceleo protected areas](https://mipalgu.github.io/swift-modelling/tutorials/swiftmodelling/mtl-07-protected-areas/index.html)).

The **Markdown home** has the OBS shape: front matter for the document header and one typed fenced block per widget instance, such as ` ```se:pugh `. It applies StrictDoc's writer rules: fixed field order, an explicit type on every node "so the type survives the next read", and generated IDs when missing ([StrictDoc Markdown spec](https://strictdoc.readthedocs.io/en/latest/latest/spec/Markdown.md.html)). An Obsidian plugin can render such fences through `registerMarkdownCodeBlockProcessor` ([Obsidian post processing](https://docs.obsidian.md/Plugins/Editor/Markdown+post+processing)). That API is read-only, so the plugin is optional convenience ([Obsidian forum](https://forum.obsidian.md/t/saving-changes-in-codeblock-post-processor/47393)). A Git merge driver can later merge home files field by field ([gitattributes](https://git-scm.com/docs/gitattributes)).

The **HTML adapter** embeds the instance as a non-executing data block, which is "not processed by the user agent" ([WHATWG HTML scripting](https://html.spec.whatwg.org/multipage/scripting.html)). It escapes `<!--`, `<script` and `</script` as the spec advises. A `<meta>` element carries the template ID and version, the instance ID and the base hash. An HTML pull reads only this block and never parses the visible page. In-page save stays out of scope. Only Chromium supports `showSaveFilePicker`, and Firefox and Safari oppose it ([caniuse](https://caniuse.com/mdn-api_window_showsavefilepicker)).

The **Word adapter** comes later. Its most robust design stores the instance in a Custom XML part and binds plain-text fields with `w:dataBinding`. Word then writes edits in bound controls back into that part ([MS Learn walkthrough](https://learn.microsoft.com/en-us/previous-versions/visualstudio/visual-studio-2012/bb398244(v=vs.110))). Rich-text binding works only for leaf nodes in Word 2013 and later ([Content controls in Word](https://learn.microsoft.com/office/client-developer/word/content-controls-in-word)). The research found no open-source Go library that documents binding end to end. An unedited pull still returns the embedded instance. An edit that Word cannot carry, such as a deleted control, is refused with a report.

### An ALM tool is a first-class adapter with field-level mapping

An ALM tool is a push and pull adapter like the others. It is a code part in the company module, so it needs trust. **No template may name an ALM product or its field names.** All mapping lives in the adapter's remote configuration, in the same way that style names live in adapters and not in templates. The typical target has typed work items with custom fields and links, plus live documents that embed work items. It exposes a REST API with an OpenAPI description.

The adapter maps a **widget template to a work-item type** and each content field to a work-item field. Scalar types map directly: enum to an enumeration field, date to a date field, ID to a text field. Markdown text maps to the tool's rich-text field through a declared converter. A reference field maps to a typed link with a role, such as "issue affects package". The adapter keeps a table from instance item ID to work-item ID, so every repeating item has a stable identity on both sides.

The adapter maps a **document template to a live document**. Layout sections become document headings. Each embedded widget instance becomes an embedded work item. Prose parts become document body text. Parts with no native counterpart use the fallback chain. A Pugh matrix, for example, has no work-item equivalent, so the adapter renders it as a read-only table in the document body.

The manifest declares the round trip per field, not per template. An unedited pull is always an identity. The adapter compares the tool's current revision with the revision it recorded at push. If nothing changed, it returns the base snapshot. Issue and package cards are native in both directions. Rich text that a person edits in the tool is accepted only within the converter's declared subset. The Pugh table is push-only, so a pull refuses edits inside it with a remedy: "edit the matrix in the home file". Fields that exist only in the ALM tool stay outside the instance. The adapter keeps them there and never writes them back.

The ALM tool is a concurrent writer, so pull always runs as a three-way merge against the base snapshot. An ALM-side value that breaks the template, such as a new enum value, goes through the gate and is refused with cause and remedy. CUE v0.18.0 adds an experimental whole-document OpenAPI 3.0 and 3.1 import, `ExtractV2` ([encoding/openapi v0.18.1](https://pkg.go.dev/cuelang.org/go/encoding/openapi)). The adapter can use it to type its API calls from the tool's own OpenAPI description. Treat that import as a convenience, because it is experimental.

### The agent reaches everything through a few generic SE contract operations

The templates component registers with SE and implements a small, fixed set of operations, defined as CUE contracts in SE. The set is: `list`, `describe`, `create`, `patch`, `get`, `history`, `render` and `pull`. **Do not create one tool per template.** Claude's strict mode allows at most 20 strict tools, 24 optional parameters and 16 union-typed parameters per request ([Claude structured outputs](https://platform.claude.com/docs/en/build-with-claude/structured-outputs)). A single large template could exhaust that budget alone. With a generic write operation, the gate carries the guarantee. MCP places it there too: servers "MUST validate all tool inputs" ([MCP Tools](https://modelcontextprotocol.io/specification/2025-11-25/server/tools)).

The reference follows progressive disclosure, like Agent Skills, where a short description loads first and the body loads on demand ([Agent Skills specification](https://agentskills.io/specification.md)). `list` returns one line per template: ID, version and "when to use", taken from the first doc-comment line. `describe` returns fields, types, allowed values, guidance filled by SE, a layout outline and one valid example. Anthropic reports that tool use examples raised accuracy on complex parameters from 72% to 90% ([Advanced tool use](https://www.anthropic.com/engineering/advanced-tool-use)). `describe` can also attach a JSON Schema from `jsonschema.Generate`, but only as a hint, because that export is experimental and permissive.

**The human reference is itself a document.** A `template-reference` template takes the same CUE source, and the HTML adapter renders it. A2UI uses this principle: "the same catalog that shapes the prompt is used to validate the messages" ([A2UI catalogs](https://a2ui.org/concepts/catalogs/)). Documentation and enforcement then cannot diverge.

### The template registry reuses the SE hub, with one gap to close

CUE's own module system stores modules in OCI registries, the registries that also hold container images. Its reference describes no loading straight from Git ([CUE modules reference](https://cuelang.org/docs/reference/modules/)). SE discovers modules from Git remotes. For the first slice, the SE hub fetches modules from Git as usual. The template registry then loads them through `load.Config.FS` or `Overlay`, which v0.17.0 added ([v0.17.0 release](https://github.com/cue-lang/cue/releases/tag/v0.17.0)). SE resolves versions from Git tags. If modules start to depend on each other in depth, publish them to an OCI registry per remote. Then map each remote prefix through `modconfig.Config.CUERegistry`, which routes a module prefix to a registry ([modconfig v0.18.1](https://pkg.go.dev/cuelang.org/go/mod/modconfig)).

## How a template is designed

**A template is not purely semantic.** It holds content and layout. The layout states the order of the parts and their grouping. It states which widget, table or list shows each part, and whether a part starts open or collapsed. Only style and drawing live outside the template. Style is the colours, fonts and spacing. Drawing is how an adapter paints a layout node in HTML, Word or the ALM tool. A person cannot judge a template from its schema alone, so the design starts from its look.

**The person describes or approves the look and content as an HTML mock.** The mock shows one filled template with realistic data. The person may sketch it, describe it in words, or approve a mock that the integrator drafts. Either way, the person approves the final mock before any CUE exists.

**The integrator derives three things from the approved mock.** The first is the CUE content schema: the fields, their types, which are required and their allowed values. The second is the layout: order, grouping, widget choice, tables, lists and open or collapsed parts. The third is the style tokens: colours, fonts and spacing that the mock uses. The integrator reuses `se-std` tokens where they match and adds new tokens to the style otherwise. The mock's data becomes the template's first valid example.

**The HTML adapter must reproduce the mock, and the mock becomes the golden test.** The test renders the first example with the template and its style. It then compares the result with the mock by structure and text. A failure also produces a screenshot diff for the person to review. A later change of look starts with a new approved mock. A layout change is a template change, so it gets a new template version. A change of colours, fonts or spacing changes only the style, so the template version stays.

## How SE templates meets each requirement

Each requirement below names its mechanism, the parts that carry it, what SE adopts or builds, and the test that verifies it.

### R1 One concept

**Mechanism.** A template holds a closed content definition and a layout tree. A widget is a template that another template's layout embeds by reference. An instance is plain data that names `template@version`. **Carried by** the template registry, the layout vocabulary and the adapter host. **Adopt or build.** SE adopts CUE for schemas and copies the schema-plus-UI-schema split from JSON Forms. SE builds the layout vocabulary. **Test.** Render a Pugh matrix alone and inside a document. The embedded output must equal the standalone output inside its section.

### R2 Modular

**Mechanism.** One Git repository is one module, and its manifest lists its templates, widgets, styles, adapters and core components. The hub finds modules on Git organizations and on `se.yaml` remotes. Data parts load from any known remote; code parts load only after trust. The main case is a company module that adds new templates, widgets and styles. The special case is a company template that unifies with an `se-std` template, so it can tighten but not contradict. **Carried by** the SE hub and the template registry. **Adopt or build.** SE adopts CUE modules and semantic versions, and copies Quarto's manifest fields. SE builds the registry and the trust step. **Test.** A company module in a second repository adds a new template with no `se-std` root, and it renders. A company template that tightens the issue card applies its tighter rule. One that contradicts the issue card fails to load with a conflict error. An adapter in an untrusted module does not load.

### R3 Coverage and fallback

**Mechanism.** Each adapter manifest declares direction and a coverage level per template or ancestor. The adapter host picks the most specific native renderer, then walks the ancestry, then uses the field table. Each render returns a coverage report. **Carried by** the adapter host and the adapters. **Adopt or build.** SE copies Pandoc's `Extensions` table, DITA's fallback to an ancestor and JSON Forms ranking. SE builds the manifest schema, the selection and the report. **Test.** Render a widget that an adapter does not know. A field table must appear, and the report must name the fallback. A pull through a push-only adapter must be refused.

### R4 No wrong instance

**Mechanism.** One write gate validates every write, from the agent, a person, an adapter pull or a direct edit of a home file. It applies JSON Patches all or nothing. The structure checks apply the CUE schema and the link rules. The prose stage then applies five blocking rules from the writing-style profile. Every refusal gives path, rule, observed value, allowed values, example and remedy. The agent gets three attempts, then reports to the person. After an accepted write, the prose-review agent adds advisory notes, and the authorship mark records who wrote and who accepted each field. **Carried by** the write gate, the instance history and the prose-review agent. **Adopt or build.** SE adopts CUE validation and RFC 6902. SE builds the gate, the prose stage, the computation of allowed values, the error format and the authorship mark. **Test.** Each template ships invalid examples with expected errors. Every one must be refused with the expected path and allowed values, and the stored hash must not change. The prose stage and SE's scripts must give the same counts on a corpus of SE reports. A person accepts a field, an agent edits it, and its state must return to `unreviewed`.

### R5 One reference

**Mechanism.** The reference generator reads the CUE source: doc comments, example files and `@guide` kinds. It produces the `list` index, the `describe` output and a human page rendered from a `template-reference` template. **Carried by** the reference generator and the SE contract operations. **Adopt or build.** SE copies progressive disclosure from Agent Skills and llms.txt, and A2UI's one-catalog principle. SE builds the generator. **Test.** Every schema field must appear in `describe` and on the human page. Every example in `describe` must pass the write gate, so the reference cannot drift.

### R6 Lossless round trip

**Mechanism.** The Markdown home holds the instance. Every other pushed output carries the full instance or its base snapshot: a data block in HTML, a Custom XML part in Word, and a recorded revision for the ALM tool. Owned regions with hashes make an unedited pull an identity. Edits that an adapter cannot carry are refused with a report, never dropped. **Carried by** the adapter host, each adapter, the write gate and the instance history. **Adopt or build.** SE adopts the HTML data block and, later, Word content controls. SE builds the region map, the pull parsers and the identity check. **Test.** Push every template example through every adapter and pull it back with no edits. The result must equal the home instance byte for byte. A second test edits one field and expects exactly one patch operation.

### R7 Documents first

**Mechanism.** The layout vocabulary describes documents only, and every adapter writes a document. **Carried by** the layout vocabulary and the adapters. **Adopt or build.** SE builds the vocabulary. **Test.** Every first-slice template must render to HTML and Markdown with no running server.

### R8 Standalone HTML first

**Mechanism.** The HTML adapter writes one file. Own code and CSS are inline, style tokens become inline CSS custom properties, third-party libraries load from pinned CDN versions, and a data block holds the instance. **Carried by** the HTML adapter. **Adopt or build.** SE adopts the WHATWG data block and keeps the OBS conventions for libraries and inline code. SE builds the adapter new. **Test.** Open the file from disk with no server. It must render, every external address must name a pinned version, and the data block must parse to the stored instance.

### R9 Styles without semantics

**Mechanism.** Styles hold DTCG tokens only: colours, fonts and spacing. Layout is not style; it belongs to the template. The map from template meaning to style name lives in each adapter, and templates contain no style. **Carried by** the styles and the adapters. **Adopt or build.** SE adopts DTCG 2025.10 and builds a small Go translator for colour, dimension, font and typography tokens. **Test.** A lint refuses any template that names a token and any token file with keys outside DTCG. A second test swaps the style and checks that the text content and layout of the output stay the same.

### R10 Versioned templates

**Mechanism.** Each module has semantic versions, and each instance pins `template@version` with its module's version. A minor version must accept every instance that the previous version accepted. A major version ships CUE migration files. **Carried by** the template registry and the write gate. **Adopt or build.** SE adopts CUE module versioning and builds the compatibility check and the migration runner. **Test.** In CI, validate every example and corpus instance of version N against the next minor version. All must pass.

### R11 History

**Mechanism.** Each accepted write creates a snapshot with parent hash, template version, actor, cause and time. SE offers log, show, diff and revert, and stores snapshots as project files in Git. **Carried by** the instance history. **Adopt or build.** SE adopts Git for durability and JSON Patch for diffs, and builds the snapshot store. **Test.** Create an instance, patch it three times and revert once. The log must show five snapshots with correct parents. The diff from first to last must turn the first into the last.

## The first slice renders three real widgets through two adapters

**The first slice proves the whole loop on documents SE already produces.** It contains three widget templates, one document template and one style in `se-std`. It also contains two adapters, the write gate, the instance history and the SE contract operations. Each template comes from an approved HTML mock. Word, the ALM tool, OCI registries and cross-adapter merges stay out.

The **issue card** and **package card** templates should import SE's existing CUE types for issues and packages, not redefine them. This keeps one source for SE's contracts and the document view. The research did not inspect SE's code, so the team must confirm which definitions exist. Each card adds only layout, guidance kinds and a link rule, such as "an issue's package reference resolves".

The **Pugh matrix** template shows what CUE adds over JSON Schema: cross-field references and computed totals. The sketch below uses v0.18 language features and is untested.

```cue
package pugh

import "list"

// A Pugh matrix compares options with a baseline, criterion by criterion.
#Pugh: {
	title!:    string @guide(kind=decision-question)
	criteria!: [...#Criterion] & list.MinItems(1)
	options!:  [...#Option] & list.MinItems(2)
	baseline!: or([for o in options {o.id}])
	scores!: [...{
		criterion!: or([for c in criteria {c.id}])
		option!:    or([for o in options {o.id}])
		score!:     -1 | 0 | 1
	}]
}

#Criterion: {
	id!:    =~"^[a-z][a-z0-9-]*$"
	name!:  string @guide(kind=criterion-definition)
	weight: *1 | 2 | 3 | 4 | 5
}

#Option: {
	id!:   =~"^[a-z][a-z0-9-]*$"
	name!: string @guide(kind=option-summary)
}
```

A wrong write shows the gate at work. Suppose the agent writes a score of 2. The gate refuses it with path `/scores/3/score`, observed value `2`, allowed values `-1, 0, 1` and a corrected example. Suppose it names a missing option. The gate then lists the valid option IDs. Weighted totals live in a hidden computed field, so the instance stores only inputs and never stale sums.

The **document template** is a thin "note": a header plus an ordered list of parts. Each part is either Markdown prose or a widget instance. This keeps the mix of prose and typed blocks that SE documents already use. The **style** holds DTCG tokens for colour, typography and spacing. The HTML adapter turns them into inline CSS custom properties. A small Go translator handles this subset, because Style Dictionary 5.8.1 is a JavaScript tool ([Style Dictionary releases](https://github.com/style-dictionary/style-dictionary/releases)).

The slice is done when five checks pass. First, every template passes its golden test against its approved HTML mock. Second, every template example survives home to HTML to home, and home to home, byte for byte. Third, a company module in a second repository adds a new template, and it renders. Fourth, an unknown widget renders through the field-table fallback and appears in the coverage report. Fifth, an agent session creates, patches, refuses and reverts a Pugh instance through SE's contracts alone.

## Move all CUE to v0.18 now, write templates new, retire OBS

**SE is closer to current CUE than it may seem.** SE's Go module already uses `cuelang.org/go` v0.15.4, and `se/cue.mod/module.cue` declares language v0.15.0. The v0.13.2 version applies only to the `cue` command-line tool. A document-check script calls that tool on old contract-research samples written in the old alias syntax. SE did not start on v0.18 because it did not exist: v0.18.0, a long-term support release, was tagged on 2026-11-20 ([Go proxy version list](https://proxy.golang.org/cuelang.org/go/@v/list)). The library is now three minor releases behind. Peer projects show both outcomes. Timoni v0.38.0 requires CUE v0.18.0, while KubeVela v1.12.0 still requires v0.14.1 ([Timoni](https://proxy.golang.org/github.com/stefanprodan/timoni/@latest); [KubeVela](https://proxy.golang.org/github.com/oam-dev/kubevela/@latest)).

**Step 1 is one independent change that can start now.** It does three things together. It bumps `cuelang.org/go` from v0.15.4 to v0.18.1. It raises the language version from v0.15.0 to v0.18.0 with `cue mod upgrade` or `cue fix --exp=explicitopen,aliasv2` ([v0.18.0 release](https://github.com/cue-lang/cue/releases/tag/v0.18.0)). It moves the check script's `cue` tool from v0.13.2 to v0.18.1 and upgrades the old samples with the same fix.

The Go API breaks come from v0.16 and v0.17 only. v0.16.0 removed `ast.Node.Comments`, `AddComment`, `parser.FromVersion` and `cue.Instance.Eval` ([v0.16.0 release](https://github.com/cue-lang/cue/releases/tag/v0.16.0)). v0.17.0 removed the `cue.Instance` methods `Lookup`, `LookupDef`, `LookupField` and `Fill`, and `ast.File.Imports` ([v0.17.0 release](https://github.com/cue-lang/cue/releases/tag/v0.17.0)). It also requires `modconfig.Registry` implementations to report default major versions. The language changes come from v0.18.0. Old prefix aliases are rejected, embedding closes a struct, arithmetic is exact, and `[string]?:` is a parser error.

After the change, regenerate the Go types from CUE and diff them. Re-run every contract test and the document check. Tighter closedness and newly enforced bounds can reject data that v0.15 accepted. Treat the step as one-way, because "Files at v0.18.0 cannot revert". If a historical sample must stay unchanged, keep it in its own module that declares the old language version. Since v0.18.0, CUE parses each module "at the language version it declares" ([v0.18.0 release](https://github.com/cue-lang/cue/releases/tag/v0.18.0)). The gains include typechecker caching with up to 80% speedups in v0.16.0 and officially supported concurrent use of `cue.Value` in v0.17.0 ([v0.16.0 release](https://github.com/cue-lang/cue/releases/tag/v0.16.0); [v0.17.0 release](https://github.com/cue-lang/cue/releases/tag/v0.17.0)).

**Step 2 writes every template at language v0.18.0 from the start.** Use postfix aliases, `self`, and the postfix `...` where a layer must stay open. Strict embedding now "closes the enclosing struct to the embedded value's fields" ([v0.18.0 release](https://github.com/cue-lang/cue/releases/tag/v0.18.0)). That matters, because templates compose by embedding.

**Step 3 retires OBS, with no migration.** SE templates are written new from approved HTML mocks. OBS stays as it is and keeps working until the end of the iteration. Then SE removes OBS and its scripts. SE builds no converter for old OBS documents. An `obs:` fence alias is worth keeping only where it costs nothing. That is the case when a new template accepts the old YAML unchanged, because the alias is then one entry in a lookup table. Where the shapes differ, SE drops the alias.

## Risks and open questions, each with a next step

| Risk or open question | Why it matters | Proposed next step |
|---|---|---|
| Step 1 rejects data that v0.15 accepted | Tighter closedness and new bounds apply at v0.18 | Run step 1 on a branch; pass all contract tests and the document check before merge |
| Template authors find CUE hard | Commenters flag CUE usability and unfamiliar syntax ([Show HN: Holos](https://news.ycombinator.com/item?id=42366665)) | Time the three slice templates; ship a lint command and document `cue lsp` |
| Git remotes versus OCI registries | CUE resolves dependencies only through OCI | Spike: load one template from Git through `load.Config.FS`; revisit OCI at the first deep dependency |
| Attribute merging is unverified | The spec says only that attributes "accumulate" | Test two layers with different `@guide` values; lint refuses conflicts |
| Draft versus complete states | R4 could also mean "no incomplete instance" | Ask the owner to confirm the two-state rule |
| Is a style error a wrong instance? | R4 speaks of data; the prose stage blocks text | Ask the owner; this report proposes yes for the five blocking rules only |
| Prose rules block real work | False positives stop agents and people | Keep five blocking rules; record person waivers and review them |
| Reviewer noise and over-editing | Weak critics made 30.6% of texts worse ([DeCRIM](https://arxiv.org/html/2410.06458v1)) | Advisory only, one rewrite pass; measure agreement with the person |
| Direct edits of home files | A person can save a wrong home file in Obsidian | Run the gate on every changed home file; add a Git pre-commit check |
| JSON Schema export is experimental | Output changed in v0.17 and v0.18 | Use it only as a hint; snapshot-test it; never validate with it |
| Gate speed per write is unmeasured | Published figures cover large projects only | Benchmark the Pugh gate in the slice and set a budget |
| CDN libraries break offline viewing | R8 asks for standalone HTML | Decide; option: inline pinned libraries, as Pandoc `--embed-resources` does |
| Word edits are fragile | Users delete or copy controls; no Go library documents binding | Spike content controls with Custom XML in slice 3; refuse and report edits Word cannot carry |
| ALM fields are configured per project | The mapping can drift from the tool's schema | Validate the mapping against the live OpenAPI description on every push |
| ALM tool is a concurrent writer | Edits on both sides collide | Record the tool's revision with each push; merge three-way at field level |
| Template majors need instance migration | Cambria lenses are "not yet ready for production use" ([Cambria](https://inkandswitch.com/cambria)) | Write CUE migration files per major; test them on the corpus |
| Minor versions might break old instances | R10 needs safe upgrades | In CI, check that the new version accepts all examples and corpus instances |
| Company modules hold code | Quarto warns extensions "may execute code" | Load code parts only after trust, pinned by version and hash; never run data parts |
| The name `se-std` is a proposal | Names are hard to change once modules refer to them | Confirm the name with the owner before the first company module |
| Output drifts from the approved mock | The person judges a template by its look | Run every golden test in CI; show a screenshot diff to the person on each failure |
| ISO 15289 content lists are paywalled | Root templates need required content | Use only the seven type names until a copy is bought |

## Conclusion

The research changes the question. It is not "which system should SE adopt", because **no system owns the write path, coverage or the instance across formats**. Those three are SE's actual product. Everything around them is a known pattern or an open standard. CUE turns the hardest-sounding rule, "a layer may tighten but never contradict", into ordinary unification. The new engineering is a gate that explains its refusals, and adapters that admit what they cannot do.

The precise R6 makes the design simpler, not harder. Because the home holds the truth, every other output only has to carry the instance back unchanged. Edits in weaker outputs may fail, as long as they fail loudly. The ALM case tests this best. A live document with embedded work items has the same shape as an SE document with embedded widgets. If a manifest can state per field what survives a pull, it can describe any target, including Word and the ALM tool.

## Implementation order

The table gives the shape and order of the work, from first to last. Each step depends only on earlier steps. Steps 2 to 7 together deliver the first slice described earlier. The ALM tool adapter comes last.

| Step | Delivers | Depends on | Serves | Done when |
|---|---|---|---|---|
| 1 | SE's CUE on v0.18: library v0.18.1, language v0.18.0, the check script's tool and the old samples | None; it is its own change | Base for R2, R4, R10 | All contract tests and the document check pass on v0.18.1 |
| 2 | Smallest end-to-end loop: approved Pugh mock, Pugh template, local `se-std` vocabulary, structure checks, Markdown home, HTML push, snapshots, `create`, `patch`, `get`, `render` | 1 | R1, R4, R6, R8, R11 | The Pugh passes its golden test. An agent gets a refusal with allowed values and fixes it. Home to HTML to home gives the same instance. |
| 3 | Adapter host: manifests, coverage levels, ancestry fallback, field table, coverage report | 2 | R3 | An unknown widget renders as a field table, and the report names the fallback |
| 4 | Modules on remotes: manifests, `se-std`, a company module in its own repository, trust for code parts, pinned `template@version`, minor-version check in CI | 2 | R2, R10 | A new company template renders, a tightening one applies, a contradicting one fails, and untrusted code does not load |
| 5 | Issue card, package card and note document from approved mocks, the generic style, and link rules | 3, 4 | R1, R4, R7, R9 | Link rules refuse a dangling reference. Swapping the style keeps the output text and layout the same. |
| 6 | Reference generator: `list`, `describe`, human page, guidance filled by kind | 5 | R5 | Every field appears in `describe` and on the page, and every shown example passes the gate |
| 7 | Prose stage, writing-style profile, open questions, three attempts, authorship marks, advisory review | 3, 5 | R4, R5 | Counts match SE's scripts, an agent passes within three attempts, and both adapters show the mark |
| 8 | Full history: `history`, diff, revert, three-way merge of pulls with stable item IDs | 2, 3 | R11, R6 | The five-snapshot test passes, and two non-overlapping pulls merge without conflict |
| 9 | Retire OBS: stop new use, keep a free `obs:` alias only where shapes match, remove OBS at the end of the iteration | 5, 6 | R7, R8 | No SE document, script or check calls OBS, and its code is gone |
| 10 | Word adapter: Custom XML part, bound controls, refusal of edits Word cannot carry | 3, 7, 8 | R3, R6, R9 | Every example passes home to Word to home unchanged, and a deleted control is refused with a report |
| 11 | ALM tool adapter in a company module: work-item and live-document mapping, revision tracking, field-level merge | 4, 7, 8 | R2, R3, R6 | Every example passes home to ALM tool to home unchanged, and the mapping matches the live OpenAPI description |

