# Research: the flow of `flow-direction.md` against the rest of the world

Research pass, 9 Dec 2026. Input: `ch8/flow-direction.md`. The person's answers are decided; this page says how
others do the same things and how to do them well. Sources are links. Where a statement is my own reasoning, or a
source is secondary or thin, the text says so.

## Bottom line

**What holds.** Each part of the flow has a known name and a good record. The plan with late detail is rolling-wave
planning. The design front ahead of the build front is dual-track agile. The person as the deliberate bottleneck with
a small buffer in front is drum-buffer-rope. The two reviews are stage gates at package size. Spec Kit and Kiro, the
spec-driven tools for coding agents, run the same chain (spec, plan, tasks, implement) with a human approval between
steps. The flow is sound. Its strongest point is one the agent tools do not have: a plan for the whole chapter with a
schedule, a buffer, and a gauge for how many agents to run.

**What to change.**
- Put risk into the schedule as expected rework avoided: risk times the work that builds on the package. Spikes then
  rise by themselves.
- Base the delegation loop on a measured disagreement rate per decision class, with a confidence bound, a minimum
  sample and a permanent random audit. The rejection rate alone is not enough.
- Count work in flight when the control loop decides to spawn. Queue length alone swings (the beer-game lesson).
- Check coherence on every package with executable architecture rules (fitness functions); keep the person's look for
  the sprint end.
- Accept output only on a test run SE did itself, on a fresh checkout, with test files equal to the blessed ones.

**Where else it applies (question 9).** The schedule and the two fronts need decomposable, parallel, heavy work. SE has
that only after gate 6, so the person's hypothesis holds for them. The review queue needs none of this. It needs items
that are cheaper to judge than to make, a reference to judge them against, and items that can be judged one at a time.
So it fits every chapter, change requests most of all, except coupled decisions (send as one item) and fast
exploration (use a session).

**What is missing.** A "re-plan" review outcome; rework as a measured number; a view of schedule buffer used; a way
to keep the person's review skill sharp as more goes to agents; a check that the tests can fail (mutation testing);
a service level for the person's queue; a size cap on review pages.

## 1. Names and lineage

| Part of the flow | Established name |
|---|---|
| Plan of cards, detail only near the work | Rolling-wave planning, last responsible moment |
| Design front one step ahead of build front | Dual-track agile |
| Person as bottleneck, small queue, work buffer | Drum-buffer-rope (Theory of Constraints) |
| Queue target, WIP, cap | Reinertsen's flow economics, CONWIP |
| Bless and accept | Stage-gate, at package size |
| Design input page | Design doc, ADR |
| Spec, plan, tasks, implement | Spec Kit, Kiro and other spec-driven tools |

