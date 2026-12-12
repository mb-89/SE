# The box, line by line, with the line O

Each row is a facet; each column a line; each cell the option the line picks (descriptions in `ch4/i2/rows/row-N.md`).

## Agent runtime (D2, C3, C4, C7, C13)

| Facet | A | B | C | D | E | O |
|---|---|---|---|---|---|---|
| 3a Package | R3.2 Harness plugin | R3.4 One manifest, packager per harness (APM) | R3.4 One manifest, packager per harness (APM) | R3.4 One manifest, packager per harness (APM) | R3.5 Generator from one folder | R3.22 Generated from SE's registry |
| 3b Hook to SE | R3.1 Shell scripts (old SE) | R3.11 Thin hub client | R3.11 Thin hub client | R3.11 Thin hub client | R3.11 Thin hub client | R3.11 Thin hub client |
| 3c Who drives | Agent calls SE (MCP, hooks) | Agent calls SE (MCP, hooks) | Agent calls SE (MCP, hooks) | R3.13 SE drives the agent (ACP) | Agent calls SE (MCP, hooks) | R3.13 SE drives the agent (ACP) |
| 3d Tool reach | MCP beside native tools | MCP beside native tools | MCP beside native tools | R3.9 Cage: SE tools only | MCP beside native tools | R3.16 MCP gateway |
| 3e Observe | R3.18 Transcript reader | R3.18 Transcript reader | R3.19 OpenTelemetry receiver | R3.17 Model API proxy | R3.18 Transcript reader | R3.17 Model API proxy |
| 6a Process data | R6.5 Nested steps with evidence (v5) | R6.5 Nested steps with evidence (v5) | R6.5 Nested steps with evidence (v5) | R6.5 Nested steps with evidence (v5) | R6.18 CUE | R6.18 CUE |
| 6b Reuse | R6.17 Typed parameters, set at each use | R6.17 Typed parameters, set at each use | R6.33 Pinned resolution per use | R6.17 Typed parameters, set at each use | R6.18 CUE unification | R6.33 Pinned resolution per use |
| 6e Guidance | R6.1 Tags (old SE) | R6.32 Tagged guidance on steps | R6.32 Tagged guidance on steps | R6.26 Skill names only | R6.32 Tagged guidance on steps | R6.32 Tagged guidance on steps |
| 7a Settings store | A3 Scoped YAML files | A3 Scoped YAML files | A5 Files true, hub KV a projection | A3 Scoped YAML files | A3 Scoped YAML files | A8 Settings as items |
| 7b Chat holds | B1 File keyed by session | B1 File keyed by session | B2 Re-stated at compaction | B1 File keyed by session | B1 File keyed by session | B2 Re-stated at compaction |
| 7c Proof of a person | C3 Terminal command | C1 Typed command caught before the model | C4 Act on an SE page | C7 Harness ask | C1 Typed command caught before the model | C4 Act on an SE page |
| 7d Guard stands | D1 Pre-tool hook to the hub | D1 Pre-tool hook to the hub | D1 Pre-tool hook to the hub | D3 MCP cage | D1 Pre-tool hook to the hub | D1 Pre-tool hook to the hub |
| 7e Push guard | E3 Hook by RUNME | E1 Tracked pre-push hook | E2 Local gate remote | E2 Local gate remote | E1 Tracked pre-push hook | E1 Tracked pre-push hook |
| 7f Override | F4 Lowered level | F3 One action | F2 Time-boxed | F3 One action | F3 One action | F2 Time-boxed |
| 10a Notes | N3 One file per note, outside the repo | N3 One file per note, outside the repo | N5 Hub note | N7 Marker in the transcript | N3 One file per note, outside the repo | N5 Hub note |
| 10b Close | R2 Session-end hook | R2 Session-end hook | N8 Digest at checkpoints | R2 Session-end hook | R2 Session-end hook | R8 Empty session, no report |
| 10c Private check | R5 Pattern scrub | R7 Pattern scrub plus the person reads | R7 Pattern scrub plus the person reads | R7 Pattern scrub plus the person reads | R6 gitleaks | R5 Pattern scrub |
| 10d Measure | M1 Transcript adapters | M1 Transcript adapters | M5 Hub log | M3 OpenTelemetry | M4 ccusage | M5 Hub log |
| 10e Retro finds | A8 Micro-retro at close | A6 Exceedance per step | A3 Repeated sequences | A6 Exceedance per step | A6 Exceedance per step | A6 Exceedance per step |
| 10f Accepted tool | B2 Ordinary work item | B2 Ordinary work item | B4 Skill evaluated with and without | B2 Ordinary work item | B2 Ordinary work item | B2 Ordinary work item |

