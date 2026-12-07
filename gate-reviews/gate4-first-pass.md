# Gate 4 review: Chapter 4 Candidates (first pass, rounds 1 to 6)

Reviewer: outside agent, fresh context. Inputs: `ch4/chapter4.md`, `ch4/context-ch1-3.md`, the data and tools in `ch4/`, old SE on `origin/main`. I ran `step43.py`, `step44.py` and `step41.ts` on a copy. They give the outputs that are in the chapter.

## Round 1: Form (fail)
- Said twice, and the two versions do not agree. The 4.2 step model row "First pass on SE" (line 47) gives the fill as Test cost, Harness portability (with DEP4), Version moves (Q6, F18, F3) and State and recovery (H,M). It leaves out Foreign projects and Install. The 4.2 output table gives Removable rules, Harness portability, Delegation and State and recovery (H,L). "Version moves" is in no other place. A reader cannot tell which criteria set the gate approves.
- The same IDs name two things. C1 to C7 are constraints in chapter 3. C0 to C4 are candidates. Examples: "C3 allows one today" (4.3 enablers) means the constraint. "C3 breaks requirements by design" (4.4 findings) means the candidate. "A7 ... (C1 to C3)" is ambiguous. In 4.2, criterion 9 cites "C1, C2, C3, C4" (constraints) in a chapter that also has candidates C1 to C4.
- The step models hold first-pass data. The 4.2 model has a "First pass on SE" row. The method and its application are mixed, and this caused the contradiction above.
- Facts said more than once: each option's full name is in the 4.3 table, again in each box cell, and again in the card prose. "Options no line uses" repeats names from 4.3. The branch and data location are in the 4.1 findings and again in 4.5.
- Terms a newcomer cannot resolve: flow Kind S, A, T (T is not defined, and "store" is not given a letter). Also "Thebeau-style", "datum", "graft check", "door", "battery", "landing", "bus", "Renames count", "fixed block", "kern", "quack v3 cage", "Q v4", "board".
- Order: "4.5 Gate preparation" is an output section, but the intro lists only 4.1 to 4.4 and Gate 4. The effort line (15 minutes, 174k tokens) is in the 4.4 findings, not in 4.5.
- Leftover working notes: "Guess: ... mine; correct them" (4.2), "My judgment added 3" (4.4), "Goals (draft)", "Passes when (draft)". The intro also says "Accepted by the person, 7 Dec", while the goals and pass criteria are still drafts.
- Count mismatch: the 4.3 findings say prior art 66 and own finders 22. `step44.out.json` holds 64 options marked prior art and 24 marked with other finders.
- Size: 77 KB. The outputs are 63 KB (81 %). The 4.3 table has 88 rows with CLI flags and file paths. This is more detail than the chapter's own "Lean" goal ("only at the grade of detail that shows feasibility") permits.

## Round 2: Verify
Passes when:
- Every step has its outputs: **partial**. 4.1, 4.3 and 4.4 have their outputs. 4.2 has no "order, each place with its reason". It gives one sentence for the whole order. It also has no comparison findings (cycles, unjudged pairs). 4.5 lists the Passes-when items but shows no review rounds run on the author's own work (4.5 process step 2).
- Each function serves a requirement, each F requirement has a function, no function names a technology: **pass**. `step41.ts` gives 0 findings. Note: the tool checks a hard-coded F1 to F33 and a regex of technology words. It does not check IF, Q or C requirements.
- Each flow is typed, has a producer and a consumer, and joins matching types: **partial**. Closure passes (66 flows). The "type" is free prose, and the match is by flow name only (4.5 says so). The match check cannot fail by construction.
- Each criterion traces to a VP or a requirement group, with its weight fixed before the candidates: **partial**. The traces are present. The board script (20:31) comes before 4.3 (20:33). But the person did not decide the order or the weights, and the 4.2 process requires this ("the person decides"). The selection also breaks the step's own rule: "Take (H,H), then (H,M) and (M,H)". DEP1 and UC2 are (H,L), and they were taken.
- Each cluster has prior-art options, and trimming was tried: **pass**. The coverage table has prior art 6 to 9 and trimming 1 to 2 for each cluster.
- Each excluded pair has a reason, and each candidate is a consistent line: **partial**. All 5 exclusions have reasons. But `step44.py` checks a line only against those 5 pairs and checks that all 8 rows are present. The "fit check by flow type" in the step model is in fact a hand-coded list of trimming options by list index (`removes={66:[...],...}`). There is no check of fit inside a row and no check that a line covers each function (4.4 admits this).
- Two or more candidates, or say why not: **pass** (5).

