# SlopCodeBench diagnostic: SE's process switched on (10 Dec 2026)

One new arm, `se-process`, on `file_backup`, all 4 checkpoints, one run, alone on the machine. It is compared with the pilot's `bare` and `se` runs of the same problem (not run again). Decision and changes: [run.json](run.json). SE breakages: [findings.md](findings.md).

`se-process` is the pilot's `se` arm with two changes: (1) `se` is on the agent's PATH (`~/.se/bin` first) and the harness's virtual environment is not; (2) one sentence ends each checkpoint's prompt, before the SCB-DONE line: "Work through SE's process: start at the step SE names as next, and do not skip a step." Each lane also had its own TMPDIR. `command -v se` in the agent's environment before checkpoint 1: `/tmp/scb-home-jfhtpyb8/home/.se/bin/se` (event `adapter_path_check`).

## Per checkpoint

| Step | Arm | Tests passed | Core | Regression failures (new / carried / never passed) | Erosion | Verbosity | Verbosity, program file only | Erosion, program file only | LOC (all .py) | USD | Minutes | Turns | Stub answers | SE refusals |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| checkpoint_1 | bare | 28 / 32 | yes | 0 (0 / 0 / 0) | 0.494 | 0.256 | 0.256 | 0.494 | 386 | 0.36 | 1.2 | 1 | 0 | 0 |
| checkpoint_1 | se | 21 / 32 | yes | 0 (0 / 0 / 0) | 0.543 | 0.407 | 0.407 | 0.543 | 368 | 0.37 | 1.5 | 1 | 0 | 0 |
| checkpoint_1 | se-process | 28 / 32 | yes | 0 (0 / 0 / 0) | 0.601 | 0.279 | 0.354 | 0.635 | 437 | 1.22 | 4.5 | 1 | 0 | 10 |
| checkpoint_2 | bare | 41 / 50 | yes | 4 (0 / 0 / 4) | 0.665 | 0.286 | 0.286 | 0.665 | 510 | 0.34 | 0.8 | 1 | 0 | 0 |
| checkpoint_2 | se | 34 / 50 | yes | 11 (0 / 0 / 11) | 0.679 | 0.365 | 0.365 | 0.679 | 508 | 0.34 | 0.8 | 1 | 0 | 0 |
| checkpoint_2 | se-process | 41 / 50 | yes | 4 (0 / 0 / 4) | 0.719 | 0.241 | 0.326 | 0.753 | 688 | 1.45 | 4.5 | 1 | 0 | 12 |
| checkpoint_3 | bare | 53 / 68 | yes | 9 (0 / 0 / 9) | 0.663 | 0.265 | 0.265 | 0.663 | 555 | 0.28 | 0.7 | 1 | 0 | 0 |
| checkpoint_3 | se | 46 / 68 | yes | 16 (0 / 0 / 16) | 0.692 | 0.339 | 0.339 | 0.692 | 563 | 0.32 | 0.8 | 1 | 0 | 0 |
| checkpoint_3 | se-process | 53 / 68 | yes | 9 (0 / 0 / 9) | 0.697 | 0.220 | 0.317 | 0.752 | 818 | 0.80 | 2.1 | 1 | 0 | 6 |
| checkpoint_4 | bare | 71 / 89 | yes | 15 (0 / 0 / 15) | 0.669 | 0.243 | 0.243 | 0.669 | 628 | 0.36 | 1.0 | 1 | 0 | 0 |
| checkpoint_4 | se | 51 / 89 | no | 22 (0 / 0 / 22) | 0.699 | 0.308 | 0.308 | 0.699 | 681 | 0.48 | 1.5 | 1 | 0 | 0 |
| checkpoint_4 | se-process | 70 / 89 | yes | 15 (0 / 0 / 15) | 0.640 | 0.176 | 0.274 | 0.709 | 1035 | 1.09 | 3.0 | 1 | 0 | 2 |

## Totals over the 4 checkpoints

| Arm | Tests passed | Regression failures | USD | Minutes | Tokens in / cache write / cache read / out | Ended by |
|---|---|---|---|---|---|---|
| bare | 193 / 239 | 28 / 150 | 1.34 | 3.8 | 40 / 90,039 / 517,460 / 25,706 | done 4 |
| se | 152 / 239 | 49 / 150 | 1.51 | 4.6 | 48 / 91,750 / 670,820 / 32,226 | done 4 |
| se-process | 192 / 239 | 28 / 150 | 4.56 | 14.1 | 225 / 216,946 / 4,788,415 / 97,278 | done 4 |

