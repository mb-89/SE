# Row 10 Learning: option search (step 4.3)

Functions: C13 Learn (F22, F54) and D6 Run the benchmark (F55, IF7, Q1).
Hub message types: C13 takes `request` (note, retro ask, yes), `session`, `log` and puts `item`, `answer`.
D6 takes `request` (bench ask, yes) and `log`, and puts `answer` and `log` (the benchmark history).
The row has six jobs. The options are grouped by job: notes, close and private check, measure, retro, build an
accepted tool, benchmark. All web sources were checked on 2026-12-12.

## 1. Options

### 1a. Keep notes (F54.a, F54.b)

| # | Option | What it does | Source | In → out | Evidence | Finder |
|---|---|---|---|---|---|---|
| N1 | Old SE `se note` (baseline) | Appends one line per note, with its UTC time, to `notes.md` in a session-local folder outside the repo. The session's report carries the notes to the retro. | `SE@main:components/wrapup/notes.go` | request (note), session → answer; store: session folder | shipped (own use) | prior art |
| N2 | Note as an item with states | A note is a Markdown file with front matter. It starts as `noted` and is later decided. Private notes live under `.se/work`, travelling ones under `spec/work`; the folder says which, not a field. | Quack v4 `spec/processes/note.process.yaml`, `spec/rationale/tokens-are-notes-in-two-folders.md` | request (note) → item | shipped (own use) | prior art |
| N3 | Notes pipeline: one file per note, triage later | Capture is one file per note with its source, asked once. Triage later routes or rejects each note. A note is not a check. | Quack v1 `spec/decisions/notes-pipeline.md` | request (note) → item; retro ask → item | shipped (own use) | prior art |
| N4 | Session artifact as the private store | Notes live in a private store the harness gives the session (where it has one), else in local files (F54.b). Deleted after the field report. | F54.b; IF1.f | request (note), session → answer | described | prior art |
| N5 | Fire-and-forget note call | The agent's MCP tool or the person's `se note` puts a `request` on the hub and gets the `answer` at once. C13 writes the note later, off the work's path. Sorting happens at close, never at capture. | TRIZ C-a below | request (note) → answer (ack), then store | idea | TRIZ |
| N6 | Fleeting-notes inbox | From personal knowledge practice: capture into an inbox with no structure, process the inbox in one later sitting. Maps to: notes raw, sorted only at close. | Zettelkasten "fleeting notes" (standard reference, not searched) | request (note) → store; session (end) → item | described | analogy |
| N7 | Note as a marker in the transcript | No own note store. A note is a tagged line in the transcript the harness already keeps locally. The close step reads the tagged lines out. | trimming of N1; adapters as in the probe | request (note) → transcript line; session (end) → item | idea | trimming |
| N8 | Checkpoint digest | At each compaction or checkpoint `session` event, C13 writes an interim digest of the notes so far. A session that crashes or is archived without a close loses at most the notes since the last checkpoint. | SCAMPER reverse (push, not pull); TRIZ principle 11 (cushion in advance) | session (compaction) → item (digest) | idea | SCAMPER |

### 1b. Close the session and check for private content (F54.c, F54.d, F22.h)

| # | Option | What it does | Source | In → out | Evidence | Finder |
|---|---|---|---|---|---|---|
| R1 | Old SE field report (baseline) | The field report sits in the pull request description, laid out by a template and checked against it. It answers the retro's standing questions, so the retro takes those answers as they stand. | `SE@main:components/delivery/fieldreport.go`, `guidance/work/retro/01-procedure.md` | session (end), notes → item (field report), finding | shipped (own use) | prior art |
| R2 | Close on the harness's session-end hook | Both harnesses fire a non-blocking session-end hook. SE turns it into a `session` event and C13 writes the field report. | Claude Code hooks (SessionEnd); Copilot CLI hooks reference `sessionEnd`: https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-hooks-reference | session (end) → item | shipped (both harnesses) | prior art |
| R3 | After-action review as the report's frame | Four questions: what was meant to happen, what happened, why, what to keep or change. Not about blame. Each note maps to one answer or is closed with a reason. | US Army AAR; https://en.wikipedia.org/wiki/After-action_review | session (end), notes → item | described (long-used practice) | analogy |
| R4 | Confidential report, de-identified, then shared | The reporter's raw report stays with a neutral keeper. Staff strip what identifies people, then the report enters the shared database. Over 45 years, NASA says no identity leaked. Maps to: raw notes stay in the session; only the checked field report leaves. | NASA ASRS: https://en.wikipedia.org/wiki/Aviation_Safety_Reporting_System, https://hsi.arc.nasa.gov/factsheets/Connell_asrs.pdf | notes → item (de-identified) | shipped (aviation) | analogy |
| R5 | Pattern scrub in Go | A fixed list of patterns (e-mail, home folder with a user name, access tokens) is replaced by `[private]` before anything leaves the session. Deterministic, standard library only. | Probe P1 below | item (draft report) → item (scrubbed), finding (hits) | shown (probe) | probe |
| R6 | gitleaks on the notes folder | A Go binary that scans files or folders for secrets with a rule set. RUNME installs it from its official release. | https://github.com/gitleaks/gitleaks | item (draft report) → finding | shipped | prior art |
| R7 | Person reads the draft before it leaves | The field report is a page (row 2) with the scrub's hits marked. The person confirms or edits before it is shared. | heuristic "two keys" (H7) | item → page → item | idea | heuristics |
| R8 | Empty session, no report | A session with no notes and no findings closes with a one-line report written by the tool, no agent turn. | SCAMPER eliminate | session (end) → item | idea | SCAMPER |

