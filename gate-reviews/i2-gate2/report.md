# Gate 2, iteration 2: review report

Scope: chapter 2 as exported in `work.md` (main board, learning path board, use case board, RAID register), against
`method.md` and `preparation.md`. Chapter 1 is read only for the goals and value propositions that chapter 2 must
serve. Review findings use the prefix G2-.

## Proposed verdict

**Passed once the listed fixes are made.** The outputs exist and are complete in structure. Every story step is in a
use case. One point blocks.

Blocking point:
- **G2-2 (H, L).** The push guardrail contradicts itself. Story 2 and UC4 say that work cannot reach the default
  branch while an error is open. Story 3 and UC4 also say that an agent can push past the checks, and SE only warns.
  Chapter 3 cannot write one requirement from this. Decide: a wall or a warning.

All other findings are open points or notes for later chapters. Ratings and fixes are in round 7.

## Round 1: Understandable and in form

The work, explained back:
- **Chapter 2 page.** Goals, steps (kickoff, 2.1 to 2.4) and Passes when. The context diagram names three kinds of
  people (you, the SE developer, colleagues) and six outside interfaces (package managers, benchmark suites, version
  control with pages, the agent, other tools, Teams calls).
- **Learning path.** A developer joins a team that uses SE. Week 1 is on the team's project, week 2 on their own. Days
  link to stories; small ideas (recovery, ask why, share for review, Teams call) join a day without a story.
- **Stories 1 to 12, 3.1, 3.2.** Install, continue, change settings, develop SE, plan streams, start, feed forward,
  build on two fronts, bless a work item, deliver, learn, foreign project, remove, read without SE.
- **UC1 to UC17.** Each use case generalizes one to three stories or path ideas, with variations and failures.
- **RAID register.** Risks, assumptions, issues, dependencies and decisions. New column "Relied on by" for
  assumptions and dependencies.

I could explain every part from the written work alone. The work can be judged.

Names and terms the chapter does not explain or link:
- G2-11. "Marker file" (Story 3.1, Story 4, UC6), "release suite" (Story 9, UC12), "private check" (Story 7, UC9),
  "Loop Tuner" and "bench manager session" (Story 9). "Loop Tuner" was already F10 at Gate 1.
- G2-11. One thing, three names: "default branch" (Stories 2, 3), "dev branch" (Stories 7, 9) and "development
  branch" (UC12). The Terms define landing on the default branch only. The retro trigger is "pushes to the dev
  branch" in Story 7 and "landings" in UC9.
- G2-11. "Notes" means two things: a review's notes about later chapters (UC4) and a session's notes (Story 7, UC9).

Form:
- G2-6. Story 9 carries a draft and design: "The benchmark: decisions (to walk into chapters 2 and 3)", "Trace
  (draft): F15 and F25 ...", and "The benchmark set" (arms, model names, benchmark names, branch, bench manager).
  UC13 already holds the usage. The rest is owned by `ch8/benchmark-proposal.md` and branch `bench-results`.
- G2-12. Forward assertions and history: Story 10 "is an interface requirement (chapter 3)"; Story 12 "Streams exist
  only inside chapter 8; chapter 7 plans them"; the path notes card "Decisions and open points" with "Dropped: ...".
  Open markers: Story 3 "Guess: row 2 is mine"; Day 5 "to fill".
- G2-13. The context diagram export is flat: step boxes (Kickoff, 2.1, ...) are mixed with context boxes, and the
  lines are lost. A reader cannot see who connects to what.

The form does not stop the review.

## Round 2: Verify

Open points and notes of the last review (Gate 1):

| Item | State, checked |
|---|---|
| Note for chapter 2: the notes system | Closed: UC4 variation; Story 7 and UC9 for session notes |
| F14: list the open points of the last review | Closed: the table in `preparation.md` |
| Notes for chapter 3 (Q1, F33, three zones) | Open, correctly carried to chapter 3 |
| Note for the benchmark (ColBench, MINT, third arm, correction rounds) | Open, correctly carried |

