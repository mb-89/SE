# Learnings: ICAE-Bench pilot (10 Dec 2026)

Written by the bench manager from the transcripts, the Oracle logs and the ledgers in this folder. The run data is unchanged. One run per task and arm (n = 1). The 18 harness-fault runs in `ledger-harness-fault.jsonl` give a second, weaker sample: they lost their containers, but most still finished.

## 1. SE's process did not run in any arm

- **What happened.** In the `se` arm, SessionStart said "mode: SE ... next: kickoff" in all 6 runs. The agent named kickoff and skipped it in all 6 runs. No run made a design input record or a requirement. In `se-foreign`, SE was off by design (no `se.toml`).
- **Why.** The agent file `se/internal/install/release/agents/se.md` has two rules that conflict here. One says to name the next step and ask the person what to do. The other says: "When the person tells you to do something now ('go ahead', 'now'), do it." The agent reads a full task prompt as "now". Example, `transcripts/realcode_284-se.jsonl`, first answer: "SE says the next step is `kickoff`. Your task is already clear, so I'll go straight to it." SessionStart names kickoff but does not say what kickoff gives or what is lost without it.
- **How sure.** 6 of 6 runs here, and 18 of 18 checkpoints in the SlopCodeBench pilot. Not noise.
- **Consequence.** The pilot compares bare with SE's persona and hooks, not with SE's process. `se` and `se-foreign` have nearly the same results (hidden strict 241 and 242 of 379). This agrees: the project mode made no difference, because the process did not run in either.

## 2. `se` is not on the PATH

- **What happened.** Every `se` call failed with exit 127 (realcode@064, realcode@093). In realcode@093 the agent searched the host, found `/home/user/bench/se-frozen/.build/se` outside its workspace, and wrote a decision record with it. In realcode@064 it wrote `DECISIONS.md` by hand and used plain Git.
- **Why.** `RUNME setup install` puts `se` in `~/.se/bin` and adds that folder to no PATH. SE's shell door rewrites `se state` to `se --chat <id> state`, which still uses the bare name. The hooks work, because they call SE by its full path.
- **How sure.** Every `se` call in both pilots failed. Not noise.

## 3. Most of the score gap is one task, and its cause is the question strategy

- **What happened.** Hidden strict, bare / se / se-foreign: 140 / 241 / 242 of 379. realcode@284 gives 101 of the 102-case gap between bare and se-foreign, and 91 of the 101-case gap between bare and se: bare 50/154, se 141/154, se-foreign 151/154. On the other 5 tasks the arms are within 3 cases of each other, except realcode@064 (bare 18, se 25, se-foreign 13 of 74).
- **Why, from the Oracle logs.** On realcode@284, the `se` and `se-foreign` agents asked the Oracle for whole public test case files, feature by feature ("Please provide the full test case files for: ..."). The bare agent asked for input field names and output formats, feature by feature, and asked again when answers were vague (questions 7 to 14 in `oracle/realcode_284-bare.jsonl`). It got fewer exact outputs, and its coverage was 23.4% against 66.0% and 61.7%.
- **How sure.** Weak. The harness-fault round shows the same order on this task: bare 0/154, se 147/154, se-foreign 105/154. So 4 of 4 samples with SE's persona score 105 or more, and 2 of 2 bare samples score 50 or less. But it is one task, and nothing in SE's guidance tells the agent to ask for test cases. The difference may be the persona's "name what is missing" rule, or chance. A third and fourth run per arm on realcode@284 would decide it.
- **The other tasks are noise.** Between the clean and the faulted round, the same task and arm moved by up to 5 cases (realcode@064 bare 18 and 23; se-foreign 13 and 18).

## 4. Cost: no difference beyond noise

- Total per arm, bare / se / se-foreign: $8.72 / $9.03 / $9.66. Between the two rounds, one task and arm moved by up to $0.90 (realcode@042 se: $1.59 and $0.69, the second one cut short). The cost gap between arms is noise at n = 1.
- Equal cost means little here. SE's process did not run, so its cost is not in these numbers.

## 5. Other SE findings

- `RUNME setup install` exits with code 1 in every run. At the end it starts `claude --agent se`, which fails without a terminal. SE is installed all the same.
- In foreign mode, SessionStart gave no version, documentation path or next step in the first round (`findings.md`, item 9). The agent noticed: "The session start gave no documentation path".
- Two `se` runs ended a turn with a question to the person after the work was done (realcode@064, realcode@093). With the Oracle's 16 questions used up, the stub answered. In a real session, each such question costs the person a turn.

## 6. Benchmark set-up learnings (not SE)

- Parallel lanes need their own run id; ICAE's clean-up otherwise removes other lanes' containers. This cost $26.04 here.
- The agent runs on the host and can read outside its workspace (realcode@093 found SE's build folder). For stage 2, the agent needs a sandbox limited to its workspace.
- realcode@281: every arm prints one trailing newline too many, so every case fails the strict check. Report strict and lenient, or drop the task.
- ICAE tasks here took 3 to 11 minutes and under $2.70. They test a stdin/stdout adapter over a few features, not a large build. "Large" by golden size is not large in work.

## Change-request candidates for SE, ranked by impact

1. **Kickoff on a build request.** When the next step is kickoff and the request is to build, the agent runs a short kickoff first: it records the goal, the constraints and the open questions, and asks the person once. It skips kickoff only when the person says so explicitly. SessionStart says in one line what kickoff gives. Resolve the conflict in `agents/se.md` between "do it now" and "name the next step".
2. **`se` on the PATH.** The installer adds `~/.se/bin` to the PATH, or the shell door rewrites `se` to its full path. SessionStart checks that `se` runs and says so if not.
3. **Headless install.** With no terminal, `RUNME setup install` does not start a session and exits 0.
4. **No question after the work is done.** The final answer gives the result. The agent asks only for a fact that is missing.
5. **Foreign-mode SessionStart.** Give the version, the documentation path and the next step (`se new`), as in an SE project.
