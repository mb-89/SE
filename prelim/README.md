# Preliminary planning and design input, iteration 2

**Preliminary.** Everything in this folder was written without the walk with the person. It is a starting point for
chapters 5.6, 6 and 7, not a decision: those chapters replace it, and anything here may be dropped or rewritten.

- [plan.yaml](plan.yaml): the work packages, one card each (the source). [plan.md](plan.md) and
  [schedule.svg](schedule.svg) are generated from it by [plan.py](plan.py), which also checks the cards and the
  coverage of the requirements and the 5.4 decisions.
- [reuse.yaml](reuse.yaml): what each package builds on in quackitect v1 to v5, the old SE components and iteration 1's
  `se/`, with the open points where the earlier code chose differently. [reuse.md](reuse.md) and the "Builds on"
  section of every design input are generated from it by [reuse.py](reuse.py). The plan holds no time estimates
  (DEC-U26); work packages are measured, and the times stay private.
- [acceptance.md](acceptance.md): acceptance cases per milestone, one per story row (the outer loop).
- [design-input/](design-input/): design input for the packages whose design could be settled without the walk; each lists its open points. Spikes have the spike
  shape of step 5.2 (claim, prediction, what refutes it, budget). Every other package has the design input shape below.

## Design input shape

Front matter: `id`, `title`, `status: preliminary`, `element`, `serves`, `in`, `review`. Then:

1. **Bottom line**: what the package delivers and why, in three sentences at most, and what the person decides.
2. **Decisions to bless**: each with its proposal, because, and what was rejected instead.
3. **Open points**: each with the problem, why it matters, risk, confidence, and a proposal.
4. **What this package covers**: the types and calls it declares, and the ones it reuses with their owner.
5. **Settled inputs**: what the package takes as given (decisions, requirements, code that exists).
6. **Story** and **Example**: one concrete use, with data.
7. **Goals and non-goals**: numbered goals (G1, G2, ...), each testable.
8. **How**: where the code goes and what it reuses.
9. **Test plan**: per goal, the test that shows it.
10. **Builds on**: the earlier code it reuses (generated from `reuse.yaml`).
11. **Sources**: the requirements, records, spikes and code it rests on.
12. **Align notes** (only when an input changed after the freeze so that a decision, goal or test must change):
    what changed and what it means for this package (F57.i). A smaller change the agent aligns itself, without a note.

The page of a design input also shows its version history (DEC-U29).

## Design output shape

The worker who builds the package fills the second half of its page (DEC-U30). These shapes fix the content, not the
form; the work item page's own work package designs the form.


1. **Bottom line**: what was built, and whether the output needs a decision of the person.
2. **Deviations you accept**: each departure from the frozen design input, numbered (DV1, DV2, ...), with its reason
   and priority.
3. **Checks handed to later packages**: open points for later work packages (O1, O2, ...), each naming the package
   (F57.e).
4. **Result**: the branch and commit; what is done.
5. **Evidence**: per test of the design input, the check run and its result.
6. **Learnings**: what went wrong, the proposed fix, the owner and place, and the state (done or proposed) (LN1).
7. **Planned versus actual files**: the files the card owns against the files changed.
8. **What Accept means**: what merges, and what the later packages then rely on.

## Packages without design input yet

They wait for a spike or for the walk: PS1 and PS2 (SP2, CUE), WQ2 to WQ6 (SP4, and the bless model in the walk),
PG1 to PG4 (SP5), IT2 (named values need the person's view on derivations), CK2 (the trace's scope after the board),
CK5 and CK6 (release flow and editor support come late), LN2 (the retro after LN1), BM1 (the benchmark is owned by
its own manager session).