Passes when:

| Criterion | Verdict |
|---|---|
| Every step has its outputs | Yes. Kickoff goals, path and stories, context, UC1 to UC17, preparation. Day 5 is empty on purpose |
| Use, not design | Mostly. Design remains in Story 9 (G2-6), Story 10's page look (G2-7) and DEC10 (G2-14) |
| Each value proposition has a story step | Yes, with weak citations for Efficiency (G2-8) and partial ones for Without an agent (G2-9) and Lean output (G2-10) |
| Each story step is in a use case, in general form | Yes. I checked every row of every story. Small losses only: Story 1 "shows where the documentation is" is not in UC1 |
| Each use case names its stories, with main path, variations, failures | All have the three parts. UC17 names no story, only day 8 ideas; UC4 names "Gate 1" as a source (G2-9) |
| Each assumption is in the RAID register, with what relies on it | No. A3 is in the matrix and is cited by chapter 3, but has no row (G2-5). Story 1 assumes Git (G2-1) |

## Round 3: Validate (live prior-art scan)

Prior art:
- Kiro (AWS) runs specs in phases: requirements, then design and tasks, with an approval between each. Its Markdown
  Review lets a person comment on exact passages and send all comments to the agent at once. "Quick Spec" skips the
  approvals for well-understood work. Sources: kiro.dev/docs/specs/feature-specs/ (docs updated 2026). This is close
  to Story 10 (bless the design input, then the output) and to UC17 (comments come back to their place).
- User story mapping (Patton, 2005 and 2008; book 2014): stories on two axes, releases cut as horizontal slices, the
  first slice a walking skeleton. This is close to the open feature planning question and to backlogging (Story 12).
- The review bottleneck: LinearB's 2026 report (8.1 million pull requests) says that agent pull requests wait about
  4.6 times longer for a human review, and review time rose about 91% in teams with much AI use. Vendor data,
  directional only. This bears on Stories 10 and 11, where the person reviews everything.

Findings:
- G2-8. The bet says design input matters most. Benchmark lesson L3 says that exact examples from the person decided
  a run. No story step shows SE asking for the person's concrete examples or hidden requirements before it builds.
  Story 2 step 3, "answer its questions", is generic.
