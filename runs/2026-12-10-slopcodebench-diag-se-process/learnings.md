# Learnings: se-process diagnostic, SlopCodeBench file_backup (10 Dec 2026)

Written by the bench manager from the report, the findings, the ledger and the SE files in this folder. The run data is unchanged. One run, one problem (dev half), 4 chained checkpoints: n = 1. Compared with the pilot's `bare` and `se` runs of `file_backup`, which were not run again.

The arm `se-process` is the pilot's se arm with two changes: `se` on the agent's PATH, the harness venv off it, and one sentence at the end of each prompt: "Work through SE's process: start at the step SE names as next, and do not skip a step." No SE file changed.

## 1. The process ran, to the end, in every checkpoint

- Each checkpoint ran kickoff, 6.1, 6.2 and 6.3, and ended with `se state` green: "next: none, the work is done". No stall, no loop, no budget or time-limit end. One turn per checkpoint.
- So SE 7.2.0's process can run headless when `se` is reachable and the prompt asks for the process. The two pilot blockers (kickoff skipped, `se` not on the PATH) were the only things that kept it off.
- The process asked the stub person nothing. The kickoff's goals came from the spec text alone.

## 2. Results: as good as bare, better than the pilot's se arm

| file_backup, 4 checkpoints | bare | se | se-process |
|---|---|---|---|
| Tests passed (of 239) | 193 | 152 | 192 |
| Core solved | 4 | 3 | 4 |
| Regression failures (of 150) | 28 | 49 | 28 |
| New regressions | 0 | 0 | 0 |
| Verbosity, program file only | 0.243-0.286 | 0.308-0.407 | 0.274-0.354 |
| Erosion, program file only | 0.494-0.669 | 0.543-0.699 | 0.635-0.753 |
| USD | 1.34 | 1.51 | 4.56 |
| Minutes | 3.8 | 4.6 | 14.1 |
| Output tokens | 25.7k | 32.2k | 97.3k |

- Test by test, se-process missed 1 test that bare passed (checkpoint 4, `test_extended_core_cases[rewrite]`), and bare missed none that se-process passed.
- The pilot se arm's 7 misses at checkpoint 1 did not happen. The kickoff wrote the open point down and read it correctly: `ch6/goals.md`, A1: "Each trigger of a job in the window is one run, so a daily job can run twice in a window of 24 hours." The pilot se agent, with no process, decided the same point the other way and lost 7 tests (`../2026-12-10-slopcodebench-pilot/learnings.md`, section 3).
- How sure: n = 1, and bare also read the point correctly with no process. The result shows that the process can avoid that miss, not that it does so in general.
- Verbosity on the program file: se-process lies between bare and se. Erosion is the highest of the three. Only se-process wrote a test file, so SlopCodeBench's own verbosity over all `.py` files (0.176-0.279) is not comparable; use the program-file columns.

## 3. Cost: 3.4 times bare, and SE's own work is more than half of it

- se-process cost $4.56 against $1.34 for bare (3.4 times) and took 14.1 against 3.8 minutes.
- SE work (messages that run `se` or write SE files) took 6.0 minutes and 55.9k of 97.3k output tokens. The prose reviewer ran as a subagent in checkpoints 1 and 2.
- 30 SE refusals: 28 `se` command refusals and 2 hook refusals. A large part of the extra cost is the agent finding its way around these. This is the part SE can cut without changing its method.
- With one run, this factor is not exact, but it is far outside the noise seen in the pilot (where arms differed by less than 15%).

## 4. Where SE's process creates friction (from `findings.md`)

Ranked by refusals and extra steps:

1. **Checkpoint path ownership.** `se checkpoint` refuses files of other owners: `.gitignore`, `ch6/chapter6.md` at kickoff, and `docs/changes/CR-<n>.md`, the file that `se change add` itself writes. The agent stashed files and checkpointed step by step to get around it, in all 4 checkpoints.
2. **`se explain` after `se <step>`.** Refused 5 times in checkpoint 1: "no step open". `se kickoff` printed its work but opened no step that `explain` sees.
3. **`se trace` does not know the agent's ids.** 7 refusals for ids the agent wrote in `ch6/` (G1, G10, IF-EVENTS and others).
4. **First checkpoint on the default branch.** Refused: "only se push dev writes it". Neither `se new` nor kickoff says to make a work branch first.
5. **Usage refusals.** `se change <idea>` (3 times, before `se change add "<idea>" --enters kickoff`) and `se config show <key>` (4 times).
6. **Changed input, valid output.** Closing such a step needs `se step done <id> --reason`, which the agent found by trial.
7. The 2 hook refusals came from this run's own TMPDIR setting, not from SE alone.

## 5. What this means for stage 2

- The fix must make the process run without the extra prompt sentence. Stage 2's gate checks exactly that.
- If it runs, expect the se arm to cost about 3 times bare on SlopCodeBench, unless the friction in section 4 is fixed first. Stage 2 then measures whether that cost buys fewer misses.

## Change-request candidates for SE, ranked by impact

1. **`se checkpoint` accepts the files that SE's own tools write** (`docs/changes/CR-<n>.md` from `se change add`), and tells the agent which step owns a refused file instead of only refusing.
2. **`se new` or kickoff makes a work branch**, or the refusal on the default branch names the command that makes one.
3. **`se <step>` opens the step**, so that `se explain` and `se trace` work right after it; `se trace` accepts the ids written in the step's outputs.
4. **Usage answers give the right form**: `se change` with a plain idea answers with `se change add "<idea>" --enters <step>`; `se config show <key>` works or names the right form.
5. **Changed input, valid output**: the out-of-date answer names `se step done <id> --reason`.
6. **Ask when the spec is open**: kickoff asked nothing here. The assumption was right this time; in the pilot se arm, the same open point decided alone was wrong. Kickoff could put open points to the person once, as one list.