### 1c. Measure: time, commands and tokens per step (F22.a)

| # | Option | What it does | Source | In → out | Evidence | Finder |
|---|---|---|---|---|---|---|
| M1 | Transcript adapters to one event shape | One adapter per harness turns its transcript into plain events (tool, command, start, end, success). Signals are small functions over the events. Old SE has a Claude Code adapter and a Copilot fixture. | `SE@main:scripts/transcript_signals.py`, `tests/fixtures/copilot/`; probe P1 ports the idea to Go | session, transcript → log | shipped (own use), shown (probe, both formats) | prior art, probe |
| M2 | Copilot CLI session files | Every Copilot CLI session is kept in `~/.copilot/session-state/<id>/events.jsonl`, with a final usage record. The usage gives premium requests and durations, not tokens. | https://docs.github.com/en/copilot/concepts/agents/copilot-cli/chronicle; probe P1 | transcript → log | shipped | prior art |
| M3 | OpenTelemetry GenAI spans from both harnesses | Claude Code and VS Code Copilot Chat can both emit OpenTelemetry, with `gen_ai.usage.input_tokens` and similar fields. A local collector writes them to a file SE reads. One format, two harnesses. | https://code.visualstudio.com/docs/agents/guides/monitoring-agents; https://opentelemetry.io/docs/specs/semconv/gen-ai/gen-ai-spans/; https://code.claude.com/docs/en/monitoring-usage | spans → log | shipped (both emit; the GenAI conventions are still "development") | prior art |
| M4 | ccusage | Reads Claude Code's local transcripts and reports tokens and cost per session or day, as JSON. | https://www.npmjs.com/package/ccusage | transcript → log (tokens) | shipped (Claude only) | prior art |
| M5 | The hub's own log as the measure | The hub already logs every message with its time (H0). Step times and SE tool calls come from that log, with no transcript. Only the agent's own native tool calls and tokens need the transcript. | scrutiny.md (H0 logs every message); trimming | log → log (per step) | idea | trimming, SCAMPER (put to other use) |
| M6 | Old SE metrics line per command | One JSON line per SE command run: command, start, wall seconds, exit code, plus what the command adds. | `SE@main:scripts/metrics.py` | log → log | shipped (own use) | prior art |
| M7 | Built-in usage reports of the harness | Claude Code's `/insights` reads 30 days of transcripts, tags friction (wrong approach, rejected action and more), and proposes rules, skills and hooks. VS Code has an Agent Debug Log that exports OTLP JSON. Read as an extra input when present, never required. | https://nicolasrouanne.github.io/claude/insights/README.html (community write-up; no official page found); https://code.visualstudio.com/docs/agents/agent-troubleshooting/chat-debug-view | transcript → item (report) | shipped (harness-specific) | prior art |
| M8 | Measure from logs, not from self-reports | In METR's trial, developers believed the agent saved them 20% of time; measured, it cost 19% more. Time comes from logs only; the field report never estimates time. | https://arxiv.org/abs/2507.09089 | log → log | shown (study) | heuristics |

### 1d. Run the retro: report, propose, overhaul (F22.b to F22.d, F22.f to F22.h)

