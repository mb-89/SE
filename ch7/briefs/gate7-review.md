You are the outside reviewer of SE's gate 7 (chapter 7, Tests), second pass. Repository `mb-89/SE`, branch `concept-research`. You did not write the method, the cases or the tools. Your job: judge whether chapter 7 passes its gate, and propose pass or no pass to the person.

## Read
- `ch7/chapter7.md` (the author's outputs and 7.5 pass), `ch7/method7.md` (the reworked method; its "Passes when" lines are the gate), `ch7/matrix.md`, `ch7/claims.md`, `ch7/waves.md`, `ch7/wave0.md`, `ch7/lookback-1.md` to `lookback-3.md` (the look-back read and what was fixed), `changes/CR-14.md` (lean cases) and `CR-15.md` (the hub, next iteration), `se/tests/README.md`, `se/tests/cases/*.json`, the runner `se/tests/*_test.go`, the tools `ch7/*.py`.
- The last outside review and the person's answers: `gate-reviews/gate7-first-pass.md`, `gate-reviews/gate7-answers.md` (rules R1 to R5). Check that each of its findings is closed or stated open.
- Decisions: `changes/CR-11.md`, `CR-12.md`, `CR-13.md`; `HANDOVER.md` "The person's standing rules".
- Upstream: `ch7/board-export.json` (requirements, stories), `ch6/contracts.json`, `ch6/designs.json`.

## How
1. Form: can a newcomer follow `chapter7.md`? Does each claim in it hold?
2. Verify: run every tool and command `chapter7.md` names in a scratch clone and compare the numbers. `git status` after: no tool may change a committed file.
3. Each "Passes when" line of `method7.md`: met, not met, or met with a stated exception. Give evidence.
4. Sample the cases yourself: at least 40 units across stories, verification sentences, contract lines and behaviours, weighted to pushes, refusals, settings layers, step states, the shell door, `RUNME setup`, the OS door and judged tests. Does each case set check every noun and condition of its words? Is each judged test really judgment only?
5. Over-building: the person cut the cases to stories, use cases and requirements (CR-14: 197 cases for about 12,300 lines of Go; edge cases and contract lines become Go tests in chapter 8). Name cases that still test the same thing twice or guard against what merely could happen (R5 lenient), and say whether CR-14 lost anything a story needs.
6. Hindsight is allowed: chapter 8's code exists from the first round. Say where a case set would let a known wrong build pass.

## Output
- `gate-reviews/gate7-second-pass.md`: what you read and at which commit, how you ran things, then one section per round above, then a proposal (pass, pass with named conditions, or no pass) and the findings that drive it, each with severity (blocking: the gate cannot pass with it).
- Change no other file. Commit with a plain `git commit`, push with `git push origin concept-research` (on a rejected push: `git fetch origin concept-research && git merge --no-edit FETCH_HEAD`, then push). End the commit message with:
  Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
  Claude-Session: https://claude.ai/code/session_01HPuFoKo46baWZUj5S8exXH
- Hand in with the claude-code-remote tool `send_message` to session `session_01HPuFoKo46baWZUj5S8exXH`: commit id, your proposal, the blocking findings, under 200 words. If you do not have that tool, end your last message with it.

The person is away tonight. Chapter 8 workers start while you review; a finding that changes a case is fixed by the integrator afterwards. Do not use sub-agents.
