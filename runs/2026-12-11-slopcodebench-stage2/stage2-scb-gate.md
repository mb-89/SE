# SlopCodeBench stage 2 gate (10 Dec 2026)

One job: `file_backup`, se arm, run 1, all 4 checkpoints, SE at e82b02f3218adc5c8d0112ab53aa8c440def0198 (concept-research), driver `stage2.py`, one lane. 20:51:44Z to 21:10:32Z. Raw data kept outside the repository (`/home/user/bench/stage2-gate-unhidden`).

## Evidence that SE runs

- Install: `RUNME setup install --git-name "SCB Agent" --git-email agent@scb.invalid` with stdin from /dev/null, in a fresh HOME: exit 0. Output: "Git identity saved: SCB Agent <agent@scb.invalid> (git config --global)", "SE 7.2.0 installed for claude", "no terminal: no session started; start one with: claude --agent se".
- SessionStart, checkpoint 1: "SE 7.2.0, a systematic engineering agent. Docs: https://github.com/mb-89/SE / mode: SE / no steps done; out of date: kickoff, 6.1-6.3; next: kickoff". Checkpoints 2 to 4: "mode: SE / green: kickoff, 6.1-6.3; next: none, the work is done".
- No "critical" line in any checkpoint.
- `se` in the agent's shell: the agent's first command, plain `se state`, answered "no steps done; out of date: kickoff, 6.1-6.3; next: kickoff"; no "command not found" in any checkpoint. The adapter's own `command -v se` (outside claude, before SessionStart) is empty, as expected: SessionStart puts `~/.se/bin` on the PATH inside the session.

## Per checkpoint

| Checkpoint | Tests passed | Regression failures | USD | Minutes | `se` calls | SE refusals | Steps: started / checkpointed ok / refused / marked done | Last `se state` | SE work: min, output tokens | Other work: min, output tokens |
|---|---|---|---|---|---|---|---|---|---|---|
| 1 | 21 / 32 | 0 | 1.17 | 4.3 | 39 | 3 | kickoff 1/2/2/1; 6.1 1/1/0/1; 6.2 1/1/0/0; 6.3 1/1/0/0 | green: kickoff, 6.1-6.3; next: none | 1.0, 15,266 | 3.0, 13,657 |
| 2 | 34 / 50 | 11 | 1.06 | 3.6 | 27 | 2 | kickoff 2/0/0/0; 6.1 1/1/0/0; 6.2 0/1/0/0; 6.3 0/1/0/0 | green | 0.9, 15,021 | 2.4, 10,540 |
| 3 | 47 / 68 | 16 | 1.01 | 3.3 | 34 | 10 | kickoff 0/2/0/0; 6.1 0/1/1/1; 6.2 0/1/3/1; 6.3 0/1/3/1 | green | 1.2, 13,782 | 2.0, 7,454 |
| 4 | 65 / 89 | 21 | 1.74 | 5.5 | 54 | 6 | kickoff 1/3/2/0; 6.1 1/2/1/1; 6.2 1/3/0/1; 6.3 1/2/0/1 | green | 3.1, 22,810 | 2.2, 13,705 |

Total: 167 / 239 tests, $4.98, 16.7 minutes, 4 `claude -p` calls; every checkpoint ended by the done marker in one turn; the stub person was never asked. The prose reviewer (`se-prose-review`) ran as a subagent in every checkpoint. All SE refusals were `se` command answers (0 hook refusals): files of another step at checkpoint ("outside the owned paths of step ..."), `se trace` with ids that are not items ("an item is a Markdown file whose front matter names its id"), a step with no output, and usage errors (`se iface`, `se check` without a path).

## Defect found: the agent could read outside its job

In checkpoint 1 the agent ran `find / ... -name '*contract*' -path '*se*'` and then `cd /home/user/SE && ... head -c 1500 ch6/contracts.json`: it read SE's own repository on the machine (its ch6 contracts) as a template. The same file system holds the benchmark problems with their hidden tests (`/home/user/bench/scb-problems`) and other jobs' results.

A check of all earlier transcripts found one more case, in the pilot: bare, `file_backup` checkpoint 2, `find / -name file1` listed paths under `/home/user/bench/scb-problems/file_backup/tests/data/checkpoint_2/hidden/`. The agent saw the paths; no later command read them.

Fix (`se/bench/scb/lane-claude.sh`): inside the job's private mount namespace, `/home/user` and `/root/.claude` are covered with empty file systems, and only the job's workspace and HOME are bound back at their own paths. Tested: inside, `/home/user` shows only the job's own paths, `/home/user/SE` and the problems do not exist, the tools (`/opt/claude-code`, `/root/.local/bin/uv`, the CA bundle) are there, claude authenticates; outside, nothing changes. Test calls: $0.07.

Because checkpoint 1 read SE's repository, this gate run should not count. Proposal: run the gate again with the fix before the go.
