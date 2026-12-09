# Chapter 8 Implementation: outputs and gate preparation (9 Dec 2026)

Method: [method8.md](method8.md) (the board is the source). CR-5 to CR-10 ran through this chapter: [CR-5](../changes/CR-5.md), [CR-6](../changes/CR-6.md), [CR-7](../changes/CR-7.md), [CR-8](../changes/CR-8.md), [CR-9](../changes/CR-9.md), [CR-10](../changes/CR-10.md). The integrator decided CR-5 to CR-8 during the unattended run and CR-10 from the gate review; they are open to the person's review. CR-9 follows the person's answer at the gate preparation. Gate review: [gate8-first-pass.md](../gate-reviews/gate8-first-pass.md), answers in [gate8-answers.md](../gate-reviews/gate8-answers.md).

## Bottom line
- What is built passes: every ready case passes, in memory and through the real program with real files, git and harness events.
- What is not built (stand-ins, named gaps for chapter 9): the installer (`se install`, so no hooks are registered in a harness; `se upgrade`, `se version`); the installed process model (a 5-step sketch with no gate step, so F5 "pushed at every gate" never fires); the guidance content (5 entries for 6.1); `se trace` and `se change`; handing a step to a worker (E5); the prose rules as Vale styles; PreCompact. 27 requirements that need a test have no ready case: C6, C9, F1, F2, F3, F9, F13, F17, F19, F21, F25, F27, F30, F31, F32, F37, F38, F39, IF1, IF2, IF3, Q2, Q4, Q6, Q11, Q12, Q15. Most wait for the installer, a real harness, or a contract that says enough.
- The person answered the two questions; CR-9 follows the answers (end of this file).
- 29 cases stay manual because a contract or design does not say enough. Each one names the missing fact. They go to chapter 9 as named gaps, or to a change request.

## Outputs
- The code: `se/` (Go), about 17 600 lines, 5 800 of them package tests. One package per element; the I/O modules (E10) are in `se/internal/io/`.
- The cases: 329 in `se/tests/cases/` (63 files): 191 ready, 111 manual, 27 eval. At gate 7 there were 141 ready; the change requests and the gate preparation added the rest.
- Five waves, each closed with a checkpoint commit (`SE-Wave: N`):

| Wave | Closed (UTC) | Time | Agent tokens | Review |
|---|---|---|---|---|
| 1 | 8 Dec 21:14 | 50 min | over 0.83 M (two workers not recorded) | [review-w1.md](review-w1.md) |
| 2 | 8 Dec 22:39 | 1 h 25 min | 1.78 M | [review-w2.md](review-w2.md) |
| 3 | 9 Dec 00:35 | 2 h | 2.06 M | [review-w3.md](review-w3.md) |
| 4 | 9 Dec 02:26 | 1 h 51 min | 2.01 M | [review-w4.md](review-w4.md) |
| 5 | 9 Dec 03:28 | 1 h 2 min | 1.01 M (then 8.5: about 0.46 M, the prose review and fix-M) | [review-w5.md](review-w5.md) |

