# The corrected texts of the sweep of 27 December 2026

**Provisional.** One file for each issue of SE that waits for the person: the whole text, ready to be handed in. No issue was changed.
`node .flow/flow.html check` passes on each text. The answers of the person come from `prelim/decisions-2026-12-24.md`, which sums them up
and is no quote of their words. "The word of 27 December" is what the dispatcher passed on.

| Number | What changed | Left for the person | Where I disagree with the sweep, and what the integrator should know |
| --- | --- | --- | --- |
| 2985 | Your yes in the chat counts at a gate too, and what becomes of #2987 stands at the top. | nothing but the yes | q1 speaks of designs and results and names no gate. The text says that the agent read the gate in (CH15). |
| 2559 | The line on #2558 is right again, and q30 is named. | nothing but the yes | none |
| 2560 | Only q30 is named. | nothing but the yes | none. It needs `blocked_by` 2558, 2559, 2760 on GitHub. |
| 2903 | It says only what is left to build, and q12 closes the question of the history. | nothing but the yes | The sweep closes OP1 and OP2 as if they were answered. The person did not answer them by name: the text shows both as choices of the agent (CH1, CH2). OP5 needs a new issue: one clean-up of the history for the old retro and the old test program. |
| 3029 | It names today's commit of se-flow, 8fb539b, with the hash of the built file, what is noticed, and how it stands to #3035. | nothing but the yes | I disagree with "do only #3035": #3035 has no design. Found: SE's test of story 3.3 fails with 8fb539b, and passes with d1ec827 and with the copy of today. The cause is the test's stand-in for GitHub, which does not know `.flow/`. Found: the command `changed` of the new tool goes against q18 (see 2528). |
| 2768 | The editor is the third reader of the templates; #2765 blocks no more; the trial build is named. | nothing but the yes | none. `blocked_by` #2765 goes on GitHub. Step 5, the repository se-templates, is not built. |
| 2643 | The form stands in its new place, waits for #2768, has the mark for a waiting requirement, and OP1 is closed. | whether these are the right fields | none. The text needs `blocked_by` #2768 on GitHub. Best read together with the forms. |
| 2717 | The rule is one of its own, so #2644 blocks no more; the names of the rules are those of today. | OP1: does a release need a document of its own? Proposal: no | none. `blocked_by` #2644 goes on GitHub. |
| 3030 | q4, q5, q21, q45 and t2 are in; no proof rests on GitHub's check; the commit is 8430be4f, which holds the two repairs for Windows. | OP2: what the guard does with a line that it cannot read in time | q21 is not built in this commit: an agent's release is refused there. The text says so. q45 is built on `provisional/answers-24` (1499854f, 9b259284) and has no issue: OP3 asks for one. No Windows has run the two repairs. |
| 2644 | The names of the rules are those of today; the fields stand at the top; the trial build is named. | whether these are the right fields | The trial branch has no `docs/raid.md` any more, for it holds #2636 too: the build takes the commit 7dd8acc29 and not the branch. While one types, `docs/raid.md` shows no error (q14): the text says so. |
| 2528 | A blessed design stays blessed after a changed requirement (q11, q18); the half in se-flow is named as done. | OP1: do the issues that wait for a sent-back result go back too? Proposal: no | The main branch of se-flow does the opposite of q18 today (rule R5.ae, the move `align`). That needs a small change there: this issue names it. |
