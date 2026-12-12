# Chapter 4 Candidates: method and first pass on SE

## Chapter intro
Steps after quack v3's gate M4 "candidates" (`rigor_matrix/rows/M4_*`), with merges. Accepted by the person, 7 Dec.
- 4.1 Function structure: functions as transformations of typed flows, each serving an F requirement or enabling another function. The function DSM follows from the flows; its clusters are the rows of 4.4.
- 4.2 Decision criteria: the value propositions, filled up to 11 with rated requirement groups, ordered by pairwise comparison and weighted before any candidate exists.
- 4.3 Option search: the heavy research step. For each function cluster, the finders search for options: prior art and benchmarks, TRIZ, analogy, trimming (not doing it at all), heuristics, SCAMPER, probes. Each finder runs or is skipped with a named reason.
- 4.4 Morphological box: one row per function cluster, its options in the cells. It marks which options do not fit together. Each candidate is a consistent line through the box, chosen with judgment, with one card: how it works, its seams, what it leans on.
- Gate 4 approves the candidate set, never a winner. The Pugh matrix (5.1) evaluates it.

**Goals** (draft)
- Real alternatives: outside frameworks, and the option of not building a part, sit in the box beside our own designs.
- No favourite built in: no function names a technology, and the criteria and weights stand before the first candidate.
- Each candidate is judged on what the value propositions need, through the requirements.
- Lean: options and candidates only at the grade of detail that shows feasibility.

**Passes when** (draft)
- every step above has its outputs
- each function serves a requirement or enables another function, each F requirement has a function, and no function names a technology
- each flow is typed, has a producer and a consumer, and joins matching types
- each criterion traces to a value proposition or a requirement group, with its weight fixed before the candidates
- each cluster has options from prior art, and trimming was tried
- each excluded pair in the box has a reason, and each candidate is a consistent line through it
- the set has two or more candidates, or says why not

## Step models
| 4.1 Function structure | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - Chapter 3: requirements<br>- Chapter 2: context diagram, use cases<br>- RAID register: assumptions<br>- The person: answers |
| Inputs | - F requirements: what the functions must do<br>- IF requirements and the context: the boundary flows<br>- Use cases: the order of the flows |
| Process | 1. Black box: SE's overall function with its boundary flows.<br>2. Open the box: each function turns an input flow into an output flow (verb plus noun). Each flow has a type: an artifact or a signal, with its format. State sits in stores.<br>3. Join the functions where an output's type matches an input's type.<br>4. Derive the function DSM from the joins, by tool. Take the bus out first: the message types a third or more of the functions write or read become design rules. Cluster the rest to propose modules (Methods: Clustering a structure); the clustering numbers propose groups, they do not score a structure (5.5 scores it by change impact: Methods, Scoring a structure). Confirm or move each function.<br>5. Close the flows: each flow has a producer and a consumer. Gaps go back to chapter 3.<br>6. Search units: the main functions, at most about 20. Merge two functions in one module when one only restates a requirement or they share a narrow type nothing else reads. More than 20 after merging: look at the structure again. |
| Outputs | - Function structure: functions, typed flows, stores<br>- Function DSM (derived, never drawn by hand)<br>- The bus (design rules) and the modules, with ties inside, modularity and the types crossing<br>- Search units, with each merge and its reason<br>- Gaps: missing or changed requirements<br>- Renames count: functions that only restate one requirement |
| Customers | - 4.3 Option search: options per search unit<br>- 4.4 Morphological box: search units as rows, grouped by module; flow types show which options fit together<br>- 5.5 Element structure: crossing flows and shared stores become interfaces<br>- Chapter 3: the gaps |
| Enablers | - Method cards: Function structure, Clustering a structure (Methods page)<br>- Tools: DSM derivation and clustering<br>- Validators: flow closure, matching types, output differs from input, every F requirement has a function<br>- The person, for the clusters |
| Why the step pays | Requirements say what a person gets, not what passes inside SE. Only the typed flows give the interfaces (5.5) and the clusters (4.4). The step also finds functions no requirement names, and gaps in the requirements. |
| Skip rule | Skip 4.1 when most functions only restate one requirement, every function has a requirement, flow closure finds no gap, and the system is likely one element. Then the box rows are the requirements. |

| 4.2 Decision criteria | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - Chapter 1: goal system, value propositions<br>- Chapter 3: requirements<br>- RAID register<br>- The person: the judgments |
| Inputs | - Value propositions with their measures: the seed<br>- Requirements with their From trace: the groups<br>- RAID register: impact and probability per source |
| Process | 1. Seed: each value proposition is one criterion, with the requirements that trace to it. The vision is the same for every candidate: no criterion.<br>2. Fill up to 11: group the other requirements by their shared source (a risk, a dependency, a use case). A rating function gives each group its importance and difficulty, H/M/L, from data already collected (for a RAID source: its probability and impact). The person can change the function's weights. Take (H,H), then (H,M) and (M,H).<br>3. Each criterion gets a definition and how it is judged.<br>4. Order by pairwise judgments. The agent proposes, with a reason per place; the person decides.<br>5. Weight: two lines through the order give three bands; the band gives the weight.<br>No requirement is scored alone: 5.6 checks the winner against every requirement.<br>All before any candidate exists. |
| Outputs | - Criteria table: name, definition, how judged, source, requirement ids, ratings, weight<br>- The order, each place with its reason<br>- Groups left out, with their ratings<br>- Findings: cycles, unjudged pairs, a criterion that lost every pair |
| Customers | - 5.1 Pugh matrix: criteria and weights<br>- 5.3 Graft check: what "better" means |
| Enablers | - Method cards: Decision model, Prioritization (Methods page)<br>- Comparison tool: asks only the pairs not yet implied (10 to 26 questions for 11 criteria), computes the order, flags cycles<br>- The person, for every judgment |
| Why the step pays | Nobody can score every option on every requirement. The criteria are the few that tell candidates apart, fixed before any candidate exists, so nobody can tune them to make a favourite win. Requirements give no weights. |
| First pass on SE | - Value propositions (7): Guidance, Tools, Guardrails, Speed, Lean output, Modularity, Without an agent.<br>- Fill (4): Test cost (R1: F27, F29, F30, C6, Q11) H,H · Harness portability (DEP1, DEP4: IF1, Q13, C1) H,H · Version moves (Q6, F18, F3) H,H · State and recovery (UC2: F4 to F6) H,M.<br>- Left out: Foreign projects (UC6: F13, F14, Q3, Q16) M,M · Install (UC1: F1, F17, IF2, Q7, Q12) M,L.<br>- To check: Test cost overlaps Speed (R1 is a speed risk).<br>- Prior art, nothing invented: criteria from the primary needs, weighted scoring (Ulrich & Eppinger); importance × difficulty in H/M/L (ATAM utility tree); architecturally significant requirements (Chen, Ali Babar, Nuseibeh 2013); mandatory and enhancing criteria that separate the options (NASA handbook 6.8). |

| 4.3 Option search | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 4.1: search units, modules and typed flows<br>- 4.2: criteria and knock-outs<br>- The outside world: papers, products, open repositories, catalogs<br>- Old systems: quack, kern, old SE<br>- The person: options they know |
| Inputs | - Search units with their flow types: what an option must take in and give out<br>- Modules: for the wider passes<br>- Criteria: what makes an option worth a cell<br>- Requirements: what prunes an option<br>- What exists today: the baseline and its parts |
| Process | 1. Per search unit, run every finder; options are not capped. One session per module works through its units, for speed only. Each searches a different way:<br>- prior art: written down or shipped, our old systems included<br>- TRIZ: a contradiction that looked impossible<br>- analogy: the problem solved in another field<br>- trimming: do not do it at all<br>- heuristics: old engineering rules<br>- SCAMPER: change what exists<br>- probe: the cheapest runnable try, to see if it is an option at all<br>2. A finder may be skipped, with a named reason.<br>3. Record each option: what it does, its source, its flow types in and out, and its evidence: shipped, shown, described, or only an idea.<br>4. Merge duplicates. Prune what breaks a requirement, with the reason.<br>5. Two wider passes: products that cover a whole module, and products that cover units in two or more modules.<br>6. Challengers: an option that covers units in two or more modules. Run 4.1 again with those units merged and show the person the clustering numbers before and after; the person may change the structure before the box is drawn. The modules are a result of the search, not a fence around it.<br>The search gives no scores: an agent that knows the score writes options that earn it. |
| Outputs | - Option list per search unit: name, what it does, source, flow types in and out, evidence<br>- Pruned options, each with its reason<br>- Coverage: search unit × finder, with the count or the skip reason<br>- The two wider passes<br>- Challengers, with the clustering numbers before and after |
| Customers | - 4.4 Morphological box: options fill the cells; flow types feed the fit check<br>- 5.3 Graft check: the whole list, pruned options included<br>- 5.4 Decision records: the roads not taken<br>- Gate 4: coverage shows the search was wide |
| Enablers | - Method cards for the seven finders (quack v3 has them)<br>- Web search and researcher workers: as many in parallel as the configuration allows (C3 allows one today)<br>- Validators: each option has a source and flow types; each coverage cell has a count or a reason<br>- The person, for options they know |
| Why the step pays | One agent asked for "options" finds the obvious ones. Each finder searches a different way, and an agent can run each catalog to the end. Without the step, the box holds near-twins and the Pugh matrix compares variants of one idea. Coverage tells the gate an empty cell from a search nobody did. |
| Skip rule | Skip the search for a search unit with one obvious option that meets every requirement, when nobody proposes a second. It enters every candidate as a fixed block. Skip a finder only with a named reason. |

