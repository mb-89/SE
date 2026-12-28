# The gates of SE against the canvas

Read on 28 December. The canvas is `board-export/method.md` and `board-export/work.md` at `7ed54e215`; "m" and "w" with a number are their lines. SE is `provisional/all` at `659021cb3`, and `main`. Nothing was changed for this table.

**In one sentence:** the order of a gate is that of the canvas, and most lines of "Passes when" have your words; but one agent does the work of several fresh reviewers, a repair comes before you instead of after your verdict, SE turns a serious point into a fail where the canvas makes it a repair in a pass, and the trace is not checked at all.

## What weighs most

1. **The verdict is not wholly yours (V1 to V5).** The canvas gives you three words: passed; passed, once the listed fixes are made; failed. In SE an agent says these words, its "failed" brings a new round without you, and you can only say yes or send back. On main an agent's word alone passes a gate.
2. **The fixes come before you see the gate (V2).** The canvas: after the gate, with no second review.
3. **A serious point makes a fail (V3).** The canvas: "A blocking point is a listed fix."
4. **One reviewer reads all rounds (R1).** The canvas has fresh ones.
5. **No trace check (P9), and a step whose outputs are partial does not fail the gate as the canvas says (R10).**
6. **On main the gate asks for "the chapter's list", and the list stands nowhere.** The lists are only on `provisional/all`.

## Since when, by whom, and where

| Letter | What | Since | Decided by | Where |
| --- | --- | --- | --- | --- |
| M | the form of a gate, the preparation and the eight rounds in short words | `ad3fe3fc1`, 21 December | an agent. No decision record found in `ch5/i2/records.md`. The issues #2515 to #2519 are open and were sent back on 27 December | main |
| L | the lists "Passes when" | `cfd38e856`, 28 December | an agent, ordered by the integrator | only `provisional/all` |
| V | the words of the verdict, the fixes, the points and their places, `--as-it-is` | `4b183491d` to `0b042471f`, 24 December | agents. #2516 was sent back | only `provisional/all` |
| N | notes, points of earlier gates, the question on the backlog | `ff0f7ee11`, 24 December | agents. #2517 was sent back | only `provisional/all` |
| H | the Handover for the reviewer | on main as a heading since `ad3fe3fc1`; its content since `d271176eb`, 24 December | agents. #2515 was sent back | the content only on `provisional/all` |
| D | the review of a late change | `c92611d95`, 24 December | agents. #2518 was sent back | only `provisional/all` |
| F | that the process was followed, and what nothing needs | `fd275ca90`, 24 December | agents. #2519 was sent back | only `provisional/all` |
| W | the work of today at the gate: the short text, the yes in the chat, `now`, "In short" | 28 December | an agent, ordered by the integrator | only `provisional/2516-now` (joined) and `provisional/2516-more` (not joined) |
| - | asked nowhere in SE | | nobody | neither |

"By whom" is by reading: a word of yours in a chat would not show. The guidance files have no quote of the canvas.

