**Gate 5 (Architecture): first-pass review by an outside reviewer** (7 Dec 2026)

Read: `ch5/method5.md`, `ch5/chapter5.md`, `5.1-pugh.md`, `5.4-records.md`, `spikes.md`, the ch5 data and tools, `tools/pugh.py`, `tools/trace.py`, and the ch1 to ch4 context. I reran `pugh.py`, `arch.py measure|records|seed` and `trace.py` on a copy. The matrix, `measure.json` and `records.json` come out the same. `seed.json` differs: it was made before the bus change (see 8). Online checks are dated in round 3.

## 1 Form

- Passes. `chapter5.md` (161 lines) is generated from the data and is easy to follow, step by step.
- The 13 walk hinges appear twice: in the walk table and again, word for word, in RAID R5 to R17.
- Some hinges refer to history the reader cannot see ("The new path guard does not help here").
- The 5.1 note is stale. Its pugh fence holds L0 to L4 only, so the note's engine still suggests L1. Its "What if" item compares against L1, not W. Bless is pending.
- The spike record says "main → subagent → subagent → worker", but `spike1/worker.txt` says "depth 2".

## 2 Verify

Open points of Gate 4: point 11 (A8: pre-push hooks can be skipped) was "moved to 5.2". 5.2 did not spike it and gives no skip reason. The other points are closed or carried.

| Passes when | Verdict | Evidence |
|---|---|---|
| every step has its outputs | pass | 5.1 to 5.6 each have files and a section |
| guessed marks that flip, and feasibility doubts of a winning candidate, spiked or skipped with a reason | partial | 1 of 7 L1 doubts was spiked (nesting). No reason is given per doubt for hooks deny `--no-verify`, contextgit F31, testmon F29, K3.11, K4.12, or for the G1 doubt (build targets for prose steps). Mark flips: none, checked |
| the matrix computes the winner against today | pass | rerun: L1 26, L2 21, L4 3, L3 veto; W 32; no weight flip |
| graft check done, each graft with its result | pass | G1 and G4 kept, G2 and G3 dropped, each with a reason |
| each decision has a record with rejected options and requirement | partial | DEC2 to DEC9 exist. Rejected options are IDs without reasons. The 6 or so unused options per row are not named. "Requirements" lists the whole cluster, not the one that forced the choice |
| each function on an element, each flow an interface, each move its driver | partial | 36/36 functions on one element. Flows through the stores state, config and findings have no interface (finding 8). The IGTA output (42 singleton groups) did not lead to the 9 elements, and the moves between them are not recorded |
| every requirement reaches the structure; each budget adds up | partial | F20 is counted as reached, but it is not (finding 6). Q2 (5 min + 30 s + 5 min) and Q11 (9×13 s + 3 s) add up. Q1 and Q15 are not split |
| each scenario has a fresh verdict; at risk = RAID risk, unaddressed = issue | partial | 17/17 verdicts, R5 to R17 logged. Q3, Q5 and Q15 name parts with no allocation but are rated "at risk", not fixed. Every R is P3: the ratings are mechanical |

Step models: 5.1 is followed (bless pending). 5.2 is followed for one doubt only. 5.3 is followed. 5.4 is missing step 2 (reasons). 5.5 is missing the decision × element matrix, the co-change DSM from old SE's git history (that history exists), decisions shared, size against one agent's budget, and make/buy per element. 5.6 is followed, and the send-back to 5.5 worked once.

## 3 Validate

Is this the right architecture? Mostly yes. W is the harness-native line plus APM and build targets. It leads by 11 points with no weight flip. It uses what both harnesses ship in 2026. The facts it rests on, checked online on 7 Dec 2026:
- APM: `apm-cli` 0.39.4 on PyPI, 2 Dec 2026, confirmed. Its targets matrix writes hooks to `.claude/settings.json` and `.github/hooks/`, and path-scoped rules to `.claude/rules/`. It does **not** translate hook events or payloads between Claude and Copilot, so SE still keeps two hook dialects. 0.39.0 to 0.39.4 came out in 8 days: the format is still young.
- Claude Code: 2.1.337 exists (2.1.339 is the latest). Changelog: 2.1.217 turned nesting off; 2.1.219 made "nested subagents up to depth 3 by default". The spike's depth-1 result comes from this cloud environment, not from the default. The default changed twice in one week.
- Copilot: the CLI reference lists `COPILOT_SUBAGENT_MAX_DEPTH`, default 4, but the same page also has a table that says 6. VS Code `chat.subagents.allowInvocationsFromSubagents` is off by default, confirmed. A `preToolUse` deny is documented for the CLI and the cloud agent. VS Code hooks are Preview. VS Code reads Claude-format hooks only with `chat.useClaudeHooks`, which is off by default. Copilot hook timeouts (30 s default) fail open.
- contextgit (K5.17, which carries F31): 1.2.0 of 5 Dec 2025 is the last release. Four releases came out in 3 days, none since. The repo has 10 stars, one maintainer and about 28 downloads a month. No orphan or "traces to nothing" report is documented.
- Vectimus: 0.22.2 of 2 Jul 2026. Dropping G3 is justified.
- Copilot OpenTelemetry: a JSON-lines file export exists. The default exporter is otlp-http, so the Q8 hinge is real.
- **Missed prior art:** both harnesses now have OS-level local sandboxes with a filesystem write policy. Copilot local sandboxing went GA on 7 Oct 2026 (CLI, app, VS Code Agent Host), with the working directory writable by default. Claude Code has a Bash sandbox. Neither appears in 4.3/4.4 (`grep sandbox` finds nothing). They carry Q16, and part of Q3, better than a hook that must parse every shell command (R8).

