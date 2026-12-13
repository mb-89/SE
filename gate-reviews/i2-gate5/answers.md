# Gate 5, iteration 2: answers to the review

Verdict of round 1, by the person: passes once the findings are fixed. Round 2 reviews the fixes (`preparation-round2.md`).

## The person's answers

- **G5-6, G5-1, GQ5-2: W was scored, and no mark was skipped.** One fresh agent marked W and O side by side, at the
  same level of detail (`scoring/BRIEF-W-vs-O.md`, `marks-W-vs-O.json`): W 33, O 21 (W 34 after the 4d delta). Where W's notes name a part O
  also needs, the brief told the agent to assume O has it, so the notes gave W no unfair credit. No single mark can
  close a gap of 12 points (one step moves a line by at most 3), so no guessed mark flips W, and nothing needed a
  spike. The flip list in the Pugh note came from the earlier whole-line matrix (W 28, O 30), which the side-by-side
  scoring replaced. The preparation cited the wrong matrix. The old matrix and its inputs are removed; the note now
  computes W from the side-by-side marks (no one-step flip, W in all 10,000 weight draws).
  Stale: W changed after that scoring on 9a (from the merge train, as O, to serial merges through pull requests;
  CR-18) and on 4d (the scorer marked W with undo as a forward commit; W now has jj, as O). Fresh agents mark the deltas: 9a changes no W mark (`scoring/marks-9a-delta.json`); 4d is in round 2.
- **GQ5-4, G5-14: the hub.** CR-17: a cheap switch turns the hub off; the next benchmark round runs with and without
  it; the switch is removed unless it pays off.
- **GQ5-1, G5-5: one place per decision.** A decision with a tripwire lives only in the RAID register, with its full
  record; all others live only in `records.md`. IDs are never renamed: the RAID entry keeps its ID (DEC18 to DEC26),
  its From names the record, and `records.md` lists which records live in the register.
- **GQ5-3, G5-9: settled earlier, not reopened.** "Only a person" guards against a careless agent, not a malicious one.
  The bless in the issue body is an accepted risk under that rule.
- **GQ5-5: settled.** Q1 is addressed. The benchmark is the measurement; it is decided and is built later.
- **G5-7: Simplicity.** Keeping things simple is a ground rule of engineering. The criterion was forgotten in 4.2, not
  invented for W. It is recorded as a 4.2 change, without debate.
- **G5-11: issues and repository.** The repository wins for results and "done". Issues are the only source for the
  plan. An issue closed without its work is a risk now, because chapter 8 runs on issues; it closes only through a merged pull request (see
  CR-18).
- **G5-16: test selection, two layers.** SE's own impact layer sits on top of any language's selector. It works on
  SE's trace and stops the ripple at a contract that holds, independent of the language. It runs a test only with
  proof that something it depends on changed. Below it, the language's own selector (Go's test cache) refines
  inside a module. The design has the contract layer on Go's cache (DEC-8g), but it does not say the layer is
  language-independent or that it tests only on proof of change. DEC-8f/8g are reworded (CR-18).

## Fixed

- **Outdated content removed:** the whole-line matrix and its scorings (`scoring/`), chapter 5's iteration 1 files
  (`ch5/` outside `i2/`), the superseded flow-cohesion structure and the draft decision DSMs (`elements/`).
- **RAID register made mechanical:** a State column (open, accepted, closed, merged into, superseded by); an entry no
  longer relevant may be deleted, but its ID is never used again (backlog: "Link model"); `tools/raid.py` checks the register and derives the heat map from live entries.
- **G5-1, G5-6:** see above. **G5-2:** the spike has "Back to 5.1". **G5-3:** `elements/interfaces.md` (pairs and the
  element DSM, derived by `interfaces55.py`). **G5-4:** the rejected reasons are true; options W also took are no longer
  rejected (6d, 10e, 4e name both). **G5-15:** the step models are exported with the board.
