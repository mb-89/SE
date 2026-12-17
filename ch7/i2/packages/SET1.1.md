---
id: SET1.1
title: "SE templates: the smallest end-to-end loop"
group: SET1
kind: feature
serves: [R1, R4, R6, R8, R11, DEC-U88]
in: [MSG1.7]
where: [se/internal/sedoc/, se/std/, se/cmd/se/, ch6/i2/contracts/contracts.cue]
estimate_min: 400
---
# SET1.1 SE templates: the smallest end-to-end loop

Outcome: an agent creates a Pugh matrix through SE's tools. When it writes a wrong value, SE refuses it and lists
the values that are allowed there; the agent fixes it. The matrix lives in a Markdown file in the project, and its
standalone HTML page reads back to the same matrix.

Bottom line: a new component, `sedoc`, owns the only write path of a document: the write gate. A Pugh template in
CUE (in the data module `se-std`) says what a matrix may hold. Four requests (`doc/create`, `doc/patch`, `doc/get`,
`doc/render`) reach it through SE's tools. The Markdown file is the home; the HTML page carries the matrix in a data
block, so HTML to home is exact. Three points need a decision: a contract change for the four requests, the two
instance states, and the stand-in mock.

## For the person

1. **What you get:** a Pugh matrix that an agent writes through SE and can never store wrongly, as a Markdown file
   you can open in Obsidian, and as one HTML page. Each refusal names the place, the rule, the wrong value, the
   allowed values and a remedy.
2. **Contract change (decision P1).** The four requests and two message types are new names in the catalog. A new
   name is a core change (MOD1 D1), so the integrator starts this as a contract change (DEC-U75).
3. **Two states (decision P2).** A `draft` may miss required values but never holds a wrong one. A `complete`
   matrix has every required value. The report proposes this and asks you to confirm. Rejected: one state, which
   makes an agent write the whole matrix in one call.
4. **The look (decision P3).** Today's OBS Pugh look stands in as the mock (the card). I take only its matrix: the
   criteria with weights, the options with marks from −2 to +2, the totals and the suggested option. Sensitivity,
   gates and the checklist of the OBS page come with later templates. The build writes the stand-in mock as a file;
   you approve or change it before it becomes the golden test for good.