Assumptions to log: APM's format stays stable; harness nesting defaults stay as they are; contextgit is maintained.

## 4 Goals and traces

| Goal or value proposition | Met by | Verdict |
|---|---|---|
| A choice anyone can check | 5.1 `tools/pugh.py`, reproducible | met; the note's fence lacks W (form) |
| Better than today, or keep today | 5.1 datum L0 | met |
| Close calls rest on evidence | 5.1/5.2 | partial: no close call, but 6 feasibility doubts were not spiked |
| Every requirement has a home; each decision recorded once | 5.4, 5.5, 5.6 | partial: F20 is a false reach; DEC3 and DEC5 are each split over two elements |
| Guidance | E3, DEC4 (K3.2, K3.12, K3.21, K3.11) | met in structure; two parts are own ideas (K3.21, K3.11) |
| Guardrails | E6, E8, DEC6, DEC8 | met in structure; the carrier (hooks) is unproven (A8) |
| Tools | E4 (K4.10, K4.11, K4.12, K4.6), E9 K8.9 | met |
| Lean output | E6 K5.17 contextgit (F31) | at risk: weak tool (round 3) |
| Speed | cross-cutting, Q1 on E3/E4/E7 | at risk; no overhead budget (finding 2) |
| Modularity | E4 registry (Q17) | at risk (R15); shared file formats |
| Without an agent | E4 f36 (F34) | partial: the HTML-forms half of the value proposition has no requirement (ch3 gap) |
| Story 4 foreign project, story 6 remove | Q3 on E2/E6; F17 f03 on E1 | Q3 at risk; uninstall spans 5 install routes, not checked |

## 5 Red team

- The hooks are the one guard for Q3, Q16, Q14 and Guardrails. A hook cannot find the target of every shell command. VS Code hooks are Preview, and Copilot timeouts fail open. The OS sandboxes were not considered.
- Speed is goal one, and old SE died of overhead (91-min battery; ch1: "guardrails slowed us"). W adds work on every tool call (path guard, Vale, log), a checkpoint commit per step, contextgit scans and a background runner. No element has a time limit for this.
- The loops were "fixed" by adding `state`, `config` and `findings` to `BUS` in `arch.py` (commit 33fab8ce): 4 of 5 loops vanished by reclassification. The coupling remains as shared file formats with no owner or schema. The walk says the same for Q17.
- `trace.py` counts an option as covering a function when the function ID appears in its text. K1.12 reads "f04 goes", so it is counted as covering f04, and F20 shows as "reached". Chapter 3 still requires F20.
- About 15 outside tools across Python, Node, Go, Rust and winget/apt. This puts the 5-minute install (Q2), Windows (Q12) and a clean uninstall (F17) at risk. R1 says the process degenerates when we do too much.
- Q7 says "addressed", but K8.7 skill-creator and Vale style packages come from GitHub repos outside the allowlist.
- The records do not decide: lefthook/prek/pre-commit, cocogitto/git-cliff, just/go-task, MADR/adr-tools all stay open. DEC2 keeps K1.1 RUNME but says "no own installer logic". K2.7 `/init` writes CLAUDE.md, which hides the "one" AGENTS.md (K2.13) from Claude Code.
- Harness portability +2 for W is generous. APM does not translate hooks, and K3.16 (Claude only) and K3.18 (VS Code only) remain. This does not flip the winner.
- Kill criterion: in both harnesses, neither a hook nor the local sandbox can stop a write outside the repository or a `git push --no-verify`. Then the Guardrails and Q16 carrier is gone, and the work goes back to 4.4.

## 6 Steelman the opposite

The best case is for L2 "SE as one tool", or for keeping L0 and fixing its three faults. The gap claim of chapter 1 is deterministic tools. L2 owns them in one program, needs no APM 0.x and no contextgit, runs every step without an agent, and is harness-neutral through MCP and the CLI. W's two kept grafts improve it. One of them (K4.10, K4.11) came from L2, which shows L2's ideas are strong. The graft check ran one way: L2 was never offered W's hooks or skills. Of 44 marks, 35 are guessed, made by an agent that read cards written by the composer. The six unspiked doubts carry up to 19 of W's 32 points, and the one-step flip tool cannot see a combined failure. Keeping L0 (pin the version, use the local verdict, try Copilot) is the cheapest way to stay out of R1.
The steelman does not overturn the choice. L2 with a hook graft scores about 24 against 32. But it argues for spiking the doubts that carry W's lead, and for keeping the outside tool count low.

