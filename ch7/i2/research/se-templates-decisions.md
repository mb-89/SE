# SE templates: design system decisions

**Bottom line.** SE gets one template system for all its documents, called **SE templates**. A template holds content and layout. An instance holds data. An adapter draws template plus instance plus style into a target such as HTML or Word. CUE is the source language. Every write by an agent passes a write gate, so no wrong instance is ever stored. Templates are designed from HTML mocks that the person approves. UIs are out of scope until something needs them.

This file collects every decision the person made on the design system. Read it first. Then read the two reports in `reports/`. The other folders hold the evidence.

## Contents of this archive

| Path | What it is |
|---|---|
| `README.md` | This file: decisions, terms, requirements, open points, next steps. |
| `se-templates-system-design.md` (in this folder) | Main report: prior art, architecture, how each requirement is met, diagram, implementation order. |
| `agent-spec-writing-and-ste.md` (in this folder) | Companion report: how others let agents write specifications, ASD-STE100 for agents, the prose write gate. |
| `research-notes/` | The researchers' notes behind both reports, with sources. |
| `drafts/pugh-ways.html` | Early draft: one Pugh matrix drawn four ways, with the offline error for blocked CDNs. |
| `drafts/libs.html` | Early draft: widget libraries side by side (native, Web Awesome, MUI, JSON Forms), with a renderer choice per field. |
| `drafts/design-structure.html` | Early draft: the first structure diagram and the research questions. Superseded by the main report's diagram. |

The drafts show how the thinking moved. Where a draft and this file differ, this file wins.

## Terms

Each term is defined before other terms use it.

| Term | Meaning |
|---|---|
| Instance | The data of one document or one widget, for example one Pugh matrix with its options and scores. |
| Template | The definition of a kind of document or widget. It holds the content schema and the layout. |
| Content schema | What an instance must contain: fields, types, rules, defaults, and short "how to fill" text. Written in CUE. |
| Layout | How the content is arranged: order, grouping, which widget, table or list, open or collapsed. Part of the template. |
| Widget | A small template that other templates use by name, for example the Pugh matrix. |
| Style | Colours, fonts and spacing, as design tokens. Style carries no meaning. It is not part of a template. |
| Adapter | Code that pushes instances to one kind of target, pulls them back, or both. Examples: standalone HTML, Markdown/Obsidian, Word, an ALM tool. |
| Remote | One configured place that an adapter writes to or reads from, for example one Obsidian vault or one HTML file. |
| Home | The instance's source of truth: its Markdown form, which Obsidian also opens. |
| Module | One Git repository with a manifest. It can hold templates, widgets and styles (data), and adapters and core components (code). |
| se-std | The generic data module inside SE's own repository: every generic template, widget and style. Name is a proposal. |
| Company module | A company's own repository: its templates, widgets and styles, and optionally its ALM tool adapter. |
| Write gate | The only way to change an instance. It checks every write and refuses a wrong one with path, rule, observed value, allowed values and remedy. |
| HTML mock | A page that shows how a template must look, with example data. The person approves it. It becomes the template's golden test. |

## Decisions of the person

### Scope and names

1. The system is called **SE templates**, not "SE design". A template carries method knowledge, not only design.
2. Documents first. **UIs are struck** until there is a consumer. If UIs come later, they take widgets from SE templates. A2UI is the candidate then.
3. **No OBS migration.** SE templates are written new. OBS stays as it is until it is removed at the end of the iteration (card CLN1.1).
4. Fenced blocks use a namespace with a colon, for example `obs:pugh` or `se:pugh`. This rule came from the OBS discussion and still holds.
5. Never name an ALM product in a design input. Describe it as "an ALM tool".

### Concept

6. Everything is a template. A widget is also a template. A specification template and a Pugh template are the same kind of thing.
7. Rendering is template plus instance plus style, through an adapter.
8. A template is **not purely semantic**. It holds content and layout. Only style and drawing live outside it.
9. Templates, widgets, styles and adapters are all modular.
10. A table cell can show a nested widget collapsed, and expand it to the widget's form. A table can draw a Boolean as a checkbox or as a tick and a cross. These are layout choices.

### Modules, discovery and trust

11. SE templates is an SE component. The agent reaches it through SE's contracts. The SE core names no module (DEC-U88).
12. Modules are found the same way as other SE modules: from known remotes, such as a GitHub organization. `se.yaml` can list extra remotes.
13. **One repository is one module.** No separate repositories per kind of part.
14. **Trust splits data from code.** Data parts load from any known remote. Code parts load only after the person trusts the module.
15. SE's own repository holds the core, the generic adapters (code, built into SE) and se-std (data).
16. **A company can write completely new templates.** This is the main case. Tightening an se-std template is the special case.

### Content language: CUE

17. CUE is the source language of templates. JSON Schema is generated from it for form renderers and agent tools. The real check runs in CUE.
18. CUE unification lets a company layer add and tighten, but never contradict.
19. SE moves to CUE v0.18 first, as one independent change: library, language version, the `cue` tool, and the old samples (card MSG1.7). Templates are then written at v0.18.
20. **How to fill.** Short per-field instructions and examples go into the template as CUE doc comments and example values. Longer method guidance stays in SE's guidance catalog. The template names only the kind of guidance it needs (`@guide(kind=…)`), so it does not know which guidance exists.

