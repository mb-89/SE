# Two small projects through the ends of chapters 4 to 7, 28 December

The kitchen timer twice, on `provisional/night-base` 445bcebdb with `provisional/ends-rest` b33c14347:

- **A:** one element. 4.1, 5.2 and 5.4 are left out by their rule, and 6.3, 6.6 and 7.4 too.
- **B:** three elements, a spike as the first package, the outputs in the printed order, the requirements as tables.

Each output was short. A small tool asked what the end of each step lacks, as `se <step>` does. No gate was passed and no yes was given, so waiting, the commits of SE and the person's part are not tried. The code is real: its tests pass, and the acceptance tests of 6.8 were red before the build and green after it.

## What breaks, by weight

1. **A spike as the first package cannot end 7.2.** The plan wants spikes first, and a spike leaves no code. 7.2 then says "src/ says nothing", and its test command must pass where there is no test. An agent has to invent code to go on.
   Place: `holds/ch7.cue`, 7.2, the second hold (`src/`), and `NothingDue` in `work/state/files.go`.
   Repair: `none: true` for "Code"; the hold on `src/` asks for nothing while every package that is built says none there.
2. **"none" is refused in a list with marks.** `- Ratings: none` before `- Weight: 3` gives "says too little", though the step names none as an answer. So does `- Only it carries: none` in 5.5. The mark `- ` of the next line counts as a part of the value. It holds for each label that is not the last.
   Place: `label` in `work/state/holds.go`.
   Repair: cut the marks of the next line off the end of the value.
3. **An answer of IDs, or of one word, is "nothing".** Seen in the walk: 4.1 "Function DSM" (`- FN1: feeds FN2`), 6.1 "Where it runs" (`shell`), 6.5 "Per package" (`- W1: F1, F2, ...`), 6.7 and 7.3 "Green points" (`One, after W4.`). A trial with such answers also refused:
   - 4.4 "New RAID assumptions"; 5.1 "The optimal line"; 5.2 "Assumptions"; 5.3 "The declared winner"
   - 5.5 "Allocation" and "Interfaces"; 5.6 "Budgets"
   - 6.1 "Outside interfaces"; 6.4 "Enabler packages and spikes" and "Assumptions"; 6.5 "Across packages" and "In a story"; 6.7 "Each package", "Each green point" and "Hand-offs"

   Place: `holds/ch4.cue` to `ch7.cue`. Repair: `short: true` for these headings, as "The trace" of 5.6 and "Streams" of 6.7 have it.
   Left as it is, on purpose: "Checked by", "Walked by" and "Reader" refuse "a fresh agent" alone, and there more words are right.
4. **The person is asked before SE looks whether the output is whole.** At the first end of a step, without the flow, SE sends the person to say yes to an output that lacks parts. After their yes the step is refused, and their word is lost. The code means to prevent this, but it reads a list that is filled only for steps that ended once.
   Place: `target.go` in `app`, the line `if len(st.Missing[s.ID]) == 0`. Repair: ask `wstate.Missing(s.Holds, x.Files)` there.
   Seen in the red test for the skipped step, not in this walk.
5. **A false warning: "ch6/work-plan/ names W2, W3, W4, and ch6/work-packages/ has W1".** The packages have files of their own, and SE takes the list "- W1: the spike" of the page beside them for all there is. The trace also shows W1 and A2 of that page as things that serve no requirement.
   Place: `Strange` in `work/state/holds.go`. Repair: for a name with `files: true` take the names of the files (`fileNames`). The trace was not looked into.
6. **Each item in the printed form gets a warning for a long sentence** (chk-009): SE reads "Line: ... How it works: ..." as one sentence, as no label ends with a full stop. 7 such warnings in A, 12 in B; some are for other long sentences. A table gets none.
   Place: the prose check. Repair: a line that begins with a label of the hold begins a sentence.

## What went well

- The three steps left out in A end at once, and SE names what the person was not asked.
- The printed order goes through: 4.1, 4.4, 5.2, 5.5 and 6.3 name their items before they define them, and none is refused for it.
- Requirements as tables end 3.2 and 3.3, and `se check --all` gives no error on them.
- Packages one after the other: SE names the next one each time, and 7.3 takes a real commit.
- `se check --all` ends with 0 in both, with warnings only.

## Not looked at

The ends of chapter 3 but for 3.2 to 3.4, the report of each gate, the prose review, and all that needs the person. The outputs are written by one who knows the checks, so a newcomer meets more.

The outputs come from `walk-ends/gen.py` and `ch7.py`, the trial of short answers from `probe.py`; `walkends.go.txt` is the tool.
