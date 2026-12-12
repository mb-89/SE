# Step 4.4, iteration 2: morphological box and candidates (proposal)

Fixed blocks in every candidate: the hub (embedded NATS, CR-15), the RUNME script, the call listener, Go, Git, YAML,
no CI, child sessions. Options: [options.md](options.md). No scores here; 5.1 judges.

## The box

| Row | A: Today's SE, rewired (baseline) | B: Plain files | C: Git-native | D: Borrowed frameworks |
|---|---|---|---|---|
| 2 Person and pages | Local review server | Go templates, one self-contained HTML file per page | JSON Schema form library inlined in one file | JSON Schema form library inlined in one file |
| 3 Agent binding | Settings files and hooks written by RUNME | Plugin: agent file, hooks, MCP server | MCP first, findings ride on answers; hooks only for guards | Agent Skills plus MCP |
| 4 Record and state | Commits as events (checkpoint trailers) | Append-only event file, union merge | Events and claims in Git refs | beads |
| 6 Process engine | Old guidance notes and templates | Own step library and chapter manifests | Own step library; Agent Skills as the loader | Task runner as the step graph, Agent Skills |
| 7 Settings and guards | Old hook gate and switches | Layered YAML; harness hooks plus Git hooks | Layered YAML; Git hooks plus harness hooks | Layered YAML; hook manager (lefthook) |
| 8 Checks, trace, tests | Own Go checks; `go list -deps` | JSON Schema in Go, Vale, quack-style trace, expectations as tests | CUE templates, quack-style trace, expectations as tests | StrictDoc or OpenFastTrace, Vale, testmon/Go cache |
| 9 Landing and flow | Integrator lands with a local verdict | Local merge train | Claims as refs; `merge-tree` check before landing | Plan as GitHub issues; changesets for release |
| 10 Learning | Transcripts read at the retro | Transcripts, notes artifact, field report | Same as B, plus a repeated-sequence miner | Transcripts and an outside usage tool (ccusage) |

## Fit check (pairs that exclude each other)

| Pair | Reason |
|---|---|
| Row 3 "MCP only, no hooks" with any guard that refuses an action before it runs | Without hooks nothing can refuse the agent's own shell call (DEP4); C keeps hooks for guards for this reason |
| Row 4 "append-only file, union merge" with landing through a hosted merge | Hosted platforms do not run merge drivers; fine here, since landing is local (DEC15) |
| Row 8 "StrictDoc or OpenFastTrace" with "everything SE ships or tests is Go" | They need Python or Java on the machine; allowed only as outside tools RUNME installs (D carries this doubt) |
| Row 2 "local review server" with colleagues who do not use SE (IF5) | A colleague has no server; A exports files as well |

## Candidates

**A Today's SE, rewired.** The iteration 1 binary, put on the hub. Seams: checkpoints as the event record; the old
gate as guards. Leans on: what exists. Feasibility: shipped parts; the rewiring onto the hub is new.

**B Plain files.** Everything a person or colleague touches is a file: pages, events, settings, templates. Seams: the
event file's merge; one HTML file carries a form and its answers. Leans on: A18 (comments merge back), union merge.
Feasibility: the merge train and the save-into-file form are ideas.

**C Git-native.** Git is the database: events and claims in refs, merges tested before checkout. Seams: refs must be
pushed and fetched by everyone; CUE adds a language. Leans on: grite's approach (shown, June 2026). Feasibility: in
doubt on Windows Git versions and on hosts that hide custom refs.

**D Borrowed frameworks.** Use what others built: beads, a task runner, StrictDoc, GitHub issues. Seams: four outside
tools, each with its own format. Leans on: A11 (stable outside interfaces). Feasibility: shipped parts; the one-language
rule is bent.

Options no line uses: Copier update for version moves, the cockpit as a Claude artifact (optional view only). Open again
at 5.3.