5. **Order:** this waits for MSG1.7 (SE on CUE v0.18, mb-89/SE#2738). The templates are written at language v0.18.

## What the package does

It builds the first loop of SE templates, as step 2 of the report's order. An agent calls `doc/create` with a
template name, a home path and the instance data. The gate checks it against the Pugh template. A wrong value gives
a list of errors. A right one is written as the Markdown home, and a snapshot is added to the instance's history.
`doc/patch` applies a JSON Patch all or nothing, through the same gate. `doc/get` gives the instance and its hash.
`doc/render` writes the standalone HTML page. A person who edits the home file is a writer too: `doc/get` reads the
file through the gate and refuses a wrong edit, keeping the last good snapshot.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | The component is the package `se/internal/sedoc`: gate, JSON Patch, Markdown home, HTML adapter, snapshots and the four requests. It answers as a part of the daemon through `hub.Host.Each`, as the sentinel does (PS3.7), until MOD1.12 makes it a module program. | The pattern of PS3.7 and AB5.4: one responder in each workspace, no new process. | A new package named `templates`: the name is taken by PS2's work-item templates. A responder in `se mcp`: the shell would have none. |
| D2 | The data module `se-std` is the folder `se/std/`, embedded into SE for now. It holds `structure` (the layout vocabulary), `style` (one DTCG token file) and `pugh` (content, layout, examples, mock). SET1.3 loads it from remotes. | The report's step 2: a local `se-std`. One folder, so SET1.3 only changes how it is found. | `se/internal/...`: data is no Go package. |
| D3 | The Pugh content keeps the OBS fence's names where they exist: `title`, `criteria` (`key`, `label`, `weight` 1 to 5), `candidates` (`key`, `label`, `short`, `what`, `marks`: `{<criterion key>: {mark: -2..2, because}}`), `datum` (a candidate key). Keys are lowercase IDs (`^[a-z][a-z0-9-]*$`) and are the stable IDs of the items. | The stand-in mock is the OBS look; the names match what agents and people know. Stable IDs let later merges work (report). | The report's sketch (`options`, `scores`, marks −1..+1): it differs from the look the person knows. Measured criteria, gates, checklist: later. |
| D4 | Cross-field rules live in CUE: each `marks` key is a criterion key; `datum` is a candidate key; the datum's marks are 0. Totals are computed, never stored. | CUE gives them for free; stored sums go stale. | Checks in Go. |
| D5 | Two states: `draft` (closed, typed, no unknown field, required values may be missing) and `complete` (also concrete and every rule). An instance names its state. `doc/patch` may move it to `complete` only when it passes. | The report's proposal; an agent can build a matrix in steps. Decision P2. | One state. |
| D6 | The gate reuses `se/internal/templates`: its field walk and `allowed()` already give per-field problems with the allowed values. `sedoc` adds the observed value, an example from the template's example file and the remedy. When a required value is missing in a `draft`, nothing is refused; in `complete`, the remedy names the field. | Reuse before writing (brief). The allowed values matter most (report: 14/50 to 36/50). | A second CUE walk. |
| D7 | JSON Patch (RFC 6902) with JSON Pointer (RFC 6901), own code for `add`, `remove`, `replace` and `test`. A `test` on `/_hash` checks the base hash. A patch applies all or nothing. | Four operations are about 150 lines. | A new module dependency for four operations; `move` and `copy`, which no agent needs here. |
| D8 | The Markdown home has the front matter `se: {template: se-std/pugh@1.0.0, id, state}`. Then one fenced block ` ```se:pugh ` holds the instance as YAML, in the template's field order. The writer is canonical: one instance gives one byte sequence. | The OBS shape; StrictDoc's fixed order; the person's colon namespace (handover decision 4). | JSON in the fence: harder to read in Obsidian. |
| D9 | The HTML adapter writes one file. Own CSS and code are inline, and the style tokens are CSS custom properties. The instance is in `<script type="application/json" id="se-instance">`, with `<!--`, `<script` and `</script` escaped. A `<meta>` holds template, version, instance ID and base hash. It draws the matrix: criteria rows with weights, candidate columns with marks and reasons, totals, and the suggested candidate. No CDN library is needed for this. | R8 and the report's HTML adapter. | A CDN table library: nothing here needs one. |
| D10 | An HTML pull reads only the data block and its hash. SET1.1 offers it as a test path and through `doc/get --from <html>`; pull of edits made in the page is out of scope. | R6's identity test needs it. | Parse the visible page. |
| D11 | History: each accepted write appends one line to `<home without .md>.history.jsonl`. The line holds the hash of the canonical JSON, the parent hash, `template@version`, actor, cause (`create`, `patch`, `edit`), time and the canonical JSON. The project's Git keeps it. | Small and Git-friendly (R11). `log`, `diff` and `revert` come with step 8. | A folder per instance: many small files. |
| D12 | The layout vocabulary starts with the nodes Pugh needs: `document`, `section`, `field`, `matrix`. A layout refers to content by JSON Pointer. | The report's open point settled: an own vocabulary for documents (R7). | JSON Forms' UI schema: built for forms, not documents. |
| D13 | The requests: `doc/create` {template, path, state, instance} → {id, hash, state} or errors; `doc/patch` {path, patch} → {hash, state} or errors; `doc/get` {path} → {template, state, hash, instance}; `doc/render` {path, out} → {out, coverage}. Errors are one message type `doc-errors`: a list of {path, rule, observed, allowed, example, remedy}. The command word for people is `se doc`; the agent gets the MCP tools from the registry. | One generic write path, not one tool per template (report: tool limits). | A tool per template. |
| D14 | The golden test compares the matrix part of the rendered example with the stand-in mock, by structure and text. It compares the table's header, each row's cells and the suggestion line. | The mock is the OBS page, which holds much more than SET1.1 draws. | Byte equality with the whole OBS page. |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Create | an agent; a person | MCP tool from the registry; CLI `se doc create <template> <path> --state draft\|complete < instance.json` | `doc/create` {template, path, state, instance} | {id, hash, state}, or `doc-errors` |
| Patch | an agent; a person | MCP tool; `se doc patch <path> < patch.json` | `doc/patch` {path, patch (RFC 6902, may `test` `/_hash`)} | {hash, state}, or `doc-errors` |
| Get | an agent; a person | MCP tool; `se doc get <path>` | `doc/get` {path} | {template, state, hash, instance}; a home file that a person broke gives `doc-errors` and the last good snapshot |
| Render | an agent; a person | MCP tool; `se doc render <path> [--out file.html]` | `doc/render` {path, out} | {out, coverage: []} |
| Home | the person, Obsidian | file `<path>.md` in the project | front matter `se:` and one ` ```se:pugh ` block | - |
| History | SE; the person reads | file `<path>.history.jsonl` | one snapshot per line | - |
| HTML page | the person | file `<out>.html`, opened from disk | - | the matrix; the instance in `#se-instance` |
| Responder | the daemon | `hub.Host.Each` part `sedoc` in `se/cmd/se/` | the four requests | as above |

## Tests

In memory, unless named:

- T1 `TestPughExamplesPass`: every valid example of `se/std/pugh` passes the gate as `complete`.
- T2 `TestPughInvalidExamples`: each invalid example gives its expected error. A mark of 3 gives path
  `/candidates/1/marks/cost/mark`, observed `3`, allowed `-2, -1, 0, 1, 2`. An unknown criterion key in `marks`
  gives the criterion keys as allowed values. An unknown field gives "unknown field".
- T3 `TestDraftMayMissNotBreak`: a draft with no candidates passes; a draft with a wrong mark is refused; `complete`
  with a missing candidate names the field in its remedy.
- T4 `TestPatchAllOrNothing`: a patch of three operations, the third wrong, changes nothing; a `test` of a stale
  `/_hash` is refused.
- T5 `TestHomeCanonical`: home to instance to home is byte for byte the same for every example.
- T6 `TestHomeHTMLHome` (card): every example, home to HTML to home, is byte for byte the same.
- T7 `TestGoldenPugh` (card): the rendered first example matches the stand-in mock's matrix (D14).
- T8 `TestBrokenHomeKeepsLastGood`: a home file edited to a wrong mark gives `doc-errors` on `doc/get`, and the
  last good snapshot stays the truth.
- T9 `TestHistoryLine`: create and two patches give three lines with correct parents.
- T10 `TestRequestsOnTheHub`: the four requests through a fake hub with the `sedoc` part.
- Real R1 (`SE_REAL=1`, card) `TestRealAgentCreateRefuseFix`: `claude -p` with SE's plugin and the real daemon is
  asked to create a given Pugh matrix and to write the mark 3 first. The MCP answer refuses with the allowed values;
  the agent writes a right mark. The home file passes T5, and its history holds no refused write.

## Open

- P1: the four requests and `doc-errors` are a contract change. → mb-89/SE#2742
- P2: two states, draft and complete (the report asks the person). → mb-89/SE#2742
- P3: the OBS look as the stand-in mock until the person approves one. → mb-89/SE#2742
- The name `se-std` is still a proposal (handover open point). → mb-89/SE#2744
- PS2's work-item templates (`se/internal/templates`) and SE templates are two template systems. Step 5 (issue and
  package cards) should move the work-item templates into SE templates and remove the old path (DEC-U52).
  → new card: Work-item templates as SE templates
