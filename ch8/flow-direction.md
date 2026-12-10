# Direction: chapter 8 as a plan and two fronts

The person, after showing the LUNA cockpit. Not decided in detail yet; this
records the direction so the chapter 7 and 8 rework can follow it. It comes from a flow that worked well on LUNA.

This iteration finishes under the old model, with the board, the waves and the gates as they are. The second
iteration moves away from the board, uses more tools, and switches to this work model.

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

## The person, later

- **When:** the second iteration of SE. The current rework of chapters 7 and 8 goes on as planned.
- **Where the plan goes:** chapter 7. The plan replaces the waves, which were in chapter 7 already. Chapter 7 is then
  tests and planning, and gets a new name to say so.
- **The person is the bottleneck, on purpose.** SE shall not build faster than the person can review. The length
  of the person's queue is the gauge for the number of agents: target about 5, with hysteresis (spawn below 5,
  spawn no more above 10). If the queue is short of design reviews, add workers to the design front; if it is
  short of output reviews, add workers to the build front.

## Critical points to work out (red team), with the person's answers

1. Review fatigue: hundreds of small reviews invite rubber-stamping. Mechanical checks run before the person sees
   a page; the share of rejected reviews is watched (none at all is a warning sign).
2. Coherence: many local designs can drift from the architecture. A check of the whole at milestones.
3. Handed-over checks pile up on late packages. Count them per card and cap them.
4. Using output before it is accepted makes rejecting it expensive later, which pushes towards accepting.
5. Evidence written by the worker is not verification: output acceptance shows test runs that SE ran itself.
6. What the dispatcher blesses (test fakes, tools) decides what the product's tests mean. Fakes need a check of
   their own (contract suites against the real thing).
7. Scaling: the queue answers late (a design takes hours), so a pure queue rule swings. Scale on the queue and
   the work buffer together, with a cap; more workers do not help past the critical path.
8. The queue counts items, not their age. Watch the oldest item too.
9. Sorting by buffer gain ignores risk. Risky packages (spikes) go first.
10. Progress counts packages, not value. Show the stories' acceptance tests turning green (burn-up).

The person's answers:

- **1 Review fatigue:** an accepted danger. Mechanical checks before the person sees a page: yes. A second agent
  (a reviewer agent) reads the page first: yes. Only what is critical goes to the person. A loop learns from each
  judgment: where the person agrees with the agent on trivial things, more of those go to the agent in future. The
  rejection rate is one input to that loop; the details are to work out.
- **2 Coherence:** sprints. At points that make sense everything converges into a visible new feature, shippable
  in principle; that is where a coherence check runs. Retros stay too, after a number of packages; they may get a
  new name (coherence check or similar).
- **3 Handed-over checks:** they pile up only if the agent abuses them. Discourage the agent from handing over.
- **4 Using output before acceptance:** a mode switch. With time and a token budget to protect: no provisional use.
  Short of time and willing to accept rework: provisional use.
- **5 Self-reported evidence:** agreed, it is not independent verification.
- **6 What the dispatcher blesses:** agreed; a system with a reviewer agent, and a judgment about what it may
  review, is to work out.
- **9 Risk:** agreed; risky packages come earlier. This goes into the scheduling algorithm.
- **Tooling size:** LUNA's scripts are large because SE on main is broken; in SE they belong to the engine.
- **The person as single point of failure:** accepted. Keeping the person in the loop is the point; when the
  person is away, the loop waits.
- **7 Scaling:** running workers finish, never stopped; the total is capped; a rough size check by Little's law.
  The control loop itself is worked out later.

## Where the flow applies (the person)

The flow has two parts, and they apply in different places.

- **The plan with its schedule and two fronts** fits heavy, parallel, well-framed work: many units with known
  dependencies, each heavy enough that reviewing it is cheaper than doing it, and each judged on its own against
  something fixed. That is implementation, test writing and detailed design per element, after gate 6. It does not
  fit discovery (needs, use cases, requirements) or one integrated decision (the architecture).
- **The review loop applies in every chapter. Decided: it becomes the one way SE asks the person for a decision.**
  An agent proposes; mechanical checks and a reviewer agent go first; the person gets small items in one queue,
  sorted by what each one unblocks (and by risk), and blesses or rejects each. Examples today: choices made in a
  feed-through (CR-11, CR-12), gaps (CR-13), gate findings, the suspects of a change request, retro proposals.
  They no longer reach the person as a list at the end; each reaches the queue when it is ready, while work goes on.

For the second iteration, like the rest of this note. `ch8/flow-research.md` tests both parts against sources.

## After the research (the person)

