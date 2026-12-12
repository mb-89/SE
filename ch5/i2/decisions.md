# 5.1 decisions per facet

Winner = best weighted marks against what exists today (old SE's option). Score in weighted points; a tie keeps what exists. Close = runner-up within 1 point. Facet marks with reasons: `ch5/i2/facets/`.

## Agent runtime (D2, C3, C4, C7, C13)

| Facet | Winner | Pts | Runner-up | Pts | Status |
|---|---|---|---|---|---|
| 3a Package | R3.22 Generated from SE's registry | 5 | R3.2 Harness plugin | 0 | clear |
| 3b Hook to SE | R3.11 Thin hub client | 7 | R3.10 HTTP hook to SE | 1 | clear |
| 3c Who drives | R3.13 SE drives the agent (ACP) | 10 | R3.14 SE drives the SDK | 7 | Person: accepted after spike 1 (sets the mode; terms risk in RAID) |
| 3d Tool reach | R3.16 MCP gateway | 4 | R3.9 Cage: SE tools only | 3 | close, open |
| 3e Observe | R3.17 Model API proxy | 4 | R3.19 OpenTelemetry receiver | 3 | close, open |
| 6a Process data | R6.18 CUE | 2 | R6.5 Nested steps with evidence (v5) | 0 | clear |
| 6b Reuse | R6.33 Pinned resolution per use | 6 | R6.17 Typed parameters, set at each use | 0 | clear |
| 6e Guidance | R6.32 Tagged guidance on steps | 3 | R6.26 Skill names only | 2 | close, open |
| 7a Settings store | A8 Settings as items | 2 | A5 Files true, hub KV a projection | 1 | close, open |
| 7b Chat holds | B2 Re-stated at compaction | 6 | B1 File keyed by session | 0 | clear |
| 7c Proof of a person | C4 Act on an SE page | 9 | C1 Typed command caught before the model | 2 | clear |
| 7d Guard stands | D1 Pre-tool hook to the hub | 0 | D3 MCP cage | -5 | clear (what exists) |
| 7e Push guard | E1 Tracked pre-push hook | 1 | E2 Local gate remote | 0 | close, open |
| 7f Override | F2 Time-boxed | 3 | F3 One action | 0 | clear |
| 10a Notes | N5 Hub note | 4 | N7 Marker in the transcript | 1 | clear |
| 10b Close | R8 Empty session, no report | 6 | R2 Session-end hook | 0 | clear |
| 10c Private check | R5 Pattern scrub | 0 | R7 Pattern scrub plus the person reads | 0 | tie, open (what exists) |
| 10d Measure | M5 Hub log | 3 | M1 Transcript adapters | 0 | clear |
| 10e Retro finds | A6 Exceedance per step | 6 | A3 Repeated sequences | 6 | tie, open |
| 10f Accepted tool | B2 Ordinary work item | 0 | B4 Skill evaluated with and without | -1 | close, open (what exists) |

## Cockpit (D1, D5, C14, C1, C2)

| Facet | Winner | Pts | Runner-up | Pts | Status |
|---|---|---|---|---|---|
| 2a Page | O1 Go template, one self-contained file | 1 | O12 Local page served by SE (htmx) | 0 | Person: self-contained file always, the served page as fallback (email use case) |
| 2b Answers back | O3 Save in place (File System Access) | 2 | O4 Feedback server named in the page | 1 | close, open |
| 2c Form built by | O26 Own widget per field type, from the template | 0 | O10 JSON Schema form library | -3 | clear (what exists) |
| 2d Comments | O22 Git notes | 1 | O8 Annotation island in the file | 0 | close, open |
| 2e Overview | O29 Ticket rail | 5 | O7 Decision deck | 0 | clear |
| 4a State from | R4.40 Published on change | 6 | R4.3 Warm index, derived on read | 2 | clear |
| 6c Out of date | R6.19 Input hashes at checkpoints | 0 | R6.10 Red-green, early cutoff | -2 | clear (what exists) |
| 6d Next | R6.16 Worklist per role | 9 | R6.35 Toward a goal | 3 | clear |

## Quality gate (C6, C8, C9, C12)

| Facet | Winner | Pts | Runner-up | Pts | Status |
|---|---|---|---|---|---|
| 8a Templates | 8.4 CUE | 1 | 8.3 JSON Schema in Go | 0 | close, open |
| 8b Editor | 8.7 Own language server | 4 | 8.6 YAML language server | 0 | clear |
| 8c Prose | 8.8 Vale with SE style | 0 | 8.10 STE linter | -5 | clear (what exists) |
| 8d Monitors | 8.14 Daemon with watcher | 4 | 8.13 Post-tool hooks | 0 | clear |
| 8e Trace | 8.26 Derived from what exists | 10 | 8.20 Suspect fields (quack) | 0 | clear |
| 8f Test selection | 8.40 Go test cache | 6 | 8.41 Affected packages | 3 | clear |
| 8g Contracts | 8.45 Contract layer on the cache | 2 | Whole suite on change | 0 | clear |
| 9f Release | R6 git-cliff | 4 | R5 Change files | 1 | clear |

## Merge queue (D3, C10, C11)

| Facet | Winner | Pts | Runner-up | Pts | Status |
|---|---|---|---|---|---|
| 4b Checkpoint | R4.1 Commit on the work branch | 0 | R4.17 Event file, union merge | -2 | clear (what exists) |
| 4c Handover | R4.31 The checkpoint commit | 7 | R4.37 Git note | 2 | clear |
| 4d Undo | R4.18 Operation log (jj) | 1 | R4.26 Forward commit (revert) | 0 | close, open |
| 9a Landing | L3 Merge train | 12 | L2 Serial on the merged result | 9 | clear |
| 9b Bless bound to | L9 Output content hash | 6 | L11 Exact tree, fast-forward | 0 | clear |
| 9c Claim | T1 Branch push | 0 | T5 Ready list (beads) | -2 | clear (what exists) |
| 9d Dispatch | Separate dispatcher | 1 | T8 Issues as a projection | 1 | tie, open |
| 9e Buffer | S2 Person as the drum | 6 | S1 WIP cap | 3 | clear |

## Small tools on the bus (D4, D6, C5)

| Facet | Winner | Pts | Runner-up | Pts | Status |
|---|---|---|---|---|---|
| 4e SE version | R4.22 Answers file | 1 | R4.23 Version line, auto switch | 1 | tie, open |
| 10g Benchmark | X3 Every task with and without | 3 | X6 Replay for overhead | 0 | clear |
| 6f Explain | R6.31 Source on every value | 3 | R6.34 Fixed read-only queries | 0 | clear |