- Gaps found per wave and the choices the workers made: [wave-notes.md](wave-notes.md). Workers' hand-in notes: [progress.md](progress.md).
- Prose review (8.5): [prose-review.md](prose-review.md); after it, fix-M (the text `se` shows).
- CR-9 (the person's answers): fix-N, its review [review-cr9.md](review-cr9.md) (0 critical, 1 error), and fix-O (13:09 UTC). About 0.53 M agent tokens.
- Lists for the gate: `python3 ch8/gate8.py` (the cases that are not ready, by how they are checked).

## 8.5 Gate preparation (the author's pass)
Passes when, each with its evidence:
- Every step has its inputs and its outputs: above. Ok.
- Every ready test passes on the default branch: `cd se && go test ./tests/` (188 pass, 3 real-only skip, 0.15 s) and `SE_MODE=real go test ./tests/` (191 pass, 59 s), after fix-O. Ok.
- Every wave's integration test passed through the real program and the real I/O modules: the five `SE-Wave` commits, each after a real-mode run. Ok.
- No block-list use outside its module: `ch8/blockscan.sh se`, 0 findings. Ok. No code region that traces to nothing (F31): no tool yet (`tools/trace.py` stops at the options). Open.
- No open error or critical finding: each error and critical finding of the five reviews was fixed by a fix item (fix-1 to fix-L) or became a change request. The last item, w5-B (8 cases), had no review of its own. Ok, with that note.
- Each wave had one review by an agent that did not build it: review-w1 to review-w5. Ok.
- Every parked item and question is answered by the person, or carried to chapter 9 as a named gap: no item was parked. Two questions are open (below). Open.
- The prose review read all prose outputs together: [prose-review.md](prose-review.md), 70 warnings and 5 on the set. The stale case notes are fixed (18 notes); the CR questions now point here; fix-M cleaned up the text that `se` shows (help, "not built yet" in the list, no book ids, shorter answers). The rest are warnings for the gate reviewer. Ok.
- No test, contract or design changed during the build except through a change request: `git log 147bbb9c..HEAD -- se/tests/cases ch6/contracts.py ch6/designs.py`. Each change is a change request (CR-5 to CR-9 and their ripples) or a test defect that a review routed to the integrator (UC5.f1, UC5.v2, UC5.f3, UC7.v1, E8.b9, C43.u4, C02.u4) or a manual case written once its contract said enough. Ok, with these exceptions, which the method should allow by name: test defects fixed by the integrator with the review finding as the evidence; manual cases made ready once their contract said enough (`0c776693`, 11 cases); the runner (`se/tests/*_test.go`) changed by workers in seven commits (`989913ff`, `6271bd57`, `7abb291e`, `c8f528a0`, `04202179`, `58485d0c`, `507f4adc`; `build.py` does not protect it); I/O operations added to the Go interfaces before their change request (fix-1, fix-A, fix-D, fix-H; each folded into CR-5 to CR-7).

The manual and eval cases (`python3 ch8/gate8.py`):

| How it is checked | Cases | At the gate |
|---|---|---|
| An I/O contract suite, against the fake and the real module | 42 | `SE_REAL=1 go test ./internal/io/...`: 138 suite cases pass |
| The two runner modes or red mode | 2 | done above |
| A person on a real machine or a real harness | 29 | demonstrations for chapter 9; Copilot and Windows need the person's machine |
| A person reads code, files or documents | 7 | the gate reviewer |
| An agent judges | 27 | eval cases for chapter 9 |
| Underspecified: a contract or design does not say enough | 29 | named gaps (below) |
| Other | 2 | C41.e2 (a book tool, not `se`); E10.b6 (a finding note) |

Open points for the reviewer (this list owns the open points of chapter 8; the change requests and the wave notes refer here):
1. Gaps that a change request should fill (from the cases that stay manual): C41 keys of `modules.toml` and `io-suites.toml`; C35 the change/1 syntax, its trace data and an open or closed state; the tree argument of C10 `results_for`; the event that starts E9's step-cost extraction; the installed path (C01); the suite-only test marker (E7); the prose rules as Vale styles (E6.b7); the broken-link check (UC10).
2. Gaps found by the build, without a case: which step commits a change of `process/`, `registry/` or `.gitignore`; how a project component runs (the manifest does not say); who commits the retro report (so the retro stays due); PreCompact is not wired; `process/model.toml` has its own reader, not the TOML library.
3. Ready cases that check book ids or long answers in what the user sees held fix-M back: "(A8)" in the `--no-verify` refusal (C18.e3, C29.u2, C43.u6), "checks 0 error" and "no error finding" in the landing answer (C18.u1). A hook warning prints twice on stderr. A change request should let these cases check the cause, not the id.
4. The harness module changed for w5-B (SessionEnd events, transcripts with no timed entry): a change request against C39 is still to be written.
5. Which repository decides the mode of a call: the event's folder or the target's own repository ([review-cr9.md](review-cr9.md) finding 2)? Today a call from a nested foreign repository (a submodule, a vendored clone) may write the SE project's `se.toml`. Recommendation: the target's repository. A change request for the next session.
6. Wave 0's Copilot halves (A13, A8, A14, A12, A7, DEP4) still wait for the person's machine; the Copilot dialect has no recorded events.

## The person's answers (9 Dec)
1. Foreign projects: SE must work in them (UC6, F13, Q3): the agent writes as usual, the guard does not fire, and SE writes nothing of its own unless the person asks. The E6 design had drifted from the requirements. [CR-9](../changes/CR-9.md) K1 to K3.
2. "SE folders in the person's project" was a wrong question: the designs mixed SE's own code folders with the project's paths. CR-9 K4 splits them. A new project gets SE's layout; an existing one keeps its own, and the agent uses judgment within the house rules.
3. Backlog for the next session: the SE code folders (12 plus 3 files) break the rule of 5.

Gate 8 tag: the commit that holds this file is the gate 8 state.
