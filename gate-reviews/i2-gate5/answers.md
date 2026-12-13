# Gate 5, iteration 2: answers to the review

Verdict of round 1, by the person: pending.

## The person's answers

- **G5-6, G5-1, GQ5-2: W was scored, and no mark was skipped.** One fresh agent marked W and O side by side, at the
  same level of detail (`scoring/BRIEF-W-vs-O.md`, `marks-W-vs-O.json`): W 33, O 21. Where W's notes name a part O
  also needs, the brief told the agent to assume O has it, so the notes gave W no unfair credit. No single mark can
  close a gap of 12 points (one step moves a line by at most 3), so no guessed mark flips W, and nothing needed a
  spike. The flip list in the Pugh note comes from the earlier whole-line matrix (W 28, O 30), which the side-by-side
  scoring replaced. The preparation cited the wrong matrix.
  Stale: W changed after that scoring on 4d (jj, which O also picks) and 9a (L2 serial landing). A fresh delta mark
  of those two facets settles it (F37: a delta review, not the whole matrix).
- **GQ5-4, G5-14: the hub.** CR-17: a cheap switch turns the hub off; the next benchmark round runs with and without
  it; the switch is removed unless it pays off.
- **GQ5-1, G5-5: decision records.** `records.md` is the general decision record. Decisions with a higher risk (a
  tripwire) also get a RAID line. The RAID card says so.
- **GQ5-3, G5-9: settled earlier, not reopened.** "Only a person" guards against a careless agent, not a malicious one.
  The bless in the issue body is an accepted risk under that rule.
- **GQ5-5: settled.** Q1 is addressed. The benchmark is the measurement; it is decided and is built later.
- **G5-7: Simplicity.** Keeping things simple is a ground rule of engineering. The criterion was forgotten in 4.2, not
  invented for W. It is recorded as a 4.2 change, without debate.
- **G5-11: issues and repository.** The repository wins for results and "done". Issues are the only source for the
  plan. An issue closed without its work is a risk now, because chapter 8 runs on issues; a check closes it (see
  "Proposed").
- **G5-16: test selection, two layers.** SE's own impact layer sits on top of any language's selector. It works on
  SE's trace and stops the ripple at a contract that holds, independent of the language. It runs a test only with
  proof that something it depends on changed. Below it, the language's own selector (Go's test cache) refines
  inside a module. The design has the contract layer on Go's cache (DEC-8g), but it does not say the layer is
  language-independent or that it tests only on proof of change. DEC-8f/8g are reworded (CR-18).

## Process rule from this gate

A settled answer is not reopened. The preparation lists the person's settled answers that touch the chapter. A
reviewer may raise one again only with new evidence, and names that evidence.

## Proposed (for the person)

- **Issue closed without its work.** Agents do not close issues; the close command is on the block list. A package's
  commits carry its issue number in a trailer. The landing step closes the issue with the landing commit. The
  dispatcher, on each ETag read, checks every closed issue: no landed commit with its trailer means it reopens the
  issue and logs a finding.