Verdicts of the rows: **same**, **words** (the sense holds, the words are SE's), **different**, **missing**, **added** (SE has it, the canvas does not).

## A. The preparation (steps 1.10, 2.4, 3.5, 4.5, 5.7, 6.9, 7.5)

SE is `se/process/guidance/gates/gate-prep.md` ("prep") and `se/process/gates/gates.cue` ("gates") for all seven.

| No. | The canvas | SE | | From | What I would do |
| --- | --- | --- | --- | --- | --- |
| P1 | m53 "No skip. For a small chapter it is a short pass."; m199 "The last step before every gate, always done"; F61.a (w363) | the preparation is the last step of each chapter, and has no skip (gates) | same | M | quote it |
| P2 | m44 to m53, a step model: suppliers, inputs, process, outputs, customers, enablers, why, skip rule | eight lines of guidance; no step model is shown | missing | M | show the model with its quotes |
| P3 | m48 "1. Check each Passes-when item against the outputs; fill the gaps." | prep 1 "Check each item of the Passes-when list against the outputs, and fill the gaps." | words | M | the words of the canvas |
| P4 | m48 "2. Run the gate's review rounds on the own work, and fix each finding." | prep 2 "Run the review rounds on your own work, and repair each finding." | words | M | the words of the canvas |
| P5 | m48 "3. Prune: remove what no consumer needs, and each repeated fact. No drafts stay."; F61.h "asks of every item in the gated work \"what do we lose without it?\" and folds or removes each item without an answer" | prep 3 asks the question, then: "Ask the person before you fold or remove something, and wait for their yes." | different | F | the yes goes out; F37.d asks it only for what no requirement needs any more |
| P6 | m48 "4. Check the handover: a fresh agent can go on from the written outputs alone. Nothing lives only in the context." | prep 4 has the first half | different | M | the whole sentence |
| P7 | m48 "5. List each Passes-when item with a link to its evidence."; m49 "Passes when, each item with a link to its evidence" | prep 8, and the heading "Passes when" (gates) | words | M L | the words of the canvas |
| P8 | m199 "List the open points and notes of the last review, each with its state."; F61.e "their gate preparation lists each with its state" | prep 6 and 7: "done, dropped or open" for a point, and SE refuses other words | words | N | the sentence of the canvas; the three words are SE's way: a question |
| P9 | m199 "Run the trace tool: every requirement reaches the chapter's level, checked both ways, with no error (...). A trace error fails the gate." | nothing. SE only refuses the end while something is left that no requirement needs (`se/internal/app/followed.go`) | missing | - | SE runs its trace at the end of the preparation; what "the chapter's level" is for chapters 1 to 7: a question |
| P10 | m49 two outputs: the chapter's outputs, cleaned; Passes when with links | three headings: "Passes when", "Pruning", "Handover" (gates) | added | M F H | "Pruning" and "Handover" go, unless you want them |
| P11 | F61.g "every open note has one disposition: applied, dropped, backlogged, or open point for a later chapter; only open points enter the gate, and they do not block it" | a fifth one, `retro`; a note on a gap in a form has it by itself (prep 5, `gateprep.go`) | different | N W | the four of the canvas |
| P12 | not on the canvas | prep 6: "List there too what is done of the backlog, each with its name and its issue or commit" | added | N | goes |
| P13 | not on the canvas | prep 5: "Write no words of the person into a report, a note or a point as theirs" | added | N | goes from the step; it is a rule for agents |
| P14 | m199 "The gate should find nothing."; m52 "The gate aims to pass without findings." | not told | missing | - | quote it |
| P15 | m51 enablers: "Validators: form, links, traces", "Prose review rules" | not named; the prose review is a step of chapter 7 only | missing | - | quote it |

## B. Who reviews, and what they get

SE is the text that `se gate-n` prints (`se/internal/process/gates.go`, "brief") and `delta.md`.

| No. | The canvas | SE | | From | What I would do |
| --- | --- | --- | --- | --- | --- |
| R1 | m48 "the gate starts outside reviewers, each with a fresh context"; m183 "Rounds 2 to 6 run as a goldfish: a fresh session that gets the work and this method (...). Round 1 has its own goldfish check."; F61.b "a reviewer with a fresh context" | brief: "start a reviewer with a fresh context, and give it only this", for all rounds | different | M | a question: one for round 1 and one for 2 to 6, or one for each round. The dispatcher's reading today is the first |
| R2 | m183 "never the author's context, because the author reads in what they meant" | the brief gives the files and the method, no chat | same | M | quote it |
| R3 | F61.b "gets only the exported chapter and the method"; but round 4, m95 "and the earlier chapters" | round 4: "Open no other chapter. When the list lacks something that you need, write that as a finding." | the canvas has two readings | H | a question. The dispatcher's reading today: the preparation lists what it serves |
| R4 | m183 "A first pass reviews everything." | the same | same | M | quote it |
| R5 | m183 "A later iteration reviews only what changed since the last passed gate, and what that change touches." | delta.md 1: "Read nothing else of the chapter."; measured from the last review, not the last passed gate | different | D | the sentence of the canvas |
| R6 | F37.e "a delta review, or the tools only when it touches no requirement, interface, budget or decision; a full review when it overturns that gate's decision" | the three sizes (`se/internal/state/review.go`) | same | D | quote it |
| R7 | not on the canvas | after a small review with no finding the yes of the person stands | added | W | a question: does your yes stand after a delta review? |
| R8 | m183 "Until tracing is mechanical, round 4 checks traces by hand." | not told | missing | - | quote it |
| R9 | m154 "The gate changes nothing: it only writes its report."; F61.c | brief: "Write the report (...), and change nothing else." | words | M | the words of the canvas |
| R10 | F61.i "the review checks that every step of the chapter produced every output its step model names, and that each finder, check or round a step requires ran or names its skip reason. A missing or partial output fails the gate; it is never a pass with open points." | round 2 asks only "does every step have its outputs". SE itself refuses the preparation while a step is not ended, and a step ends with less than its model names | different | F | the sentence of the canvas into round 2; the outputs come with each chapter |

## C. The rounds

SE is `se/process/guidance/gates/round-*.md` and the short words in `gates.cue`. All rounds: M, but where a letter stands.

| No. | The canvas | SE | | What I would do |
| --- | --- | --- | --- | --- |
| 1a | m64 "1 Understandable and in form" | "Understand" | different: "in form" is lost | the name of the canvas |
| 1b | m65 "First, explain the work back in your own words, from what is written alone: one or two lines per part under review." | "Explain the work in your own words, from what is written alone: one or two lines per part under review." | words | the words of the canvas |
| 1c | m65 "List each name, term or reference that the written work does not explain or link." | the same, with "the text" | words | the same |
| 1d | m65 "Then: is it brief, and does it say each thing once (elephant-goldfish, left)?" | "Say where the text is long or says a thing twice." | words | the same |
| 1e | m66 "Fill: the explanation, and each finding with where." | the heading "Understand" with "what is not clear"; no "with where" | different | the words of the canvas |
| 1f | m66 "Work that cannot be understood from what is written cannot be judged: the gate fails." | "Work that cannot be understood from the text cannot be judged: the gate fails." | words | the same |
| 1g | not on the canvas | the line "In short:" for the person (W) | added | a question: you asked for a short text; who writes it stands nowhere |
| 2a | m68 "2 Verify: built it right" | "Verify" | different: the name | the name of the canvas |
| 2b | m69 "First: are the open points of the last review closed? Then: does every step have its outputs, and do they meet the gate's pass criteria?" | the same, with "the Passes-when list" and a sentence on the Handover (H) | words | the words of the canvas |
| 2c | m70 "Fill: one line per criterion, with its verdict." | "Write one line per item, with its verdict." | words | the same |
| 3a | m81 "3 Validate: built the right thing" | "Validate" | different: the name | the name of the canvas |
| 3b | m82 "Does the work answer this chapter's question, against the vision and a live prior art scan?" | "against the vision and what exists already" | different: no live scan | the words of the canvas |
| 3c | m83 "Fill: what is missing, wrong or out of scope; assumptions to log." | "each assumption that the work makes and does not name" | different | the words of the canvas |
| 4a | m94 "4 Goals and traces"; m95 "Does the work serve the goals written at the kickoff, the value propositions and the earlier chapters? A step's own claim that it is complete counts for nothing." | the same | words | the words of the canvas |
| 4b | m95 "A value proposition is met only by a step that delivers it, cited by its place (story 7, step 3); a mention does not count." | "Cite the place that delivers it; a mention does not count." | words | the same |
| 4c | m96 "Fill: one row per value proposition or goal: met by which step; cross-cutting; or not met, which fails the gate." | "one row per goal: met by which step, or not met, which fails the gate" | different: the value propositions and "cross-cutting" are gone | the words of the canvas |
| 5 | m108 "5 Red team"; m109 "Attack the work: where does it break, what was overlooked?"; m110 "Fill: one finding per line, and the kill criterion." | "Where does the work break, and what was overlooked? Write one finding per line, and what would kill the project." | words | the words of the canvas |
| 6 | m128 "6 Steelman the opposite"; m129 "Make the strongest case for the opposite choice, such as not building this at all."; m130 "Fill: the case, in its best form." | the same sentence; "the best case for the opposite choice" | words | the words of the canvas |
| 7a | m153 "7 Rate every finding"; m154 "Each finding from 1 to 6 gets its impact and difficulty, and a proposed fix with its place." | "Give each finding of rounds 1 to 6 its impact and its difficulty (H, M or L), and a proposed repair with its place." | words | the words of the canvas |
| 7b | m154 "A finding about a later chapter is a note for that chapter's review; it does not count in this verdict." | main has it. On `provisional/all` it is an open point with the place `chapter 6` (V) | different | the words of the canvas |
| 7c | m173 "An open point is carried, with where, and does not stop the pass." | a table with seven columns, IDs `OP1`, words for criticality and for needs; SE refuses a pass while a point has no place, says `person` or is high (V) | different | the point with where; the table is SE's form; no refusal |

## D. The verdict

SE is `round-8-verdict.md`, `se/internal/work/state/verdict.go` and `se/internal/app/handin.go`.

| No. | The canvas | SE | | From | What I would do |
| --- | --- | --- | --- | --- | --- |
| V1 | m170 "8 Verdict, by the person"; m171 "Passed; passed, once the listed fixes are made (...); or failed"; F61.d "the verdict is a reserved act (F64)" | the reviewer writes "Verdict: passed", "passed with fixes" or "failed". The person says yes, or sends back. On main it is less: a gate counts as passed as soon as the report of the agent has its verdict (`Gates` in `se/internal/work/state/state.go`) | different | M V | the report gives no verdict; the person has the three words |
| V2 | m171 "(after the gate, with no second review)" | "`passed with fixes`: small repairs come before the person sees the gate." | different | V | the fixes come after the person's word |
| V3 | m173 "blocking is impact H, or M with difficulty H. A blocking point is a listed fix." | round 7: "SE takes no high point in a review that passes, for it blocks." | different, against the canvas | V | a blocking point is a listed fix |
| V4 | m171 "or failed, which brings a new preparation and a second gate" | so, but on the word of the reviewer | different: whose word | V | the person's word does it |
| V5 | m172 "Failed means: it is clear or very likely that the work does not meet its goals, or the work is so incomplete that the gate cannot judge it (for example, traces or test coverage missing in large parts). Work that is complete in structure, with small flaws, does not fail." | "the work very likely misses its goals, or it is too incomplete to judge" | different: the example and the last sentence are gone | M V | the words of the canvas |
| V6 | m173 "Agents always find something, so most findings are open points." | not told | missing | - | quote it |
| V7 | not on the canvas | after two reviews that say failed, the author asks the person; `se gate-6 --as-it-is` | added | V | goes with V1: each gate reaches the person |
| V8 | DEC-U14 "the process view with the gates and their bless" in the cockpit; F64.a | a press on the issue; or `yes` with a number in the chat; or `y` in a terminal | how it is done, not what is asked | V W | stays, named |
| V9 | not on the canvas | the work goes on behind a gate that waits | added | V | stays: you said it today, as the integrator passes it on |
| V10 | F53.d "the gate lists each backlogged item with its reason and asks: keep it backlogged, or work on it" | one question for the whole backlog, and the yes leaves all there | different | N | a question for each item |
| V11 | not on the canvas | the short text for the person, about 120 words | added | W | stays: you said it today, as the integrator passes it on |

## E. "Passes when", line by line

On main no gate has a list: it asks for "each item of the chapter's list" (M). On `provisional/all` each has its own (L). 36 of 50 lines have your words. Of the 14 others, 8 only lost an ID of SE in brackets or the mark "(tool)", or were cut into more sentences. 6 have other words on purpose, three in chapter 6 (560, 562, 567) and three in chapter 7 (515, 517, 519). What I would do: your words come back in all 14.

### Gate 1

Canvas: work.md from line 231. SE: `se/process/chapters/1-4/ch1.cue` from line 11.

| Line | The canvas | SE | |
| --- | --- | --- | --- |
| 232 | "every step above has its outputs" | the same words | same |
| 233 | "the problem is agreed; it may stay unsolved here" | the same words | same |
| 234 | "each value proposition has a success measure, without numbers" | the same words | same |
| 235 | "each risk is in the RAID register" | the same words | same |

### Gate 2

Canvas: work.md from line 322. SE: `se/process/chapters/1-4/ch2.cue` from line 11.

| Line | The canvas | SE | |
| --- | --- | --- | --- |
| 323 | "every step above has its outputs" | the same words | same |
| 324 | "the stories, context and use cases describe use, not design" | the same words | same |
| 325 | "each value proposition has a story step" | the same words | same |
| 326 | "each story step is in a use case, in general form" | the same words | same |
| 327 | "each use case names its stories, and has a main path, variations and failures" | the same words | same |
| 328 | "each assumption is in the RAID register, and each use case names the assumptions it relies on" | the same words | same |

### Gate 3

Canvas: work.md from line 470. SE: `se/process/chapters/1-4/ch3.cue` from line 11.

| Line | The canvas | SE | |
| --- | --- | --- | --- |
| 471 | "every step above has its outputs" | the same words | same |
| 472 | "each use case's main path, variations and failures have requirements" | the same words | same |
| 473 | "each value proposition and goal is delivered by named requirements" | the same words | same |
| 474 | "each requirement follows the template, with its record fields" | the same words | same |
| 475 | "each marked matrix cell has a requirement, and each requirement's cell is marked" | the same words | same |
| 476 | "each assumption is in the RAID register" | the same words | same |

### Gate 4

Canvas: work.md from line 81. SE: `se/process/chapters/1-4/ch4.cue` from line 9.

| Line | The canvas | SE | |
| --- | --- | --- | --- |
| 82 | "every step above has its outputs" | the same words | same |
| 83 | "each function serves a requirement or enables another function, each F requirement has a function, and no function names a technology" | the same words | same |
| 84 | "each flow is typed, has a producer and a consumer, and joins matching types" | the same words | same |
| 85 | "each criterion traces to a value proposition or a requirement group, with its weight fixed before the candidates" | the same words | same |
| 86 | "each cluster has options from prior art, and trimming was tried" | the same words | same |
| 87 | "each excluded pair in the box has a reason, and each candidate is a consistent line through it" | the same words | same |
| 88 | "the set has two or more candidates, or says why not" | the same words | same |

### Gate 5

Canvas: work.md from line 272. SE: `se/process/chapters/5-8/ch5.cue` from line 9.

| Line | The canvas | SE | |
| --- | --- | --- | --- |
| 273 | "every step above has its outputs" | the same words | same |
| 274 | "each guessed mark that can flip the winner, and each feasibility doubt of a candidate that can win, was spiked, or the skip has a reason" | "each guessed mark that can flip the winner was spiked, or the skip has a reason. The same holds for each feasibility doubt of a candidate that can win" | different |
| 275 | "the matrix computes the winner against what exists today" | the same words | same |
| 276 | "the combination search was done in the box, each combination kept, dropped or flagged with its reason" | the same words | same |
| 277 | "each architectural decision has a record with its rejected options and its requirement" | the same words | same |
| 278 | "each function sits on an element, each flow between elements has an interface, and each split or merge names its driver; each element has a case (its value proposition, the requirements only it carries, what breaks without it)" | the same words, other sentences | same |
| 279 | "every requirement reaches the structure, none left; each number budget adds up" | the same words | same |
| 280 | "each quality scenario has a verdict from a fresh agent; each one at risk is a RAID risk, each one unaddressed a RAID issue" | the same words | same |

### Gate 6 (the canvas marks this list as a draft)

Canvas: work.md from line 558. SE: `se/process/chapters/5-8/ch6.cue` from line 11.

| Line | The canvas | SE | |
| --- | --- | --- | --- |
| 559 | "every step above has its inputs and its outputs" | the same words | same |
| 560 | "each story row has its usage and expected result, and runs through the runner (tool)" | "each story row has its usage and expected result, and runs as a test" | different |
| 561 | "the consistency check ran, tools first; each finding is fed forward or has its reason" | the same words | same |
| 562 | "each message type has one owner, a version and examples; both sides agree, and no contract runs past the hub (tool)" | "each kind of message between the parts has one owner, a version and examples; both sides agree, and no part reaches another past the ways they agreed on" | different |
| 563 | "each package names its element, its files, what it serves and its contracts" | the same words | same |
| 564 | "each verification sentence sits at one level: a package, a story acceptance test or an integration test; none at two (tool)" | "each verification sentence sits at one level: a package, a story acceptance test or an integration test; none at two" | different |
| 565 | "each package is in the plan with its stream and reviewer (no estimate, DEC-U26); each integration test has a green point; the person blessed the plan" | "each package is in the plan with its stream and reviewer (no estimate). Each integration test has a green point. The person blessed the plan" | different |
| 566 | "every test is red for the right reason (tool)" | "every test is red for the right reason" | different |
| 567 | "every note has a disposition (F61.g); trace, cases, RAID, reuse and plan exit 0 (tools)" | "every note has a disposition; the checks of the trace, the test cases, the risks, the reuse and the plan find nothing open" | different |

### Gate 7 (the canvas marks this list as a draft)

Canvas: work.md from line 509. SE: `se/process/chapters/5-8/ch7.cue` from line 11.

| Line | The canvas | SE | |
| --- | --- | --- | --- |
| 510 | "every step above has its inputs and its outputs" | the same words | same |
| 511 | "every package of the plan is merged into main, or backlogged with its reason" | the same words | same |
| 512 | "each spike held or failed; a failed one is a change request" | the same words | same |
| 513 | "every green point is green: its integration test passes on main (tool)" | "every green point is green: its integration test passes on main" | different |
| 514 | "every test passes on main (tool)" | "every test passes on main" | different |
| 515 | "no block-list use outside its module; no code region that traces to nothing (tools, F38, F31)" | "what the design allows in one part only is used in no other part; no code that traces to nothing" | different |
| 516 | "no open error or critical finding (tool); every note has a disposition (F61.g)" | "no open error or critical finding; every note has a disposition" | different |
| 517 | "every parked item and question is answered by the person, or carried to chapter 8 as a named gap" | "every parked item and question is answered by the person, or carried on as a named gap" | different |
| 518 | "the prose review read all prose outputs together; each break is a finding at its rule's severity (F32)" | "the prose review read all prose outputs together; each break is a finding at its rule's severity" | different |
| 519 | "no test or contract changed during the work except through a change request (tool: diff against the gate 6 tag)" | "no test or contract changed since gate 6 except through a change request" | different |

## Not looked at

- "SE pushes at every gate" (F4.b, w336): whether SE does so.
- The steps themselves, and what each has to hold: `prelim/canvas-steps.md` on `provisional/overview`.
- Whether the program behaves as its texts say, beyond what `prelim/round/2516-trial.md` on `provisional/2516-more` tried.

## Known gaps after the port

- **A send back on the issue of a gate leaves no sign in Git.** Until the new preparation is there, `se next` still says that the gate waits for your verdict, and the work behind it goes on as if you had said nothing. A "no" in the chat or in your own terminal has no such gap: SE writes it down, and the next step is the new preparation.
- **SE sees a listed fix as made when its place changed.** It does not see whether the change is the right one.
- **The report has a part on the change, or it is refused.** After a late change SE asks for one such part, not for one from each of the two reviewers.
