# Direction: chapter 8 as a plan and two fronts

The person, 9 Dec 2026, after showing the LUNA cockpit (snapshot of 9 Dec, 14:20). Not decided in detail yet; this
records the direction so the chapter 7 and 8 rework can follow it. It comes from a flow that worked well on LUNA.

What carries over is the flow, not LUNA's formats: the cards, the design input page and the output report are
to be built better, in Markdown rendered with obs.

## The flow

1. **The plan, at the start of chapter 8.** The architecture (chapter 6) is cut into work packages. Each package is
   a card: what it needs (`in`, the packages whose outputs it uses), what it delivers, the files it owns, the
   tests that must pass, an estimate, who reviews it, and what it serves. Suppliers and customers follow from
   `in`. An algorithm schedules the cards on N workers (longest remaining chain first, milestones first) and
   gives the baseline: the burn-down of the chapter.
2. **Two fronts.**
   - The **design front** writes the detailed design input of the next package and its tests (red), as late as
     possible, so it can take in what the packages before it found.
   - A **review** blesses the design input. Blessing records a fingerprint; starting the work freezes the brief.
     A design that changed after blessing is blessed again.
   - The **build front** implements the package until its tests are green and writes the output report: result
     per goal with evidence, deviations, checks handed to later packages, learnings.
   - A **review** accepts the output.
3. **Who reviews.** The person blesses and accepts what touches the product. An agent (the dispatcher) blesses
   and accepts the rest: enablers, spikes, tools. The plan says which, per package.
4. **The person's queue stays small.** It holds only the person's reviews, sorted by planned day, then by how much
   each review grows the work buffer: the packages agents can work through without the person. The buffer has a
   target (LUNA: 3).
5. **Findings move forward.** A finding goes into the design input of a later package; nothing in the plan is
   detailed further ahead than needed. A package may hand a check to a later package: it is blessed under the
   expectation that the later package does it, and the check is written as a test on that later card. If the
   check later fails, the earlier package goes back, and so does what built on it. Technical debt or a change one
   package creates is attached to a fitting later package the same way.
6. **Moved inputs.** When the material a blessed card links to moves, the dispatcher checks the impact: it blesses
   again with its analysis, or sends the card to the person.

## What it changes in SE (to work out)

- Chapter 7 no longer writes every test up front. It writes the stories' acceptance tests (the outer loop) and
  the plan. Contract- and design-level tests are written per package on the design front, just before the work
  (the inner loop).
- Gate 7 judges the plan and the acceptance tests. Gate 8 judges that every package is accepted, every story
  is green, and the documentation (`docs-direction.md`).
- Open: whether SE offers this flow to its users (requirements), or it is only how SE is built for now.
