# The steps of SE against your canvas

For your review, 28 December. Two readers compared each step from 1.0 to 7.4 with the export of the canvas; the integrator checked a part of the lines again. Nothing was changed, and no test was run. SE is read at `659021cb3` of `provisional/all`. The gates have a list of their own.

**In one sentence:** the steps, their names, their numbers and their order are those of the canvas, and for chapters 4 to 7 SE shows the step models word for word; but what SE **checks** at the end of a step is much less than the canvas asks, and that short form was never put before you, as far as the record shows.

## What weighs most

93 differences, 27 of them high (two of those are the same one). In plain words:

1. **A new project starts with a small process of five steps**, with none of the seven chapters. The canvas: every task walks the full process, and you can override it. (1, 49)
2. **Steps can be left out that the canvas does not let go:** 1.4 prior art, 1.8 the hostile questions, 3.1 the matrix, 3.3 the qualities, 4.2 the criteria, and 5.3, where the canvas says "No skip". Any line "Skipped: ..." with a reason passes. (2 to 5, 55, 66)
3. **A requirement is much thinner than yours.** SE asks for the sentence, where it comes from and a check. Kind, phase, why, "adds", the parts a, b, c with a check each, and a check by looking or analysis are missing or only told. se-flow's trial wrote such requirements, and nobody noticed. (31 to 33, 41)
4. **The agent does not ask you inside a step.** The canvas has you decide or bless in 4.2, 4.4, 5.1, 5.5, 6.1, 6.7, 7.1 and 7.3. SE's text for agents says: work to the end without another question. (50)
5. **The kickoff only asks for goals.** The canvas: a fresh agent starts each chapter and reads the guidance for all of it first. (8)
6. **Chapters 4 and 5 lose their depth:** no coverage and no second searcher in 4.3; no matrix for each facet in 5.1; the winner is named in 5.1 and not in 5.3; elements without their black box; and a requirement is tied straight to an element, which the canvas forbids. (58, 63, 64, 68, 70)
7. **Chapter 6:** contracts between two elements in place of one for each type of message; packages and the plan with few of their fields; and SE wants red tests before chapter 7, where the canvas has the worker write them. (75, 77, 81, 82)
8. **Chapter 7 is walked once for all packages.** The canvas designs the next package as late as possible, with its tests, your bless, the merge and what goes on to later packages. SE asks for a proof of each requirement, which the canvas puts into chapter 8. (84, 85, 88, 89)
9. **Chapter 8 is not in SE at all.** You said so on #2503, and it is open there as OP7.

## Since when, by whom, and where

