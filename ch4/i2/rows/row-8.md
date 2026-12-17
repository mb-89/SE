# Step 4.3, row 8: Checks, trace and tests (C6, C8, C9)

Functions and their hub messages (`model.py`):
- C6 Check work: in `item`, `settings`, `trace`; out `finding`. Serves F8.f, F10.b, F10.c, F31.e, F32, F33, F44.a, F44.c to F44.e, F63.
- C8 Trace: in `item`, `request`; out `trace`, `finding`. Serves F31, F37.c, F37.d, F37.f, F53.
- C9 Select and run tests: in `item`, `trace`, `settings`, `request`; out `result`, `finding`. Serves F26.b, F26.c, F29.

All web links were checked on 2026-12-12. "Own use" means shipped in old SE or Quackitect and used only by us.

## 1. Options

### C6 Check work

| ID | Name | What it does | Source | In → out | Evidence | Finder |
|---|---|---|---|---|---|---|
| 8.1 | Old SE checks component (baseline) | A Go component runs hygiene, door and syntax checks. The `se-check` Git hook and the stop hook call it. | `SE@main:components/checks/`, `.githooks/se-check`, `docs/tests.md` | item, settings → finding | shipped (own use) | prior art |
| 8.2 | Quackitect check engine | A Go lint engine. Each lint gives pass, fail or defer to judgment, nothing else. It walks the whole tree. A folder with a leading `_` is parked. | Q v2 `spec/ledger/se/adr-a-lint-decides-or-defers.md`; Q v4 `spec/rationale/a-lint-reads-the-whole-tree.md`, `src/engine/checkengine_test.go` | item → finding | shipped (own use) | prior art |
| 8.3 | Templates as JSON Schema 2020-12, checked in Go | A child template refers to its parent with `allOf`/`$ref` and states only its differences. `unevaluatedProperties: false` finds unknown fields. Libraries: [santhosh-tekuri/jsonschema v6](https://github.com/santhosh-tekuri/jsonschema) (drafts 4 to 2020-12) or [google/jsonschema-go](https://pkg.go.dev/github.com/google/jsonschema-go/jsonschema) (2020-12 only, `format` not enforced). | links | item, settings → finding | shown (probe P2) | prior art, probe |
| 8.4 | CUE as the template language | `cue vet -d '#Def'` checks YAML against a CUE definition and points to file and line. CUE is a Go library, so SE can embed it. | [cue vet](https://cuelang.org/docs/reference/cli/cue-vet/), [YAML tutorial](https://cuelang.org/docs/tutorial/validating-simple-yaml-files/) | item, settings → finding | shipped | prior art |
| 8.5 | Typed records with user check rules (TRLC style) | Requirements are typed records. A static checker runs user-written check rules over them, with a severity per rule. | [TRLC](https://github.com/bmw-software-engineering/trlc), [PyPI](https://pypi.org/project/trlc) | item → finding | shipped (Python); idea for Go | prior art |
| 8.6 | Editor check through the YAML language server | The editor gets the template's schema from a modeline or a schema map. It shows errors and offers completion per field (F44.e). | [yaml-language-server](https://github.com/redhat-developer/yaml-language-server) | item → finding (in the editor) | shipped (needs Node) | prior art |
| 8.7 | SE's own language server | SE serves LSP diagnostics and completion from the same template checks as C6. No second checker. | idea; LSP pattern as in 8.6 and 8.9 | item, settings → finding | idea | SCAMPER (combine) |
| 8.8 | Vale with an SE style, built from Go source | Vale rules in YAML decide the F32 rules a tool can decide: sentence length (STE), foreshadowing (F32.g), terms. Vale installs with `go install`. | [Vale](https://vale.sh/); module `github.com/vale-cli/vale/v3` | item, settings → finding | shown (probe P4) | prior art, probe |
| 8.9 | vale-ls in the editor | Language server for Vale: prose findings while the person types. | [vale-ls](https://github.com/vale-cli/vale-ls), [Vale LSP guide](https://vale.sh/docs/guides/lsp) | item → finding (in the editor) | shipped | prior art |
| 8.10 | STE linter (stelint) | Checks text against ASD-STE100 with spaCy and prints Vale-format alerts. | [stelint](https://pypi.org/project/stelint/) | item → finding | shipped (v0.1.5, Python, young) | prior art |
| 8.11 | Prose review agent as a rule-by-rule judge | The end review of F32 gets one pass/fail criterion per rule. Each finding names its rule ID and the passage. The judge may abstain; it is checked against human labels before it is trusted. | [Databricks guidelines judges](https://docs.databricks.com/gcp/en/mlflow3/genai/eval-monitor/concepts/judges/guidelines), [api-style-spec judge](https://pkg.go.dev/github.com/plexusone/api-style-spec/pkg/judge), [Datadog on calibration](https://www.datadoghq.com/knowledge-center/llm-as-a-judge/) | item → finding | described | prior art |
| 8.12 | Output presence check per step | For each step, the process model names its outputs and their templates. A check lists each declared output that is missing or does not match its template, as an error. A gate with such an error fails; it is not a pass with open points. | old SE gate list "every step above has its inputs and its outputs" (`board-export/work.md` 8.5); F8.f; Make (a target exists or not) | item, state (step list), settings → finding | idea (the list line is prose today) | SCAMPER (modify), heuristics |
| 8.13 | Monitors through harness post-tool hooks | After each tool call, a hook runs the checks for the touched files and returns findings in the same turn. Claude Code `PostToolUse` and Copilot `postToolUse` both exist; Kiro has file-save hooks. Git hooks are the fallback without an agent. | iteration 1 K5 (Claude and Copilot hook docs); [Kiro hooks](https://kiro.dev/blog/introducing-kiro/index) | item (via D2) → finding | shipped (harness feature) | prior art |
| 8.14 | Monitor daemon with a file watcher | The SE process watches the project files and runs the checks on change. Findings wait on the hub and ride on the next hook or answer (piggyback). Needs no agent turn. | analogy: LSP push diagnostics; old SE feedback budgets | item → finding | described | TRIZ, analogy |
| 8.15 | Machinery self-check by hashes and pings | At session start and before each push: hash the installed files against the lockfile (as `go mod verify` does against `go.sum`), read `core.hooksPath`, and ping each hook. A broken or missing part is a critical finding (F10.b). | `go help mod` (verify); old SE dead-man switch `SE_TEST_DOOR` (`SE@main:docs/tests.md`) | settings, session → finding | shipped (parts, own use) | prior art, heuristics |
| 8.16 | Findings as SARIF | One standard JSON format for findings: rule, severity, location, fix. | iteration 1 K5; [SARIF](https://docs.oasis-open.org/sarif/sarif/v2.1.0/sarif-v2.1.0.html) | finding → finding (store) | shipped (format) | prior art |
| 8.17 | Correction with "did you mean" (F33) | When exactly one near match exists (edit distance), the tool takes it and reports it. Two near matches: refuse with both. | Git's and Cobra's command suggestions | item → item, finding | shipped (in those tools) | analogy |
| 8.18 | Named values as keys (DITA keyref) | A value is defined once in a key map; content holds only a reference. A check flags each reference to a missing key (F63.e). | [Oxygen: define keys](https://www.oxygenxml.com/doc/versions/27.1/ug-editor/topics/insert-define-keys.html), [Avaya keyref guide](https://documentation.avaya.com/en-us/home/bundle/avaya-documentation-standards/DITA_KCGuidelines/defining-variablesusingkeyreferences/Key_references.html) | item → finding, trace | shipped (DITA) | analogy |

### C8 Trace

| ID | Name | What it does | Source | In → out | Evidence | Finder |
|---|---|---|---|---|---|---|
| 8.20 | Quackitect suspect field and edges | The suspect mark is a front-matter field with the cause. A change marks what depends on it as suspect until a person re-blesses it. Edges are kept per connection. | Q v1 `spec/decisions/suspect-bless.md`; Q v2 `spec/ledger/se/adr-suspect-frontmatter.md` | item → trace, finding | shipped (own use) | prior art |
| 8.21 | Doorstop | One YAML file per item in Git; documents form a tree. Each link stores a hash stamp of its target; a changed target makes the link suspect until `doorstop clear`. A bare `doorstop` runs integrity checks. | [Doorstop on PyPI](https://pypi.org/project/Doorstop), [docs](https://doorstop.readthedocs.io/) | item → trace, finding | shipped (Python, v3.x) | prior art |
| 8.22 | OpenFastTrace | Spec items in Markdown; code and tests carry tags such as `[impl->dsn~x~1]`. Each item lists the coverage types it needs; the tracer reports what is missing. | [user guide](https://github.com/itsallcode/openfasttrace/blob/main/doc/user_guide.md); 4.0.2 on Maven Central | item → trace, finding | shipped (Java) | prior art |
| 8.23 | LOBSTER | A tracing policy in a config file names the levels (requirements, implementation, activity such as tests) and which must trace to which. Readers exist for TRLC, code and tests. Gives an HTML report. | [LOBSTER report](https://bmw-software-engineering.github.io/lobster/tracing-core_online_report.html), [TRLC tracing](https://bmw-software-engineering.github.io/trlc/tracing.html) | item → trace, finding | shipped (Python) | prior art |
| 8.24 | sphinx-needs link schema | A schema per link type: minimum and maximum links, allowed target types, ID patterns. A need that breaks its type is a warning. | [sphinx-needs schema validation](https://sphinx-needs.readthedocs.io/en/8.5.0/schema/index.html) | item → trace, finding | shipped (Python) | prior art |
| 8.25 | StrictDoc language-aware trace | Links requirements to functions in source by parsing the language (Python, C), and to tests. | [StrictDoc](https://strictdoc.readthedocs.io/) | item → trace, finding | shipped (Python) | prior art |
| 8.26 | Trace derived from what exists | No hand-written link tables. Code to design: a map file assigns each Go package or folder to a design element. Tests to requirements: the test's doc comment (`// verifies F29.b`) or the requirement's verification field names the test. References: the import graph. | DO-178C discourages trace tags in operational code ([Wikipedia DO-178C](https://en.wikipedia.org/wiki/DO-178C)) | item → trace, finding | idea | TRIZ |
| 8.27 | One graph for trace and test selection | C8 and C9 share one dependency graph. A change gives, by one walk, its suspects (F37.c), its affected tests (F26.b) and the requirements those tests verify. | idea; parts in 8.40, 8.41, 8.26 | item → trace, result | idea | TRIZ, SCAMPER (combine) |
| 8.28 | Trace as Git trailers | A commit carries `Implements: F29` or `Verifies: F29.b`. The trace of a code region comes from blame. | IF6.a (trailers); idea | item → trace | idea | SCAMPER (substitute) |
| 8.29 | Requirement names its test (reverse direction) | The requirement's verification field names its test IDs. The trace check confirms each named test exists and passes; a test no requirement names is an orphan. | `board-export/work.md` already has a verification column per requirement | item → trace, finding | idea | SCAMPER (reverse) |
| 8.30 | Backlog clip as a graph filter | Before each trace query, remove each backlogged item and its subtree. A link from outside into the removed part is a missing-reference error; a link out of it is ignored (F53.b, c). | F53; quack v2 parked folders (`_` prefix) | item, request → trace, finding | idea | heuristics |
| 8.31 | Where-used and sole-use query | The PLM "where-used" query, turned around: for each requirement, list what serves only it (F31.d), and what no requirement needs any more (F37.d). | analogy: PLM where-used; DO-178C orphan code review ([NASA SWEHB](https://swehb.nasa.gov/x/wAP7)) | trace → trace, finding | shipped (in PLM) | analogy |
| 8.32 | Dirty marks as in a spreadsheet | A change sets a dirty mark; the mark spreads along the dependency graph; only dirty cells recompute. Suspects and out-of-date state are the same walk. | analogy: spreadsheet recalculation; Polarion `doSuspectDerivedItems` ([API](https://testdrive.polarion.com/polarion/sdk/doc/scripting-api/pages/com_polarion_alm_tracker_model_iworkitem.html)) | item → trace, state (via C1) | described | analogy |
| 8.33 | Two-sided check as in double-entry bookkeeping | Every link is checked from both ends (DO-178C bidirectional trace). A link with only one end is an orphan or a broken reference. | analogy: double-entry bookkeeping; DO-178C | trace → finding | described | analogy |

### C9 Select and run tests

| ID | Name | What it does | Source | In → out | Evidence | Finder |
|---|---|---|---|---|---|---|
| 8.40 | Go test cache as the proof | `go test ./...` reruns only the packages whose test binary changed. Read files and environment variables are part of the key. Edits that compile to the same binary stay cached. | [`go help test`](https://manpages.ubuntu.com/manpages/jammy/man1/go-test.1.html), [test_cache_inputs.txt](https://go.googlesource.com/go/+/8d11b1d1172817359d08231deaf29f72d315b762/src/cmd/go/testdata/script/test_cache_inputs.txt) | item, request → result | shown (probe P1) | prior art, probe |
| 8.41 | Affected packages from the diff | Map the diff to changed packages, add their reverse dependencies, give the list to `go test`. The open tests list feeds F26.b. Tools: gta, find-affected-packages, cascade, slim, or `go list -deps` directly. | [gta](https://pkg.go.dev/github.com/algolia/gta), [find-affected-packages](https://github.com/launchdarkly-labs/find-affected-packages), [cascade](https://pkg.go.dev/github.com/geomyidia/cascade) | item, trace → result, finding | shipped | prior art, probe |
| 8.42 | Old SE test door (baseline) | `work_tickets.py suite` selects tests by imports and an `se.toml` map; runners refuse to start outside the door (dead-man switch). | `SE@main:docs/tests.md` (The test door) | request, item → result | shipped (own use) | prior art |
| 8.43 | Dynamic file dependencies per test (Ekstazi style) | Record the files each test reads; rerun a test when one of them changes. Covers data files and non-Go projects. Misses files read by child processes. | [Ekstazi paper](https://typeset.io/pdf/practical-regression-test-selection-with-dynamic-file-28si4g2dlc.pdf), [safety study](https://par.nsf.gov/servlets/purl/10421200) | item → result | shipped (Java) | prior art |
| 8.44 | Language tools for other projects | testmon (Python), Jest `--changedSince`, Bazel and Nx affected, for projects that SE works on in other languages. | iteration 1 K6 (`ch4/options-prior-art.md`) | item, request → result | shipped | prior art |
| 8.45 | Contract shortcut on top of the cache | Store each helper's contract test results with their inputs. While a helper's contract results stay the same, its users stay closed (F29.c). The Go cache does not do this. | Pact messages ([pact-go](https://github.com/pact-foundation/pact-go/blob/v2.0.5/docs/messages.md)); probe P1 | result, trace → result, finding | idea (in-process form) | prior art, probe |
| 8.46 | Results ledger from `go test -json` | Store each test's result per input hash from the JSON event stream. Two different results for one hash is a flaky finding (F26.c). Passed-since-change comes from the same ledger (F26.b). | `go help test` (`-json`); [gotestsum `--jsonfile`](https://github.com/gotestyourself/gotestsum) | result → result, finding | shown (stream format, probe P1) | probe, heuristics |
| 8.47 | Background flaky hunt | When the machine is idle and the settings allow it (F29.d), rerun passed tests with the cache off and in random order (`-count=N`, `-shuffle=on`). Order-dependent tests are found by the shuffle. | [iDFlakies](https://cs.gmu.edu/~winglam/publications/2019/LamETAL19iDFlakies.pdf) | settings, item → result, finding | shipped (method, Java) | TRIZ, prior art |

## 2. Pruned options

| Option | Breaks |
|---|---|
| Predictive test selection (Launchable, Meta 2018) | F29.b (a model, not a proof); C13 (hosted service) |
| gotestsum `--rerun-fails` as the pass rule | F26.c: a test that passes on the second try is flaky, an error |
| Go test cache alone for the contract shortcut | F29.c: probe P1 shows a helper change reruns its users' tests |
| GitHub code scanning or CI as the check runner | C13 (no CI) |
| Agent-written inline suppressions (`nolint`, `<!-- vale off -->`) | F51, F64 (overriding a guard is a reserved act) unless a guard refuses them |
| Hosted trace tools (DOORS, Jama and similar) | IF3 and IF6 (the repository is the one home; work stays readable without SE) |
| Trim the F32 review agent; the gate reviewer reads the prose | F32 (one review agent at the end of the implementation step) |
| Trim flaky detection to "rerun until it passes" | F26.c |

## 3. Coverage

- Prior art: 26 options (8.1 to 8.6, 8.8 to 8.11, 8.13, 8.15, 8.16, 8.20 to 8.25, 8.40 to 8.45, 8.47).
- TRIZ: 4 options. Contradictions and principles:
  - C6: checks must catch every gap within 1 minute, but cost no agent turn. Principles 10 (preliminary action) and 24 (intermediary): 8.14.
  - C8: the trace must be complete, but nobody writes links by hand. Principles 25 (self-service) and 6 (universality): 8.26, 8.27.
  - C9: never miss an affected test, but run few. Principles 1 (segmentation, per test binary) and 3 (local quality, the contract boundary): 8.40, 8.45.
  - C9: the cache never reruns, but flakiness shows only on reruns. Principle 19 (periodic action): 8.47.
- Analogy: 6 options (8.14, 8.17, 8.18, 8.31, 8.32, 8.33).
- Trimming: 4 options. C9 selection trims into the Go cache (8.40). C8 trims into C6 as one more check plug-in, with trace marks as item fields read by C1 (8.20, 8.26). Suspects and out-of-date state go to C1 (8.32). Monitors use only harness and Git hooks, no own watcher (8.13 without 8.14). Two trims were pruned (table 2).
- Heuristics: 5 options. "A lint decides or defers" (8.2); "in doubt, it is affected", the safe-selection rule (8.40, 8.43); "a dead-man switch" (8.15); "a target exists or not" (8.12); "parked means the whole subtree" (8.30). "A flaky test is a failure" pointed to 8.46.
- SCAMPER on old SE and Quackitect: 6 options. Substitute: `impact_selection.py` → Go cache and `go list` (8.40, 8.41); trace links → Git trailers (8.28). Combine: trace graph and selection graph (8.27); checker and editor (8.7). Modify: the gate's prose line on outputs → a tool (8.12). Reverse: the requirement names its test (8.29). Put to other use and eliminate gave nothing new.
- Probe: 4 probes run, 5 options touched.
  - P1 Go test cache (Go 1.25). Unchanged: all cached. Body edit `x + x` → `2 * x`, a comment edit, and `if x == 0 { return 0 }` added: all stayed cached, because the binary did not change. An edit with a real effect (a call counter) reran the helper and its user; the unrelated package stayed cached. A test that fails on even process IDs passed six single runs in a row, so rare flakes need many reruns (8.46, 8.47). `go test -json` gives one event per test.
  - P2 JSON Schema in Go (santhosh-tekuri v6, YAML read with yaml.v3). A derived template (`allOf` on a base) caught the wrong type, the unknown field and the missing field. It also gave two extra errors: once the parent part fails, `unevaluatedProperties` calls the parent's fields unknown. The F44.d test ("three errors") would need a filter or another way to derive.
  - P3 Reference check over `board-export/work.md`: 128 defined IDs, 99 referenced. One broken reference: F38 (in the 8.5 gate list). Seventeen UC references point outside the file (use cases live in chapter 2), so the check must read every chapter.
  - P4 Vale v3.31.0 built with `go install`. A two-rule SE style found the foreshadowing phrase in a test text. On `ch4/chapter4.md`, 41 sentence-length alerts; many are table cells joined by `<br>`, which Vale reads as one sentence. Tables need their own scope rule.

## 4. Open questions for the person

1. Trace from code: DO-178C advises against trace tags in operational code. Is a map file (package or folder → design element) enough for F31.a, with tags only in tests?
2. Outside tools: Doorstop, LOBSTER, sphinx-needs, stelint and the YAML language server need Python or Node. May RUNME install them as outside tools, or must row 8 be Go only? (Vale and CUE build with Go.)
3. Projects in other languages: for F29 in a non-Go project, is "run the whole suite" acceptable in this iteration, with 8.43 or 8.44 later?
