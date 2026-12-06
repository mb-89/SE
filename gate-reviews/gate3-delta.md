# Delta review, rounds 1 to 6 (goldfish)

## A. Chapter 1: Lean output; Guardrails "lands"
**1 Form.** "lands" (1.5 Guardrails) and "landings" (story 7, UC9) are defined only in ch3 Terms; a ch1/ch2 reader meets them undefined. Lean output's SE line names the mechanism ("through guidance and review", "through traces"): how, not what (1.5).
**2 Verify.** Outputs present: met. Measure without numbers: met ("less is better"). Each risk in RAID: open. Trace and review costs for Lean output have no risk entry, and the 1.3 critics name "heavy workflows" as a known failure.
**3 Validate.** Assumption to log: code (and prose) can be traced to requirements cheaply enough. Lean output is not in the 1.1 goal system; fine as a VP, but its "no trade-off" claim against Speed is unstated.
**5 Red team.** The prose half of the measure ("prose that no requirement needs") has no way to be counted; prose is not traced to requirements. Kill criterion: drop the trace part if tracing costs more time than the overbuild it removes (Speed measure).
**6 Steelman.** Lean output is not a VP of its own: it is guidance (be brief) plus a guardrail (output shape) on output; a fifth VP repeats Guidance and Guardrails (one point of truth) and invites the rule bloat 1.3 warns about.
**Verdict: pass with open points.** The VP has a need, an offer and a measure without numbers; open: the risk entry, the undefined "lands", and how-wording.

## B. Chapter 2: stories 6 to 8, story 2, UC1, UC6 to UC10
**1 Form.** delta.md says story 2 "row 4"; the lean text sits in data row 3 ("Answer its questions"). UC7 has no Variations line (use case shape). "20" and "every third" sit in story 7, UC9 and F23 (one point of truth); only F23 marks 20 as a guess. "Gate 2: passed" now sits above ungated UC8 to UC10 and stories 6 to 8.
**2 Verify.** Context (2.2) is not updated: stories 6 to 8 add Obsidian, other agents and frameworks, and harness deregistration; "Version control" and "Agent" still say stories 1 to 4.
**4 Goals and traces.**
- Lean output: story 2, row 3. Tools: story 7, row 3 (builds the tool, runs the step through it). Guidance: story 3, row 4. Speed: cross-cutting; story 7 says "faster" only in its Want.
- Guardrails: lenient while working (story 2, row 3), strict at release (story 5, rows 1 to 3), switch-off (story 3, row 5). The changed part, "QA where work lands", has no story step: no row shows a landing being checked or refused.
- UC1's new variation (silent update, named version) has no story step: story 1, row 3 only "skips what is installed".
- UC7 dropped "one artifact", but story 5, row 1 still offers "or one artifact of it", and its Want says "a finished artifact". These contradict.
- UC8 → story 6, UC9 → story 7, UC10 → story 8: all Froms resolve. Story 2's lean step reaches no use case: UC2 and UC4 do not mention it.
**5 Red team.** UC10's failure ("SE's monitor reports it") needs SE in a use case defined as reading without SE. Story 6 "nothing of it is left behind" vs marker files, state and logs left in projects: what does uninstall leave? UC10 says "plain Markdown", story 8 says "Obsidian-compatible"; Obsidian wiki-links do not render as plain Markdown links. UC10 still carries "Guess: ... correct them".
**Verdict: pass with open points.** Stories and use cases trace by From; open: story 5 vs UC7, the UC1 and Guardrails-"lands" steps, context, UC10 failure.

## C. Chapter 3: changed requirements, matrix, and the gate card
**1 Form.** F43 "Before prose lands" is not an EARS condition; F42 nests a second condition ("when a requirement is removed"). F11 and F20 carry time budgets but are Kind Functional, not Performance: time behaviour. Q2 absorbed Q3 and Q20 but keeps phase 4 only; its "what next" and landing items apply in 5a.
**2 Verify (card).**
- Every step has outputs: met.
- UC paths: not met. UC9 failure (missing log) has no requirement (Q8 From omits UC9). UC10 failure (broken link) has no link-check requirement. UC10 variation "another framework" has none. UC6's new failure is only implied by F8 item 3, whose From omits UC6.
- VPs and goals: met. Guidance F8; Guardrails F11, F12, F13, F16, F17, F30; Tools F24, F25, C5; Lean output F42, F43; Speed Q1, Q2; goals F8, Q1. The prose half of the Lean output measure has no requirement.
- Template and record: mostly met; see round 1, and C4 From F8, F21 From Q2, Q14, and F32 From C5 name requirements, not a use case, VP or RAID entry.
- Matrix: not met. UC10 × 8 is marked with no requirement (IF3 is 5a; Q21 From omits UC10). F42 is phase 5a and 6 From UC4, but UC4 × 6 is unmarked.
- Assumptions in RAID: met for the listed ones; the trace-cost assumption from A is not logged.
**4 Froms.** All resolve; no absorbed ID is referenced anywhere. C4 → F8 is weak after the merge: F8 no longer speaks of fresh workers or old context.
**5 Red team.**
- F42 + F17: every untraced piece of code (tests, glue, build) is a warning, and a warning blocks the release tag. "Piece of code" has no granularity.
- F11 + F30: a critical finding ("SE itself failed") blocks all landings, so SE's own fault stops the person's work, against "lenient while working".
- F3 allows a move to an older version, but Q9 and F19 only cover updates; projects already migrated forward are not handled.
- F3 upgrades shared dependencies "older than SE requires" as a side effect of the install line; this touches Q21 (nothing outside SE's installation) and may break other programs.
- F43 puts a review in every landing with no severity, against Q2's 5-minute landing.
- F8 lacks the "SE project" scope of F11 and F34: in a foreign project, item 6 still reports template gaps, against story 4 (guardrails do not fire).
- Kill criterion: F42 goes if tracing costs more agent time than the overbuild it finds.
**6 Steelman.** Drop F42's traces: F34's test tool already computes which tests reach which code. Code that no requirement-tracing test reaches is the untraced code, found mechanically with no new trace artifact (existing solutions first).
**Verdict: pass with open points.** The core holds; open: UC9 and UC10 failure requirements, UC10 × 8 and UC4 × 6 cells, Q2 phase, F42 with F17, F11 with F30, and the downgrade path.