| Letter | What | Since | Decided by | Where |
| --- | --- | --- | --- | --- |
| H | what the output of a step must hold, and which step may be left out (`se/process/chapters/holds.cue`) | `ad3fe3fc1`, 21 December | an agent. No decision record and no blessed issue found | main |
| Z | the small process as the start of a new project | `ad3fe3fc1`, 21 December | the same commit; none found | main |
| K | the kickoff | `dd5a7537d`, 14 December (#2502, whose design has your yes); "Goals" as all that it holds since `ad3fe3fc1` | the step: blessed. What it holds: an agent | main |
| M | the step models of chapters 4 to 7 | 14 and 20 December (#2502; #2503) | blessed designs; #2503's result waits for you | main |
| S | the text for the agent (`se.md`) | on main at the latest since 22 December | none found | main |
| I | the note on contracts (`interfaces.md`) | `2d9743119`, 14 December (#2501) | accepted with its issue | main |
| R | the register of risks | on main at the latest since 22 December; the command since 9 December | none found | main |
| W | the form of a work item | 14 to 20 December (#2823, #2846) | not looked up | main |
| P | the prose review as a step | `739c170e1`, 22 December (CK4.2) | not looked up | main |
| G | how to do the steps of chapters 1 to 3 | `43eecaff6`, `df9696133`, `aa7f76ce7`, 28 December | an agent today, ordered by the integrator; shown as a provisional decision | only `provisional/all` |
| Q | a result for each quality requirement in 7.3 | 28 December | the integrator, from the trial walk; provisional | only `provisional/all` |
| N | asked nowhere in SE | | nobody | neither |

"None found" means: looked for in `ch5/i2/records.md`, in the commits, in the issues and in the decisions of 24 December. A word of yours in a chat would not show there. The copy of the history here goes back to 22 December; older dates come from GitHub.

On main the steps of chapters 1 to 3 have no "how" at all, so there the distance to the canvas is larger than the rows with G say.

## Differences that came by an order of the integrator today

- Six lines of the lists "Passes when" of chapters 6 and 7 no longer have your words: they named inner parts of SE, and another project could not answer them (`3e363af7a`; the table is in `prelim/passes-when/report.md`). By your rule that the canvas wins, your words come back, unless you say otherwise.
- 7.3 asks for a result of each quality (Q above).
- "Whoever changes a few words needs no reviewer" at a gate: taken back the same day, never built.
- `process.with-person` (#2985, not joined): a yes at the end of a chapter for all its steps, in place of a yes for each, which you had answered on 24 December.

## Chapters 1 to 3

Kind: **A** SE asks less or something else; **B** SE asks more; **C** only words. `work` is `board-export/work.md`, `method` is `board-export/method.md`; ch1 to ch3 are `se/process/chapters/1-4/`; holds is `se/process/chapters/holds.cue`.

| No. | Step | Kind | The canvas | SE | From | Weight |
|---|---|---|---|---|---|---|
| 1 | All | A | work:188 "By default, a task is walked through the full process; the person can override that"; work:253 "Until then, every task walks the full process" | se/internal/process/steps.go:28 "Any other project starts small"; small.cue:2 "the process of a new project". The small process has 5 steps and none of 1.0 to 3.4. SE proposes the full one only once the project has grown (se/internal/state/status.go:222) | Z | high |
| 2 | 1.4 | A | No skip. method:59 "starts from a live scan of what exists"; work:268 "every step above has its outputs" | ch1:172 "Skip it only for a throwaway tool" (marked); holds:22 `skip: true` | G H | high |
| 3 | 1.8 | A | No skip. Chapter goal work:137 "the pitch survives a hostile FAQ" | ch1:329 "Skip it when only the person uses the result" (marked); holds:39 | G H | high |
| 4 | 3.1 | A | No skip. work:432 "with an applicability matrix first"; work:518 "each marked matrix cell has a requirement" | ch3:60 "Skip it for a small tool with one use case" (marked); holds:62 | G H Z | high |
| 5 | 3.3 | A | No skip. work:440 "Each lifecycle phase and quality is checked for gaps" | ch3:150 "Skip it when no quality matters beyond "it works"" (marked); holds:72 | G H | high |
| 6 | 3.4 | A | No skip. work:519 "each assumption is in the RAID register" | ch3:194 "Skip it when nothing is taken as true unchecked" (marked); holds:77 | G H | low: nothing is lost if the reason is true |
| 7 | These five | A | As above | The program takes any line "Skipped: ..." with words after it. It does not check the condition (holds.go, the `h.Skip && ... "Skipped"` test; step.cue:47) | H | middle |
| 8 | 1.0, 2.0, 3.0 | A | method:86 "A fresh agent starts each chapter. It reads the guidance for the whole chapter first, then works, from what earlier chapters wrote down"; method:262 Cynefin "Use: every kickoff" | kickoff.cue:4-13 has no `model`, and pins.cue has no note for these steps. The agent gets only "Goals: what this chapter must reach" | K | high |
| 9 | 1.0, 2.0, 3.0 | A | The canvas gives each chapter its goals: work:133-137, work:325-329, work:436-440 | kickoff.cue:11 asks for goals but does not give those of the canvas. Only the Passes-when lists are carried over. A few goals stand as "why" lines (ch1:92, ch1:326, ch3:57) | G K | middle; see Unclear 1 |
| 10 | 1.1 | A | work:147-150 "The bet", "Kill criterion" | Told (ch1:36, ch1:42), not checked: holds:9 has only "Vision" and "Goals" | G H | middle |
| 11 | 1.1 to 1.9 | A | Card work:230 "Business case. Internal and strategic. Not a product" | No step of ch1 asks for a business case | N | middle |
| 12 | 1.1 and all | A | F8.c, work:381 "ask the person for information it lacks ... instead of assuming it" | ch1:37 "Ask the person wherever you would guess" agrees. But se/internal/agent/agents/se.md:35 says "After the answer, work to the end without another question" (two exceptions), after one round of questions. se.md:96 again says ask, so SE contradicts itself | G S | middle |
| 13 | 1.2 | A | work:134 "The problem is named, with evidence"; method:222 RCA "Use: 1.2" | Problem, evidence and root cause are told (ch1:73-79). holds:13 checks only "Today" | G H | middle |
| 14 | 1.2 | B | The card "Today, without SE" (work:159) names no cost | ch1:69 "What it costs: time, errors, money"; holds:13. Not marked. method:225 (costs, harm) is near it | G H | low |
| 15 | 1.5 | A | work:186-189: each value has Need, "SE:" (the answer) and Measure | "need, answer and measure" is told (ch1:192). Output and check have only Need and Measure (ch1:199, holds:26) | G H | middle |
| 16 | 1.5 | C | Values have names: "Efficiency", "Lean output" (work:203-208, used in "From") | IDs V1, V2 (ch1:199) | G | low |
| 17 | 1.6 | B | method:56 "Each fact lives in one place"; work:240 "R1 and R2 in the RAID register" | Each risk is written twice: K1, K2 with Sign and Answer in ch1/top-risks, and an entry in the register (ch1:238-239). The register gives its own ID R... (se/internal/learn/raid.go:42). holds:30 checks only the K items, not the register | G H R | middle, against the canvas |
| 18 | 1.6 | A | method:257 "RPN = O × S × D. Act on the highest, then rate again" | ch1:232 rates and acts, with no second rating | G | low |
| 19 | 1.6, 3.4 | A | method:113 register for "risks, assumptions, issues, dependencies, decisions and debts" | raid.go:22 knows only risk, assumption, issue, dependency. The prefix of a dependency is "D" (raid.go:42). On the canvas it is DEP, and D is a debt (work:643, work:696) | R | middle |
| 20 | 1.7 | A | Card work:250 "Later, and must slot in" | Told (ch1:273), but not in the outputs (ch1:277-278) and not checked (holds:34) | G H | low |
| 21 | 1.7 | A | work:238 Scope covers the whole of SE; what comes later stands apart | ch1:271 "what the first release has". Not marked | G | low |
| 22 | 1.7 | B | work:242-245: two of three non-goals have no reason | ch1:278 "Non-goals, each with its reason". Not marked | G | low |
| 23 | 1.8 | C | "Press release", "Hostile FAQ" (work:247, work:258) | "Announcement", "Hard questions" (ch1:314-315) | G | low |
| 24 | 2.1 | A | method:95 "a mention does not count" | ch2:40 tells it rightly. The check (holds:48) needs only that the name V1 stands in the text | G H | middle |
| 25 | 2.1 | A | method:92: the want, each step "with what SE does in response", "Below: what it assumes" | Told (ch2:37-39). holds:47 checks only "S1: ..." with no parts | G H | low |
| 26 | 2.2 | A | work:331 "Context diagram" (boxes with arrows) | ch2:75 "Draw", but the outputs are two lists (ch2:82-83, holds:52), and ch2:91 says "Two short tables" (marked) | G H | low |
| 27 | 2.3 | A | work:370 "names its stories, and has a main path, variations and failures"; work:371 "names the assumptions it relies on" | Told (ch2:114-115). holds:56 checks only Main path and Failures. Variations, touched boxes and assumptions are not checked, and the output line ch2:119 leaves out the assumptions | G H | middle |
| 28 | 2.3 | A | work:369 "each story **step** is in a use case" | holds:57 checks each story, not each step. The step check is by hand (ch2:128) | G H | low |
| 29 | 3.1, 3.3 | A | method:133 "a quality names its sub-characteristic"; method:142-151 lists them to "check against the standard" | ch3:32 has only the nine main names. No step asks for a sub-characteristic | G | middle |
| 30 | 3.1 | A | work:475 settles what never applies, with the reason | In the outputs (ch3:44), not checked (holds:61) | G H | low |
| 31 | 3.2 | A | Requirement record method:132-140: ID, Statement, **Kind, Phase**, Verification, **Why**, From, **Adds**; work:517 "with its record fields" | Checked are only From and Check (holds:66). Why and Phase are told (ch3:86). "Adds" appears only as the "tag" sentence (ch3:89). Kind is not asked at all | G H | high |
| 32 | 3.2 | A | method:137 "test, analysis, inspection or demonstration; a pass value only where one must be met" | ch3:84 "its Check: the test that shows it"; ch3:85 "The input, and the output you expect"; the example is checked (holds:66). There is no place for an inspection or an analysis, such as C5 or Q13 | G H | high |
| 33 | 3.2 | A | method:180: general rule, "Facets a, b, c each refine it ... with their own verification", exceptions last | ch3:81 "One idea for each requirement"; no facets, no exceptions | G | high; see Unclear 4 |
| 34 | 3.2 | A | Kind "constraint" (method:135); C1 to C14 (work:423-430) | ch3 has no word about constraints | N | middle |
| 35 | 3.2 | A/C | Interface requirements are a kind of their own, IF1 to IF10 (work:413-422) | ch3:88 "It is an item F like the others: the program knows no other letter for it" (marked) | G | low |
| 36 | 3.2 | A | method:167 "solution-free ... "as defined in" its definition" | ch3:87 has what crosses, which way and the standard, but no pointer to a definition | G | low |
| 37 | 3.2 | A | method:176-181: middle part "provide \<whom\> with the ability to", active voice, "Terms live only in the glossary" | ch3:81-83 has none of the three | G | low |
| 38 | 3.2 | A | method:139 From: "use case, value proposition or RAID entry" | ch3:84 "the use case or value"; holds:66 "the use case it comes from" | G H | low |
| 39 | 3.2 | A | method:254 Prioritization (PICK, Wiegers) "Use: 3.2" | Not in 3.2 (ch3:102-106) | G | low |
| 40 | 3.2 | B | Not on the canvas for this step | ch3:94 "The gaps, sent back to chapter 2"; ch3:105 "one example for each requirement". Not marked | G | low |
| 41 | 3.3 | A | work:517 "each requirement follows the template, with its record fields"; the Q table (work:481) has Why, From, phase and Adds | ch3:126-132 asks for a scenario and a number. It asks for no template, Why, From or phase. holds:71 checks only "Check" | G H | high |
| 42 | 3.3 | A/B | A number only where needed: method:137, method:207 "A number with no such case is not a requirement"; Q3, Q5, Q7 and Q13 have none | ch3:128 "Give it a number and a unit"; holds:71 "one quality with a number". Not marked. (I did not see the program test for a digit) | G H | middle, against the canvas |
| 43 | 3.3 | A | method:196, work:521: a budget is in seconds on the reference machine and scales with the reference task | ch3:131 "how a person measures it on their own machine" (marked). No reference machine or task | G | middle |
| 44 | 3.3 | A | method:249 Planguage: minimum, target, outstanding, past | ch3:129 only "the least that is good enough" | G | low |
| 45 | 3.4 | A | work:505: this step puts A, DEP, I, R, DEC and D entries into the register | ch3:176 only assumptions | G | middle |
| 46 | 3.4 | B | method:56 "Each fact lives in one place" | Written twice: item A1 with "If wrong" in ch3/assumptions-into-raid, and the register (ch3:176-177). The same ID is used in both (ch3:172), so it is milder than in 1.6. The register entry itself is not checked (holds:76) | G H | middle |
| 47 | 3.4 | A | method:113: each entry says "where it comes from" | ch3:171 names only impact and probability (1.6 has it, ch1:234) | G | low |
| 48 | 3.4 | B | method:126 Experiment "Use: 5.2 Spikes" | ch3:173 "Name the cheapest try that could prove it wrong", already in 3.4. Not marked | G | low |

### Lines that SE marks as not from the board (kind B)
There are 32: 17 in ch1, 5 in ch2, 10 in ch3. The mark is a comment at the end of the line, `// not on the board`. **The agent does not see it:** se/internal/msg/way.go:7-12 passes on only the text of the lines. The unmarked lines above break the promise of the file headers (ch1:3-4 "A line that the board does not have says so").

- **Against the canvas:**
  - the five skips: ch1:172, ch1:329, ch3:60, ch3:150, ch3:194
  - ch3:85 (a Check always has input and output)
  - ch3:131 (own machine)
  - ch3:88 (only the letter F)
- **Fits the canvas or helps:**
  - ch1:37 (ask the person; F8.c)
  - ch1:152 (search for what breaks the gap claim)
  - ch1:196 (for whom)
  - ch1:231
  - ch1:233 (Sign and Answer; the canvas register itself writes "Tripwire")
  - ch1:274, ch1:311
  - ch1:349
  - ch2:42 (failures in stories; the canvas puts them in use cases, method:99)
  - ch2:78, ch2:128
  - ch3:169, ch3:170
- **Neutral:**
  - reasons only: ch1:93, 128, 252, 289, 290, 364; ch2:131; ch3:190
  - use of the program: ch1:235, ch3:172
  - form: ch2:91

## Chapters 4 to 7

The canvas marks chapters 6 and 7 as drafts; each row on them rests on that.

| No. | Step | Kind | The canvas | SE | From | Weight |
|---|---|---|---|---|---|---|
| 49 | all | A | work:253 "Until then, every task walks the full process"; also :188 | `se/internal/process/module.yaml:26` `*"small" \| "full"`. The small process (`small/small.cue`) has none of these steps, and is the default for a new project | Z | high |
| 50 | 4.2, 4.4, 5.1, 5.5, 6.1, 6.7, 7.1, 7.3 | A | The person acts inside the step: work:745 "the person decides"; :777 "The person blesses"; :821 "Choose (agent, then the person)"; :843 "agent with the person"; :909 "Bless (the person…)"; :931, :953 | se.md:35 "work to the end without another question. Do not ask the person to approve the text you wrote". No hold of these steps asks for the person's word. Exceptions stand at se.md:36-37 and :96 | S | high |
| 51 | 4.1 to 4.4, 5.2, 5.4, 6.2, 6.3, 6.6 | A | Each skip row names its condition, such as work:739 "when all of these hold" and :793 | holds `skip: true`: any "Skipped: <why>" line passes (`holds.go:41`). The condition is only shown. se.md:21 also says "Skip no step" | H S | middle |
| 52 | 4.1 to 5.6, 6.x | A | Enablers: "Method card: …" (work:737, 748, 758, 769, 791, 824), "SE decision skill" (:780) | SE ships step notes only for gates and for `interfaces` (6.3); the tags in ch4.cue reach no note. Models name files of SE's own repository (`ch5/i2/facets.py` ch5.cue:67, `ch6/i2/plan67.py` ch6.cue:313), which another project lacks | M | middle |
| 53 | 4.0, 5.0, 6.0, 7.0 | A | method:86 "A fresh agent starts each chapter. It reads the guidance for the whole chapter first"; :262 Cynefin "Use: every kickoff" | kickoff.cue:11 asks only for "Goals"; no model or note. se.md:44 "You may write the outputs of several steps in one go" | K S | middle |
| 54 | 4.1 | A | work:735 typed flows, function DSM, clusters, gaps, renames count | holds:81 only "Functions" (in and out) and "Stores". No types, clusters or gaps, though 4.3 and 4.4 work per cluster | H | middle |
| 55 | 4.2 | A | The table has no skip rule (work:741-749); :749 "fixed before any candidate exists" | holds:88 `skip: true`; ch4.cue has no skip row either | H | high |
| 56 | 4.2 | A | work:746 definition, source, requirement ids, ratings, order with reasons, groups left out; "up to 11" (:745) | holds:87 only "Weight" and "Judged by" | H | middle |
| 57 | 4.2 | C | "C" ids are constraints (work:35 "C5", :37 "C13") | holds:87 prefix "C" = "one criterion" | H | low |
| 58 | 4.3 | A | work:756 "Coverage: cluster × finder, with the count or the skip reason"; "Pruned options"; flow types and evidence; :755 "Miss check: a second searcher with a fresh context" | holds:92 one item per option with "Source" only | H | high |
| 59 | 4.3 | A | work:760 skip per cluster "with one obvious option"; it stays as a fixed block | holds:93: one line skips the whole step | H | middle |
| 60 | 4.4 | A | work:767 excluded pairs with reasons, seams, what it leans on, unused options; :766 "What exists today is one line" | holds:97 "Box" and "Candidates … with its doubts" | H | middle |
| 61 | 4.4 | A | work:771 no box, but "the options of that row are the candidates" | holds:98: the skip line stands for the whole output, so the candidates go too | H | middle |
| 62 | 4.4 | C | Rows are "the clusters of 4.1" (work:766) | holds:97 "each function with its options"; 4.3 also "for one function" (:92) | H | low |
| 63 | 5.1 | A | work:777 a fresh agent per module marks "every option of each facet"; "best of each facet"; then the line-level matrix. Outputs :778 | holds:101 "each candidate against what exists today, per criterion": the line-level matrix only. No facet matrices, optimal line, conflicts, or doubts for 5.2 | H | high |
| 64 | 5.1 / 5.3 | A | work:281 and :799 "Declare the winner, here and not before" (5.3); 5.1 "proposes" (:279) | 5.1 must state "Winner: which candidate wins" (holds:101); 5.3 has no winner, only "Combinations" (:111) | H | high |
| 65 | 5.2 | A | work:789 "claim, prediction, refutation, budget, result" | holds:106 "Prediction", "Result" (with what it changed). No refutation or budget | H | middle |
| 66 | 5.3 | A | work:804 "No skip" | holds:112 `skip: true`, against SE's own model (ch5.cue:175) | H | high |
| 67 | 5.4 | A | work:811 "Decision entries in the RAID register": also evidence, consequences, back-check, probability and impact, tripwire | holds:115-116 items "D" in `ch5/decision-records/` with "Why" and "Not" only | H | middle |
| 68 | 5.5 | A | work:822 black boxes, cases, interfaces, numbers, "each move and its driver"; DMM and element DSM | holds:121 "what it does and what it hides" and "Files" | H | high |
| 69 | 5.5 | B | The black box (work:821) names no files; they come in 6.4 (:876 "the files it owns") | holds:121 "Files: where its code is" | H | low |
| 70 | 5.6 | A | work:832 "No path jumps to an element; the tool refuses a direct link"; it goes through functions or design rules | holds:126 "each element with the requirements it carries": the direct link | H | high |
| 71 | 5.6 | A | work:833 budgets per element, RAID risks and issues, fitness test candidates; :832 "Walk (fresh agent)" | holds:126 "Walk" with a verdict; none of the rest | H | middle |
| 72 | 6.1 | A | work:570 "each story row"; :843 "row by row", where it runs, "each design change with its reason" | holds:131 "each story with the exact command or action"; no place, no changes. ch6.cue:12 (the gate list) does say row | H | low |
| 73 | 6.1, 6.5 | A | Suppliers "Chapter 2: the stories", "Chapter 3" (work:841, 885) | Inputs only 6.0, 5.5 (ch6.cue:26) and 6.0, 6.4, 6.3 (:203). Chapters 2 and 3 count only through the chain. 4.x does list 2.x and 3.x | M | low |
| 74 | 6.2 | A | work:854 "a fresh reader … not one session's memory"; :855 "The tools at exit 0" | holds:136 "what did not fit together, and what was changed" | H | middle |
| 75 | 6.3 | A | work:866 "One contract per message type"; owner, version, ports, wiring file, contract tests; :865 "no contract runs between two elements past the hub" | holds:142 "each call between two elements: its input, its output, its errors". `guidance/interfaces/interfaces.md` "one contract for each interface between two elements" | H I | high |
| 76 | 6.3 | C | Contracts are 6.3 | `interfaces.md:3` "How to write the interfaces of step 6.1", shown in 6.3 | I | low |
| 77 | 6.4 | A | work:876 one sentence, one output, files, contracts, tests, reviewer; trivial mark; prepared card; enabler packages and spikes | holds:148 "Element" and "Serves" only | H | high |
| 78 | 6.5 | A | work:888 also "The sentences that span unordered packages" | holds:154 "each package with the checks it must pass" | H | low |
| 79 | 6.5 | B | not asked | holds:153 the line "Test command" | H | low |
| 80 | 6.6 | A | work:897 only what "unordered packages serve and no story acceptance test covers"; :898 a second reader | holds:159 "each test that needs more than one package" | H | middle |
| 81 | 6.7 | A | work:909-910 streams, schedule, green points, the person's bless, projection | holds:164 "the packages in their order, with what each waits for" | H | high |
| 82 | 6.8 | B | work:887 "No package test is written here: a worker writes them in the design input"; :919 only "Every test written in this chapter" | holds:171-173: `tests/` must name every F requirement and be red now, before chapter 7 | H | high |
| 83 | 6.8 | A | work:921 "Every test red, each with its reason"; :920 a test that passes before the build tests nothing | SE runs one command; it is red if the whole run fails (checkpoint.go:211, 220). A test that already passes shows only in the written list (holds:169) | H | middle |
| 84 | 7.1 to 7.3 | A | work:527 "the next package's design input … as late as possible"; :538 "nothing is detailed further ahead than needed"; :529 findings move into later packages | One pass per chapter: 7.1 ends only when it names every W (holds:179; `holds.go:95-104`), then 7.2, then 7.3 | H | high |
| 85 | 7.1 | A | work:931 the change, "its tests (red)", its plan, open points with proposals, then the bless that "freezes the input" | holds:178 "how it will work inside, and the traps". No tests, plan or bless; 7.1 owns only `ch7/design-input/` (ch7.cue:28), `tests/` belongs to 6.8 | H | high |
| 86 | 7.1 | B | work:876, 908 "No estimate" | `templates/work-item/work-item.cue:30` `estimate_min!` is required in a design input. No step is bound to this template | W | low |
| 87 | 7.2 | A | work:942 "the result per goal with evidence, the deviations, the checks handed to later packages, the learnings" | holds:183 "its code and what changed against its design" | H | middle |
| 88 | 7.3 | A | work:953-954 bless, merge onto main, affected tests, findings handed forward, green points | holds:186-195 ask for none of these | H | high |
| 89 | 7.3 | B | work:532 "Not here: … the proof that SE meets its requirements (chapter 8)" | holds:188, 192: a result per F and Q requirement, "on the real program" | Q H | high |
| 90 | 7.4 | A | work:964 park the package; "the work goes on with the next ready package" | It stands after 7.2 and 7.3 (ch7.cue:146), but 7.2 ends only when all tests pass (holds:185). It is a report afterwards, not a way out | H | middle |
| 91 | 7.4 | A | work:965 questions, change requests, parked packages | holds:198 "what did not work, what was tried, and who decides" | H | low |
| 92 | prose review | A | work:391 one agent "reads all prose outputs together"; :561 same (draft) | gates.cue:77 reads only `["7.2", "7.3"]`: not 7.1 or 7.4 | P | middle |
| 93 | prose review | B | Not in the canvas's step list (work:527-531); no table | Own step "prose-7" before 7.5, with a model of SE's own (prose-review.cue:22-48) | P | low |

## Where the canvas can be read in two ways

These are yours to answer; until then SE follows the reading named in each line, where one is named.

### Chapters 1 to 3

1. **Chapter goals:** are work:133, work:325 and work:436 the goals of SE's own book, or of each project's chapter? method:86 says that the kickoff writes them down.
2. **Which card belongs to which step:** work:1 says that the export loses the lines. So "Goal system" can be 1.1 or 1.2 (SE: 1.1), and "Business case" 1.6 or 1.7.
3. **Parallel steps:** work:131 "steps side by side run in parallel". The export does not show which. SE runs all of them one after another.
4. **Facets or single:** method:180 wants facets a, b, c; method:237 wants each requirement "singular".
5. **Kickoff reading:** method:86 "reads the guidance for the whole chapter first"; F8.a (work:381) "only the guidance and tools that step needs".
6. **Rule fields:** method:156-162 (Guards against, Cost, Replaces, Review at) hold for "every rule: requirements ...", but the requirement record (method:132-140) and the canvas's own tables do not have them. SE's 3.2 does not ask for them; it has only "try to sharpen one that is there" (ch3:89).
7. **Template and the canvas's own text:** method:178 asks for "provide \<whom\> with the ability to"; the canvas's own requirements say "SE shall let a person" (F11).
8. **Prior art:** method:59 wants the scan before a solution is framed; the canvas puts the gap claim (1.3) before prior art (1.4). SE follows the numbers.
9. **Skips:** for chapters 1 to 3 the canvas says nothing about skipping, neither yes nor no. I read work:253 and "every step above has its outputs" as "no skip".
10. **Phases:** method:116 "phases 1 to 8"; work:434 splits 5a and 5b. SE lists nine names without numbers.

### Chapters 4 to 7

1. **Name of 5.3:** "Synergies" (work:281), "Selection" (:298), "Synergies (combination search, then the winner)" (:795), "Combination search" (:747). SE took the table's.
2. **Who blesses a design input:** "an agent for enablers, spikes and tools" (:931, draft), but F56.e "no agent blesses" (:401).
3. **Milestones:** green points are "the only milestones" (:576), but F58 has streams with sync points (:403).
4. **Customers and suppliers do not match:**
   - 4.2 and 4.3 name 5.3 as customer (:747, 757); 5.3 names neither as supplier (:797).
   - 4.4 names 5.5 (:768); 5.5 does not name it (:819).
   - 5.2, 5.4, 5.6 and 6.1 name chapter 7's design input (:790, 812, 834, 845); 7.1 names none (:929).
   - 5.6 gives fitness tests to chapter 6 (:834); no step there takes them.
   - 6.2 names 6.4 (:856); 6.4 does not name it (:874).
   - SE's inputs follow the supplier side.
5. **4.2 has no skip row:** "never" or forgotten? I read it as no permission.
6. **6.1 and 6.3:** "A change inside one element starts at 6.3" (:848), but 6.3 is skipped when no crossing flow, store or message type is added (:870).
7. **F32 "at the end of the implementation step"** (:391): 7.2 or all of chapter 7? And "all prose outputs": of which steps?
8. **The hub in 6.3** (:865): SE's own architecture, or a rule for every project? SE generalised it for the gate list (ch6.cue:14) but not in the step model. The 6.3 row weighs less if it is SE's own.

## What was not compared

- The gates and their preparation: the list of the writer, on its own branch.
- The 13 new forms for chapters 1 to 3: they came after the commit that was read. They ask questions of their own.
- The picture of the canvas itself. The export has no lines between the boxes, so which card belongs to which step was partly guessed.
- Whether SE refuses a step out of order.
