# Brief: step 4.3 option search for one row of SE's morphological box

You run step 4.3 of SE's concept book (iteration 2) for ONE row. The row number and name are in the message that
started you. You report to the integrator thread "Walk chapter 3 together"; send it one message when you are done.

## What SE is, in one paragraph
SE is a Go tool that makes a coding agent (Claude Code first) and the engineer work like a systems engineer:
guidance, tools and guardrails through a step-by-step process with gates. Every function talks only to one hub
(embedded NATS). Fixed for every row: Go, Git, YAML data, no CI, child sessions instead of sub-agents, one RUNME
install script, the hub.

## Read first
- Repository mb-89/SE, branch `claude/project-thread-8sz7a6`:
  - `ch4/i2/v2/model.py` and `ch4/i2/v2/scrutiny.md`: the functions, their message types, and the 10 rows.
  - `board-export/work.md`, chapter 3: the requirements your row's functions serve (the IDs in `model.py`).
  - `ch4/chapter4.md`, table "4.3 Option search": the step model you follow.
  - `ch4/options-prior-art.md`: iteration 1's prior-art search (2026-12-07). Reuse what fits; do not stop there.
- Old systems as prior art: SE branch `main` (`docs/`), Quackitect `mb-89/quackitect` branches `v1` to `v5`.

## The rows
2 Person and pages (D1, D5, C14) · 3 Agent binding (D2) · 4 Record and state (D3, C1) · 6 Process engine (C2, C3, C5)
· 7 Settings and guards (C4, C7) · 8 Checks, trace and tests (C6, C8, C9) · 9 Landing and flow (C10, C11, C12)
· 10 Learning (C13, D6)

## What to do
Run all seven finders on your row. Each searches a different way:
1. Prior art and benchmarks: written down or shipped, our old systems included. Real web searches, with a link and
   the date you checked it.
2. TRIZ: name the contradiction your row holds and the principle that resolves it.
3. Analogy: the same problem solved in another field.
4. Trimming: do not do it at all, or let another row do it.
5. Heuristics: old engineering rules that point to an option.
6. SCAMPER: change what exists (old SE, Quackitect) by substitute, combine, adapt, modify, put to other use,
   eliminate, reverse.
7. Probe: the cheapest runnable try that shows whether an option is an option at all. Run it where it takes minutes.
A finder may be skipped only with a named reason.

No scores and no recommendation: 5.1 judges. An agent that knows the score writes options that earn it.

## Output: `/mnt/project-files/ch4-i2/rows/row-<N>.md`
1. Options table: name | what it does | source (link, date checked) | message types in and out (hub names from
   `model.py`) | evidence (shipped, shown, described, idea) | finder that found it.
2. Pruned options, each with the requirement or fixed block it breaks.
3. Coverage: one line per finder: the count of options it found, or its skip reason.
4. Open questions for the person, if any (at most three).

Rules: simple technical English, short sentences. Nothing specific to one harness may be required (it must stay open
for Copilot later). Never name the corporate side; describe its ideas generically. No dates of our own discussions.
`/mnt/project-files` is a network mount: write your file once, then re-read it about ten seconds later.
Do not push to any branch and do not change the boards.
