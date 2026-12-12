# Step library: what the old systems already have

Input for row 6 (process engine) and for chapter 6. Each line: what exists, where, and what to take.

| Source | What it has | Take |
|---|---|---|
| Quackitect v5, `spec/processes/*.yaml` and `spec/schemas/process.schema.yaml` | A process is a bare YAML file: `for`, `ask` (typed fields the minter fills), `steps` as a tree. Each step: `does`, `by` (person, anyone), `from`, `when`, `input`, `checklist`, `evidence` with a form (text, list, verdict). The route is copied onto the ticket and frozen. Schema in JSON Schema 2020-12, one home for the route's fields | The step shape (does, by, input, checklist, evidence forms); the frozen copy per work item (F44.b); one schema home |
| Quackitect v5, `spec/rationales/the-processes-speak-nats.md` | The index and its processes speak NATS, the server inside the index; weighed against gRPC streams | Confirms the hub choice and its reasons |
| Quackitect v4, `spec/processes/*.process.yaml`, `src/engine/process.go` | Processes whose activities are SIPOC rows; tests that each process is workable and one process is one row | SIPOC as the step template; the workability test |
| Quackitect v4, `spec/rationale/the-folders-are-read-once-per-process.md` | Work folders read once per process; every ask answered from that copy; callers get copies | The in-memory rule (Q21) and copy-on-read |
| Quackitect v3, `deliverable/machines/` | State machines as canvases with named conditions (`read`, `evidence_form`, `script`, `no_pending_note`) | Named, reusable conditions as the gate checks of a step |
| Quackitect v1 | Markdown templates with front matter in one home; the rigor ladder (vibe, lean, systematic) | Front matter as data; the ladder for F47 later |
| Old SE, `docs/templates.md` (branch `main`) | Typed template fields, `extends`, nesting, template manifests, versions, fill from material, the filled template as a type, which template judges a write | Inheritance by delta and nesting (F44.a); the template version; "which template judges a write" |
| Old SE / kern, `docs/go-core.md` | The files module: the warm model with a watcher and hash reconcile; compare-and-swap writes | Row 4 as decided |

Gaps none of them closes: one step defined once and used at several places with declared parameters (masks, F43),
and a chapter manifest that uses library steps by link. Those are ours to build.
