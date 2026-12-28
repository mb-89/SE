# What #2985 needs once #2516 has its new text

Only on this branch. `prelim/round/2985.md` is the text as it stands on the issue. The six issues of the gates are one now, #2516 (`prelim/round/2516.md`). It goes in first, and a chapter passes there only by a press on its issue or, where no issue can carry the yes, by a y in a terminal of the person. #2985 brings the yes in the chat, for steps and for chapters, and SE finds the words itself in both. This list takes the place of the earlier one.

Bottom line: each change below was put into a copy of the text by a script. Each old line stands there once, and the new text has the right form.

## 1. Front matter

Old:

~~~~
blocked_by: ["#2515", "#2516", "#2517", "#2518", "#2519", "#2712"]
~~~~

New:

~~~~
blocked_by: ["#2516", "#2712"]
~~~~

## 2. Versions, new row

Behind the line that begins with `| v6 | 2026-12-27 | Design | agent | SE fi`, new:

~~~~
| v7 | 2026-12-27 | Design | agent | A chapter yes is checked too |
~~~~

## 3. Opening, third point

Old:

~~~~
- For a step, SE itself finds your typed answer. A risk: the agent judges if it means yes.
~~~~

New:

~~~~
- For a step or a whole chapter, SE finds the yes you typed. If not, say it again; a chapter also has its issue. A risk: the agent judges if you mean yes.
~~~~

## 4. Opening, "What you decide"

This goes, with nothing in its place:

~~~~
I read your chat yes as valid for chapters too; the agent writes that down.
~~~~

## 5. A step with the person, "A row holds the words ..."

Old:

