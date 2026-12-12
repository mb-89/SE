# 5.1 facet scoring brief: g2-agent-guard-learn

You are a fresh scoring agent of step 5.1 (Pugh matrix) for SE, iteration 2. You did not take part in the search,
the candidate lines or the criteria, and you get no reasoning from whoever did. Read the repository `mb-89/SE`,
branch `claude/project-thread-8sz7a6`.

## Your task

For each facet below, mark every option against that facet's datum option (what exists today), on the 11 criteria.

- Judge each option on its own merits within its facet, as if every other facet stayed as the datum. Do not
  assume any other option goes with it.
- Mark only the criteria the facet touches; a criterion the facet does not touch is 0 for every option and needs
  no reason. A mark is -2, -1, 0, +1 or +2 (much worse ... much better than the datum option).
- Every non-zero mark has a reason of one or two sentences, citing a probe result or a source from the row files
  where one exists. Mark the basis `sourced` or `guessed`.
- Where a probe measured a value for two options, use the ratio: within 20% is 0, up to twice as good or bad is
  +1 or -1, beyond that +2 or -2.
- Feasibility is no criterion and effort to build is no criterion. Put a doubt that an option can be built under
  `doubts` with what would settle it.
- If you notice that two options (in your facets or with any facet of the box) would do more together than apart,
  or that an option suggests a function nobody listed, write it under `synergies`. Do not let it change a mark.

## Output

Write `ch5/i2/facets/g2-agent-guard-learn.json` on your own branch, push it, and report the commit and branch to the thread
"Walk chapter 3 together". Shape:

```json
{
  "3a": {"R3.4 One manifest, packager per harness (APM)": {"tools": {"mark": 1, "because": "...", "basis": "sourced"}}, "...": {}},
  "doubts": [{"facet": "3a", "option": "...", "doubt": "...", "settled_by": "..."}],
  "synergies": [{"options": ["3b R3.11", "7d D1"], "idea": "..."}]
}
```

Use the option labels exactly as listed below. List every option of every facet, the datum too (as `{}`).
Criteria keys: efficiency, guidance, two-fronts, guardrails, tools, lean-output, state-and-recovery,
stays-in-bounds, modularity, version-moves, without-an-agent.

## The criteria (fixed in 4.2, weights set before any option was drawn)

| # | Criterion | Weight | Definition | How judged in 5.1 | Source | Requirements |
|---|---|---|---|---|---|---|
| 1 | Efficiency | 3 | Same or better quality than a plain agent at a lower total effort: tokens, and the person's answers, blessings and correction rounds | Proxy: per typical step, the model calls the line needs and the times the person is asked, counted from its cells; plus the per-call overhead the probes measured | VP Efficiency | Q1, Q2, F55 |
| 2 | Guidance | 3 | The agent gets only the guidance and tools a step needs, and SE can say which it followed and why | How the line loads guidance (on demand or always) and whether it can explain a step's guidance, from rows 3 and 6 | VP Guidance | F7, F8 (not b) |
| 3 | Two fronts | 3 | The person designs ahead while blessed work is built; each item reaches the person twice through one queue | Whether building and designing run at once without the person waiting, and what a crash mid-stream loses, from rows 4 and 9 | Group: UC14, UC15 | F56, F57, F58, Q18, Q19.a |
| 4 | Guardrails | 3 | Improper work does not land or reach a release; walls are few, overrides are logged | Which acts the line can stop (action, push, landing, release, reserved act), and how each can be got around, from row 7 and its probes | VP Guardrails | F10, F26, F51, F15.c |
| 5 | Tools | 2 | Frequent work runs as fast, deterministic tools for the agent and the person | The share of a step's parts the line serves by tool, and the tool overhead the probes measured | VP Tools | F8.b, F22.d, F22.e, F33, C5, F62 |
| 6 | Lean output | 2 | Output carries only what a requirement needs; what none needs is found | Whether the line traces each output to a requirement and finds orphans and padding, from row 8 | VP Lean output | F31, F32, F37.d |
| 7 | Project state and recovery | 2 | Anyone sees where each item stands, and work resumes after a crash or restart | How state is derived, how long a read takes (probes), and what a crash loses, from row 4 | Group: UC9, R18 | F4, Q19 (b on), C13 |
| 8 | Stays in bounds | 2 | SE changes nothing outside its installation and the project, and only reads a foreign project | Where the guard stands and what it can see (shell commands, other tools), from rows 3 and 7 | Group: UC12, R5, R8 | Q3, F13 |
| 9 | Modularity | 1 | Components are chosen and ordered per machine and project; private parts stay private | How many components a typical change spans, and what loads unused, from row 3 and the hub contracts | VP Modularity | Q17, F11.h |
| 10 | Version moves | 1 | SE updates on the person's yes without breaking a project | What an update must migrate in the line: stored formats, outside tools and their versions | Group: UC1, R6 | F1.e, Q6 |
| 11 | Without an agent | 1 | Every step can be done by a person with the CLI and HTML pages | The steps the line leaves that need an agent, from rows 2 and 6 | VP Without an agent | Q20, IF4.b, IF5, F59 |