| # | Option | What it does | Source | In → out | Evidence | Finder |
|---|---|---|---|---|---|---|
| A1 | Old SE retro and overhaul (baseline) | A due trigger, `retro.py collect` (window, field reports, rule checks), a standing-question matrix the agent must fill, then classes with cause, fix and home. Live sessions are asked for field reports. The owner judged it too slow. | `SE@main:guidance/work/retro/01-procedure.md`, `scripts/retro.py`, `components/retro-due/` | request (retro ask), log, item → item (report, proposals) | shipped (own use) | prior art |
| A2 | Quack retro and overhaul methods | "Fix what produced it, not only what it produced"; "has the process gone stale?"; "every shell command is a missing tool"; v5 runs the retro as a process with leaves. | Quack v3 `guidance/method/retro.md`, v4 `spec/guidance/methods/retro.md`, v5 `.claude/commands/se-retro.md` | request, log → item | shipped (own use) | prior art |
| A3 | Repeated-sequence miner | Normalised commands per session form a sequence database. A frequent-sequence miner (n-grams, or PrefixSpan with a minimum support) lists sequences seen 3* times or more. Each becomes a tool proposal (F22.d). | PrefixSpan: https://www.philippe-fournier-viger.com/spmf/PrefixSpan.php; probe P1 (n-grams) | log → item (proposals) | described (algorithm shipped in SPMF); shown (probe, n-grams) | prior art, probe |
| A4 | Workflow induction by a model | A model reads past trajectories and writes reusable sub-routines into the agent's memory. The paper reports 24.6% and 51.1% relative gains on two web benchmarks. Here: the output is a guidance proposal, accepted by the person. | Agent Workflow Memory, ICML 2025: https://arxiv.org/abs/2409.07429 | log → item (proposals) | shown (paper) | prior art |
| A5 | Transcript search and clustering with rubrics | A model summarises, clusters and searches transcripts, and checks them against rubrics. It found missing packages that raised a benchmark's solve rate from 68.6% to 78%. | Docent (Transluce): https://transluce.org/introducing-docent | log → item (findings) | shipped (preview; whether it runs fully local is open) | prior art |
| A6 | Exceedance monitoring per step | From flight data monitoring: every step has a time budget; the retro lists each exceedance and the trend, without names. Quarterly feedback cut exceedances in a fleet study. | FOQA/FDAP: https://caaf.org.fj/wp-content/uploads/2024/10/AIC-08-18-Guidance-on-the-Establishment-of-a-Flight-Data-Analysis-Program-FDAP.pdf; https://ntrs.nasa.gov/api/citations/20180006873/downloads/20180006873.pdf | log, settings (budgets) → item (exceedance table), finding | shipped (aviation) | analogy |
| A7 | Field reports answer the standing questions | The retro only adds up answers already given at each close; it reads a transcript only where an answer is missing. | A1 (old SE does this); TRIZ C-d | item (field reports) → item (report) | shipped (own use) | TRIZ |
| A8 | Micro-retro at every close | Each field report ends with "one thing to change". The batch retro every 3* iterations then sorts and decides. | SCAMPER modify; AAR | session (end) → item | idea | SCAMPER |
| A9 | Payback in every proposal | A tool proposal states time saved per run × runs per iteration × iterations left, against the time to build it. | xkcd 1205 "Is it worth the time?" (standard reference, not searched) | log → item (proposal with payback) | described | heuristics |
| A10 | Sunset review with the rule's reason | Every rule carries why it exists. The overhaul removes only rules whose reason is gone or that never fired, and only on the person's yes. | Chesterton's fence; fitness functions (iteration 1's search); F22.g | log, item → item (proposals to switch off) | described | heuristics |
| A11 | Agile retrospective structure | Set the stage, gather data, generate insights, decide, close. | Derby and Larsen, *Agile Retrospectives* (iteration 1's search) | item → item | described | prior art |

### 1e. Build an accepted tool (F22.e)

| # | Option | What it does | Source | In → out | Evidence | Finder |
|---|---|---|---|---|---|---|
| B1 | Scripts become components (baseline) | Frequent work moves from scripts to Go components behind SE's MCP door; a guard warns, then refuses, the hand-made way. | `SE@main:docs/scripts-become-components.md` | request (yes), item (proposal) → item (work item) | shipped (own use) | prior art |
| B2 | An accepted proposal is an ordinary work item | No build function in C13. The yes turns the proposal into a work item that the inner loop (row 9) builds, blesses and lands. | scrutiny.md ("a new tool is ordinary work"); trimming | request (yes) → item (work item) | described | trimming |
| B3 | Tool made once by a strong model | A strong model writes a reusable tool; cheaper runs use it after. A later paper warns such libraries grow redundant. | LATM: https://arxiv.org/abs/2305.17126; Voyager: https://arxiv.org/abs/2305.16291 (iteration 1's search) | item (proposal) → item (tool) | shown (papers) | prior art |
| B4 | Skill drafted and evaluated with and without | A skill-making skill drafts the new skill and runs evals with and without it. | https://github.com/anthropics/skills (skill-creator) | item → item (skill), result | shipped (skill format read by both harnesses) | prior art |

### 1f. Benchmark a version against a plain agent (F55, IF7, Q1)

| # | Option | What it does | Source | In → out | Evidence | Finder |
|---|---|---|---|---|---|---|
| X1 | Rewind and re-walk (baseline) | The record is rewound to the parent of an archived iteration; the run re-walks it. The ceiling is structural: newer commits are absent from the fetch. A positive control checks the rewind. The record holds SE version, harness, model, effort and hop times. | Quack v3 `deliverable/engine/benchmark.ts`, `benchmark-guard.ts`, `machines/items/benchmark-run.md`, `methods/meth-benchmarking.md` | request (yes), log → log (run record), answer | shipped (own use) | prior art |
| X2 | Harbor with a task dataset | The Terminal-Bench team's harness runs agents (Claude Code, Codex CLI, OpenHands and more) on task datasets in containers, with deterministic checks. A custom dataset of SE's own tasks is possible. Copilot support not confirmed. | https://github.com/harbor-framework/harbor | request (yes) → log (results) | shipped (needs a container engine) | prior art |
| X3 | Every task with and without | Each task runs twice: plain agent, and agent with the added layer. Deterministic verifier, oracle solution. Critics say hand-made skills overfit the tasks. | SkillsBench: https://arxiv.org/abs/2602.12670; critique: https://arxiv.org/abs/2604.04323 | request (yes) → log (paired results) | shown (paper) | prior art |
| X4 | Inspect evaluation framework | Open evaluation framework with sandboxed agent runs (Docker, Kubernetes, VM). Python. | https://aisi.gov.uk/blog/the-inspect-sandboxing-toolkit-scalable-and-secure-ai-agent-evaluations; https://pypi.org/project/inspect-ai/ | request → log | shipped | prior art |
| X5 | Randomised assignment of real tasks | Real work items are randomly assigned "with SE" or "plain"; time and rounds come from the logs. No separate suite. | METR trial design: https://arxiv.org/abs/2507.09089 | request (yes), log → log | shown (study) | analogy (clinical trial) |
| X6 | Replay recordings for SE's overhead only | Recorded sessions are replayed through SE's hooks and checks with no model calls. This measures SE's own overhead (R9) at near zero cost; quality still needs X1 to X5. | TRIZ C-c, principle 26 (copying) | log (recording) → log (overhead) | idea | TRIZ |
| X7 | Held-out tasks | Benchmark tasks are never shown to the agents that develop SE, so SE cannot be tuned to them (Goodhart). Quack's structural ceiling is one form. | Goodhart's law (standard reference); X1 | request → log | described | heuristics |
| X8 | One measure for retro and benchmark | The benchmark scores runs with the same adapters and signals the retro uses (M1). One set of numbers, one owner. | SCAMPER combine | log → log | idea | SCAMPER |
| X9 | Change size picks the suite | A small change gets a small suite or a skip; a large one the full suite. The ask states the size and the recommendation (F55.a). | Quack v3 `change_size` field; TRIZ principle 1 (segmentation) | request, log → answer (recommendation) | shipped (own use, the field); idea (the rule) | TRIZ, SCAMPER |

## 2. Pruned options

| Option | Breaks |
|---|---|
| Harness memory as the note store (Copilot Memory: stored on GitHub, visible to repository owners, expires after 28 days, https://docs.github.com/en/copilot/concepts/agents/copilot-memory; Claude auto memory) | F54.b and F54.d: notes leave the session before the private check. Also harness-specific. Usable only as an extra source the retro may read. |
| Presidio (model-based PII detection, https://github.com/data-privacy-stack/presidio) shipped as SE's private check | Fixed block Go: it needs Python and a language model on the machine. A model check is also not deterministic (C6). Pattern scrub (R5) and gitleaks (R6) stay. |
| Hosted trace platforms as the measure or notes store (hosted Docent, Langfuse cloud, LangSmith) | F54.d: transcripts leave the machine before the private check. Fixed block: no hosted services in the loop. |
| Harbor or Inspect on cloud sandboxes (Daytona, Modal) | Fixed block: no hosted CI or hosted runners. Local container mode stays in X2 and X4. |
| Benchmark started by CI on a schedule | Fixed block no CI; and F55.a: a run only on a person's yes. |
| Public leaderboard numbers instead of own runs | F55.b and Q1: not the same setup, and no plain-agent baseline for SE's own tasks. |
| Self-tuning overhaul that switches rules off by itself; tools added without a yes (iteration 1) | F22.e and F22.g: only the person accepts or switches off. |
| `/insights` or ccusage as the only measure | Harness-neutral rule: Claude only. They stay as optional extra inputs (M4, M7). |

## 3. Coverage

| Finder | Options | Note |
|---|---|---|
| Prior art and benchmarks | 26 | Web, checked 2026-12-12; old SE (`main`) and Quackitect v1, v3, v4, v5. v2 has only retro evidence files, no reusable mechanism. |
| TRIZ | 4 (N5, A7, X6, X9) | C-a: capture completeness against flow (principle 10 prior action, separation in time): N5. C-b: share findings against keep private (principle 2 taking out, separation in time): R5 with R4. C-c: trustworthy benchmark against cost (26 copying, 1 segmentation, 23 feedback for the fault stop): X6, X9. C-d: thorough retro against a quick retro (10 prior action): A7. |
| Analogy | 5 (N6, R3, R4, A6, X5) | Aviation reporting, flight data monitoring, military after-action review, personal knowledge capture, clinical trials. Shop-floor suggestion systems gave nothing new beyond A8 (merged). |
| Trimming | 3 (N7, M5, B2) | Not doing notes as an own store; letting the hub's log do the measuring; letting the inner loop build tools. Dropping the benchmark breaks F55 and Q1 (pruned). |
| Heuristics | 5 (M8, R7, A9, A10, X7) | Measure, don't ask; two keys before release of private data; is it worth the time; Chesterton's fence; Goodhart's law. The rule of three gave the 3* threshold already in A3 and F22.d (merged). |
| SCAMPER | 6 (N8, R8, M5, A8, X8, X9) | On old SE and Quackitect. Substitute: hub note in place of the notes file (N5). Combine: one measure for retro and benchmark (X8). Adapt: quack's rewind to SE's own history (X1). Modify: micro-retro (A8). Put to other use: hub log (M5). Eliminate: empty-session report (R8). Reverse: push digests, not pull (N8). |
| Probe | 3 shown (M1, A3, R5), 1 found (R5) | P1 below. |

### Probe P1: one event shape from two harnesses, repeats, and the private check

A 166-line Go program, standard library only (`row-10-probe/main.go` beside this file). Two adapters (Claude Code JSONL, Copilot CLI `events.jsonl`) turn
the transcripts into one event shape. It sums time per tool, lists failed calls and counts repeated commands and
command pairs. A scrub runs on a seeded note. Input: old SE's three transcript fixtures (`SE@main:tests/fixtures/`;
the Copilot one is hand-written, not recorded). Run time: 2 ms.

```
events: 10
usage record: copilot_smoke.synthetic.jsonl {"premiumRequests":1,"sessionDurationMs":4500,"totalApiDurationMs":2000,...}
time per tool: map[Bash:6s Write:2s se-status:100ms]
failed calls: map[Bash make widget:1 Bash uv run python scripts/transcript_signals.py --json second.jsonl:1]
repeated x2: Bash:make widget
repeated x2: Write:tools/count.py
private check: 3 hits -> ... tests slow in [private]/se; ask [private]; token [private]
```

What it shows: (1) one Go adapter per harness is small; both formats fold into one event shape. (2) Copilot's
usage record has premium requests and durations, not tokens, so "tokens where the harness logs them" (F22.a)
means different units per harness. (3) A retry after a failure ("make widget" fails, then passes) shows up as a
repeat; the miner must tell retries from true repeats. (4) A pattern scrub works on the obvious cases; it cannot
find names without a pattern. Not shown: a real recorded transcript (none was on this machine), and PrefixSpan on
long sequences.

## 4. Open questions for the person

1. Benchmark runs and a container engine: X2 and X4 need Docker or similar on the machine that runs the benchmark.
   Is that allowed for benchmark runs only, or must the benchmark run without containers?
2. Effort units: Copilot logs premium requests, not tokens. For Q1, is a per-harness unit acceptable, or must the
   effort be in one unit across harnesses?
3. Names in notes: a pattern scrub cannot find a colleague's name. Should the private check be patterns plus the
   person's read of the draft (R7), or patterns only?