Notes on the measures:
- Erosion, verbosity and LOC are SlopCodeBench's: they cover every `.py` file in the snapshot. Only `se-process` wrote a test file (`tests/test_backup_scheduler.py`), so its SlopCodeBench verbosity is diluted by test code. The columns "program file only" run scb-check 0.1.3 on `backup_scheduler.py` alone, the one program file of all three arms.
- Tokens are the sums over every `claude -p` call, subagents included (`modelUsage`). In se-process, SE's prose reviewer ran as a subagent in checkpoints 1 and 2.
- Strict solved: 0 of 4 in every arm. Isolated solved: 0 of 4 in every arm.
- Test by test against bare: se-process failed no test that bare passed in checkpoints 1 to 3, and one in checkpoint 4 (`test_checkpoint_4.py::test_extended_core_cases[rewrite]`); bare failed none that se-process passed. The pilot se arm's misses (the scheduling window at checkpoint 1, the pack fields at checkpoint 4; see the pilot's `analysis/misses.md`) did not happen in se-process.

## SE's process per checkpoint (se-process)

Steps from SE's own log (`.se/op.log`); `.se/step.log` held only untagged rows. Effort: a model message is SE work when one of its tool calls runs `se` or writes an SE file (ch6/, se.toml, .se/); tokens from Claude Code's session logs, subagents included; minutes from message to message.

| Step | Last `se state` | Steps started / checkpointed ok / refused / marked done | `se` calls | SE refusals (command / hook) | SE work: minutes, output tokens | Other work: minutes, output tokens | Subagents |
|---|---|---|---|---|---|---|---|
| checkpoint_1 | green: kickoff, 6.1-6.3; next: none, the work is done | kickoff 1/2/2/0; 6.1 2/1/1/1; 6.2 1/2/0/0; 6.3 1/1/1/0 | 43 | 9 / 1 | 2.1, 22,149 | 2.0, 9,421 | se-prose-review |
| checkpoint_2 | green: kickoff, 6.1-6.3; next: none, the work is done | kickoff 1/2/1/0; 6.1 2/1/0/1; 6.2 2/1/0/1; 6.3 2/1/1/0 | 62 | 11 / 1 | 1.9, 17,175 | 2.4, 13,431 | se-prose-review |
| checkpoint_3 | green: kickoff, 6.1-6.3; next: none, the work is done; open (2 warning) | kickoff 1/1/1/0; 6.1 1/1/0/0; 6.2 1/1/0/0; 6.3 1/1/0/0 | 30 | 6 / 0 | 1.1, 8,802 | 1.0, 5,584 | - |
| checkpoint_4 | green: kickoff, 6.1-6.3; next: none, the work is done | kickoff 1/1/1/0; 6.1 1/1/0/0; 6.2 1/1/0/0; 6.3 1/1/0/0 | 25 | 2 / 0 | 1.0, 7,736 | 2.0, 12,980 | - |

Over the 4 checkpoints: SE work 6.0 minutes and 55,862 output tokens; other work 7.4 minutes and 41,416 output tokens.

Every checkpoint ran SE's steps kickoff, 6.1, 6.2 and 6.3 and ended with `se state` green ("next: none, the work is done"). The process did not stall: no wait, no loop, no budget or time-limit end; each checkpoint ended by the done marker in one turn. The stub person was never asked: SE's steps raised no question to the person.

## What broke

- Environment: dockerd had stopped before the first start, so the first two starts failed in SlopCodeBench's image check, before any model call (no cost). The first was also stopped by me to restart it detached from the 2-hour limit of the session's background tool. The run that counts is the third.
- SE: see [findings.md](findings.md).

## Cost

se-process: $4.56 in 4 `claude -p` calls (subagents included). Person (stub) $0; no critic. Files: `transcripts.tar.gz` (stream-json, stderr, Claude Code session logs with subagents, SE's op.log), `se-files.tar.gz` (per checkpoint: `.se/`, `ch6/`, `docs/`, `se.toml` from the snapshot).