The requirement texts (F, Q, C, IF ids) are in `board-export/work.md` (chapter 3 section).

## Context

Every option talks to one fixed block, the hub: one embedded NATS server per machine inside SE; each project is a
workspace; every module talks only through the hub. A format that a chosen outside tool forces comes with the tool.

## Your facets

Each option is described, with its sources and probe results, in `ch4/i2/rows/row-N.md` (N is the number before
the facet letter). Probe code and outputs: `ch4/i2/rows/row-6-probe`, `row-10-probe`.

### 7a Settings store (Agent runtime (D2, C3, C4, C7, C13))

- A3 Scoped YAML files  **(datum: all marks 0)**
- A5 Files true, hub KV a projection
- A4 Hub KV only
- A8 Settings as items
- A7 Event-sourced

### 7b Chat holds (Agent runtime (D2, C3, C4, C7, C13))

- B1 File keyed by session  **(datum: all marks 0)**
- B2 Re-stated at compaction
- B3 Rebuilt from the transcript

### 7c Proof of a person (Agent runtime (D2, C3, C4, C7, C13))

- C1 Typed command caught before the model
- C3 Terminal command  **(datum: all marks 0)**
- C4 Act on an SE page
- C7 Harness ask
- C5 OS user
- C6 Signed act

### 7d Guard stands (Agent runtime (D2, C3, C4, C7, C13))

- D1 Pre-tool hook to the hub  **(datum: all marks 0)**
- D3 MCP cage
- D2 OS sandbox

### 7e Push guard (Agent runtime (D2, C3, C4, C7, C13))

- E1 Tracked pre-push hook
- E2 Local gate remote
- E3 Hook by RUNME  **(datum: all marks 0)**

### 7f Override (Agent runtime (D2, C3, C4, C7, C13))

- F3 One action
- F2 Time-boxed
- F4 Lowered level  **(datum: all marks 0)**
- F1 Tag

### 10a Notes (Agent runtime (D2, C3, C4, C7, C13))

- N3 One file per note, outside the repo  **(datum: all marks 0)**
- N4 Session artifact
- N5 Hub note
- N7 Marker in the transcript

### 10b Close (Agent runtime (D2, C3, C4, C7, C13))

- R2 Session-end hook  **(datum: all marks 0)**
- N8 Digest at checkpoints
- R8 Empty session, no report

### 10c Private check (Agent runtime (D2, C3, C4, C7, C13))

- R5 Pattern scrub  **(datum: all marks 0)**
- R7 Pattern scrub plus the person reads
- R6 gitleaks

### 10d Measure (Agent runtime (D2, C3, C4, C7, C13))

- M1 Transcript adapters  **(datum: all marks 0)**
- M5 Hub log
- M3 OpenTelemetry
- M4 ccusage

### 10e Retro finds (Agent runtime (D2, C3, C4, C7, C13))

- A6 Exceedance per step
- A3 Repeated sequences
- A4 Model induction
- A8 Micro-retro at close  **(datum: all marks 0)**

### 10f Accepted tool (Agent runtime (D2, C3, C4, C7, C13))

- B2 Ordinary work item  **(datum: all marks 0)**
- B3 Made once by a strong model
- B4 Skill evaluated with and without

## Fit rules of the box (for your information; the engine applies them)

Excluded pair:
- 3d R3.9 Cage with 7d D1 Pre-tool hook as the only guard: with a cage the guard sits in the MCP tools; D1 then guards nothing

Conditions:
- 3b R3.10 HTTP hook to SE: needs SE listens on a local port; HTTP hooks post to a URL; met: the hub listens on this machine (its card)
- 7a A4 Hub KV only: needs a hand edit of a settings file is seen; the KV store does not see a hand edit (probe, F11.e)
- 8f 8.40 Go test cache: needs the contract layer 8.45; the cache alone reruns on any real effect and breaks F29.c (probe)
- 4b R4.17 Event file, union merge: needs events with ids; union merge folds two identical lines into one (probe)
- 2b O3 Save in place: needs colleagues on Chromium; File System Access exists only in Chromium; O2 stays the common path
- 7e E1 Tracked pre-push hook: needs A20: a skipped hook is found afterwards and logged; a client hook can be skipped with --no-verify (probe)

## Do not read

`ch4/i2/box-walk.md`, `ch4/i2/step-4.3-4.4.md` (the lines), `ch5/` except this folder's brief, `gate-reviews/`,
`HANDOVER.md`: they hold the lines, the composer's and the person's preferences, which this step must not see.