Step models followed:
- 4.1: process step 1 (black box with boundary flows) has no output. In step 4, 17 of 35 functions were placed by judgment (15 singles plus f04 and f29 moved). The tool's level 2 still gives 20 clusters (`step41.level2.json`). The claim "derived, never drawn by hand" therefore applies to the DSM, not to the clusters. The person did not confirm the clusters (an enabler). The validators were named and run.
- 4.2: the comparison tool (an enabler) was not run. There was no pairwise judgment and no involvement of the person. The rating function was run (`step42.py`).
- 4.3: the finders ran, and the skips have reasons. The validators were run. Two prunes are not requirement breaks, which the step rule requires: K3 "guidance as prose with no check" ("not a constraint break") and K8 "hosted usage dashboards". `options-prior-art.md` line 205 says 16 options were "not searched, from standard references". The chapter shows them as "shipped" and gives no such note.
- 4.4: the cards have how, seams, leans on and doubts. The person's fit judgments are missing (the 3 judgment exclusions are "not yet checked by the person"). For "New RAID assumptions (in the register)": A7 to A11 are in no file I can read, and the supplied register ends at A6.
- Gate preparation: step 2 (run the review rounds) and step 3 (prune) show no evidence. Drafts and guesses stay in the text.

## Round 3: Validate
The question: which candidates are worth comparing?
Missing (from the vision and from a live scan, 8 searches on 7 Dec 2026):
- Candidate shape: **SE owns design input, and an outside framework does design output.** This is the vision's own scope ("The design output stage can host another framework", e86) and the bet (DEC1). No line has this shape. C4 buys design-input guidance as well (K3.4 Spec Kit clarify/specify, K3.3 Superpowers brainstorming). This works against the bet.
- Candidate shape or option: **SE as its own agent on the vendor SDKs.** The Claude Agent SDK gives Claude Code's loop, hooks, skills and subagents. The GitHub Copilot SDK (public preview) gives custom agents, sub-agent delegation and preToolUse hooks. This shape would remove the hook-parity doubt of C1 and the MCP-only token cost of C2. It needs a check against IF1. Sources: code.claude.com/docs/en/agent-sdk; docs.github.com/en/copilot/how-tos/copilot-sdk.
- K1 option: **Agent Plugins 1.0**, an open standard (GitHub changelog 2026-08-12). Copilot CLI and VS Code read a root `plugin.json`. They prefer it to `.claude-plugin/plugin.json` and accept `${CLAUDE_PLUGIN_ROOT}`. This answers A7 better than "Copilot keeps reading Claude's manifest". A7 should change to this standard.
- K3 option: **AGENTS.md** as the one cross-harness instruction file. Copilot reads it. Claude Code reads it as a fallback when no CLAUDE.md exists (reported since September 2026, behind a feature flag). This option bears directly on criterion 7 (Q13). The chapter does not have it.
- K3 evidence: Agent Skills is now an open standard under the Agentic AI Foundation, and Copilot CLI, VS Code and the Copilot app support it. This makes K3.2 stronger and shows the platforms converge on one shape.
- K5 options: Markdown-native trace tools without Java: contextgit (frontmatter, git-local), tracey-cli, and the AWS AIDLC traceability sample (agent-native, supports Claude Code and Copilot). These are alternatives to K5.5 OpenFastTrace (Java) for C2 and C4.
- K3/K4 option: GSD, a lean spec framework for Claude Code. It is the nearest outside match to C3.
- Settled fact, not a doubt: Copilot CLI `preToolUse` supports `permissionDecision: deny` with a reason. Hook parity is shipped. The real seam is the payload dialect (camelCase against snake_case `tool_input`). C1's doubt "hook parity ... described" should change to this.

Wrong:
- K1.10 "No installer" (C1, C3) breaks F1 (one line with only Git installs every dependency), F3 and IF2 (winget or apt). C1 and C3 also need Vale, lefthook, cocogitto and testmon, and no option in those lines installs them. By the 4.3 rule, K1.10 should be pruned, or the line should keep an installer.
- C3 is not a feasible candidate. By design it breaks C1 to C4, F19, F21 to F25, F31 (no trace option) and F11/F12 (no switch option). It is a benchmark reference, not a candidate for Gate 4 to approve.
- Function coverage per line (my rough check by flow word, then confirmed by hand):
  - f06 Tell the project mode (F13, F14, UC6) has an option only in C4 (K2.7).
  - f14 Keep corrections (the Guidance measure) has no option in C2 or C4.
  - f23 Trace requirements (F31, Lean output) has none in C1 or C3.
  - f27 Switch a rule off (F11, F12) has none in C3 or C4.
  - f08 Keep projects on SE's version (Q6, F18) has a real option only in C0 (K2.6) and C3 (K2.5 Copier).
  - f15 Explain the guidance has an option in no line.
  - These are the same kind of gap as f04, which 4.4 found and fixed.

