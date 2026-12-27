# What #2985 needs once #2516 has its new text

Only on this branch. `prelim/round/2985.md` is the text as it stands on the issue. The six issues of the gates are one now, #2516 (`prelim/round/2516.md`), so these places of #2985 follow. Its opening stays as it is.

- **`blocked_by`:** `["#2516", "#2712"]`
- **"What to take", 1, first sentence:** "First #2516 goes in, with the work of #2515, #2517, #2518, #2519 and #2816, and then #2712. `handin.go` comes with #2516."
- **"The designs that this touches", the line on the gates:** "The gates: #2516 holds the work of #2515, #2517, #2518, #2519 and #2816, and its yes closes them. #2712 is apart."
- **"A step with the person", the last two sentences of "A row holds the words ..." ("The gate needs a yes of its own ... CH15)."):** "The gate needs a yes of its own (#2516). Its report ends without the person: `se gate-1` asks for no words. Only the yes to the gate needs theirs. Where an issue carries it, they press Bless, or the agent writes their words there (q1, CH15). Where no issue carries it, SE finds the words itself with `step/word`, as for a step. The word of the agent counts only where SE cannot look, and the line then says so."
- **"Still to build", new 7:** "**A gate's report ends without words.** The build ahead of the yes ends a gate with the person's words (`End` gives `EndYes` for it). Take that out for the report. `se gate-1 --yes`, which #2516 brings, asks `step/word` first."
- **"For the builder", the last point ("The yes to a whole chapter in the chat (CH15) is another matter ..."):** "The yes to a whole chapter (CH15): on an issue the agent writes the words. Where no issue carries it, SE looks for them itself."
- **OP4 of #2516, as a new row OP8:** `| OP8 | An agent can take a gate out of the process (OP4 of #2516) | Criticality: medium. SE refuses a gate that asks for no verdict. But an agent can turn a gate into a plain step, or take it out. | mechanism | `se/internal/vc/gatepush.go` must refuse such a push: it is outside `where` | Only a yes to an issue may take a gate away. SE warns on the branch, and refuses the push to the default branch. |  |`