## Findings

| # | Finding | Impact | Difficulty | Blocking |
|---|---|---|---|---|
| 1 | Q16 (and part of Q3) rests on a hook path guard that must parse shell; the OS-level local sandboxes in both harnesses (Copilot GA 7 Oct 2026; Claude Code Bash sandbox) were missed in 4.3/4.4. Add the option, re-allocate Q16 and Q3 | H | L | yes |
| 2 | Q1 has no budget. SE's own overhead (hooks on every call, checkpoint commits, Vale, contextgit, background runner) has no limit per element, though overhead is what failed before (R1) | H | L | yes |
| 3 | Gate 4 point 11 (A8: a hook refuses `git push --no-verify` in both harnesses) was moved to 5.2 and not spiked; VS Code hooks are Preview | M | L | no |
| 4 | Six L1/G1 feasibility doubts not spiked and no per-doubt skip reason; together they carry up to 19 of W's 32 points | M | L | no |
| 5 | contextgit is too weak for F31 (last release 5 Dec 2025, 10 stars, no orphan report documented); DEC6 rated P M should be higher; check the tripwire now | M | L | no |
| 6 | F20 shows as reached but is dropped: the ID match in `trace.py` counts K1.12's "f04 goes". Decide F20 in chapter 3 or choose K1.8; fix the tool | M | L | no |
| 7 | Records: rejected options have no reasons; unused options not named; requirement is the whole cluster; sub-choices left open; DEC2 RUNME contradiction; K2.7 against K2.13 | M | L | no |
| 8 | Loops removed by marking state/config/findings as bus; these stores have no interface or owner; DEC3 and DEC5 each shared by two elements; decision × element, co-change and size not computed | M | M | no |
| 9 | Walk rates allocation gaps "at risk" (Q3 own writers ignore the mode; Q5 refusals in E1/E2/E8 and hooks; Q15 long work in E1/E7/E8); allocate them now | M | L | no |
| 10 | Q7: K8.7 skill-creator and Vale packages come from outside the allowlist | M | L | no |
| 11 | About 15 outside tools across 5 ecosystems put Q2, Q12 and F17 at risk; no tool budget | M | M | no |
| 12 | IGTA output (42 singletons, from a stale seed) unused; the elements are the box rows; moves not recorded | L | L | no |
| 13 | Nesting depth is volatile (Claude Code default changed twice in July 2026; Copilot docs say 4 and 6; VS Code off); A12 P2 is low; spike record against worker.txt | L | L | no |
| 14 | W's Harness portability +2 is generous: APM does not translate hooks; harness-only K3.16 and K3.18 remain | L | L | no |
| 15 | 5.1 note stale: fence without W and grafts, "What if" against L1, bless pending | L | L | no |
| 16 | Form: R5 to R17 repeat the walk hinges; all R at P3; the input of the second walk was not kept | L | L | no |
| 17 | The HTML-forms half of "Without an agent" has no requirement (ch3 gap) | L | L | no |
| 18 | The graft check ran one way (L2 not offered W's parts); the steelman shows W still leads | L | L | no |

## Proposed verdict

**Pass once blocking points 1 and 2 are closed, with no second review.** The architecture is sound at its core. The winner is robust (lead 11, no weight or one-step mark flip). The tools reproduce, and every step has its outputs. To close 1: add the harness sandboxes as a K5 option, graft them into W, and move Q16 (and the write part of Q3) onto them, with the hook as a second line. To close 2: give Q1 an overhead budget per element (for example time per hook call, per checkpoint commit and per landing check), with a fitness test. Findings 3 to 6 are cheap and should be closed in the same pass. The rest are open points, carried into chapter 6 or the next iteration.

Sources: [Claude Code changelog](https://raw.githubusercontent.com/anthropics/claude-code/main/CHANGELOG.md); [Copilot CLI reference](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-command-reference); [Copilot hooks reference](https://docs.github.com/en/copilot/reference/hooks-reference); [VS Code subagents](https://code.visualstudio.com/docs/agents/subagents); [VS Code hooks](https://code.visualstudio.com/docs/agent-customization/hooks); [Copilot local sandboxing GA](https://github.blog/changelog/2026-10-07-local-sandboxing-for-github-copilot-now-generally-available/); [APM targets matrix](https://microsoft.github.io/apm/reference/targets-matrix/); [apm-cli on PyPI](https://pypi.org/project/apm-cli/); [contextgit on PyPI](https://pypi.org/project/contextgit/); [ContextGit repo](https://github.com/Mohamedsaleh14/ContextGit); [vectimus on PyPI](https://pypi.org/project/vectimus/); [Copilot OpenTelemetry reference](https://docs.github.com/en/copilot/reference/enterprise-administrators/opentelemetry-reference).