- **Acceptance stays light.** No hidden tests, no mutation-testing machinery, no build attestation. Editing a test
  to get green is the agent taking a shortcut, not malice, and lenient by default covers it: at blessing SE stores
  a hash of the package's test files; at acceptance SE compares it and runs the tests itself (the run a push to dev
  does already), and the page shows that run, not the worker's claim. A changed test file goes back to review. The
  in-memory runner with its fakes stays as it is; the existing "want can fail" check (SE_WRONG) stays.
- **Per chapter, rules for what the agent may decide.** Each chapter gets its own rule for which decisions go to the
  person and which the agent takes. Example: tests are the agent's; the person's part of testing is the stories'
  acceptance tests (the outer loop).
- **Coupled items go as one block.** Requirements come as clusters that belong together, not one by one; writing
  a single requirement is too cheap to review alone.
- **The pre-review is switchable.** The reviewer agent before the person, and each other element of the loop, can be
  switched on and off (settings), and is tried out before it becomes the default.
- **Architecture:** the person reviews the morphological box (the options per function and their scores), not
  whole architecture candidates. Agents may work candidates out from the box; they do not go to the person's queue.
- **Where the plan and two fronts match:** wherever a high-level separation is fixed first and planned, so that the
  details can then be worked out in parallel.

## The work item: one page in all its states (the person)

The review queue holds work items. A work item is one page for one unit of work: a block of requirements, a
change request, a package. The person and the agent see the same page in each state. "Work item" is a working name.

- **A one-pager at first glance.** Bottom line up front: the most important part first. Each section expands. Each
  state is a tab.
- **A progress bar at the top** shows the state and the number of review rounds so far.
- **Two blessings, no more.**
  1. **Design input.** The agent writes it as a proposal, with the tests and the plan. Open points and decisions are
     marked. Each decision has a switch set to the agent's proposed answer, and a field where the person writes what
     they want instead. The person blesses the tab.
  2. **Output.** The agent fills in its checklist (each step done, each test green), its evidence and its
     deviations. The person blesses the tab.
- **Mechanical checks first.** Everything that a tool can check is checked before the person sees a tab. Test runs
  are SE's own runs, not the agent's claims.
- It replaces the design input page and the output report above: they become the work item's two tabs.

To design before SE uses it everywhere. Prior art to learn from:

- The A3 report (Toyota): one sheet for one problem, plan on the left, do, check and act on the right; the same
  sheet grows as the work goes on. [lean.org](https://www.lean.org/lexicon-terms/a3-report/),
  [MIT Sloan Management Review](https://sloanreview.mit.edu/article/toyotas-secret-the-a3-report).
- Kiro specs: requirements, design and tasks as three files, with an approval between each.
  [kiro.dev](https://kiro.dev/docs/specs/index).
- GitHub Copilot Workspace (preview 2024): a spec as "current" and "proposed" bullet lists, then a plan, then the
  diff; an edit upstream regenerates what follows.
  [user manual](https://github.com/githubnext/copilot-workspace-user-manual/blob/main/overview.md).
- Engineering change records in PLM systems: a request (ECR) is assessed and approved, then becomes an order (ECO);
  the record has a cover page and a workflow tab. [Oracle Agile PLM](https://docs.oracle.com/cd/E50306_29/otn/pdf/user/html_agaad/output/chapter_7.htm),
  [PTC](https://www.ptc.com/en/blogs/plm/what-is-an-engineering-change-request).

Open: the name; the form for iteration 2 (by hand) and for iteration 3 (Markdown, rendered as HTML; comments come
back through the `html::` bridge).

## Cloud delegation (the person)

Cloud delegation is an important use case: workers run as cloud sessions, and the cloud parts talk to each other
through GitHub and its issues. GitHub (`gh`) becomes a dependency of SE then. Next iteration, not this one.

## Architecture: a star around an index (the person)

The person's intent: modules talk only to one central part, the index, and everything goes through it. Each module
has one interface to the index; the number of interfaces stays close to the number of modules. Contracts that go
crosswise between modules are not wanted.

What iteration 1 has: 10 elements and 43 contracts. 6 are the I/O modules (files, git,
programs, harness, clock, OS), 16 face only the outside (person, harness, CLI), and 21 run between elements.
33 of the 45 possible element pairs are connected; E2, E4 and E10 each touch 9 others. E2 (session and state) is
the nearest thing to a hub (13 contracts), but it is not the only path. For about 12,300 lines of Go product code
there are 596 test cases; the case files (750 KB) outweigh the code.

For the next iteration: chapter 6 starts from the star. The index is an element of its own; every other module gets
one contract with it (its use and error lines are the signals). The I/O modules and the outside-facing contracts
stay outside the count. A check fails a design with a contract between two modules that are not the index. Cases are
counted per interface and must earn their place; the case count is watched against the lines of product code.