- **G5-13:** the trace now goes through the facets that serve each requirement, checked both ways (CR-18 Part E). Every
  element has a case (`fit/cases.md`). Gate preparation runs the trace tool from now on.
- **G5-10:** DEC19's fallback no longer uses the SDK. **G5-17:** Q21 states the need; the design is DEC29.
- **Words and IDs:** a Methods card bans unclear words ("landing", "graft") and states the ID rule.

## Round 2 findings and their fixes

- **N1:** the scorer marked W's 4d as a forward commit. A fresh agent marked the jj delta (`scoring/marks-4d-delta.json`): state
  and recovery 1 to 2, version moves 1 to 0; W 34, O 21, no one-step flip. The note applies both deltas.
- **N2:** the "upper bound" paragraph is in `interfaces55.py`; the rerun adds the Log pairs.
- **N3:** a fresh agent walked Q21 and Q2 again (`fit/walk-round2.md`): both at risk on slow machines. New risk R22; R10 and DEC29
  extended; The person's answers below narrow R22 and drop the walk's simulated slow machine. Chapter 6 probes
  Git and Go's test cache under the stand-in and splits the budgets.
- **N4:** CR-17 applied: DEC17 can switch the hub off; F55.e runs the tasks with the hub off. GQ4-2 is closed by CR-17.
- **N5, N6:** SE pushes the tested commit to `main`; Git refuses the push when `main` moved. A pull request names its
  issue without a closing keyword (C1.b, IF6.b, DEC26).
- **G5-7:** criterion 12 names its source and R2. **G5-11:** F4.f and DEC18 state that the repository wins for results
  and "done". **T5:** the 5.3 review's record stays as written; the drop still holds.
- **Style:** "graft" is gone from the step models; `cases56.py` runs from any folder.

## Round 2

Verdict, by the person: **passed**.

The person's answers to the round 2 walk (`fit/walk-round2.md`):
- **SE itself starts no process per push.** SE is one Go process that keeps running, with the hub, the index and the
  MCP server. What remains are the outside tools the push runs: `go test` (the Go command, the compiler and a test
  binary per package) and Vale. R22 now covers only these.
- **Git runs inside SE where it can.** The Version control I/O module uses a Go implementation of Git, or else keeps
  one Git process running. Chapter 6 chooses by a probe.
- **No cold rebuild test at 50,000 items.** A cold rebuild is the slowest SE can be, and any other way of working over
  those items is slower still. The index stays on disk across restarts, so a restart reconciles instead.
- **Checks in layers.** A fast check with some false alarms may come first and a slow, exact check after it. The
  reconcile compares size and modification time first and hashes only what that check flags (DEC29).
- **No simulated slow machine.** Time budgets already scale with the reference task timed in the same run (Methods:
  Timing budgets). Q21's tests and the tripwires of R10 and R22 drop the slow stand-in.
- **Tests run against their doors.** A door's own tests run when the door or its outside tool's version changes
  (DEC25); no suite swaps in real tools.
- **Derived results are stored in the hub.** Storing derived results and clearing them on change is what the hub is
  for, as in the old systems. This is not specific to slow machines; DEC29 states it.

## Process rule from this gate

A settled answer is not reopened. The preparation lists the person's settled answers that touch the chapter. A
reviewer may raise one again only with new evidence, and names that evidence.

## Decided after round 1 (CR-18)

- **Issues close only through merged pull requests.** A worker that thinks its package is done opens a pull request
  into `main`; SE merges it after the checks and then closes the issue. Agents cannot close issues. An issue left
  open after its code is done is not a risk; an issue closed without code is.
- **Branches.** `main` is the development branch; releases go to `release`.
- **Test selection.** Only I/O modules touch the outside world; everything else is pure. SE's impact layer, independent
  of the language, runs a test only on proof of change; the language's selector refines below it. I/O module tests
  run when their module or its outside tool's version changes.
- **Chapter 3 and 4 changes made in chapter 5** and Simplicity in 4.2 are recorded in CR-18, with suspects.