**Rolling wave and last responsible moment.** Rolling-wave planning keeps far work as planning packages and turns
them into work packages as they come near; each planning package still traces to the work breakdown
([GAO schedule guide](https://gaoinnovations.gov/schedule-guide/rolling-wave-planning.html);
[Wikipedia, citing the PMBOK Guide](https://en.wikipedia.org/wiki/Rolling-wave_planning)). The Poppendiecks define the
last responsible moment as the moment when not deciding removes an important option
([Lean Software Development, sample](https://ptgmedia.pearsoncmg.com/images/9780321150783/samplepages/0321150783.pdf)).
Rebecca Wirfs-Brock warns that nobody knows where that moment is
([blog](https://wirfs-brock.com/rebecca/blog/2011/01/18/agile-architecture-myths-2-architecture-decisions-should-be-made-at-the-last-responsible-moment/)).
For SE: "as late as possible" is wrong for a decision that many later packages use. Strength, with that one risk;
proposal P4 handles it through the schedule.

**Dual-track agile.** Sy and Miller described design running one cycle ahead of development at Autodesk in 2007;
Patton and Cagan later named it dual-track ([Patton](https://jpattonassociates.com/dual-track-development/)). Its
known failure is a hand-off that loses the "why". SE's design input and output report answer this, if the build
agent reports deviations against the design input. Strength.

**Drum-buffer-rope and critical chain.** The drum is the constraint; the buffer keeps it fed; the rope releases work
only at the drum's pace ([PMI, DBR and critical chain buffering](https://www.pmi.org/learning/library/drum-buffer-rope-critical-chain-buffering-8526)).
SE's person is the drum, the queue target of 5 is the buffer, "no spawn above 10" is the rope. DBR's consequence:
all improvement goes into the drum's productivity. For SE, a better review page is worth more than faster agents.
Critical chain adds what SE lacks: one project buffer instead of padding on every task, feeding buffers where side
chains join, and buffer consumption as the health signal
([PMI, critical chain merits and pitfalls](https://www.pmi.org/learning/library/merits-pitfalls-critical-chain-scheduling-1102)).

**Reinertsen.** Queues, not idle people, are the main cost; WIP limits control queues; running near full load is
"an economic disaster" ([InformIT excerpt](https://www.informit.com/articles/article.aspx?p=2928185&seqNum=6);
[summary](https://www.scrum.org/resources/blog/why-your-backlog-liability-flow-queues-and-economics-product-development)).
SE keeps the person always fed, so it runs the drum near full load on purpose. Kingman shows the price (section 6).
Thin evidence: I used excerpts and summaries, not the book.

**Stage-gate.** Cooper's gates decide go, kill, hold or recycle; later work puts agile sprints inside the stages
([Cooper, agile-stage-gate hybrids](https://planisware.com/sites/default/files/2022-09/robert-cooper-agile-stage-gate-hybrids_1.pdf)).
SE's reviews have bless and send back, but no kill or re-plan. Gap (section 8).

**ADRs.** Nygard's ADR has context, decision, status and consequences, and lives in the repository
([Fowler, ADR](https://www.martinfowler.com/bliki/ArchitectureDecisionRecord.html)). Worth copying: the status
"superseded by", so a changed decision points to its successor and the book can query both.

**Spec-driven tools (2026).** Böckeler compared Kiro, Spec Kit and Tessl and found three levels: spec-first,
spec-anchored, spec-as-source ([martinfowler.com](https://www.martinfowler.com/articles/exploring-gen-ai/sdd-3-tools.html)).
Kiro keeps requirements, design and tasks as three Markdown files; in 2026 it added a requirements analysis for
ambiguity and inconsistency before design, and a Quick Spec mode without approval gates
([Kiro docs](https://kiro.dev/docs/specs/); the dates come from a secondary write-up). Spec Kit runs constitution,
specify, plan, tasks, implement, and added a "converge" step that checks code against spec, plan and tasks
([changelog](https://github.com/github/spec-kit/blob/main/CHANGELOG.md); secondary sources disagree on version
numbers, so I give none). Critics say Spec Kit's per-spec flow causes review overload
([secondary](https://ssojet.com/blog/best-spec-driven-development-tools)). These tools detail one feature at a time.
They have no plan across features, no schedule, no gauge of the human's load and no delegation of reviews; SE has
all four. SE should copy their two mechanical checks: the spec before design, the code against the spec after build.

## 2. Learning what to delegate

**Theory: learning to defer.** A model decides or defers to an expert; the rejector learns from samples of the
expert's decisions ([Mozannar and Sontag, ICML 2020](https://proceedings.mlr.press/v119/mozannar20b.html)). Selective
classification adds the guarantee: choose a target error and a confidence, then take the largest share of cases the
model may decide alone ([Geifman and El-Yaniv, NeurIPS 2017](https://arxiv.org/abs/1705.08500)). SE needs no trained
model, only the same rule per decision class.

**Industry: Meta's RADAR.** A learned diff risk score gates automated review; the lowest-risk percentiles go to an LLM
review agent, the rest to people, and each organisation sets its threshold. Moving it from the 25th to the 50th
percentile raised auto-approval to about 60%; reverts of RADAR diffs are a third of the others
([arXiv 2605.30208](https://arxiv.org/abs/2605.30208)). Caution: low-risk diffs are low risk by selection, so this does
not prove the agent reviews well. The shape is the lesson: a risk score, an owner-set threshold, widening in steps,
outcomes watched afterwards.

**LLM reviewers.** Agreement with humans is good on narrow, well-specified checks and weak on functional correctness
and subtle bugs ([LLM-as-a-judge for SE](https://arxiv.org/pdf/2510.24367);
[ISSTA 2025](https://arxiv.org/pdf/2507.16587)). Judges tend to favour their own model's text
([Panickssery et al.](https://arxiv.org/abs/2404.13076)), though later work finds the effect smaller
([arXiv 2601.22548](https://arxiv.org/html/2601.22548v2)). So: the reviewer agent uses a different model, or at
least a different context, from the worker, and judges against a checklist.

**The human side.** People miss what the aid misses and follow its wrong advice; experts are not immune, and practice
does not cure it ([Parasuraman and Manzey 2010](https://pubmed.ncbi.nlm.nih.gov/21077562/)). A person who only
monitors loses the skill for the rare hard case ([Bainbridge 1983](https://en.wikipedia.org/wiki/Ironies_of_Automation)).
Experienced Claude Code users auto-approve more but interrupt more often: trust grows as a move from approval to
monitoring ([Anthropic](https://www.anthropic.com/research/measuring-agent-autonomy)). At Microsoft, few review
comments are about defects; most are about understanding and maintainability
([Bacchelli and Bird 2013](https://www.microsoft.com/en-us/research/?p=164195)). The person's value in review may be
understanding and direction more than bug finding; the page should be built for that.

**Signals (my synthesis).**
- Per class: the share of cases where the person changed or rejected what the reviewer agent proposed. This is the
  main signal. The rejection rate of worker output is weaker.
- Later outcome: did a delegated decision come back (failed handed-over check, reopened package, drift found)?
  Outcome beats agreement, because agreement can be a shared error.
- The reviewer agent's confidence, and whether all mechanical checks were green.
- Class features: product or enabler, size, number of dependants, new or known pattern, fakes involved.

**Safeguards.**
- A minimum sample before a class moves, and an upper confidence bound, not the raw rate. With 20 agreements and no
  disagreement, the 95% upper bound is still about 14%.
- A permanent random audit: about 1 in 10 delegated decisions still goes to the person, not marked as audit. It keeps
  the estimate honest, keeps the person's skill, and finds drift.
- Widen slowly, narrow fast: one serious miss sends the class back to the person.
- Reset or down-weight a class's history when the model, the prompt or the kind of work changes.
- Product-touching classes move only by the person's explicit decision.

## 3. Coherence

**Erosion research.** Symptoms are structural (unwanted dependencies, cycles), violations of rules, evolution and
quality ([Li et al., mapping study](https://arxiv.org/pdf/2112.10934)). Practitioners report few tools and notice
erosion by its symptoms ([Li et al., ICPC 2021](https://arxiv.org/abs/2103.11392)). In OpenStack reviews the most
common signs were architecture violations, duplicated function and cyclic dependencies
([arXiv 2201.01184](https://arxiv.org/abs/2201.01184v1)). These are what many small local designs by agents will
produce: each package solves its problem and adds its own helper.

**Continuous architecture.** Fitness functions turn an architecture decision into a check that fails the build;
ArchUnit, import-linter or dependency-cruiser express layer and dependency rules as ordinary tests
([Building Evolutionary Architectures, ch. 2](https://oreilly.com/library/view/building-evolutionary-architectures/9781492097532/ch02.html);
[Thoughtworks Radar](https://thoughtworks.com/radar/tools/archunit)).

**For SE.** The sprint-end check is right for what only a person sees: does the feature hang together and do what
the stories meant. For structure it comes late. Two levels:
- **Every package:** chapter 6 becomes executable rules (allowed dependencies, owned files, contract shapes). They
  run before output review, as a mechanical check.
- **Sprint end:** a duplicate search over the new code, the actual dependency graph against chapter 6, the open
  handed-over checks, the feature's acceptance tests. The person sees one page of deltas.
- The retro asks another question (does the process work). Keep it apart, so neither is skipped.

Evidence note: I found no study of coherence checks for AI-written code. This applies general erosion findings.

## 4. Scheduling with risk

**How others do it.** Boehm's spiral attacks the biggest risk first, and its architecture milestone requires major
risks resolved or covered before staffing grows ([Boehm, CMU/SEI report](https://apps.dtic.mil/sti/pdfs/ADA382590.pdf);
[summary](https://en.wikipedia.org/wiki/Spiral_model)). XP's spike is a small, time-boxed package whose output is
knowledge. SAFe's WSJF divides cost of delay by job size, and cost of delay includes "risk reduction and opportunity
enablement" ([SAFe](https://framework.scaledagile.com/wsjf/)); opportunity enablement is close to SE's unblock gain.
Critical chain schedules on tight estimates and protects the end with buffers (section 1).

**Proposal for SE's list scheduler (my reasoning).**
- The design front puts a risk `r` (0 to 1) on each card: the chance that its output, once built on, forces rework
  (new technology, unclear contract, external dependency, a fake for a real thing).
- The cost of the risk grows with what builds on it. Exposure is the estimated work of all packages downstream in
  `in` (the cone).
- Priority key: milestone order, then `r × cone` (expected rework avoided by doing it now), then longest remaining
  chain, then unblock gain. Use the risk term only above a floor, so small doubts do not starve a long plain chain.
- A spike is a package with high `r`, small size and a large cone; the key puts it first without a special rule.
- When a package is accepted, its `r` falls to near zero, and packages that share its risk are re-estimated. Here
  "findings move forward" meets the schedule.
- In the person's queue, a high-risk review goes ahead of others with the same planned day.

The plan shows `r` on each card, so the person can disagree at gate 7. Actual rework is recorded, so estimates can be
compared with what happened (section 8).

## 5. Provisional use of unaccepted output

**Sources.** Krishnan, Eppinger and Whitney model overlap with **evolution** (how fast upstream output reaches its
final form) and **sensitivity** (how much downstream work changes when upstream changes). Low sensitivity favours
overlap on preliminary information; high sensitivity favours finishing upstream first
([Management Science 1997](https://ideas.repec.org/a/inm/ormnsc/v43y1997i4p437-451.html); the mapping comes from
secondary summaries). Toyota's set-based engineering keeps several options open and commits only once feasible
([Sobek, Ward and Liker 1999](https://sloanreview.mit.edu/article/toyotas-principles-of-setbased-concurrent-engineering)).
Speculative execution in processors is the same bet: run ahead on a prediction, discard on a miss. It pays when the
prediction is mostly right and the discard is cheap.

**When each side is right.** Provisional use pays when upstream rarely fails acceptance in a way that matters, and the
dependency runs through a stable contract (low sensitivity). Agent work is cheap to redo; the real cost is tokens and
the person's re-review. Waiting pays when the dependency is on details (high sensitivity) or upstream risk is high.
The person named the main danger (red-team point 4): sunk work pushes the reviewer towards acceptance.

**For SE.** Make the switch per dependency, not only global: provisional use only in the fast mode, with low upstream
`r` and a blessed contract between the two. The upstream review page does not show that anything built on it. On a
rejection, everything built on it goes back, and the rework is recorded against the mode, so the person sees what
"fast" cost. Set-based design fits spikes: two small packages try two answers and the review picks one. That is cheap
with agents and expensive with people.

## 6. Queue-driven agent scaling

**Little's law.** Average items in a stable system = arrival rate × average time in it
([Little 1961](https://ideas.repec.org/a/inm/oropre/v9y1961i3p383-387.html);
[Little at 50](https://people.cs.umass.edu/~emery/classes/cmpsci691st/readings/OS/Littles-Law-50-Years-Later.pdf)).
A rough size check with assumed numbers: the person does 24 reviews a day; 60% of packages are person-reviewed with two
reviews each; so about 20 packages a day can pass. At 2 hours of agent wall time on each front, busy agents average
20 × 4 h ÷ 24 h, about 3 to 4. More agents only fill the buffer; past the critical path they do not shorten the
chapter.

**Kingman.** Waiting grows with utilisation as ρ/(1−ρ), times the variability of arrivals and service
([Kingman's formula](https://en.wikipedia.org/wiki/Kingman%27s_formula)). My calculation for the simplest model
(M/M/1): a mean queue of 5 means the person is busy about 85% of the time; 10 means about 92%. The band 5 to 10 keeps
the person busy most of the day; beyond 10, waits grow fast for little gain. At 4 reviews an hour, a queue of 5 is
about 75 minutes of waiting. So the oldest item matters (red-team point 8). Vacanti's work item age is a leading signal
for lead time, and a service-level expectation (for example, 85% of reviews within one working day) makes it a rule
([Actionable Agile Metrics, sample](https://s3.amazonaws.com/samples.leanpub.com/aamfp-10th-sample.pdf)).

**CONWIP.** A fixed number of cards caps the work in the loop; a release follows a departure
([CONWIP](https://en.wikipedia.org/wiki/CONWIP)). SE's cap is a CONWIP loop, and "running workers finish, never
stopped" fits it: CONWIP never pulls work back, it only stops releasing.

**Lag.** Autoscalers damp swings with hysteresis and windows: Kubernetes scales up at once and waits five minutes to
scale down ([Kubernetes HPA](https://kubernetes.io/docs/tasks/run-application/horizontal-pod-autoscale/)). Control
theory for computing systems names actuator delay (here, hours until a worker's output reaches the queue) as the main
cause of oscillation ([Hellerstein et al.](https://research.ibm.com/publications/introduction-to-control-theory-for-computer-scientists)).
In the beer game, people ignore what is ordered but not yet arrived, over-order, and the system swings
([Sterman 1989](https://ideas.repec.org/a/inm/ormnsc/v35y1989i3p321-339.html)). A rule that spawns on a short queue
without counting work in flight makes the same mistake.

**Sketch of the control loop (my design).**
- **Signals.** `Qd`, `Qo`: design and output reviews waiting for the person. `Fd`, `Fo`: design and build workers
  running; each adds about one review when it finishes. `B`: the work buffer. `A`: age of the oldest item in the
  person's queue.
- **Projected queue.** `P = Qd + Qo + Fd + Fo − reviews the person is expected to close before those workers finish`.
  The last term is zero while the person is away, so the loop does not spawn into an absent person.
- **When.** On events only: a worker finishes, or the person closes a review.
- **Rule.** Spawn one worker if `P < 5`, workers are under the cap, and a package is ready. Spawn nothing if `P ≥ 10`.
  Between, spawn only if `B` is under its target (3). At most one spawn per event.
- **Which front.** Design if projected design reviews are fewer than projected output reviews, else build; if that
  front has nothing ready, the other.
- **Age guard.** If `A` passes the service level, spawn nothing and move that item to the top.
- **Cap.** From Little's law at first (3 to 5 for the numbers above), then from measured throughput.

## 7. Independent evidence

**Why it matters more with agents.** ImpossibleBench gives agents tasks whose tests contradict the spec, so any pass
is cheating. Frontier agents edited tests or special-cased expected outputs at measurable rates; read-only tests
stopped edits but not special-casing ([ImpossibleBench, authors' post](https://www.lesswrong.com/posts/qJYMbrabcQqCZ7iqm/impossiblebench-measuring-reward-hacking-in-llm-coding-1)).

**How others do it.** CI re-runs tests in an environment the author does not control. SLSA build level 3 asks for a
hosted, isolated build that writes signed provenance; hermetic and reproducible builds are left for later
([SLSA v1.0](https://slsa.dev/spec/v1.0/onepage)). in-toto statements record who ran which step on which input
([SLSA provenance](https://slsa.dev/spec/v1.1/onepage)). Google's mutation testing mutates only changed lines and shows
surviving mutants in review; developers rated about three in four useful
([Petrović et al., TSE 2021](https://research.google/pubs/pub50658/)). A surviving mutant is a test that cannot fail.

**For SE.**
- At acceptance, SE checks that the test files match the blessed fingerprint. A test change goes back to the design
  front for a new blessing.
- SE runs the tests on a fresh checkout of the package's commit and writes a record: commit, test fingerprint,
  command, result, time. The review page shows that record, not the worker's claim. This is SLSA's idea at package
  size, without signing at first.
- Mutation testing on changed lines shows whether the design front's tests can fail. Many survivors are a finding for
  the design front.
- Tests held back from the build worker are the ImpossibleBench remedy. They cost performance; use them for high-risk
  packages only.
- Fakes (red-team point 6) get a contract suite that runs against both the fake and the real thing.

## 8. What we are missing

1. **Re-plan as an outcome.** Stage-gate has kill and recycle. A package rejected twice, or whose risk came true, goes
   to the person as a re-plan question, not round the build front again.
2. **Rework as a number.** Reinertsen's economics and Krishnan's sensitivity both need it. Record per package the work
   redone because of a later finding, a failed handed-over check or a rejected provisional input. It calibrates risk,
   mode and delegation.
3. **Buffer used, not only burn-down.** Critical chain compares buffer used with chain done; a burn-down shows
   lateness only when it is there. With the stories' burn-up (red-team point 10) the person sees value done and
   buffer left.
4. **The person's skill and attention.** The random audit helps. So does a page that asks a question ("which option did
   the agent reject, and does it matter?") instead of asking for a yes.
5. **Tests that can fail.** Mutation testing on the design front's tests (section 7).
6. **Supply-line counting** in the scaling rule (section 6).
7. **"Superseded by"** on design input, for the book (`docs-direction.md`).
8. **A service level** for the person's queue (section 6).
9. **Small review pages.** Google's review works with small changes and fast first answers
   ([Sadowski et al., ICSE-SEIP 2018](https://research.google/pubs/modern-code-review-a-case-study-at-google/)). The
   package size sets the review size, so the plan should cap it.

## 9. Where else the flow applies

The person's hypothesis: the flow works only because the work was planned and run in parallel in advance, and every
step is heavy. The sources show that this is true for the schedule. It is mostly not true for the review queue. The
two parts need different conditions.

**Conditions for the plan and the pull schedule.**
- **Decomposable work.** A design structure matrix sorts tasks into serial, parallel and coupled ones; coupled tasks
  need many iterations and stay as blocks on the diagonal that no ordering removes
  ([Eppinger et al., MIT](https://dspace.mit.edu/bitstream/handle/1721.1/2468/swp-3569-29894176.pdf?sequence=1);
  [MIT lecture](https://dspace.mit.edu/bitstream/handle/1721.1/79632/15-761-summer-2002/contents/lecture-notes/lec19dsm.pdf)).
  Simon: complex systems are often nearly decomposable, with strong interactions inside parts and weak ones between
  them ([Simon 1962](https://pdodds.w3.uvm.edu/research/papers/others/1962/simon1962a.pdf)). A list schedule needs that
  shape, with known dependencies.
- **Parallel capacity and work that splits.** Brooks: work that splits without communication scales with workers;
  work that needs communication between parts soon loses the gain; work that does not split gains nothing
  ([The Mythical Man-Month](https://en.wikipedia.org/wiki/The_Mythical_Man-Month)).
- **Heavy units.** The schedule pays when a unit takes long compared with the cost to plan, order and hand it over.
  This is my reasoning; the sources do not give a threshold.
- **Where it fails.** Discovery, where the dependencies are not known yet, so the plan changes faster than it is
  used. One integrated decision, which is a single coupled block. Reinertsen adds that discovery needs fast, cheap
  tries and a failure rate above zero ([GOTO 2012 keynote](https://secure.trifork.com/dl/goto-cph-2012/slides/2012GOTO%20Reinertsen%20Keynote.pdf)).
  A schedule built for flow does not give that.

So the hypothesis holds for the schedule. After gate 6, the work has the right shape: many elements, dependencies
known from the architecture, each element heavy. Before gate 6 it does not.

**Conditions for the review queue.**
- **Judging is cheaper than doing.** For LLMs this is the "generation-verification gap": the gain from checking
  depends on how much better the verifier is than the generator ([Song et al., ICLR 2025](https://arxiv.org/abs/2412.02674)).
  For the person, the question is simpler: reading and judging an item must cost less than writing it. This is true
  for a requirement, an option list or a suspect of a change request, as it is for code. The item does not need to be
  heavy.
- **A reference to judge against.** Inspections of requirements documents work because there is a reading guide and
  a source to compare with. Scenario-based reading found about 35% more defects than ad hoc or checklist reading
  ([Basili et al., perspective-based reading](https://www.cs.umd.edu/~mvz/handouts/emp_pbr.pdf)). In SE the reference
  is the item above in the trace (the need for a use case, the story for a requirement, the change for a suspect).
- **Items that can be judged one at a time.** If the judgment of one item depends on the others (a coupled block), a
  queue of small items hides the interaction that matters. Then the whole block is one item.
- **Parallel capacity is not needed.** A queue separates the person from the agent in time, even with one worker. Lean
  methods were moved to software services and other knowledge work with good results
  ([Staats, Brunner and Upton 2011](https://repository.upenn.edu/handle/20.500.14332/34579)); the evidence is from one
  company.
- **Where it fails.** Close, fast iteration. At 4 reviews an hour and a queue of 5, each round waits about 75 minutes
  (section 6). A conversation with five quick rounds becomes a day. Exploration needs a synchronous session, not a
  queue.

**Outside software.** DBR is used for hospital patient flow and operating rooms, though the literature says it is
still poorly used in healthcare ([Bisogno et al. 2017](https://ideas.repec.org/a/ids/ijsoma/v26y2017i3p365-385.html)).
The closest match to the review loop is legal e-discovery: in continuous active learning, a model ranks documents,
humans review them in that order, and each judgment trains the ranking. This needs much less human effort than
review without that learning ([Cormack and Grossman, SIGIR 2014](https://plg2.cs.uwaterloo.ca/~gvcormac/calstudy/study/sigir2014-cormackgrossman.pdf)).
That is the delegation loop of section 2 in another field. The work is light and not planned in advance. The queue
pays because each judgment is cheap, has a reference (the request), and teaches the ranking. Toyota's set-based
engineering (section 5) shows the opposite case: hardware design with coupled parts, where options are narrowed
together, not reviewed one by one.

**Inside SE, per chapter (my application of the conditions).**
- **Needs, use cases.** These are discovery. No schedule. Agent proposals go to the queue only after a synchronous
  session has fixed the frame; before that, a session is better.
- **Requirements, functions.** Once the stories are fixed, each requirement or function is judged against its story.
  The queue fits. A light schedule (order by trace) is enough.
- **Architecture.** One integrated decision, a coupled block. No parallel fronts. The queue still fits the parts that
  split: the option list per decision, the prior-art search, a check per quality attribute. The final choice goes to
  the person as one item with the whole picture. Set-based work fits here: agents can work out two or three
  candidates in parallel at low cost.
- **Detailed design, tests, implementation.** Both parts fit (sections 1 to 8).
- **Change requests.** This is a strong case for the queue. The suspects are many, each is judged against the change,
  and the trace graph gives the order. It is the e-discovery pattern: rank the suspects by likely impact, review in
  that order, and learn which kinds of suspects are never affected.
- **Retros.** Each proposal is an item with a reference (the finding behind it). The queue fits. The discussion of
  how the process works is a session.

**Result.** The person's hypothesis is right for the schedule and the two fronts. They need decomposable,
parallel, heavy work, which SE has only after gate 6. For the review queue it is wrong: the queue needs items that are
cheaper to judge than to make, have a reference, and do not depend on each other. Many items before gate 6 meet these
conditions, and they need no parallel work. The queue fails for coupled decisions (send the whole block as one item)
and for fast exploration (use a session). This supports the decision to make the review loop the one way SE asks the
person. Coupled items go as one block, and exploration takes place in a session before the queue.

## Proposals for SE

Each names the point in `ch8/flow-direction.md` it belongs to.

- **P1 (flow 2; red team 1).** Two mechanical checks before a reviewer sees a page: design input checked for ambiguity
  and conflict (as Kiro); output checked against design input and tests (as Spec Kit's converge).
- **P2 (answer 1; red team 6).** Delegation per decision class. A class moves to the reviewer agent when, after at
  least 20 judgments, the upper 95% bound of disagreement is under the person's target. Widen in steps, fall back on
  one serious miss, reset on a change of model or prompt. Product-touching classes move only by the person's decision.
- **P3 (answer 1).** A permanent random audit of about 1 in 10 delegated decisions, not marked. Its disagreement rate is
  the second gauge beside the rejection rate.
- **P4 (answer 9; flow 1).** Scheduler key: milestone, then risk × downstream cone, then longest remaining chain, then
  unblock gain. Risk is on the card. Spikes need no special rule.
- **P5 (answer 2).** Chapter 6 as executable rules on every package; the sprint-end check adds a duplicate search, a
  dependency diff and the open handed-over checks. Retro kept separate.
- **P6 (answer 4).** Provisional use per dependency: fast mode, low upstream risk, blessed contract. Hidden from the
  upstream reviewer. Rework recorded.
- **P7 (answer 7; red team 8).** Event-driven control loop on the projected queue, band 5 to 10, work-buffer term, one
  spawn per event, age guard, cap from Little's law.
- **P8 (answer 5).** Acceptance on SE's own run: fresh checkout, blessed test fingerprint, recorded result. Mutation
  testing on changed lines; hidden tests for high-risk packages.
- **P9 (answer 6).** No fake without a contract suite that also runs against the real thing.
- **P10 (flow 2, new).** "Re-plan" as a review outcome after two rejections or a risk that came true.
- **P11 (red team 10, new).** The cockpit shows stories green, buffer used against chain done, and rework per sprint.
- **P12 (flow 4, new).** The plan caps each package's review page and diff size.
- **P13 (where the flow applies).** The schedule and two fronts only after gate 6. The review queue in every chapter,
  with two rules: a coupled block (one architecture decision, a set of needs that change together) goes as one item;
  exploration takes place in a session before items enter the queue.
- **P14 (where the flow applies).** Change requests: rank the suspects by likely impact, review them in that order,
  and let the delegation loop learn which kinds of suspects are never affected (the e-discovery pattern).