## Cockpit (D1, D5, C14, C1, C2)

| Facet | A | B | C | D | E | O |
|---|---|---|---|---|---|---|
| 2a Page | O12 Local page served by SE (htmx) | O1 Go template, one self-contained file | O1 Go template, one self-contained file | O14 Page inside the harness (MCP Apps) | O1 Go template, one self-contained file | O12 Local page served by SE (htmx) |
| 2b Answers back | O34 File only | O4 Feedback server named in the page | O4 Feedback server named in the page | O4 Feedback server named in the page | O2 Save as download | O3 Save in place (File System Access) |
| 2c Form built by | O26 Own widget per field type, from the template | O26 Own widget per field type, from the template | O26 Own widget per field type, from the template | O13 MCP elicitation | O10 JSON Schema form library | O26 Own widget per field type, from the template |
| 2d Comments | O8 Annotation island in the file | O8 Annotation island in the file | O8 Annotation island in the file | O8 Annotation island in the file | O9 Anchoring library inlined | O22 Git notes |
| 2e Overview | O5 Local review server | O29 Ticket rail | O29 Ticket rail | O29 Ticket rail | O7 Decision deck | O29 Ticket rail |
| 4a State from | R4.24 Input hashes in checkpoint trailers | R4.3 Warm index, derived on read | R4.40 Published on change | R4.3 Warm index, derived on read | R4.9 Lock file of hashes | R4.40 Published on change |
| 6c Out of date | R6.19 Input hashes at checkpoints | R6.19 Input hashes at checkpoints | R6.19 Input hashes at checkpoints | R6.19 Input hashes at checkpoints | R6.7 Task checksums | R6.19 Input hashes at checkpoints |
| 6d Next | R6.22 From position, never stored | R6.22 From position, never stored | R6.16 Worklist per role | R6.35 Toward a goal | R6.22 From position, never stored | R6.16 Worklist per role |

## Quality gate (C6, C8, C9, C12)

| Facet | A | B | C | D | E | O |
|---|---|---|---|---|---|---|
| 8a Templates | 8.3 JSON Schema in Go | 8.3 JSON Schema in Go | 8.3 JSON Schema in Go | 8.3 JSON Schema in Go | 8.4 CUE | 8.4 CUE |
| 8b Editor | 8.6 YAML language server | 8.6 YAML language server | 8.7 Own language server | 8.6 YAML language server | 8.6 YAML language server | 8.7 Own language server |
| 8c Prose | 8.8 Vale with SE style | 8.8 Vale with SE style | 8.11 Review agent per rule | 8.8 Vale with SE style | 8.10 STE linter | 8.8 Vale with SE style |
| 8d Monitors | 8.13 Post-tool hooks | 8.13 Post-tool hooks | 8.14 Daemon with watcher | 8.13 Post-tool hooks | 8.13 Post-tool hooks | 8.14 Daemon with watcher |
| 8e Trace | 8.20 Suspect fields (quack) | 8.26 Derived from what exists | 8.26 Derived from what exists | 8.26 Derived from what exists | 8.21 Doorstop | 8.26 Derived from what exists |
| 8f Test selection | 8.42 Old test door | 8.40 Go test cache | 8.43 File deps per test | 8.40 Go test cache | 8.41 Affected packages | 8.40 Go test cache |
| 8g Contracts | Whole suite on change | 8.45 Contract layer on the cache | 8.45 Contract layer on the cache | 8.45 Contract layer on the cache | 8.45 Contract layer on the cache | 8.45 Contract layer on the cache |
| 9f Release | R2 Kind from trailers | R2 Kind from trailers | R2 Kind from trailers | R2 Kind from trailers | R6 git-cliff | R6 git-cliff |