- `se/cmd/se/` gets one more daemon part. → mb-89/SE#2760 (MOD1.12)

## Red

- T1 to T10 do not compile without `se/internal/sedoc` and `se/std`.
- The gate's first form, CUE's `Validate` on the whole instance, gave only the bad weight: mark 3, the unknown key
  `colour` and a wrong datum were not reported. That is why the gate walks the instance and repeats (see below).
- Live, before the daemon part: `se doc create` says "not built yet: no element of this build answers doc/create".

## Design output

### For the person

1. An agent now writes a Pugh matrix only through SE. A wrong value is refused with its place, the value, the
   allowed values and a remedy, for example `/candidates/1/marks/cost/mark is 3; allowed: -2, -1, 0, 1, 2`.
   Nothing is written then.
2. The matrix lives in `<path>.md` (front matter `se:` and one block ` ```se:pugh `), with
   `<path>.history.jsonl` beside it. `se doc render` writes one HTML page that reads back to the same matrix.
3. **Please look at the stand-in mock** `se/std/pugh/mock.html` (P3). I drew it by hand in the OBS matrix look for the
   example `transport.json`. The golden test T7 compares the rendered page with it.
4. Two states as proposed (P2): `draft` may miss values, `complete` has them all.
5. Live: a real `claude -p` with SE's MCP server sent the mark 3, read the refusal, and wrote 2. The document's
   history holds only the right write.

### What was built

- `se/std/` (package `std`, embedded): `structure/structure.cue` (document, section, field, matrix),
  `style/tokens.json` (DTCG), `pugh/content.cue`, `pugh/layout.cue`, 2 valid and 4 invalid examples with the expected
  errors, and `pugh/mock.html`.
- `se/internal/sedoc/`:
  - `template.go`: `Load` reads a template of se-std.
  - `gate.go`: `Check` gives each wrong field with the allowed values, the example value and a remedy.
  - `patch.go`: JSON Patch add, remove, replace and test; a test of `/_hash` checks the base.
  - `home.go`: the canonical Markdown home, `ReadHome`, `Hash` and the snapshot line.
  - `html.go`: `Render` (inline CSS from the tokens, the matrix with totals and the suggestion, the data block)
    and `Pull`.
  - `service.go`: the four requests, the history, the last good snapshot, and `Owners`.
  - `module.yaml`: the commands `doc create`, `doc patch`, `doc get` and `doc render` (shell and MCP tool).
  - `examples.cue`: the contract examples and error cases.
- `se/cmd/se/sedoc.go`: the daemon part `documents`, which answers in each workspace through `Host.Each`.
- `se/internal/app`: the shell (`se doc …`) and `se mcp` count the four requests as answered while the hub is on.
- `se/internal/hub/daemon.go`: a client's workspace now opens before the register's reply, so the first `doc` call
  finds its responder.
- `se/internal/io/files`: the owner key `/` (`files.Root`) owns every path that no other key names. sedoc's files
  door has it, so a document may not go into another element's folder.
- Contracts (authorized P1): 4 requests in the catalog and in the chapter 6 record. The instance `sedoc`
  (element Documents, outside thing `se-documents`, through the files door). Call ports for the shell and the agent.
  `cases.json`, `contracts.md` and `verification.md` are written again. The cut `ch6/i2/packages.yaml` gets the group
  SET1 with SET1.1, which owns the four names.
- Tests: T1 to T10 in `se/internal/sedoc/`, R1 `TestRealAgentCreateRefuseFix` in `se/cmd/se/` (`SE_REAL=1`).

### Differences from the design input

- D13's message type `doc-errors` is not built. Errors travel as the hub's refusal (Q5): the cause and the remedy
  name each field with its allowed values, and `detail.errors` holds the list {path, rule, observed, allowed,
  example, remedy}. The MCP tool and the shell already show refusals, and no new generated type was needed. The
  answers are `answer` messages; `lines[0]` holds the document and its hash as JSON.
- D6: the gate does not call `templates.Check`; its walk stops at lists, and the Pugh matrix is lists. It keeps
  the idea: each field is checked alone against the template unified with the rest of the instance. Wrong fields
  are removed and the check repeats (at most 6 rounds) until the list stays the same, so a wrong weight does not
  hide the marks.
- `instance` and `patch` are text inputs (JSON text): only text inputs read `-` and `@<path>` in the shell. The
  contract also accepts an object.
- `doc/patch` takes `state` to move a draft to complete.
- The document ID is the home's file name without `.md`.
- The layout draws the matrix and each candidate's "what". The suggestion is the highest total; when the datum is
  highest, the page says "Keep <datum>: nothing beats it".
- R1 registers `se mcp` with `--mcp-config` instead of installing the plugin.

### Findings

- The cut's scripts `plan67.py` and `red68.py` stop with `KeyError: 'MSG1.4'`. That is not caused by this card.
  → new card: plan67 and red68 read the MOD1 packages
- Field names that the template takes from the instance (the criterion keys) are ordered by their first mention in
  the instance, which is a heuristic. → no issue: correct for Pugh; SET1.2 can give the layout an explicit order
- An agent passes the instance as JSON text through MCP. → no issue: it works (R1); an object input needs `-` and `@`
  for the `any` type in the command line, which is SET1.2's call
- The two template systems (PS2 work items, SE templates). → new card: Work-item templates as SE templates (already
  named in the design input)

### Decided without a person

- Errors as a Q5 refusal with `detail.errors`, not a new message type.
- P2: two states, as the design input proposed.
- P3: the stand-in mock is drawn by hand from the OBS figure's matrix (`table.pugh-matrix`, the totals row, the
  "Suggestion:" line). The OBS page draws its matrix by script, so its file holds no table to compare.
- The owner key `/` in the files door, and the outside thing `se-documents`, so `items` stays the one owner of
  `project-files`.
- The register opens the workspace before it replies (a change to HUB1.9's order).
- The group SET1 with SET1.1 in the chapter 6 cut, so verify65 finds an owner of the four names.

### Time

estimate_min: 400 (my guess at design time). I did not measure the time.
