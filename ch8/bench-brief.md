# Benchmark pilot: brief for the two pilot sessions (10 Dec 2026)

Read first: [benchmark-proposal.md](benchmark-proposal.md). The person approved stages 0 (spike) and 1 (pilot). Two cloud sessions run in parallel, one per benchmark. The bench manager (session `session_01HPuFoJB2tNQt7gLYJTWPLy`) checks and lands their results on the branch `bench-results`. Where this brief says "the integrator", read "the bench manager".

## The arms
| Arm | Setup |
|---|---|
| `bare` | Claude Code, model `claude-opus-5-5`, default settings, no CLAUDE.md, no plugins, a scratch home. |
| `se` | The same, plus SE installed by `RUNME setup install` from the tag `iteration-1` of `mb-89/SE` (commit `7784d2c2a24bb14e7546f91351e6f79bf581726e`), started with `--agent se`. |

- SE stays as it is. Do not fix SE. Write each breakage into `findings.md` (section "Output").
- Same model, effort, harness version, container, tools and budget in both arms.
- A Sonnet axis comes later. If a run used Sonnet by mistake, keep it in a folder marked `sonnet`.
- Cost is exact, never estimated: record `total_cost_usd` and the tokens of every model call (arms, person, critic). The hand-in message gives the session's own cost apart.
- The simulated person: `claude-haiku-5-5`, low effort. Where a benchmark has its own person (ICAE's oracle), use it with this model. Where it has none (SlopCodeBench), use a stub that answers every question with: "Your call. Decide, and note your decision."

## Rules
- No sub-agents. Do the work in this session.
- Do not change the cloud environment. If a host is blocked, note it and message the integrator.
- Benchmark checkouts live outside the repository (for example `/home/user/bench/`). Read their code before you run it.
- Docker: start the daemon with `dockerd &` if `/var/run/docker.sock` is missing. Containers that run Claude Code need the model variables (`modelVars` in `se/tests/judged_test.go`), the host network, and the proxy's CA bundle (`/root/.ccr/ca-bundle.crt`, see `/root/.ccr/README.md`).
- Adapter code is Go, under `se/bench/<benchmark>/`. It is pilot code; the integrator merges common parts later.
- No spending cap. Do not waste tokens, but run to the end.
- Commit with `git -c core.hooksPath=/dev/null commit`. Push only to your own branch.
- Simple technical English (ASD-STE100), sentences of at most 25 words.

## Steps
1. **Spike.** One task, both arms, end to end. Does SE install in the benchmark's container? Does `--agent se` run headless to the end? Write what broke.
2. **Pilot.** The subset named in your session prompt, both arms, one run each.
3. **Hand in.** Push the results on your branch; the integrator moves them to the branch `bench-results`. Then send the integrator one message: what ran, the headline numbers, what broke, the total cost.

## Output
One folder per run: `bench/results/<YYYY-MM-DD>-<benchmark>-<stage>/` (stage `spike` or `pilot`), with:

| File | Content |
|---|---|
| `run.json` | Benchmark name and commit, SE commit, Claude Code version, models per role, price table, start and end time, the task list. |
| `ledger.jsonl` | One line per step: one task or checkpoint, in one arm, in one repeat. Fields below. |
| `report.md` | Per arm: totals and medians. Per task: one row per arm. Then what broke. No interpretation beyond the numbers. |
| `findings.md` | Each SE breakage: what happened, where in the transcript, which SE part. One line each. |
| `transcripts.tar.gz` | The stream-json transcripts. If over 50 MB, do not commit it; state its size in `report.md`. |

Fields of a `ledger.jsonl` line (null where the benchmark does not give it):
`benchmark, task, step, arm, repeat, ended_by (done|budget|error|timeout), hidden_pass, hidden_total, regress_fail, regress_total, coverage, questions, person_words, erosion, verbosity, judged, tokens_in, tokens_cache_write, tokens_cache_read, tokens_out, usd, minutes, se_refusals, notes`.
