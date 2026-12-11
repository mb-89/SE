# Gate 2, iteration 2: preparation (the author's own pass)

Chapter 2 sits on three boards: the main board (chapter 2, context, RAID register), the learning path board (2.1
user stories) and the use case board (2.3). `work.md` exports all three.

Passes when (board, chapter 2), with evidence:
- **Every step has its outputs.** Kickoff: Goals. 2.1: the learning path, stories 1 to 12 with 3.1 and 3.2. 2.2: the
  context diagram, people and outside interfaces apart. 2.3: UC1 to UC17. 2.4: this file. Day 5 of the path is
  empty on purpose; it is filled in a later iteration. Ok.
- **Use, not design.** Fixed in preparation: Story 3 named a command (`se push dev`); Story 10 carried a note on the
  form's look. Kept, as the person sees them: Git repository, release branch, marker file, Obsidian-compatible
  Markdown. Ok, the reviewer may judge these.
- **Each value proposition has a story step** (place: story, step):

  | Value proposition | Met by |
  |---|---|
  | Guidance | Story 3, step 2 (proposes the next step); Story 2, step 4 (explains its guidance) |
  | Guardrails | Story 2, step 3 (warns, the default branch only without an open error); Story 5, step 1 (full strictness); Story 7, step 3 (private check) |
  | Tools | Story 7, step 5 (builds the tool, runs the step through it) |
  | Lean output | Story 2, step 3 (no code or prose that no requirement needs); Story 3, step 6 (simple technical English, says when it needs you) |
  | Efficiency | Story 2, step 2 (loads only what the work needs); Story 11, step 4 (never builds faster than you review); Story 9, step 5 (exact cost per version) |
  | Modularity | Story 3.1, step 5 (components). Added in preparation |
  | Without an agent | Story 3, step 7 (commands work from the command line). Added in preparation. Day 8, share for review (UC17) |

  Ok.
- **Each story step is in a use case, in general form.** Stories inform use cases. Fixed in preparation: six story
  steps were missing from the use cases (see below). Ok.
- **Each use case names its stories, and has a main path, variations and failures.** UC1 to UC17 each have all four
  parts. UC17 comes from two day 8 ideas that have no story yet. Ok.
- **Each assumption is in the RAID register, with what relies on it.** New column "Relied on by", filled for every
  assumption and dependency. Added: A16 (session notes per harness), A17 and A18 (comments in an
  exported HTML file), A19 (private check), R18 (a session ends without its field report), DEP5 (cloud agents
  overnight). The "Assumes" lines of Stories 1 and 2 are DEP1 and DEP2. Ok.

Fixed in preparation:
- Use cases checked against every story step; the missing steps went into the use cases. Added: UC1 untested operating system; UC2 no agent or no tokens; UC4
  free to talk while agents work, no default branch with an open error, an agent pushes past the checks; UC6 marker
  file removed; UC14 a blessing freezes the design input; UC16 stream estimates against the sprint.
- Goals and Passes when: history removed from their headings. Gate 2 no longer reads "passed". Passes when gains
  two checks from the person: story steps in use cases, and what relies on each assumption.
- Templates (DEC10): iteration 2 builds them as typed classes that inherit from a generic base template, with a
  generic HTML representation in which people fill them in. A typed agent representation comes later.

Open points and notes of the last review (Gate 1):

| Item | State |
|---|---|
| Note for chapter 2: the notes system | Done: UC4 (a review writes notes, the next review reads them, gate preparation lists them); Story 7 and UC9 (session notes) |
| F14: list the open points of the last review | Done: this table |
| Note for chapter 3: restate Q1 without the time target; retrace Q1 and F33 to Efficiency or Tools | Open, for chapter 3. F33 still names Speed |
| Note for chapter 3: judge Q1 by three zones | Open, for chapter 3 |
| Note for the benchmark (Loop Tuner): ColBench and MINT, the third arm, count correction rounds and the person's answers | Open, for the benchmark |

Carried to later chapters, or open:
- Chapter 3: the look of the work item page (Story 10) is an interface requirement.
- Open: Story 3, step 2 is still marked as the author's guess.
- For the reviewer: give review findings their own prefix from this gate on; F is taken by the requirements.