## Merge queue (D3, C10, C11)

| Facet | A | B | C | D | E | O |
|---|---|---|---|---|---|---|
| 4b Checkpoint | R4.1 Commit on the work branch | R4.1 Commit on the work branch | R4.25 Side ref, gates on the line | R4.25 Side ref, gates on the line | R4.15 Event log in refs | R4.1 Commit on the work branch |
| 4c Handover | R4.2 Local file | R4.31 The checkpoint commit | R4.31 The checkpoint commit | R4.31 The checkpoint commit | R4.37 Git note | R4.31 The checkpoint commit |
| 4d Undo | R4.26 Forward commit (revert) | R4.26 Forward commit (revert) | R4.26 Forward commit (revert) | R4.21 Shadow repository | R4.18 Operation log (jj) | R4.18 Operation log (jj) |
| 9a Landing | L1 Integrator verdict (old SE) | L2 Serial on the merged result | L3 Merge train | L12 Land then test, auto undo | L4 Batch with bisection | L3 Merge train |
| 9b Bless bound to | L11 Exact tree, fast-forward | L9 Output content hash | L9 Output content hash | L9 Output content hash | L9 Output content hash | L9 Output content hash |
| 9c Claim | T1 Branch push | T1 Branch push | T3 Hub key-value | T4 Hub work queue | T5 Ready list (beads) | T1 Branch push |
| 9d Dispatch | T10 Integrator dispatches | T10 Integrator dispatches | Separate dispatcher | T10 Integrator dispatches | T10 Integrator dispatches | Separate dispatcher |
| 9e Buffer | S7 One stream until needed | S1 WIP cap | S2 Person as the drum | S1 WIP cap | S1 WIP cap | S2 Person as the drum |

## Small tools on the bus (D4, D6, C5)

| Facet | A | B | C | D | E | O |
|---|---|---|---|---|---|---|
| 4e SE version | R4.32 Installation lockfile | R4.32 Installation lockfile | R4.32 Installation lockfile | R4.32 Installation lockfile | R4.22 Answers file | R4.22 Answers file |
| 10g Benchmark | X1 Rewind (old SE) | X3 Every task with and without | X6 Replay for overhead | X2 Harbor dataset | X2 Harbor dataset | X3 Every task with and without |
| 6f Explain | R6.34 Fixed read-only queries | R6.31 Source on every value | R6.31 Source on every value | R6.31 Source on every value | R6.31 Source on every value | R6.31 Source on every value |

## Fit rules

Excluded pair:
- 3d R3.9 Cage with 7d D1 Pre-tool hook as the only guard: with a cage the guard sits in the MCP tools; D1 then guards nothing

Conditions:
- 3b R3.10 HTTP hook to SE: needs SE listens on a local port; HTTP hooks post to a URL; met: the hub listens on this machine (its card)
- 7a A4 Hub KV only: needs a hand edit of a settings file is seen; the KV store does not see a hand edit (probe, F11.e)
- 8f 8.40 Go test cache: needs the contract layer 8.45; the cache alone reruns on any real effect and breaks F29.c (probe)
- 4b R4.17 Event file, union merge: needs events with ids; union merge folds two identical lines into one (probe)
- 2b O3 Save in place: needs colleagues on Chromium; File System Access exists only in Chromium; O2 stays the common path
- 7e E1 Tracked pre-push hook: needs A20: a skipped hook is found afterwards and logged; a client hook can be skipped with --no-verify (probe)