Out of scope: none found. All options stay in guidance, tools and guardrails.

Assumptions to log:
- K1.10 assumes the harness and every tool dependency are already installed (against F1, IF2).
- Copilot and VS Code keep Agent Plugins 1.0 (to replace A7).
- Claude Code's AGENTS.md fallback depends on a feature flag and may be absent on Bedrock.
- The Copilot SDK leaves public preview.
- Language-native selection (testmon by coverage, Jest by import graph) meets F29's "proven to reach; in doubt, not affected". A9 states one interface, not these semantics.
- A pre-push hook stops a push by the person or by a non-SE agent. C7 depends on this.

## Round 4: Goals and traces
| Goal or VP | Met by | Verdict |
|---|---|---|
| Goal: real alternatives | 4.3 (88 options, 9 trimming), C3, C4 | Partial: the hybrid from the vision's scope is missing |
| Goal: no favourite built in | 4.1 tool (no technology names); 4.2 board before 4.3 | Partial: the same agent wrote the criteria and drew the lines, and the person judged nothing |
| Goal: each candidate judged on VP needs, through requirements | none in ch4 | Not met: the cards do not refer to criteria; two criteria have no requirement (see Modularity, Without an agent) |
| Goal: lean | none | Not met: 63 KB of outputs; CLI flags and paths in 88 rows |
| VP Guidance | K3 row: K3.2, K3.10, K3.11 (C1); K3.1 (C0) | Partial: f14 (corrections) has no option in C2 or C4 |
| VP Guardrails | K5 and K7 rows; K5.9 and K7.8 in C1, C2 | Partial: no switch-off (f27) and no switched-off rules in the tag (Q9) in C3 or C4 |
| VP Tools | K4.4, K4.6, K4.10, K8.9 probe, K8.7 | Met (C1, C2, C4) |
| VP Speed | criterion 1; C3 as lower bound | Cross-cutting; deferred to 5.x (I1 still open) |
| VP Lean output | K5.3 to K5.5, K5.12 | Partial: no trace (f23, F31) in C1 or C3 |
| VP Modularity | none | Not met: no function, no option, no card text. 4.1 "Gaps for chapter 3" does not list it |
| VP Without an agent | none | Not met: same as Modularity. C2 (one SE program) could give "every command from a CLI", but no card says this |
| Vision: good output from raw ideas | f13 via K3.1, K3.4, K3.5 | Partial |
| Bet (DEC1) and scope (host a design-output framework) | none | Not met: no line keeps SE's own design-input method with an outside design-output framework |
| "Later, must slot in" (fleets, autonomy) | none | Not met: no card says whether delegation can scale. C3 removes the mechanism that the vision says "is built now" |
| UC1 / F1 (one line, only Git) | K1.1 (C0), K1.4 (C2, C4) | Not met in C1 or C3 (K1.10) |
| UC6 foreign projects (F13, F14) | K2.7 (C4) | Not met in C0 to C3 |
| Gate 3 open point I3 (C1 to C4 as design) | C3 by design only | Not addressed: no option set challenges C1 to C4 on purpose |
| Gate 3 open point A5 (tracing cost) | K5.5 to K5.7 | Not addressed: C1 drops tracing without saying so |