- G2-1. Story 1: "Run it, with only Git installed", and "Assumes: Git with its bash". The bare-host rule (HANDOVER,
  the person's standing rules) and F1 in chapter 3 say that SE relies only on the package manager and installs Git
  itself. The entry story contradicts both.
- G2-3. Stories 11 and 12 run several workers at once: streams "each with its own agents", cloud workers overnight.
  Chapter 1 puts "several workers at once" under "Later, and must slot in". A4 says one worker at a time, yet lists
  stories 11 and 12 as relying on it. The learning path shows both on days 4 and 9 as normal use.
- Harness neutrality: no story depends on a Claude-only feature without a fallback. UC1 names both harnesses; UC9
  keeps notes "where its harness allows", else local files (A16); settings commands rest on A13 for both harnesses.
  Ok for Claude first, Copilot may degrade.
- Assumptions to log: Git as a prerequisite, if Story 1 stays (G2-1); a host for pages (Story 5, UC7) that a company
  may not offer; Teams lets an agent listen to a call (later, with the side tool).

## Round 4: Goals and traces

| Goal or value proposition | Met by | Verdict |
|---|---|---|
| Use, not design | Stories, UCs | Met, except G2-6, G2-7, G2-14 |
| Each value proposition shows up in a story step | See below | Met |
| Each use case comes from stories | UC1 to UC16; UC17 from path ideas | Met; UC17 and UC4 notes variation have no story (G2-9) |
| The context shows who and what SE touches | Context diagram | Met in content; structure lost in the export (G2-13) |
| Guidance | Story 3 step 2; Story 2 step 4; Story 3 step 4 (corrections stick) | Met; Story 3 step 2 is still marked as a guess (G2-12) |
| Guardrails | Story 2 step 3; Story 5 step 1; Story 3.1 step 4 | Met; the push guard contradicts itself (G2-2) |
| Tools | Story 7 step 5 | Met |
| Lean output | Story 2 step 3; Story 3 step 6 | Partly: "what no requirement needs is found, and can go" has no step (G2-10) |
| Efficiency | Story 2 step 2 | Partly: Story 11 step 4 and Story 9 step 5 measure or pace the work, they do not give fewer corrections (G2-8) |
| Modularity | Story 3.1 step 5 | Met; "for your machine" and "order them" have no step |
| Without an agent | Story 3 step 7 | Partly: "colleagues without SE take part" is only UC17, with no story (G2-9) |

Traces:
- G2-4. The method says: "a consumer names its sources; a source never names its consumers, so every change happens
  in one place". The new column "Relied on by" makes each assumption name its consumers. It already drifts: A4 names
  stories 11 and 12, which do not name A4 and contradict it. Stories and use cases do not name their assumptions,
  except the "Assumes" lines of Stories 1 and 2.
- G2-5. The RAID matrix lists about a third of the entries. It places I1 at impact 3; the table says 4. A3 is in the
  matrix and cited by chapter 3, but the table has no row for it. The matrix repeats the table (one point of truth).
- G2-14. DEC10 records class design (typed classes, inheritance, a typed agent representation) as a chapter 2
  decision. The RAID register is for what touches the outside world; chapter 2 answers use.

## Round 5: Red team

- G2-2. The push guard is a wall in Story 2 and UC4's failures, and a warning in Story 3 and in the same UC4 failure
  list. An agent that runs plain `git push` either is stopped or is not. A8 and DEC8 (a hook refuses `--no-verify`)
  assume a wall. Guardrails' measure counts improper work that lands.
- G2-15. Backlog is an escape hatch. Story 12 and UC16 do not say who may backlog. Clipping removes an item from the
  trace and the reviews, so an agent that backlogs a failing item turns the gate green. Story 3.1 already has the
  matching rule for settings: only your command, never the agent.
- G2-16. The private check (A19: P3, I4) has no step where the person sees what leaves. If it misses, private content
  goes into a field report. On Copilot, notes are local files; a cloud session that ends takes them along (R18 is
  larger there).
- G2-17. Stories 10 and 11 put every package through two blessings, about five items in the queue, five more each
  evening. Efficiency counts the person's answers as effort. Nothing bounds the review effort, and prior art names
  review as today's bottleneck. Note for chapter 3.
- G2-18. Story 1: a later run "updates SE silently". Guidance and guardrail defaults can change in the middle of a
  project without the person seeing it. Guardrails promise changes "visibly"; the benchmark needs "the same setup".

Kill criterion: over a build and a few changes on work with hidden requirements, the person's effort with SE
(answers, blessings, tabs sent back, correction rounds) is not lower than with a plain agent, at the same quality.
Then the flow of Stories 10 and 11 fails Efficiency.

## Round 6: Steelman the opposite

Write fewer stories. Chapter 2 holds 14 stories, 17 use cases and a two-week path on three boards, for a bet that no
benchmark has tested yet (I1, A15). Every story becomes requirements, tests and gate work in each later chapter. The
stories that need fleets (11, 12) and the side tools (day 8) are "later" by chapter 1's own scope. Story mapping
offers the alternative: one map, and a thin first slice that crosses the whole flow (install, start, continue, bless,
deliver, retro). Backlog the rest with Story 12's own mechanism. The chapter then states the full vision and the
iteration's cut, and chapters 3 to 8 carry only the cut.

## Round 7: Ratings and fixes

| ID | Finding | Impact | Difficulty | Fix | Place |
|---|---|---|---|---|---|
| G2-2 | Push guard is a wall and a warning at once | H | L | The person decides. Wall: Story 3 step 5 and UC4 say SE refuses the push and names its command. Warning: Story 2 step 3 and UC4 drop "cannot reach the default branch" | Story 2, Story 3, UC4 |
| G2-1 | Story 1 assumes Git; bare host and F1 install Git | M | L | "Run it on a machine with only its package manager"; drop Git from Assumes | Story 1 |
| G2-3 | Stories 11, 12 need several workers; chapter 1 and A4 say later | M | L | The person decides: mark the parallel parts as later (or backlogged) on the path, or change chapter 1's "Later" and A4. Remove stories 11, 12 from A4's "Relied on by" either way | Stories 11, 12; path days 4, 9; A4 |
| G2-4 | "Relied on by" breaks the trace rule | M | L | Derive the column from the consumers: stories and use cases name their assumptions ("Assumes"), a tool fills the column. Or write the exception into the method | Method "Traces point to what is consumed"; RAID |
| G2-5 | A3 has no row; matrix stale, I1 misplaced | M | L | Restore A3 with "Relied on by". Generate the matrix from the table, or remove it | RAID |
| G2-8 | No step asks for the person's concrete examples; Efficiency cited weakly | M | L | Story 2: "Answer its questions: SE asks for exact examples of what you expect before it writes design input". Cite it for Efficiency | Story 2, UC4; preparation |
| G2-6 | Story 9 holds a draft trace and benchmark design | M | L | Remove "decisions", "Trace (draft)" and "The benchmark set" from the story; UC13 keeps the use; the proposal and `bench-results` keep the design | Story 9 |
| G2-15 | An agent can backlog to get a green gate | M | L | "Only you backlog an item, never the agent", as for settings | Story 12, UC16 |
| G2-16 | No step shows the person what leaves the private check | M | L | Story 7: the field report shows what the check removed, and you confirm before it leaves | Story 7, UC9 |
| G2-9 | UC17 and UC4's notes variation have no story | L | L | Change Passes when to "names its stories or path ideas", or give day 8 a story | Chapter 2 Passes when |
| G2-10 | Lean output: finding unneeded work has no step | L | L | A step where SE lists code or prose that no requirement needs, for example on the output tab (Story 10) | Story 10 or 5 |
| G2-7 | Story 10 still describes the page's look | L | L | Keep what you do and see (state, rounds, a choice per decision); move bars, tabs, switches to the chapter 3 interface requirement | Story 10 |
| G2-11 | Unexplained terms; three names for one branch; "notes" twice | L | L | Explain marker file, release suite, private check in the step that first uses them; use "default branch" throughout; call UC4's notes "review notes" | Stories 3.1, 7, 9; UC4, UC9, UC12 |
| G2-12 | Forward assertions, history, open markers | L | L | Remove the chapter pointers in Stories 10, 12 and "Dropped"; confirm or correct Story 3 row 2 | Stories 3, 10, 12; path notes |
| G2-13 | Context export flat, lines lost | L | M | Export the context as a list of who connects to SE through what | `tools/export_board.py` |
| G2-14 | DEC10 holds class design | L | L | Keep the scope ("iteration 2 builds templates with an HTML form people fill in"); move the class design to chapter 4 or 5 | RAID DEC10 |
| G2-18 | Silent update changes defaults unseen | L | L | Update silently, then say at session start what changed | Story 1, UC1 |

Blocking: G2-2. The rest are open points.

## Notes for later reviews

- **Chapter 3:** bound the person's review effort. Efficiency and Q1 count blessings and tabs sent back, not only
  correction rounds (G2-17, kill criterion above).
- **Chapter 3:** the work item page's look is an interface requirement (carried from preparation, and G2-7).
- **Chapter 4:** weigh Kiro's phase approvals and Markdown Review against Story 10 and UC17 ("Existing solutions are
  alternatives").
- **Feature planning:** story mapping with release slices is prior art for cutting an iteration (round 6).
- **Still open from Gate 1:** the chapter 3 notes on Q1 and F33, and the benchmark note, as listed in `preparation.md`.