### Styles

21. Styles are design tokens in the W3C DTCG format. Each adapter translates them: CSS for HTML, a CSS snippet for Obsidian, named styles in a reference document for Word.
22. Styles are separate from widgets and templates. There is no matrix of style per component.

### Adapters and round trip

23. Adapters are modules. Each declares push, pull or both, what it covers, and its fallback. A widget an adapter cannot draw falls back to a field table.
24. The ALM tool is a first-class adapter with pull and push: work items with fields and links, and live documents.
25. **Lossless round trip, as the person means it.** The home (Markdown/Obsidian) holds the truth. Home to any adapter and back, with no edits, must give exactly the same instance. A round trip that starts in another adapter may lose detail. An edit that a weaker adapter cannot carry may fail. It must then be reported or refused, never lost silently.
26. Each instance has its own small history, like a Git repository.

### HTML output

27. Everything we write is inside the HTML. Our code is never on a CDN. Third-party libraries load from public CDNs at pinned versions.
28. A CDN may not load in a preview pane, on a document-sharing site or in a mail client. Then the page shows the cause and the remedy: download the file and open it once in a browser with network.
29. Inside the HTML adapter, JSON Forms can draw forms. The renderer is selectable per form and per field: native controls, Web Awesome or MUI. A module may bring its own renderer. Native controls first, then Web Awesome. Weights in a Pugh matrix are small whole numbers, not sliders.

### Agent-safe writing

30. The agent must not be able to fill a template wrongly. The check is mechanical, not a request in a prompt.
31. The agent reasons about as little as possible. It gets a list of what it can put into a document. It does not know how the document is drawn.
32. One reference serves people and agents: a page for people, and `list` and `describe` operations for agents, generated from the templates.
33. The write gate has a structure stage and a prose stage. The prose stage blocks on sentence length, banned words, project terms, open questions in a finished document, and word limits per field. The prose-review agent only advises.
34. The agent gets three attempts, then reports to the person. Only the person can grant an exception.
35. Each field records who wrote it. Only the person can mark it accepted.
36. SE may claim "STE style", not "STE compliant". SE ships only its own rules and word lists. The ASD-STE100 dictionary is not licensed for use in software.

### How a template is designed

37. The person describes or approves the look and content as an HTML mock.
38. The integrator derives the CUE content schema, the layout and the style tokens from the mock. The mock's data becomes the first example.
39. The HTML adapter must reproduce the mock. The mock is the golden test. A mismatch shows the person a screenshot diff.
40. A layout change gives a new template version. A style-only change does not.
41. Templates can be designed before the implementation exists. The next design talks are about individual templates.

## Requirements

| ID | Requirement |
|---|---|
| R1 | One concept: documents and widgets are both templates; an instance is data. |
| R2 | Modular: templates, widgets, styles and adapters come as modules from remotes. A company module can add new ones. |
| R3 | Each adapter declares its direction, its coverage and its fallback. |
| R4 | No wrong instance: every write passes the write gate, including the prose stage. |
| R5 | One reference for people and agents, generated from the templates. |
| R6 | Lossless round trip from the home, as defined in decision 25. |
| R7 | Documents first. UIs are out of scope until there is a consumer. |
| R8 | Standalone HTML first: our code inline, third-party libraries from pinned CDNs. |
| R9 | Styles carry no meaning and are not part of a template. |
| R10 | Templates are versioned. |
| R11 | Each instance has a history. |

The main report has one section per requirement: the mechanism, the part that carries it, what is adopted and built, and the test.

## Implementation order and cards

The main report's last section gives the full order. The first steps are cards:

| Order | Card | What |
|---|---|---|
| 1 | MSG1.7 (#2738) | SE on CUE v0.18. |
| 2 | SET1.1 (#2742) | Smallest end-to-end loop: an agent creates a Pugh matrix, is refused, fixes it; home to HTML to home is unchanged. |
| 3 | SET1.2 (#2743) | Adapter host: coverage and fallback. |
| 4 | SET1.3 (#2744) | Modules on remotes: se-std, a company module, trust for code. |

The report lists the later steps. They are the other first-slice templates, the reference generator, the prose stage, full history, removing OBS, and the Word and ALM tool adapters.

## Open points

| Point | Next step |
|---|---|
| The name se-std is a proposal. | The person confirms or renames it. |
| No template mock is approved yet. Today's OBS Pugh look stands in for SET1.1. | Design the first templates with the person as HTML mocks. |
| Card PG2.1 "Widgets per field type" is out of date. | Parked by the person. Rethink it with SE templates. |
| The structure language: an own layout vocabulary, or JSON Forms' UI schema. | The main report proposes an own vocabulary. Settle it in SET1.1's design input. |
| CUE modules come only from OCI registries, not Git. | SET1.3 loads Git trees through SE's own discovery; OCI comes later. |
| CUE's JSON Schema export is experimental and loose. | Treat it as a hint for renderers; validate in CUE. |
| The ASD-STE100 dictionary licence. | Ship only SE's own lists; ask the maintenance group before more. |