~~~~
The gate needs a yes of its own (#2516). You give it in the cockpit, or in the chat: then the agent writes it on the issue of the gate, with your words (q1, CH15).
~~~~

New:

~~~~
The gate needs a yes of its own (#2516): a press on its issue, a yes in the chat that SE finds itself, or, where no issue can carry the yes, a y in your own terminal (the next part, CH15). What an agent writes down as your yes passes no gate.
~~~~

## 6. New part before "A step with a bless"

Old:

~~~~
### A step with a bless
~~~~

New:

~~~~
### A yes in the chat to a chapter

With #2516 a gate passes only by a press on its issue, or, where no issue can carry the yes, by a y in a terminal of the person. This issue adds the chat, by the same check as for a step.

1. `se gate-1` ends the report of the reviewer. It asks for no words of the person. When the gate is ready for them, the answer also gives the question of SE. Its mark stands for the report and its inputs.
2. The agent shows the text of the issue in the chat, and ends its message with that question.
3. The person types their answer. The agent runs `se gate-1 --yes "<their whole message>"`, which only names the message. SE looks for it itself (`step/word`), with each rule of a step. No match, and the gate stays open.
4. `BlessStep` writes the yes as a commit: `SE-Blessed: session:<id> <time>`, `SE-Blessed-By: words`, the step and its evidence, and the words, masked. `judge` takes `person` and `words`, and nothing else. No agent can write these lines by hand: a guard refuses them (#2516).
5. Where the gate has an issue, the agent pushes that commit, which changes no file, and enters the yes there, by `session`, with the words in quotation marks and the number of the issue: the flow tool asks for both (`heard`). A second hand-in is not possible, for a gate that waits takes none. The flow tool merges a yes of a session to a step only when the branch holds the line `SE-Blessed-By: words` for this step and this output, and it writes `words` into the message of the merge, not `session`. That is a change of se-flow (OP9). Without an issue, the commit goes in with the next work.

It holds in each project, with GitHub and without. Where SE did not hear the session, the gate stays open, and the work goes on: the person presses yes on the issue, or says it again in a new session. Without an issue their terminal counts too.

The same check carries a kickoff and the five steps with a real choice, where they come as an issue: for those too a yes of a session alone is not enough.

### A step with a bless
~~~~

## 7. A step with a bless, "Until #2516 is in"

Old:

~~~~
In the build ahead of the yes these steps and all gates end with the person's words in the chat, also where the flow tool is.
~~~~

New:

~~~~
In the build ahead of the yes these steps and all gates end with the person's words in the chat, also where the flow tool is. For a gate that changes: its report ends without words, and only the yes to it needs them.
~~~~

## 8. What to take, 1

Old:

~~~~
First the six issues of `blocked_by` go in, as the list of the way into main says. `handin.go` comes with #2516, and `3d8c72ba0` stands on the last commit of #2712, which stands on the other five.
~~~~

New:

~~~~
First #2516 goes in, with the work of #2515, #2517, #2518, #2519 and #2816, and then #2712. `handin.go` comes with #2516, and `3d8c72ba0` stands on the last commit of #2712.
~~~~

## 9. What I did not run

Old:

~~~~
A dry join without the six issues
~~~~

New:

~~~~
A dry join without the work of #2516 and #2712
~~~~

## 10. Still to build, new 7

Behind the line that begins with `6. **A trial.** One chapter 1 of a small t`, new:

~~~~
7. **The yes in the chat to a chapter,** as the part above says. `End` gives `EndYes` for a gate on `provisional/2985-now`: take that out for its report, and ask `step/word` in `se gate-1 --yes` instead.
~~~~

## 11. The designs that this touches, the gates

Old:

~~~~
- The gates: #2515, #2516, #2517, #2518, #2519 and #2816 have new texts of 24 December. They take the place of the folder `gate-as-issue` on `work/gate-issue`. #2712 has one too.
~~~~

New:

~~~~
- The gates: #2516 holds the work of #2515, #2517, #2518, #2519 and #2816, and its yes closes them. It goes in first, with the yes on the issue or, where no issue can carry it, in the terminal of the person. It takes the place of the folder `gate-as-issue` on `work/gate-issue`. #2712 is apart.
~~~~

## 12. Tests, to write here

Behind the line that begins with `- 5.2 does not begin before the bless of 5`, new:

~~~~
- F61.d: `TestAYesInTheChatPassesAGate`. The report ends with no words. A message that the person typed after the question passes the gate, and Git holds it. An old message, one to another text, one that was tapped, one that only the agent names, and a session that SE did not hear each leave it open.
- F61.d: `TestAYesOfAnAgentPassesNothing` of #2516 stays green: a record by `session` alone passes nothing.
- In se-flow: a yes of a session to a step is merged only with SE's line on the branch, and a squash keeps that line.
~~~~

## 13. Limits

Old:

~~~~
- An agent that uses the GitHub sign-in of the person could press Bless. This holds for each issue of the flow today (#2516).
~~~~

New:

~~~~
- An agent that uses the GitHub sign-in of the person could press Bless. This holds for each issue of the flow today (#2516). SE's look for the words closes the hole of a yes that an agent writes down, and not this one.
~~~~

## 14. For the builder, CH15

Old:

~~~~
- CH15: Your yes in the chat counts for a gate too. The agent writes it on the issue of the gate, with your words. Instead of: Only a press on Bless in the cockpit. Why: Your answer q1: a yes in the chat counts for designs and results. It does not name gates. I read them in, for a gate is "one small issue" (q16). If a gate shall be the exception, say so with your yes.
~~~~

New:

~~~~
- CH15: Your yes in the chat counts for a gate too, once SE found it itself. Instead of: a yes that the agent writes on the issue of the gate, as this text said before; or only a press on Bless. Why: your answer q1 says that a yes in the chat counts for designs and results. It does not name gates, and an agent read them in, for a gate is "one small issue" (q16). That the agent only writes it down is not enough here: the dispatcher ordered on 27 December, as the integrator passed it on, that no agent may invent your yes to a chapter.
~~~~

## 15. For the builder, an example

Old:

~~~~
and you say yes to it once: in the cockpit or in the chat.
~~~~

New:

~~~~
and you say yes to it once: on that issue, or in the chat, where SE finds your words.
~~~~

## 16. For the builder, the last point

Old:

~~~~
- The yes to a whole chapter in the chat (CH15) is another matter: there an agent writes your words on the issue of the gate, and SE does not look for them.
~~~~

New:

~~~~
- The yes to a whole chapter in the chat (CH15) goes the same way as the yes to a step: SE finds the words, and the agent only names the message. #2516 has no yes in the chat until this issue is in, and its opening says so.
~~~~

## 17. Open points, OP1

Old:

~~~~
From then on the full process needs the flow tool.
~~~~

New:

~~~~
From then on the full process needs the flow tool. The question does not go before the yes in the chat to a chapter is in: until then it is the only way to pass a gate with no issue.
~~~~

## 18. Open points, two new rows

Behind the line that begins with `| OP7 | A late idea is a file in Git, and `, new:

~~~~
| OP8 | An agent can take a gate out of the process (OP4 of #2516) | Criticality: medium. SE refuses a gate that asks for no verdict. But an agent can turn a gate into a plain step, or take it out. | mechanism | `se/internal/vc/gatepush.go` must refuse such a push: it is outside `where` | Only a yes to an issue may take a gate away. SE warns on the branch, and refuses the push to the default branch. |  |
| OP9 | The flow tool has to merge a chapter by a yes in the chat that SE found | Criticality: medium. With the change that #2516 needs (`provisional/whose-yes`, `6c3b6e9`), it merges a step only by a press, and it knows two words, `person` and `session`. So a yes in the chat would pass the gate on its branch, and the issue would still ask. A merge that said `session` behind the commit with `words` would open the gate again, for the newest line counts. | mechanism | `src/merge.js`, `src/release-note.js`, `src/node/covered.js`, `src/node/runner/merge.js` and `src/commands/close.js` of se-flow must change: they are outside `where` | That change holds nothing for `words` yet. Five things are needed beyond it. 1. `notPressed`, behind `notOwn`, refuses each yes of a session to a step. It gets one exception: the newest checkpoint of that step on the branch has `SE-Blessed-By: words`, for the same `SE-Output` as at the commit of the hand-in. Its other rules stay: nothing after this yes but a yes of the tool that names it, no hand-in after it, no comment changed since, the whole text as it was. 2. `checkpoints` reads the line `SE-Blessed-By`, which it does not today. A line `person` on the branch is never taken over. 3. `trailers` then writes `SE-Blessed-By: words`; today it writes what `giver` says, so `session`. A squash drops the commit, so the message is the only place that keeps the word. 4. The commit with the words comes after the hand-in. Today the merge asks for a new press for each such commit, and `trailers` reads the evidence at the commit of the hand-in, where the words are not yet. A hand-in or GitHub's bot alone can name another commit (`saysHead`). So the merge takes later commits that change no file and hold only this yes, and reads the word at the last of them. 5. `yesOf` and `close` get the checkpoints handed in, for neither reads them today: `close` has no Git, so it asks GitHub or refuses. In a group each issue is judged by its own checkpoints. |  |
~~~~

## 19. D1, the options

Old:

~~~~
the options `--decided` and `--yes` of `se <step>`;
~~~~

New:

~~~~
the options `--decided` and `--yes` of `se <step>`, and `--yes` alone of `se gate-<n>`; the line `SE-Blessed-By: words` in a commit;
~~~~

## 20. What to take, new 6

Behind the line that begins with `5. Generate the lists that follow the settings`, new:

~~~~
6. From `60c38334` only the bullet in `se/internal/agent/agents/se.md` and the changed answer in `se/internal/app/target.go`: from chapter 5 on the agent fills in the form of a step itself, and asks only what the project does not answer (q29, sent here by #2521). What a form lacks becomes a note, `se note "form <name>: <what it lacks>"`. That such a note waits for the retro comes with #2516.
~~~~