| 4.4 Morphological box | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - 4.1: search units, modules, flows, function DSM<br>- 4.3: options with their flow types<br>- Chapter 3: requirements<br>- What exists today<br>- The person: fit judgments |
| Inputs | - Search units: the rows, grouped by module<br>- Options: the cells<br>- Flows between clusters: which rows must fit<br>- Flow types of each option: in and out<br>- The baseline as a line |
| Process | 1. Rows: the search units of 4.1, grouped by module (at most about 20). Cells: the options of 4.3. A unit with one option is a fixed block, not a row. A challenger the person did not take is drawn as a line of its own.<br>2. Fit check, by tool first. Two rows need a check only where they exchange a flow. There, the producer's output type must match the consumer's input type. The person judges what the types cannot decide (Ritchey: cross-consistency). Each excluded pair gets a reason.<br>3. Lines, by judgment: the agent draws the lines that make sense together, never a strange line only to use an option. What exists today is one line. Lines are not checked against every requirement: 5.6 checks the winner. Options no line uses are listed: likely useless or worse, open again at 5.3. The person may draw more lines, for example to use the box for ideas.<br>4. Write each candidate: how it works, the seams between its options, what it leans on, and its feasibility: in doubt where an option is only described or an idea, or a seam was never built. New assumptions go to RAID.<br>No scores here: 5.1 judges. |
| Outputs | - The box: rows, options, fixed blocks<br>- Excluded pairs, each with its reason (tool or person)<br>- Candidates: each a line through the box, with how it works, its seams, what it leans on and its feasibility doubts<br>- Options no line uses<br>- New RAID assumptions |
| Customers | - Gate 4: the candidate set<br>- 5.1 Pugh matrix: the candidates; the baseline line is the datum<br>- 5.3 Graft check: the box, its exclusions, the unused options<br>- 5.5 Element structure: the winner's seams become interfaces<br>- RAID register |
| Enablers | - Method card: Morphological box (Zwicky; Ritchey's cross-consistency)<br>- Tools: fit check by flow type; the list of options no line uses<br>- Validators: each row is a search unit, each option has a source, each exclusion a reason, each candidate is a consistent line<br>- The person, for the fits types cannot decide and for the lines |
| Why the step pays | The box shows the whole space and which parts cannot combine. Without it, the candidates are the first ideas, and the graft check has nothing to look back at. The excluded pairs are the only record of why a combination was never drawn. |
| Skip rule | No box when only one row has more than one option: the options of that row are the candidates, each with the fixed blocks. |

| Gate preparation (every chapter) | Step model: suppliers, inputs, process, outputs, customers, enablers |
|---|---|
| Suppliers | - The chapter's steps: their outputs<br>- The kickoff: the chapter's goals<br>- The gate: its Passes when and its review rounds |
| Inputs | - The chapter's outputs<br>- Passes when<br>- The review rounds the gate runs |
| Process | 1. Check each Passes-when item against the outputs; fill the gaps.<br>2. Run the gate's review rounds on the own work, and fix each finding.<br>3. Prune: remove what no consumer needs, and each repeated fact. No drafts stay.<br>4. Check the handover: a fresh agent can go on from the written outputs alone. Nothing lives only in the context.<br>5. List each Passes-when item with a link to its evidence.<br>Then the gate starts outside reviewers, each with a fresh context. |
| Outputs | - The chapter's outputs, cleaned<br>- Passes when, each item with a link to its evidence |
| Customers | - The gate's reviewers: outside agents with a fresh context<br>- The next chapter's fresh agent<br>- The person, for the verdict |
| Enablers | - Gate review method (this page)<br>- Validators: form, links, traces<br>- Prose review rules<br>- The usefulness test of the step model |
| Why the step pays | The gate aims to pass without findings. A finding the author fixes costs less than one an outside reviewer must load the whole chapter to find. Pruning also keeps the next agent's reading short. |
| Skip rule | No skip. For a small chapter it is a short pass. |

## Outputs of the first pass
### 4.1 Function structure

| ID | Function | Serves | In | Out |
|---|---|---|---|---|
| f01 | Install SE | F1, F3, IF2, Q7, Q12 | install-cmd, package, se-release, confirm, installation | installation, upgrade-list, install-report |
| f02 | Register SE as an agent | IF1, F1 | installation | harness-entry |
| f03 | Remove SE | F17, Q16 | uninstall-cmd, installation | install-report, harness-entry |
| f04 | Measure the machine | F20 | installation | perf-factor |
| f05 | Start a session | F1, F2 | session-start, installation | identity, session |
| f06 | Tell the project mode | F13, F14 | session, repo | mode, house-rules |
| f07 | Create the project repository | F4 | problem, mode | repo |
| f08 | Keep projects on SE's version | F18, Q6 | installation, state | state, repo |
| f09 | Record the project state | F5 | step-done, repo | state, handover, remote-repo |
| f10 | Restore the project state | F6 | session, state, handover | state-report |
| f11 | Propose the next step | F7 | next-q, state, installation | proposal |
| f12 | Load a step's guidance | F8, F13 | go, installation, mode, house-rules, corrections, config | step-context |
| f13 | Ask and record decisions | F8 | step-context, answer | question, decisions |
| f14 | Keep corrections | F8 | correction | corrections |
| f15 | Explain the guidance | F9 | explain-q, step-context | explanation |
| f16 | Work through a step | F8, IF3, C2 | step-context, decisions, tool-result, work-result, repo | step-output, step-done, tool-call, work-order, test-q, land-q |
| f17 | Hand work to workers | C1, C2, C3, C4 | work-order | work-result |
| f18 | Answer during long work | F19 | message, state | reply |
| f19 | Run a tool | F8, F33, C5 | tool-call, installation, repo | tool-result, repo |
| f20 | Guard manual steps | F28 | agent-action, installation, config | agent-notice, finding |
| f21 | Watch the work | F10, F8, F14 | agent-action, repo, mode, config, installation | finding |
| f22 | Review prose | F32 | step-output, installation | finding |
| f23 | Trace requirements | F31 | repo | trace, finding |
| f24 | Keep findings | F10, Q14 | finding | findings, agent-notice, op-log |
| f25 | Select affected tests | F29 | test-q, repo, results | test-set |
| f26 | Run tests | F29, F30, F27, C6 | test-set, config, perf-factor | results, finding |
| f27 | Switch a rule off | F11, F12 | switch-q | config |
| f28 | Land a change | F26, C7 | land-q, findings, repo | landing, repo |
| f29 | Check a release | F15 | release-q, repo, results, installation | release-report, finding, overhaul-due, test-set |
| f30 | Tag a release | F16, Q9 | release-ok, findings, config | tag, repo |
| f31 | Extract step costs | F21 | agent-log | step-log |
| f32 | Run a retro | F22 | landing, step-log, op-log, findings, config, raid, repo | retro, raid, repo, overhaul-due |
| f33 | Propose a tool | F23 | retro | tool-proposal |
| f34 | Build a tool | F24, C5 | tool-proposal, accept | installation |
| f35 | Run an overhaul | F25 | overhaul-due, step-log, op-log, config | overhaul |

| Flow | Kind | Type | From | To |
|---|---|---|---|---|
| install-cmd | S | install line, optional version | person | f01 |
| uninstall-cmd | S | uninstall command | person | f03 |
| package | A | package from an official source | packages | f01 |
| se-release | A | SE release, tagged | se-repo | f01 |
| confirm | S | yes or no | person | f01 |
| upgrade-list | S | list of upgrades | f01 | person |
| install-report | S | message: done, or cause and remedy | f01, f03 | person |
| installation | T | SE installation: guidance, templates, tools, monitors, process model, versioned | f01, f34 | f01, f02, f03, f04, f05, f08, f11, f12, f19, f20, f21, f22, f29 |
| harness-entry | A | agent registration in a harness | f02, f03 | harness |
| perf-factor | T | machine performance factor, number | f04 | f26 |
| session-start | S | session event | harness | f05 |
| identity | S | message: SE agent, documentation link | f05 | person |
| session | S | running SE session | f05 | f06, f10 |
| repo | T | project repository: files and history | f07, f08, f19, f28, f30, f32 | f06, f09, f16, f19, f21, f23, f25, f28, f29, f32 |
| remote-repo | A | pushed repository | f09 | remote |
| mode | S | project mode: SE or foreign | f06 | f07, f12, f21 |
| house-rules | A | house rules: written, or read from code and history | f06 | f12 |
| problem | S | person's words | person | f07 |
| state | T | project state: steps done, open work, SE version | f08, f09 | f08, f10, f11, f18 |
| handover | A | handover note, Markdown | f09 | f10 |
| state-report | S | message: what is done, where work goes on | f10 | person |
| next-q | S | question: what next? | person | f11 |
| proposal | S | message: one next step, or done | f11 | person |
| go | S | agreed step, or the person's own instruction | person | f12 |
| step-context | A | guidance and tool list for one step | f12 | f13, f15, f16 |
| question | S | question for missing information | f13 | person |
| answer | S | person's answer or decision | person | f13 |
| decisions | T | decision records, Markdown | f13 | f16 |
| correction | S | person's correction | person | f14 |
| corrections | T | kept corrections | f14 | f12 |
| explain-q | S | question: which guidance? | person | f15 |
| explanation | S | message: guidance in use | f15 | person |
| work-order | A | work brief for a worker | f16 | f17 |
| work-result | A | worker report and changes | f17 | f16 |
| message | S | person's message during work | person | f18 |
| reply | S | answer within 1 minute | f18 | person |
| step-output | A | step output: Obsidian Markdown, code, models | f16 | f22 |
| step-done | S | event: step finished, compaction, gate | f16 | f09 |
| tool-call | S | tool invocation with arguments | f16 | f19 |
| tool-result | A | tool output, with corrections made | f19 | f16 |
| agent-action | S | command or file change about to happen | harness | f20, f21 |
| config | T | project configuration: rules on or off, refuse or warn per tool, background tests, SE version | f27 | f12, f20, f21, f26, f30, f32, f35 |
| finding | A | finding: severity, action, remedy | f20, f21, f22, f23, f26, f29 | f24 |
| findings | T | open findings | f24 | f28, f30, f32 |
| agent-notice | S | finding or refusal passed to the agent | f20, f24 | harness |
| switch-q | S | request to switch something off | person | f27 |
| test-q | S | tests the agent asks for | f16 | f25 |
| test-set | A | affected tests | f25, f29 | f26 |
| results | T | test results per test and input hash | f26 | f25, f29 |
| land-q | S | request to land a change | f16 | f28 |
| landing | A | change on the default branch, or refusal | f28 | f32 |
| release-q | S | request to release | person | f29 |
| release-report | S | message: what passes, what does not | f29 | person |
| release-ok | S | confirmation of the release | person | f30 |
| tag | A | release tag with the switched-off rules | f30 | remote |
| overhaul-due | S | event: overhaul due | f29, f32 | f35 |
| agent-log | A | harness transcript | harness | f31 |
| step-log | T | step times, commands, tokens | f31 | f32, f35 |
| op-log | T | SE operations and findings, timestamped | f24 | f32, f35 |
| trace | A | trace: requirement to design, code and tests | f23 | person |
| raid | T | RAID register | f32 | f32 |
| retro | A | retro report | f32 | f33, person |
| tool-proposal | A | tool proposal | f33 | f34, person |
| accept | S | yes to a proposal | person | f34 |
| overhaul | A | overhaul report: what to switch off | f35 | person |

### Clusters: the tool (quack v3 dsm.ts, Thebeau-style, fixed seed) proposed, two levels; the agent moved what is named. Rows of 4.4.

| Cluster | Functions | Moved, and why |
|---|---|---|
| K1 Install and remove | f01 Install SE, f02 Register SE as an agent, f03 Remove SE, f04 Measure the machine | f04 from the tests: it runs once per machine, at install; the tests only read its number. |
| K2 Session and project state | f05 Start a session, f06 Tell the project mode, f07 Create the project repository, f08 Keep projects on SE's version, f09 Record the project state, f10 Restore the project state, f11 Propose the next step, f18 Answer during long work | As the tool found. |
| K3 Step guidance | f12 Load a step's guidance, f13 Ask and record decisions, f14 Keep corrections, f15 Explain the guidance | The tool left four singles: they share only the step context. Joined: they serve one step for the person. |
| K4 Step work | f16 Work through a step, f17 Hand work to workers, f19 Run a tool | As the tool found. |
| K5 Checks | f20 Guard manual steps, f21 Watch the work, f22 Review prose, f23 Trace requirements, f24 Keep findings, f27 Switch a rule off | The tool left six singles: each sends findings to f24, a star it does not merge. Joined: one place for findings. |
| K6 Tests | f25 Select affected tests, f26 Run tests | f25, f26 from the tool's test cluster. |
| K7 Land and release | f28 Land a change, f29 Check a release, f30 Tag a release | f29 from the tests: the release uses test results, but it is a release. |
| K8 Learning | f31 Extract step costs, f32 Run a retro, f33 Propose a tool, f34 Build a tool, f35 Run an overhaul | f31, f32, f35 were singles; f33, f34 as found. Joined: they read the logs and change SE. |

| Flows from row to column | K1 | K2 | K3 | K4 | K5 | K6 | K7 | K8 |
|---|---|---|---|---|---|---|---|---|
| K1 Install and remove |  |  |  |  |  | 1 |  |  |
| K2 Session and project state |  |  | 1 |  | 1 |  |  |  |
| K3 Step guidance |  |  |  | 2 |  |  |  |  |
| K4 Step work |  | 1 |  |  | 1 | 1 | 1 |  |
| K5 Checks |  |  | 1 |  |  | 1 | 3 | 4 |
| K6 Tests |  |  |  |  | 1 |  | 1 |  |
| K7 Land and release |  |  |  |  | 1 | 1 |  | 2 |
| K8 Learning |  |  |  |  |  |  |  |  |

**4.1 findings**
- Checks (tool): 2 flows had no consumer (tag, trace). Fixed: the tag goes to the remote, the trace to the person. Now: every flow closed, every F requirement has a function, no function names a technology.
- Shared stores: the installation (14 functions) and the project repository (13). Left out of the DSM, since they would glue every cluster; they become interfaces in 5.5.
- Gaps for chapter 3: no requirement says a step writes its outputs in its template's shape (UC4 "produces outputs"); none says SE marks the projects it creates (UC6 needs the marker).
- Renames: 18 of 35 functions restate one F requirement. No skip: there are gaps, and the clusters show more than one element.
- Data and tools: `ch4/functions.json`, `ch4/step41.ts` on branch concept-research.

### 4.2 Decision criteria

| # | Criterion | Definition | How judged | Source | Requirements | Weight |
|---|---|---|---|---|---|---|
| 1 | Speed | The agent finishes good work faster than without SE; SE's own checks, tests and logs cost little time | Benchmark time at equal quality; time SE's checks take per landing | VP Speed + R1 group (P4, I5) | F33, Q1, Q2, F27, F29, F30, C6, Q11, Q14, Q15 | 3 |
| 2 | Guidance | The method loads with the agent; a correction sticks | Corrections made twice; guidance a step loads but does not use | VP Guidance | F8 | 3 |
| 3 | Guardrails | Output keeps its shape: warnings while working, strict at release | Improper work that lands or reaches a release | VP Guardrails | F10 (and F11 to F16, F26 to F28 by chapter 3) | 3 |
| 4 | Lean output | Output carries only what a requirement needs | Code and prose that no requirement needs | VP Lean output | F31, F32 | 3 |
| 5 | Tools | Frequent work runs as fast, deterministic tools | Time and tokens on boilerplate | VP Tools | C5, F8, F23, F33 | 2 |
| 6 | Removable rules | A rule or guardrail can go without touching others | Changes that a removal spans | R2 group (P3, I4) | F25, Q10 | 2 |
| 7 | Harness portability | SE works in Claude Code and Copilot, and a new harness needs no change to the guidance | Harness-specific parts | DEP1 group (P2, I4) | IF1, Q13 | 2 |
| 8 | Modularity | Components you choose, order and add without touching others' | Changes that span components; loaded parts not used | VP Modularity | none yet (gap) | 2 |
| 9 | Delegation | Long work runs in workers while the person can talk to SE | Reply time during long work; context carried across workers | A4 + UC4 group (P3, I4) | F19, C1, C2, C3, C4 | 1 |
| 10 | State and recovery | Stop at any point, go on anywhere, nothing done twice | Work lost after a killed session; time to resume | UC2 group | F4, F5, F6, F18, F26, C7, Q8 | 1 |
| 11 | Without an agent | A person can do every step without an agent, from a CLI and HTML forms | Steps a person cannot do without an agent | VP Without an agent | none yet (gap) | 1 |

| Group (source) | Importance | Difficulty | Score | RAID | Result |
|---|---|---|---|---|---|
| R1 | H | H | 6 | R1, R3, R4 | Merged into Speed: R1 is the speed risk |
| A4 | H | M | 5 | A4 | Merged with UC4 into Delegation |
| I1 | M | H | 5 | I1, A2 | Covered by Speed |
| R2 | H | M | 5 | R2 | Criterion 6 |
| UC4 | H | M | 5 | DEP4, A5 | Its own part (F19, C1 to C4) into Delegation; the rest is in Guidance, Guardrails, Lean output |
| A5 | M | M | 4 | A5 | Covered by Lean output |
| DEP1 | H | L | 4 | DEP1 | Criterion 7 (tie at 4, judgment: candidates differ most on the harness) |
| UC1 | H | L | 4 | DEP3 | Out (tie at 4): install differs little between candidates |
| UC2 | H | L | 4 |  | Criterion 10 (tie at 4) |
| UC9 | M | M | 4 | DEP4 | Out (tie at 4): mostly in Tools |
| DEP2 | M | L | 3 | DEP2 | Out: below the cut |
| UC10 | M | L | 3 |  | Out: below the cut |
| UC3 | M | L | 3 |  | Out: below the cut |
| UC5 | M | L | 3 |  | Out: below the cut |
| UC6 | M | L | 3 |  | Out: below the cut |
| UC7 | M | L | 3 |  | Out: below the cut |
| UC8 | M | L | 3 |  | Out: below the cut |

**4.2 findings and order**
- Rating function (tool, `ch4/step42.py`): importance from the RAID impact, or for a use case from its number of stories; difficulty from the highest probability of a RAID entry that names the group's requirements. H 3, M 2, L 1; score = importance + difficulty, weights 1 and 1, yours to change.
- Gap for chapter 3: no requirement traces to Modularity or Without an agent. They stay criteria, judged on the value proposition alone.
- Overlap found: the R1 group is the speed risk, so it joined Speed rather than count twice. A4 and UC4 shared C1 to C4: joined as Delegation.
- A four-way tie at score 4 (DEP1, UC1, UC2, UC9) for two places: decided by judgment, reasons in the table.
- Order: Speed first (the goal system's ruling and the top risk), then the bet's three (Guidance, Guardrails, Lean output); Tools serve Speed; the rest are enablers. Weights: three bands, 3, 2, 1.
- Guess: the order and the bands are mine; correct them. No candidate existed when this was written.

### 4.3 Option search

| ID | Finder | Option | What it does | Source | In → out | Evidence |
|---|---|---|---|---|---|---|
| K1.1 | prior art | Old SE: RUNME and session bootstrap (baseline) | Installs Git with winget or apt by hand. RUNME then installs Claude Code, uv and SE's binary. Each session start fills in anything missing. A second run installs nothing. | `SE@origin/main:docs/install.md` (Getting it running; Everything else arrives by itself), `scripts/bootstrap.sh` | install-cmd, package, se-release → installation, install-report | shipped (own use; Windows and Linux) |
| K1.2 | prior art | Claude Code plugin marketplace | A plugin bundles agents, skills, hooks and MCP servers. It installs as one unit from a marketplace and uninstalls the same way. | code.claude.com/docs/en/plugins-reference | installation → harness-entry (f02); uninstall-cmd → harness-entry removed (f03) | shipped |
| K1.3 | prior art | Copilot agent plugins and repo files | VS Code installs a plugin from source and reads `.claude-plugin/plugin.json`. Copilot CLI has `copilot plugin install`. Copilot reads repo hooks from `.github/hooks/*.json`. | docs.github.com/en/copilot/concepts/agents/hooks; `SE@origin/main:docs/install.md` (Install table) | installation → harness-entry (Copilot) | shipped |
| K1.4 | prior art | `uv tool install` / `uvx` (Spec Kit's way) | Installs a Python CLI from a git tag or PyPI into an isolated environment. Spec Kit pins a release tag from its own GitHub repository. Its `specify init --integration <agent>` registers it with Claude, Copilot and others. | github.github.com/spec-kit/installation.html | install-cmd, se-release → installation; installation → harness-entry | shipped |
| K1.5 | prior art | BMAD installer (`npx bmad-method install`) | Interactive installer with a non-interactive `--yes` mode. Has `--action quick-update` and `uninstall`, which removes chosen modules, IDE integrations or everything. | docs.bmad-method.org/how-to/install-bmad/ | install-cmd, confirm → installation, install-report; uninstall-cmd → install-report | shipped (v6.12 moves to `npx skills add`) |
| K1.6 | prior art | OS package managers: winget manifest, apt/.deb | Publishes SE as a native package and lets the OS manager handle install, upgrade and remove. | learn.microsoft.com/windows/package-manager; Debian policy | install-cmd, package → installation, upgrade-list | shipped (as tools); idea for SE |
| K1.7 | prior art | Dev container | A `devcontainer.json` declares the tools. Claude Code and VS Code Copilot run inside the container. | containers.dev | package → installation (per project) | shipped. Needs a container engine on the host. |
| K1.8 | prior art | Machine factor: env multiplier or measured benchmark | Multiplies time budgets by a factor for the machine. The factor is either set by hand (SaunaFS `..._TIMEOUT_MULTIPLIER`, OpenJDK `TIMEOUT_FACTOR`) or measured with a CPU and I/O benchmark (stx builder). | sources.debian.org/src/saunafs/5.1.2-1/tests/tools/timeout.sh; mail.openjdk.org net-dev 2025-08; swing.fit.cvut.cz stx-goodies-builder README | installation → perf-factor (f04) | shipped (in those projects) |
| K1.9 | prior art | Old SE host and metrics records | `host_size.py` measures what each host caps (a report only). `~/.se/metrics.jsonl` records wall time per command for each machine. There is no performance factor. | `SE@origin/main:docs/start.md#Host sizes`, `docs/running.md#Metrics` | installation → host report, step-log (per machine) | shipped (own use); partial for f04 |
| K1.10 | trimming | No installer: the harness plugin is the install | f01, f02, f03 become one plugin install and remove in each harness; SE brings no own installer | Claude Code and Copilot plugin docs (see prior art) | install-cmd, package → installation, harness-entry | shipped (as harness feature) |
| K1.11 | TRIZ | SE vendored and pinned in each project | Separation in space: the installation lives in the project, so the version and the project cannot drift (one per machine vs one per project) | idea; like lockfiles and .tool-versions (mise) | se-release → installation (per project), repo | idea |
| K1.12 | trimming | No machine factor: budgets relative to a reference task in the same run | f04 goes; a timing check compares a task with a fixed reference task run just before, on the same machine | heuristic: relative benchmarks (e.g. benchmark baselines in criterion, pytest-benchmark compare) | test-set → results (ratio, no factor) | described |
| K2.1 | prior art | Old SE: start report and catch-up (baseline) | The SessionStart hook prints "SE <version> started", refreshes SE and starts the core. Catch-up reads `.se/handover.md`, `git log`/`status`/`worktree list`, open issues and recent sessions, then sorts every worktree as live, stale, finished or superseded. | `SE@origin/main:docs/start.md#Start and refresh`, `guidance/se/catch-up/02-procedure.md`, v18 "handover is local" (`content-map/se.md`) | session-start → identity, session; state, handover → state-report | shipped (own use) |
| K2.2 | prior art | Harness session hooks plus default agent | Claude Code's `SessionStart` hook and `"agent"` setting, and Copilot's `sessionStart` hook, inject the identity and context at the start and on resume. | code.claude.com/docs/en/plugins-reference; docs.github.com/en/copilot/concepts/agents/hooks | session-start → identity, session | shipped |
| K2.3 | prior art | beads (`bd`) | A git-backed graph of issues with dependencies, stored in the repo. Agents ask it for ready, unblocked work instead of reading Markdown plans. There is a Claude Code plugin. | github.com/steveyegge/beads | step-done → state; next-q, state → proposal (f11) | shipped. The storage backend changed (JSONL+SQLite, then Dolt). |
| K2.4 | prior art | OpenSpec changes folder | `openspec/changes/<change>/` holds the open work. `openspec list` and `show` report it. `archive` merges finished deltas into `openspec/specs/` with a date. | github.com/Fission-AI/OpenSpec | step-done → state; state → state-report | shipped |
| K2.5 | prior art | Copier (`copier copy` / `copier update`) | Creates a project from a versioned template. Later, `copier update` replays template changes into the project, with the answers kept in `.copier-answers.yml`. | copier.readthedocs.io | problem, mode → repo (f07); installation, state → state, repo (f08) | shipped |
| K2.6 | prior art | Old SE: no pin, per-major upgrade guide | Projects do not pin SE. A breaking change reaches every project the next time SE works on it. `docs/upgrading.md` lists what each major broke, and `se update` / `refresh` updates the SE checkout. | `SE@origin/main:docs/method.md#The pin`, `docs/upgrading.md` | installation, state → state (f08) | shipped (own use; 24 majors in 3 weeks) |
| K2.7 | prior art | House rules from code: Claude Code `/init`, Spec Kit constitution | `/init` reads the codebase and writes CLAUDE.md. `/speckit.constitution` writes `memory/constitution.md` with the project's rules. | code.claude.com/docs/en/memory; github.github.com/spec-kit | session, repo → house-rules (f06) | shipped |
| K2.8 | prior art | Feedback budgets plus background work | Every command shows its first line within 1 s, and long work announces its phases. Work runs in a subagent or worker so the main session stays free to answer. | `SE@origin/main:docs/running.md#Feedback budgets`; Q v2 `se-v2-design.md#11. The phone loop` | message, state → reply (f18) | shipped (own use) |
| K2.9 | trimming | No state file: the state is read from the repository | f09 writes nothing extra: the state is which step outputs exist and the git log; the handover note stays only for what the files cannot say | Make-style: targets exist or not | repo → state (derived) | idea |
| K2.10 | analogy | Checkpoint commit per step (HPC checkpoint and restart) | Each finished step ends in a commit with a fixed message form; restore reads the last checkpoint | HPC checkpoint/restart; game save points | step-done, repo → state, remote-repo | described |
| K2.11 | TRIZ | Dispatcher session | Separation in time: the main session only talks and dispatches; every long task runs in a worker, so a reply never waits (f18) | Claude Code background agents; old SE feedback budgets | message, state → reply; work-order → work-result | shown (this session works so) |
| K2.12 | heuristics | Next step from the process model, not from the agent | f11 as a tool: the next step is the first step whose inputs exist and outputs do not | Make, build graphs; quack v3 process model | state, installation → proposal | idea |
| K3.1 | prior art | Old SE: guidance notes and templates (baseline) | Guidance lives in Markdown notes under `guidance/`. The template command prints the guidance first, once per session. Skills are generated from the notes. The decision deck brings decisions to the person through `templates/decision.md`. | `SE@origin/main:docs/guidance.md`, `guidance/decision/`, `docs/decision-deck.md` | go, installation → step-context; step-context, answer → question, decisions | shipped (own use) |
| K3.2 | prior art | Agent Skills (`SKILL.md`, loaded on demand) | The harness sees only each skill's name and description and loads the body when it is needed ("discover cheap, load late"). Claude Code and Copilot in VS Code both read skills, and plugins ship them. | code.claude.com/docs/en/plugins-reference; `SE@origin/main:docs/install.md` (Copilot reads `skills/`) | go, installation → step-context | shipped |
| K3.3 | prior art | Superpowers skill library | A skill set that covers the steps of a piece of work. `brainstorming` asks questions and saves a design doc. `writing-plans` turns the design into small tasks with checks. It is in the official Claude plugin marketplace. | github.com/obra/superpowers; skills.sh/obra/superpowers | go → step-context; answer → decisions (design doc) | shipped |
| K3.4 | prior art | Spec Kit `/speckit.clarify` and `/speckit.specify` | Fixed commands for each step. `clarify` asks targeted questions and writes the answers into the spec. Spec Kit works with 30+ agents, including Copilot and Claude. | github.github.com/spec-kit | step-context, answer → question, decisions | shipped |
| K3.5 | prior art | MADR / adr-tools | Markdown decision records: one file per decision, in a fixed template (context, options, outcome). | adr.github.io/madr; github.com/npryce/adr-tools | answer → decisions (Markdown) | shipped |
| K3.6 | prior art | Claude Code memory and auto memory; Copilot custom instructions | CLAUDE.md holds what the person writes. Auto memory keeps notes Claude takes from corrections in `~/.claude/projects/<p>/memory/`. Copilot reads `.github/copilot-instructions.md`. The docs say all of these are context, not enforcement. | code.claude.com/docs/en/memory | correction → corrections (f14) | shipped. Auto memory is Claude-only (IF1 gap). |
| K3.7 | prior art | Tessl tiles and registry | Installs packaged guidance ("tiles", such as a spec-driven methodology) per project, served to the agent over MCP (`tessl mcp`). | docs.tessl.io; tessl.io/registry | installation → step-context | shipped (the framework is in closed beta; vendor claims) |
| K3.8 | prior art | quack lazy guide catalog and guidance library | v1 has a catalog of guides loaded only when needed. v3 has a guidance library plus method cards (74). v5 has `spec/guidance/`. | Q v1 `spec/decisions/guidance.md`; Q v3 `guidance/`, `deliverable/machines/methods/`; Q v5 `spec/guidance/guidance.md` | go → step-context | shipped (own use) |
| K3.9 | trimming | Guidance inside the tools | The step tool asks the questions and writes the template; no prose guidance to load | quack v3 tools with method cards (prior art) taken further | go, installation → step-context (minimal) | idea |
| K3.10 | analogy | Checklist per step (do-confirm) | A short checklist the agent confirms at the step's end, in place of long prose | aviation checklists; Gawande, The Checklist Manifesto (2009) | step-context → step-output (confirmed) | described |
| K3.11 | SCAMPER (modify) | A correction becomes a check | Each kept correction is turned into a guardrail or a test case, not a memory note | quack v4 lesson: prose loses to the tree; old SE rule book | correction → corrections, installation (new check) | idea |
| K4.1 | prior art | Old SE: worker, integrator and reviewer agents, tickets and components (baseline) | SE briefs workers through `work_tickets.py` tickets. Each worker gets its own worktree and returns a field report. Frequent work runs as Go or Python components behind the MCP door. | `SE@origin/main:agents/worker.md`, `guidance/work/worker/`, `docs/components.md`, `docs/scripts-become-components.md` | work-order → work-result; tool-call → tool-result | shipped (own use) |
| K4.2 | prior art | Harness subagents and custom agents | Claude Code subagents run with their own context and tools. Copilot custom agents read the same `agents/<name>.md`. | code.claude.com/docs/en/plugins-reference; `SE@origin/main:docs/install.md` | work-order → work-result | shipped |
| K4.3 | prior art | Superpowers `subagent-driven-development` | Gives each task to a fresh subagent and reviews it in two stages (against the spec, then for code quality). An alternative mode runs batches with human checkpoints. | github.com/obra/superpowers | work-order → work-result | shipped |
| K4.4 | prior art | MCP server as the tool runner | Deterministic tools are served as MCP tools. One server works in Claude Code and Copilot. kern's MCP door and old SE `se/status` are examples. | `kern@main:docs/mcp.md`; `SE@origin/main:docs/doors/mcp.md` | tool-call, installation, repo → tool-result, repo | shipped (own use) |
| K4.5 | prior art | Container Use (Dagger) | Gives each agent task a container tracked by a git branch, served to any MCP agent. | github.com/dagger/container-use (via zazencodes.substack.com review) | work-order → work-result (isolated) | shipped (needs a container engine) |
| K4.6 | prior art | Task runner (`just`, go-task) | Named, deterministic project commands that both harnesses can call through the shell. Single binaries for Windows and Linux. | just.systems; taskfile.dev | tool-call → tool-result | shipped |
| K4.7 | prior art | quack v3 cage | Denies every native tool, so the agent reaches the project only through the `se` MCP server. | Q v3 `README.md`; `content-map/lessons.md` (29,300 tokens/turn) | tool-call → tool-result | shown (cost measured, then dropped in v4) |
| K4.8 | prior art | BMAD agent personas | Persona agents (PM, architect, dev) and workflows, installed per IDE or tool. | docs.bmad-method.org | go → step-output (per persona) | shipped |
| K4.9 | trimming | No workers: one agent does all | f17 goes; the main agent works the step itself | baseline harness default | step-context → step-output | shipped |
| K4.10 | heuristics | Scaffold first: a tool writes the frame, the agent fills it | Frequent outputs start as a generated skeleton (template plus ids), so the agent writes only content | code generators; Yeoman, cookiecutter; old SE templates | tool-call → tool-result, repo | shipped (pattern) |
| K4.11 | analogy | Steps as build targets | Each step declares inputs and outputs; a runner reruns a step only when its inputs changed | Make, Bazel, DVC pipelines | step-context, repo → step-output, step-done | shipped (in those tools) |
| K5.1 | prior art | Old SE: hook gate, doors, rule book, switches (baseline) | The hook gate (`components/hook/gate.go`, `triggers.toml`) refuses direct `pytest` / `go test` and reaches outside the doors. The Stop hook runs `stop-check`. The rule book has rule IDs (`guidance/rules/*`). Switches live in `scripts/switches/*.toml` and `~/.se/local.toml`. | `SE@origin/main:docs/tests.md#The test door`, `docs/fleet.md#Stop hook`, `guidance/rules/`, `scripts/switches/` | agent-action, config → agent-notice, finding; switch-q → config | shipped (own use) |
| K5.2 | prior art | Harness PreToolUse/PostToolUse hooks | Claude Code `PreToolUse` and Copilot `preToolUse` approve or deny a tool call before it runs. Post hooks see the result. Copilot hook files carry both `bash` and `powershell` commands. | code.claude.com/docs/en/plugins-reference; docs.github.com/en/copilot/concepts/agents/hooks | agent-action → agent-notice, finding (f20, f21) | shipped |
| K5.3 | prior art | Vale, plus the Vale agent-tools plugin | Lints prose against style rules kept as YAML files in the repo, skipping code. The plugin's hook lints each prose file Claude writes and returns the alerts in the same turn. Rule levels are set in `.vale.ini`. | vale.sh; github.com/vale-cli/agent-tools; quack tag `kept/vale-styles-first-cut`, Q v5 level zero | step-output, installation → finding (f22) | shipped (the plugin is young; its hook needs Git Bash on Windows) |
| K5.4 | prior art | write-good, proselint, markdownlint-cli2 | Small rule-based linters for English prose and for Markdown form. | github.com/btford/write-good; github.com/amperser/proselint; github.com/DavidAnson/markdownlint-cli2 | step-output → finding | shipped |
| K5.5 | prior art | OpenFastTrace | Traces requirements written in "Requirement-Enhanced Markdown" (a Markdown superset) to coverage tags in code and tests. Reports what is uncovered. | github.com/itsallcode/openfasttrace (user guide) | repo → trace, finding (f23) | shipped (needs Java) |
| K5.6 | prior art | StrictDoc | Requirements tool with a trace matrix, links into source files, and ReqIF/HTML export. Its native format is SDoc, with newer Markdown input. | strictdoc.readthedocs.io | repo → trace, finding | shipped (Markdown support is partial; IF3 risk) |
| K5.7 | prior art | quack trace: suspect/bless and edges | v1: a change to an input marks what depends on it SUSPECT until re-attested, with edges in `spec/connections/*/edges.jsonl`. v3: a record of 363 requirements. v5: the editor draws the trace. | Q v1 `spec/decisions/suspect-bless.md`; Q v3 `deliverable/machines/trace-schema.md`; Q v5 `spec/design_input/the-editor-draws-the-trace.md` | repo → trace, finding | shipped (own use) |
| K5.8 | prior art | SARIF findings file | A standard JSON format for findings (rule, severity, location, fix). Many linters write it, so it can serve as the store for open findings. | docs.oasis-open.org/sarif | finding → findings | shipped (as a format) |
| K5.9 | prior art | Config-level severity, changed only by the person | Rules are set off, warn or error in a config file (`.vale.ini` levels, linter configs, old SE `[tests]` toml). A guard refuses agent edits to that file, so only the person changes it. | vale.sh docs; `SE@origin/main:docs/running.md#Machine-local ~/.se/local.toml` | switch-q → config (f27) | shipped (config); the guard is an idea |
| K5.10 | trimming | No live watching: checks at landing only | f20, f21 go; all checks run once when the change lands | old practice: pre-merge checks only | repo → finding (at land) | shipped (pattern) |
| K5.11 | analogy | Ratchet baseline: findings may only shrink | Known findings are stored; a check fails only on new ones, so rules can be added to old projects | betterer; ESLint/PHPStan baselines; quack v4 'new failures against a baseline' | finding, findings → findings, agent-notice | shipped |
| K5.12 | heuristics | Deterministic first, model second | Prose and trace checks run as rules (word lists, sentence length, ids); a model reviews only what rules cannot judge | ASD-STE100 checkers; Vale (prior art) | step-output → finding | shipped (pattern) |
| K6.1 | prior art | Old SE: test door and impact selection (baseline) | `work_tickets.py suite` selects tests from Python imports, `go list -test -deps` and an `se.toml [tests.selection]` map. Runners refuse to start outside the door. The run records a test budget and its selection. | `SE@origin/main:docs/tests.md` (The test door, Selected runs, Test budget), `scripts/impact_selection.py` | test-q, repo → test-set; test-set, config → results, finding | shipped (own use; the 91-min battery is in `content-map/lessons.md`) |
| K6.2 | prior art | pytest-testmon | Builds a dependency database from coverage (`.testmondata`). `pytest --testmon` then runs only the tests affected by changed code. | pypi.org/project/pytest-testmon | test-q, repo, results → test-set | shipped |
| K6.3 | prior art | Go test cache plus `go list -deps` | `go test` caches each package's result by its inputs and reruns only what changed. | pkg.go.dev/cmd/go (Test packages, Build and test caching) | test-set → results (per input hash) | shipped |
| K6.4 | prior art | Bazel / Nx affected | Bazel reruns a test only when the test or its dependencies changed, and caches results by input. `nx affected -t test` runs changed projects and everything that depends on them. | bazel.build; nx.dev | repo → test-set; test-set → results | shipped |
| K6.5 | prior art | Jest `--onlyChanged` / `--changedSince` | Selects tests by import graph from uncommitted changes, or from changes since a branch. | jestjs.io/docs/cli | repo → test-set | shipped |
| K6.6 | prior art | kern and quack test rules | No test waits on wall-clock time; I/O modules are faked, with one contract suite per fake; hot tests. quack v4 gates on new failures against a baseline, not on absolute red. | `kern@main:docs/tests.md`, commit `6e247b5`; `SE@ff012043:spec/io.md`; Q v4 `spec/design_input/nothing-broken-lands.md` | test-set → results, finding | shipped (own use) |
| K6.7 | trimming | Run all tests, keep the suite under budget | f25 goes; a fast suite runs whole every time | practice; old SE's 91-min battery shows the limit | test-set → results | shown against (old SE) |
| K6.8 | TRIZ | Background runner on change | Prior action: tests run on file save in the background, so the results exist when the agent asks | watch modes (jest --watch, cargo watch); config 'background tests' | repo → results | shipped (pattern) |
| K7.1 | prior art | Old SE: integrator with a local verdict (baseline) | `work_tickets.py integrate` merges, runs the suite and checks, and pushes. With `ci = false` the integrator's complete local run is the verdict. A landing records its release kind. | `SE@origin/main:docs/tests.md#Landing without CI`, `agents/integrator.md`, `guidance/work/delivery/01-integration-branch.md` | land-q, findings, repo → landing, repo | shipped (own use; slow landings in retro #2326) |
| K7.2 | prior art | Old SE / kern release | `work_tickets.py release` raises the version by the highest release kind since the last release. kern refuses an unmarked break and runs its consumers' tests before the tag. | `SE@origin/main:guidance/work/integrator/03-release.md`; `kern@main:docs/release.md`, commit `95c78fa` | release-q, repo, results → release-report; release-ok → tag | shipped (own use) |
| K7.3 | prior art | Pre-push hook managers: lefthook, prek, pre-commit | Run the landing checks locally on `git push` and refuse the push if they fail. lefthook and prek ship as single binaries and are in winget. | lefthook.dev; github.com/j178/prek (docs.rs/prek) | land-q, repo → landing or refusal | shipped |
| K7.4 | prior art | "Not rocket science" rule, run locally | Merge into a temporary branch, run every check on the merged tree, and fast-forward main only if it passes. Main always passes. (bors made this rule famous on hosted CI; here it runs locally.) | graydon2.dreamwidth.org/1597.html; Q v4 `nothing-broken-lands.md` | land-q, findings, repo → landing | described (the local form); shipped (the hosted form) |
| K7.5 | prior art | cocogitto (`cog bump`) / git-cliff | Works out the version from Conventional Commits, writes the changelog and creates the tag. Hooks run before and after the bump. Runs locally. | github.com/cocogitto/cocogitto; git-cliff.org | release-ok, repo → tag, repo | shipped |
| K7.6 | prior art | changesets | Each change carries a changeset file that states its bump kind. `changeset version` bumps versions and changelogs, and `changeset tag` tags. Runs locally. | github.com/changesets/changesets | landing → (kind); release-ok → tag | shipped |
| K7.7 | prior art | release-please CLI | Works out the next version and changelog from Conventional Commits. It can run as a CLI instead of an Action, but it opens release PRs through the GitHub API. | github.com/googleapis/release-please (docs/cli.md) | release-q, repo → release-report, tag | shipped (needs the GitHub API) |
| K7.8 | prior art | Accepted deviations in the release record | The V&V record lists every deviation the person accepted. This maps to a tag message, or git notes on the tag, that lists the rules switched off. | Q v1 `spec/man-verification-validation.md`; git-scm.com/docs/git-notes | config, findings → tag (with switches) | described (quack); idea (in the tag) |
| K7.9 | trimming | No landing step: commit on the default branch, check at release | f28 goes; work lands at once; the release check catches what broke | trunk-based development without gates | repo → repo; release-q → release-report | shipped (pattern); breaks nothing but Guardrails' intent |
| K7.10 | SCAMPER (combine) | One release command: check, confirm, tag | f29 and f30 in one command with the person's yes in the middle | cocogitto and changesets do part of it (prior art) | release-q, release-ok → release-report, tag | shipped (pattern) |
| K8.1 | prior art | Old SE: retro and overhaul with one trigger (baseline) | One trigger (`components/review-due`) makes a retro due after 20 weighted landings or 7 days, within a ~7% time budget, and an overhaul after 3 retros. `retro.py collect` reads `metrics.jsonl`, landings and issues. The retro agent fills the `templates/retro*.md` templates with standing questions. | `SE@origin/main:docs/fleet.md#Retro due`, `#Overhaul due`, `agents/retro.md`, `docs/running.md#Metrics` | landing, step-log, op-log, findings → retro, raid, overhaul-due; overhaul-due → overhaul | shipped (own use; retro findings often not filed, per `content-map/lessons.md`) |
| K8.2 | prior art | quack retro and overhaul methods | v3 retro ("fix what produced it, never only what it produced"; "Has the process gone stale?"). v3 overhaul (lints land frozen; a false-positive budget). v4: "every shell command is a tool that is missing". | Q v3 `guidance/method/retro.md`, `overhaul.md`; Q v4 `spec/guidance/methods/retro.md` | retro → tool-proposal (f33); overhaul-due → overhaul | shipped (own use) |
| K8.3 | prior art | ccusage | Reads Claude Code's local JSONL transcripts (`~/.claude/projects/...`) and reports tokens and cost per day, session or 5-hour block, with JSON output. | github.com/ryoppippi/ccusage; npmjs.com/package/ccusage | agent-log → step-log (tokens; f31) | shipped (Claude only) |
| K8.4 | prior art | Claude Code OpenTelemetry | Opt-in metrics and events (`claude_code.token.usage`, `cost.usage`, `active_time.total`). They can go to a local collector or a file. | code.claude.com/docs (monitoring); freecodecamp.org/news/claude-code-observability-with-opentelemetry | agent-log → step-log | shipped (Claude only; Copilot needs a separate parser) |
| K8.5 | prior art | Voyager skill library | The agent writes code skills, checks them by running them, keeps those that work in a library indexed by description, and reuses them later. | arxiv.org/abs/2305.16291 | retro → tool-proposal → installation | shown (paper; Minecraft) |
| K8.6 | prior art | LATM (LLMs as tool makers), CRAFT | A strong model writes a reusable Python tool once, and a cheaper model uses it afterwards. In the paper this matched a GPT-4-only setup at lower cost. A 2026 ACL paper warns that such libraries grow redundant. | arxiv.org/abs/2305.17126; aclanthology.org/2026.acl-long.87 | tool-proposal, accept → installation (f34) | shown (papers) |
| K8.7 | prior art | Anthropic skill-creator | A skill that drafts a new skill, runs evals on it and tunes its description. | github.com/anthropics/skills | tool-proposal, accept → installation | shipped |
| K8.8 | prior art | Retrospective practice; fitness functions | Agile retros (set the stage, gather data, decide what to do). Fitness functions are automated checks of architecture goals, re-run at an overhaul. | Derby & Larsen, *Agile Retrospectives* (2006); Ford et al., *Building Evolutionary Architectures*; Q v1 `product/quackitect/method/map/fitness-functions.md` | step-log, findings → retro; overhaul-due → overhaul | described (documented practice) |
| K8.9 | probe | Repeated-sequence miner | A tool counts repeated tool-call sequences in the agent log and proposes the top ones as tool candidates (f33) | probe on this session's log: 361 calls; board writes (claim, write, order, id note, clear) repeat 10+ times: a real tool candidate | agent-log → step-log, tool-proposal | shown (probe, 20 lines) |
| K8.10 | analogy | Rule ablation trial | To test if a rule still pays, the person switches it off in a trial branch and the benchmark compares | A/B tests; ablation studies in ML | config, step-log → overhaul | described |
| K8.11 | SCAMPER (combine) | Overhaul inside every retro | No separate overhaul: each retro also proposes one rule to switch off | Kaizen: small steps each time | step-log, op-log → retro (with removal proposal) | described |
| K8.12 | trimming | No learning loop: SE changes only when the person changes it | f31 to f35 go; the person reads logs when they choose | the plain way of most tools | (none) | shipped (pattern) |

| Cluster | Pruned option | Reason |
|---|---|---|
| K1 | `curl \| sh` install scripts from project websites (one of beads' install routes, for example) | break Q7 when the script is not served from the project's official release. They also cover only Linux and macOS (Q12). |
| K1 | Manual first message "Act as the se agent defined in …" (old SE fallback for the cloud and Copilot) | this is not a registration. Nothing is written to the harness, so f02 is not met. Kept only as a last resort. |
| K2 | Kiro steering files and specs (`.kiro/steering/`, `requirements/design/tasks.md`) | a pattern worth copying, but Kiro is its own IDE and agent. As a product it does not run inside Claude Code or Copilot (IF1). |
| K2 | Old SE Timeline page (`src/skills/timeline/SKILL.md`) | a GitHub-built page, published hourly by a workflow. It runs on hosted CI, and its state lives outside the repo. A state report that depends on it breaks C7 in spirit and adds a remote dependency. It fits only as an optional view. |
| K3 | Guidance as prose with no check behind it (quack v4 rules) | not a constraint break, but marked as a known failure. 59 rules met 4,627 counter-examples in the tree ("the tree teaches louder than the prompt"). See `content-map/lessons.md`, Q v4 `prose-under-control.md`. It stays usable only when it is paired with K5 checks. |
| K3 | quack v2 enforcement-first, guidance never shipped | dropped by its own post-mortem ("enforcement without guidance regresses below convention", `e5bb0aaae:product/spec/v3-plan.md`). |
| K4 | Claude Squad | runs agents in tmux sessions, and tmux has no native Windows build (Q12). |
| K4 | Hosted cloud workers as the only path (old SE Go-line fleet of cloud boxes on GitHub issues, Copilot cloud agent) | these need GitHub-hosted runners. Their landing checks then run in hosted CI (C7). In old SE they were untested under Copilot. Fine as an extra, not as the path. |
| K5 | Inline suppression comments written by the agent (`eslint-disable`, `# noqa`, `<!-- vale off -->`) | the agent can switch a rule off by itself (F12). Usable only if a guard refuses suppressions the agent adds. |
| K5 | GitHub code scanning and Copilot code review as the findings store or gate | they run on GitHub's hosted runners or service (C7). |
| K5 | sphinx-needs | needs Sphinx directives (reStructuredText or MyST `{need}` fences), which Obsidian shows as code, not as notes (IF3). |
| K5 | quack v3 "waiver" (agent-filed exceptions) | already "NOT adopted" in Q v3 `spec/version-planning.md`. It would also break F12. |
| K6 | Launchable / CloudBees Smart Tests, and predictive test selection (Facebook 2018) | a machine-learning model picks the tests, and Launchable is a hosted service. This breaks C6 (the selection depends on a model, so it is not deterministic) and C7. |
| K6 | Old SE "one suite run per tree" via CI reuse (`scripts/ci_reuse.py`) | takes verdicts from GitHub Actions runs (C7). The idea of keying results by tree hash can be kept locally. |
| K6 | Timeout scaling inside unit tests (multipliers from K1) | a test during work that reads the wall clock breaks C6. A perf-factor may scale only the performance budgets that run outside the deterministic suite. |
| K7 | GitHub merge queue, bors-ng, Mergify | the landing check runs on hosted CI (C7). |
| K7 | Old SE landing on the CI verdict and the `release-tag.yml` workflow | the default path takes the verdict from GitHub Actions `check`, and the release workflow tags in CI (C7). The `ci = false` path is kept above. |
| K7 | release-please as a GitHub Action | hosted CI (C7). Only the CLI form is listed. |
| K8 | Self-tuning overhaul that switches off rules that never fire (an auto-applied overhaul result) | SE would switch a rule off by itself (F12). An overhaul may only propose; the person switches. |
| K8 | Voyager-style tools added without the person's yes | breaks the `accept` gate of f34. Kept only in the form with a proposal and an accept (above). |
| K8 | Hosted usage dashboards (vendor analytics consoles) | not a constraint break as such. They depend on API-key telemetry and cannot see subscription sessions or other machines, so they do not meet f31 on their own. Listed for completeness, not as an option. |

| Cluster | prior art | TRIZ | analogy | trimming | heuristics | SCAMPER | probe |
|---|---|---|---|---|---|---|---|
| K1 | 9 | 1 | skip: install is solved; prior art has 9 | 2 | skip: prior art covers it | skip: no change to an option gave a new one | skip: every option is shipped |
| K2 | 8 | 1 | 1 | 1 | 1 | skip: beads and OpenSpec already are substitutes | skip: options shipped or cheap to try in 5.2 |
| K3 | 8 | skip: its one option was a twin of Agent Skills, merged | 1 | 1 | skip: the guidance heuristics are the findings of quack v4 (prior art) | 1 | skip: tried in quack v1 to v4 |
| K4 | 8 | skip: no contradiction found that prior art leaves open | 1 | 1 | 1 | skip: no new option | skip: shipped options |
| K5 | 9 | skip: the lenient-strict contradiction is solved by the requirement itself (separation in time) | 1 | 1 | 1 | skip: no new option | skip: Vale is shipped; tried at quack level zero |
| K6 | 6 | 1 | skip: build caches are already the prior art | 1 | skip: kern test rules are the prior art | skip: no new option | skip: the counter-evidence exists (old SE battery) |
| K7 | 8 | skip: no contradiction found | skip: merge queue is the analogy, pruned for C7; its local form is in prior art | 1 | skip: not rocket science rule is in prior art | 1 | skip: shipped options |
| K8 | 8 | skip: no contradiction found | 1 | 1 | skip: quack retro rules are the prior art | 1 | 1 |

**4.3 findings**
- 88 options, 21 pruned. Prior art (one researcher worker, 20 web searches) found 66; the six other finders added 22; 2 were twins of prior art and merged.
- Most finder skips read "prior art covers it": for a tool like SE, the cheap finders mostly echo what exists. TRIZ and SCAMPER gave the least.
- Old SE breaks C7 on its default path (CI verdict, release workflow). Its local path (`ci = false`) is the baseline; the rest is pruned.
- No outside tool gives a machine factor; C6 allows one only for performance budgets outside the test suite.
- Probe: a 20-line miner over this session's log (361 tool calls) found the board write sequence (claim, write, order, id note, clear) 10 or more times. A tool candidate for us today.
- Data: `ch4/options-prior-art.md`, `options_own.json`, `step43.py`.

### 4.4 Morphological box

| Row (cluster) | C0 Baseline: old SE, local path | C1 Harness-native | C2 SE as one tool | C3 Lean | C4 Buy and integrate |
|---|---|---|---|---|---|
| K1 Install and remove | K1.1 Old SE RUNME and session bootstrap<br>K1.9 Old SE host and metrics records | K1.10 No installer<br>K1.2 Claude Code plugin marketplace<br>K1.3 Copilot agent plugins and repo files<br>K1.12 No machine factor | K1.4 `uv tool install` / `uvx`<br>K1.2 Claude Code plugin marketplace<br>K1.3 Copilot agent plugins and repo files<br>K1.8 Machine factor | K1.10 No installer<br>K1.2 Claude Code plugin marketplace<br>K1.3 Copilot agent plugins and repo files<br>K1.12 No machine factor | K1.4 `uv tool install` / `uvx`<br>K1.8 Machine factor |
| K2 Session and project state | K2.1 Old SE start report and catch-up<br>K2.6 Old SE no pin, per-major upgrade guide<br>K2.8 Feedback budgets plus background work | K2.2 Harness session hooks plus default agent<br>K2.9 No state file<br>K2.10 Checkpoint commit per step<br>K2.11 Dispatcher session | K2.4 OpenSpec changes folder<br>K2.10 Checkpoint commit per step<br>K2.12 Next step from the process model, not from the agent | K2.5 Copier<br>K2.10 Checkpoint commit per step | K2.4 OpenSpec changes folder<br>K2.7 House rules from code |
| K3 Step guidance | K3.1 Old SE guidance notes and templates | K3.2 Agent Skills<br>K3.5 MADR / adr-tools<br>K3.11 A correction becomes a check | K3.9 Guidance inside the tools<br>K3.10 Checklist per step<br>K3.5 MADR / adr-tools | K3.10 Checklist per step<br>K3.6 Claude Code memory and auto memory; Copilot custom instructions | K3.4 Spec Kit `/speckit.clarify` and `/speckit.specify`<br>K3.3 Superpowers skill library<br>K3.5 MADR / adr-tools |
| K4 Step work | K4.1 Old SE worker, integrator and reviewer agents, tickets and components | K4.2 Harness subagents and custom agents<br>K4.6 Task runner | K4.4 MCP server as the tool runner<br>K4.10 Scaffold first<br>K4.11 Steps as build targets<br>K4.2 Harness subagents and custom agents | K4.9 No workers | K4.3 Superpowers `subagent-driven-development`<br>K4.2 Harness subagents and custom agents |
| K5 Checks | K5.1 Old SE hook gate, doors, rule book, switches | K5.2 Harness PreToolUse/PostToolUse hooks<br>K5.3 Vale, plus the Vale agent-tools plugin<br>K5.9 Config-level severity, changed only by the person<br>K5.11 Ratchet baseline | K5.12 Deterministic first, model second<br>K5.5 OpenFastTrace<br>K5.8 SARIF findings file<br>K5.9 Config-level severity, changed only by the person<br>K5.11 Ratchet baseline | K5.10 No live watching<br>K5.4 write-good, proselint, markdownlint-cli2<br>K5.11 Ratchet baseline | K5.2 Harness PreToolUse/PostToolUse hooks<br>K5.3 Vale, plus the Vale agent-tools plugin<br>K5.5 OpenFastTrace |
| K6 Tests | K6.1 Old SE test door and impact selection | K6.2 pytest-testmon<br>K6.3 Go test cache plus `go list -deps`<br>K6.5 Jest `--onlyChanged` / `--changedSince`<br>K6.8 Background runner on change<br>K6.6 kern and quack test rules | K6.1 Old SE test door and impact selection<br>K6.3 Go test cache plus `go list -deps`<br>K6.6 kern and quack test rules | K6.7 Run all tests, keep the suite under budget | K6.2 pytest-testmon<br>K6.3 Go test cache plus `go list -deps`<br>K6.5 Jest `--onlyChanged` / `--changedSince` |
| K7 Land and release | K7.1 Old SE integrator with a local verdict<br>K7.2 Old SE / kern release | K7.3 Pre-push hook managers<br>K7.4 "Not rocket science" rule, run locally<br>K7.5 cocogitto<br>K7.8 Accepted deviations in the release record | K7.4 "Not rocket science" rule, run locally<br>K7.10 One release command<br>K7.8 Accepted deviations in the release record | K7.3 Pre-push hook managers<br>K7.5 cocogitto | K7.3 Pre-push hook managers<br>K7.5 cocogitto |
| K8 Learning | K8.1 Old SE retro and overhaul with one trigger | K8.3 ccusage<br>K8.9 Repeated-sequence miner<br>K8.11 Overhaul inside every retro | K8.9 Repeated-sequence miner<br>K8.2 quack retro and overhaul methods<br>K8.7 Anthropic skill-creator<br>K8.10 Rule ablation trial | K8.12 No learning loop | K8.3 ccusage<br>K8.7 Anthropic skill-creator<br>K8.8 Retrospective practice; fitness functions |

| Option | Option | By | Reason |
|---|---|---|---|
| K4.9 | K2.11 | tool | K4.9 removes work-result, which K2.11 needs |
| K7.9 | K8.1 | tool | K7.9 removes landing, which K8.1 needs |
| K1.11 | K2.6 | judgment | One pins SE per project, the other forbids a pin (f08) |
| K1.7 | K4.5 | judgment | Two container layers; on Windows 11 both need WSL2 and a container engine |
| K5.10 | K7.9 | judgment | No check runs before the release: nothing warns while working (Guardrails) |

**C0 Baseline: old SE, local path** (the datum for 5.1)
- How: RUNME installs; the session hook bootstraps; the template command prints guidance; workers get tickets in worktrees; a hook gate and doors guard; the test door selects by impact; the integrator lands with a local verdict; one trigger makes retros and overhauls due.
- Seams: MCP door to Go and Python components; tickets to workers; switches in TOML.
- Leans on: GitHub, Claude Code first.
- Doubts: its default path breaks C7; 24 majors in 3 weeks without a pin; slow landings (retro #2326); the Copilot path is not tried.

**C1 Harness-native**
- How: SE is one plugin package that both harnesses install. Session hooks start it. The state is read from the repository, with a checkpoint commit per step. The main session only talks and dispatches; harness subagents work. Guidance is Agent Skills, loaded on demand; a correction becomes a check. Tool hooks, Vale and a findings ratchet guard; the person sets severity in a guarded config. Language-native test selection and caches, in the background. A pre-push gate lands on a locally merged tree; cocogitto tags, with the switched-off rules in the tag. ccusage and a sequence miner feed a retro that also proposes removals.
- Seams: two hook dialects; the plugin manifest; the skill format; the findings file.
- Leans on: harness plugin and hook features (DEP1, DEP4).
- Doubts: hook parity between harnesses is described, not built by us; Vale's hook needs Git Bash on Windows; no Copilot log parser exists; `--no-verify` skips the gate unless a hook refuses it.

**C2 SE as one tool**
- How: uv installs one SE program from a tag; it serves MCP tools to both harnesses. A process model names the next step: the first whose inputs exist and outputs do not. Each step is a build target. The step tool asks the questions and writes the template; a checklist closes the step. Checks run as rules first, a model second; findings go to a SARIF file with a ratchet; the trace reads ids. The old test door becomes a tool with results by input hash. One release command checks, asks and tags. The machine factor is measured at install, for performance budgets only.
- Seams: one MCP tool schema; the process model file; SARIF.
- Leans on: MCP in both harnesses; uv.
- Doubts: most code to make; guidance inside tools is only an idea; quack v3 showed MCP-only work costs tokens (29,300 a turn), though there the native tools were denied.

**C3 Lean** (the lower bound)
- How: plugin install; Copier creates projects and replays SE's updates; a checkpoint commit per step is the state; a checklist per step plus the house instruction files; one agent, no workers; prose linters and a ratchet at landing only; the whole suite under a budget; a pre-push hook; cocogitto tags; no learning loop.
- Seams: the Copier template; the hook config.
- Leans on: Copier, lefthook.
- Doubts: it breaks Delegation (F19, C1 to C4) and the learning requirements (F21 to F25) by design. Kept to show what the process costs, for the benchmark. Old SE's 91-minute battery shows that 'run all' fails as projects grow. Auto memory is Claude-only (IF1).

**C4 Buy and integrate**
- How: Spec Kit, installed with uv, writes the constitution (house rules); OpenSpec's changes folder holds the state; Spec Kit commands and Superpowers skills guide the steps; MADR records decisions; Superpowers' subagent-driven development does the work. Tool hooks, the Vale plugin and OpenFastTrace check; testmon, the Go cache and Jest select tests; lefthook and cocogitto land and tag; ccusage, skill-creator and retro practice learn. SE is the glue: a method layer and a config.
- Seams: three outside frameworks that nobody has joined; SE's chapters mapped onto their commands.
- Leans on: the pace and interfaces of outside projects; Java for OpenFastTrace.
- Doubts: their step models differ from SE's; Superpowers is Claude-first; three state stores.

**Options no line uses** (open again at 5.3)
K1.5, K1.6, K1.7, K2.3, K3.7, K3.8, K4.5, K4.7, K4.8, K5.6, K5.7, K6.4, K7.6, K7.7, K8.4, K8.5, K8.6, K1.11, K7.9: near-twins of used options (BMAD, Tessl, Bazel, changesets, release-please, StrictDoc, OTel), heavy (dev container, Container Use), shown costly (quack v3 cage), or excluded (vendored SE, no landing step).

**New RAID assumptions** (in the register)
- A7: Copilot keeps reading Claude's plugin manifest (C1 to C3).
- A8: A hook can refuse `git push --no-verify` in both harnesses (C1, C3, C4).
- A9: Language-native test selection gives one deterministic interface for Python, Go and TypeScript (C1, C4).
- A10: MCP tools, with native tools still allowed, cost fewer tokens than shell for frequent work (C2).
- A11: The outside frameworks keep stable interfaces for a year (C4).

**4.4 findings**
- Fit check (tool, `ch4/step44.py`): 2 exclusions, both where a trimming option removes a flow another row needs. My judgment added 3, not yet checked by the person. Flow types rarely exclude, since the options were written in the same flow words.
- Gap found: on the first draw no line but the baseline covered f04 (Measure the machine). Fixed. A tool should check that each line covers every function: a validator for this step.
- 19 options unused. C3 breaks requirements by design: the lower bound for the question when the process pays.
- Effort, chapter 4 so far: about 15 minutes wall clock for 4.1 to 4.4 on this machine's clock, plus the researcher worker (5 minutes, 174k tokens, 41 tool calls). Most of 4.1 was prepared before the clock started.

**4.5 Gate preparation** (the author's own pass, before the outside review)
Passes when, with evidence:
- Every step has outputs: goals (still draft, the person's choice); 4.1 functions, flows, clusters, cluster DSM; 4.2 criteria and groups; 4.3 options, pruned list, coverage; 4.4 box, exclusions, five cards. Ok.
- Each function serves a requirement, each F requirement has a function, no function names a technology: `ch4/step41.ts`, 0 findings. Ok.
- Each flow is typed, with a producer and a consumer: same tool, 66 flows after 2 fixes. Types match by flow name only. Ok, with that note.
- Each criterion traces to a value proposition or a requirement group; weights fixed before the candidates: 4.2 table. Modularity and Without an agent trace to a value proposition only. Ok.
- Each cluster has prior-art options and a trimming try: coverage table (prior art 6 to 9, trimming 1 to 2 per cluster). Ok.
- Each exclusion has a reason; each candidate is a consistent line: `ch4/step44.py`, 0 line problems. Ok.
- Two or more candidates: five. Ok.
Fixed in this pass: f04 was in no line; A6 already existed, so the new assumptions are A7 to A11; names cut short in the box.
Open: the kickoff ran in the authoring session, not in a fresh agent; the person has not yet seen the judgment exclusions or the criteria order.
Handover: data and tools in `ch4/` on branch concept-research; `ch4/chapter4.md` holds the outputs for the reviewer.
