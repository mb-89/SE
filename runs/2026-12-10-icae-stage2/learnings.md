# Learnings: ICAE-Bench stage 2 (10–11 Dec 2026)

Written by the bench manager. By decision D4, learnings and change requests use the **12 dev tasks only**. The held-out results are in `report.md` as numbers and are not read here. SE at `e82b02f`, `claude-opus-5-5`, 3 runs per task and arm.

## 1. SE's process now runs by itself

- All 72 se runs walked kickoff, 6.1, 6.2 and 6.3 before the code, with no extra prompt and no PATH help. No `critical:` line; the headless install exited 0 every time.
- The fix of `e82b02f` works: the pilot's two blockers (kickoff skipped, `se` not on the PATH) are gone.
- SE's steps are short here: mean per run about 2.6 minutes and 8.7k output tokens for kickoff, and about 1.3 minutes for 6.1 to 6.3 together (`ledger.jsonl`, `se_steps.from_transcript`).

## 2. Results on dev: no difference beyond run noise, except the small bin

Hidden strict pass, macro (mean over tasks), bare / se, from `report.md`: small 75 / 99%, medium 72 / 70%, large 56 / 48%, all 68 / 70%.

- The run-to-run spread is large. Per task, the same arm moved between runs by up to 47 of 48 (realcode@042 bare: 46, 0, 47) and 749 of 813 (realcode@478 bare: 35, 35, 784; se: 31, 615, 35). The spread of the all-task macro over runs is 2 to 3 points, so the all-task difference (2 points) is noise.
- **The small-bin gap is two bare collapses.** realcode@005 bare run 1 scored 0/6 and realcode@042 bare run 2 scored 0/48; all 9 se runs on the 3 small dev tasks scored full or one short. In both collapsed runs the public tests also failed (0/6, 0/33), and the agent said why in its last answer: "the oracle wouldn't tell me the hidden test file format ... parts of the input side are my guesses" (`transcripts/realcode_005-bare-r1.jsonl`, last text). It guessed the input contract and guessed wrong.
- **Large bin, se lower (48 vs 56%).** This comes from single runs: realcode@281 bare run 2 scored 59/73 where all other 5 runs scored 0 (the trailing-newline task), and realcode@319 and realcode@064 se run 3 collapsed (4/14, 2/74). Noise at n = 3.
- How sure: the collapses are real events, but 2 of 36 bare runs against 0 of 36 se runs in the small bin is not enough to claim SE prevents them. se also had collapses in other bins (realcode@064 se run 3, realcode@319 se run 3, realcode@152 se run 3).

## 3. What makes a run good: exact examples from the person

- In 64 of 72 dev runs (bare 31, se 33), the agent asked the Oracle for the full public test cases, feature by feature. The 5 bare runs that did not average 47% hidden pass, against 71% for those that did. For se the 3 runs without are too few to compare.
- This is the same pattern as the pilot's realcode@284. The question that matters is "give me the exact input and expected output", not "what are the field names".
- SE's 6.1 step (interfaces, `ch6/contracts.json`) asks the agent to write exact contracts. It may push towards asking for examples, but the bare agent mostly does it too. Not a proven SE effect.

## 4. Cost: se +24%, with no gain in pass rate on dev

- Clean runs, all 24 tasks: bare $129.49, se $160.32 (+24%); agent only $97.62 against $126.18 (+29%). Median minutes 5.2 against 7.6.
- On dev, se cost more on every one of the 12 tasks (mean per run, e.g. realcode@042 $1.46 against $2.50, realcode@284 $2.39 against $3.29).
- Questions to the person: the same (median 16 of 16 in both arms). Coverage of hidden facts: 62.9 against 63.7% (all tasks). SE's process did not make the agent ask more or find more.

## 5. SE friction (from `findings.md`, dev and held-out se runs; friction is not a result, so both halves are used)

1. `.gitignore` refusal at kickoff in all 72 se runs: `se new` commits nothing, and the kickoff checkpoint then refuses `.gitignore` (owned by E2). The agent committed `se.toml` and `.gitignore` with plain git every time.
2. `se iface list` and `se iface check`, named by SE's own guidance for 6.1, answer "unknown command": 36 times in 21 runs.
3. Ownership refusals for `ch6/goals.md`, `chapter6.md` and `notes/`: 12 runs.
4. `se trace`: "no item G1" (goals without front matter) and "name one requirement": 12 runs.
5. Empty step output at checkpoint: 7 runs.
6. `.se/step.log` has one line per headless run (one turn), so SE cannot split its own effort by step. The transcript can.
7. 248 SE refusals in total (median 2 per run); none stopped a run.

## Change-request candidates for SE, ranked by impact

1. **The process must change the result, or cost less.** On dev, SE's steps ran in every run and added 24% cost, but did not change pass rate, coverage or questions beyond noise. What the steps write (goals, contracts, designs) did not lead to more or better questions to the person. Candidate: kickoff and 6.1 ask the person for exact examples of input and expected output for each feature, and write them as test cases before the code (section 3).
2. **`se new` commits its own files**, or the kickoff checkpoint accepts them (72 of 72 runs).
3. **Guidance names only commands that exist**: `se iface` (21 runs).
4. **`se trace` reads ids in the body of goals**, not only front matter (12 runs).
5. **Ownership answers name the owning step** and how to commit the file (12 runs).
6. **Per-step effort in one-turn sessions**: `.se/step.log` records step changes inside a turn.

## Benchmark learnings

- realcode@478 (813 cases) swings between 35 and 784 on one decision; report it apart, and use the macro rate.
- realcode@281: all but one run fail on one trailing newline. Keep the lenient column.
- The driver's restart deleted 7 finished transcripts (a text-match skip check). Fixed: the check reads the ledger as JSON.