## Round 5: Red team
- The criteria exist in two versions (line 47 against the 4.2 table). Version moves (Q6, F18) vanished, and old SE's worst churn (24 majors in 3 weeks) is now unweighted. Kill: the gate cannot approve a criteria set that the chapter states two ways.
- The candidate IDs collide with constraint IDs C1 to C7. Kill: every later trace ("C3 breaks", "C1 to C3") is ambiguous. Rename the candidates (for example L0 to L4).
- The consistency validator is hollow. `step44.py` checks the lines against 5 pairs and 8 rows only. Lines and trimming removals are hand-coded list indices. Kill: one reorder in `options_own.json` silently changes every line. The function gaps listed in round 3 pass the check.
- A box row holds a set of options, not one choice. C1 has 5 options in K6, and C2 has 4 in K1, including both uv and the plugin marketplace. Kill: a "line" is any union, so the box no longer shows which options are alternatives. This removes the reason for the box (Zwicky, Ritchey).
- K1.10 breaks F1 and IF2 but is not pruned. Kill: C1, the most complete card, fails UC1 on a clean machine.
- C3 is infeasible by design. Kill: a Pugh column against a line that breaks hard constraints gives no decision information. Use it as a reference only.
- Modularity (weight 2) and Without an agent (weight 1) are 3 of 23 weight points that no function, option or card supports. Kill: the 5.1 scores for them are opinion.
- No person was involved in the criteria order, the weights, the clusters or the 3 judgment exclusions. Kill: "no favourite built in" rests only on a 5-minute gap between two outputs of the same agent.
- A7 to A11 are claimed "in the register" but are in no readable file. A7 is already out of date (Agent Plugins 1.0). Kill: the RAID trace is broken.
- C1 and C2 share 12 options. C1 and C4 share 10. Kill: "five candidates" overstates the spread. The real differences are 3 or 4 rows (K3, K4, K5, K8).
- The prune rule was not applied the same way to all options. K3 "prose with no check" is pruned by a lesson, but K3.6 (memory, "context, not enforcement") stays in C3. Kill: the pruned list mixes judgment and requirement breaks.
- The effort is undercounted: "most of 4.1 was prepared before the clock started". The researcher used 174k tokens. Kill: R1 (the process takes too long) cannot be judged from the timing given.
- C7 depends on client-side pre-push hooks (K7.3) and on A8 (`--no-verify` refused). A person or a non-SE agent can push past them. K7.4 (local "not rocket science") is only "described". Kill: Guardrails at landing has no shipped local enforcement in C1, C3 or C4.

## Round 6: Steelman
The strongest opposite case: Gate 4 should approve one candidate, harness-native (C1), with C0 as the datum. The box should become 3 or 4 decision records for each row.
- The platforms converged in 2026. Agent Skills and Agent Plugins 1.0 are open standards that both harnesses read. Copilot hooks can deny. AGENTS.md is read by both. The shape of C1 is now the default, and C2 repeats quack v3 (MCP-first, 29,300 tokens a turn, dropped in v4).
- C4 works against the bet (it buys design input). C3 breaks hard constraints. C0 is the datum, not a choice. So the live set is C1 against C2, and they share 12 of 29 options.
- What stays open is a few row choices: guidance as skills or inside tools (K3.2 against K3.9); tool runner as task runner or MCP (K4.6 against K4.4); state file or derived state (K2.9 against K2.4); trace or no trace (K5.5 against none, A5). Four decision records would show this with less text than a 5-line box and 5 cards. This is the steelman from Gate 3 again: "build monitors and test impact only once the benchmark shows they pay".
- 4.1 nearly meets its own skip rule. 18 of 35 functions restate one requirement, and half the clusters were drawn by judgment. The two gaps it found (template shape, project marker) could come from a requirements review alone.
The case against the steelman: the hybrid (SE design input plus an outside design-output framework) is a real second shape that the vision asks for. One-candidate approval would hide it.

## Drowning in process?
Partly yes: there is much text for little decision value. It is not drowning in time.
- Volume: 35 functions, 66 flows, 11 criteria, 17 rated groups, 88 options, 21 prunes, a 56-cell coverage table, 5 cards, 77 KB.
- Decision value: 5 candidates. C0 is fixed (datum). C3 is infeasible. C4 is against the bet. That leaves 2 live candidates, and they share 12 options. 19 options are not used.
- The finders that are not prior art: 25 of 56 cells were skipped. They gave 24 options, mostly variants of prior art. The chapter says so: "the cheap finders mostly echo what exists".
- The fit check found 2 exclusions by tool. Its own finding says "flow types rarely exclude". The flow typing in 4.1 therefore gave almost no input to 4.4.
- The cluster structure (8 rows) is mostly judgment. The DSM tool gave 20 clusters at level 2.
- Against "drowning": the wall clock was about 15 minutes plus a 5-minute researcher run. The search found real items for later chapters: the C7 breaks of old SE, no outside machine factor, and the probe with the repeated board-write sequence. The f04 gap was found and fixed.
- Net: the steps that paid are prior art plus trimming (4.3) and the cards. 4.1 flow typing, the 7-finder catalog and the full-width box cost text and returned little. They gave little information for the decision.
