# The owner's decisions of 24 December 2026

The owner answered 65 questions on a page outside the cockpit. That page goes. This file keeps each answer, so that an issue, a requirement
or a text can name it. The IDs are those of the page (there was no q2 and no q42). The words are a summary, not a quote.

A decision here blesses no single issue. Each result still goes through its own issue (t1).

## The large ones

| ID | Decision |
| --- | --- |
| t1 | The trial branch does not become main in one piece. The owner blesses issue by issue, and agents bring over what has a yes. |
| t2 | Yes: safer push and release goes live. |
| t3 | Yes: the next version of the cockpit goes live. |
| t4 | Yes: the look "Signal", for the cockpit first, documents after it. |
| r1 | Yes: new versions of SE and the cockpit go live like every other result, by an issue with one yes. |
| r2 | No limit of 100 words for a message. The general voice rules are enforced by a module that gives errors and warnings as the others do. They go back to the agent and block nothing; that is a setting. |
| r3 | Yes: "done", "green" and "live" only after a look. |
| r4 | Yes: a full test run takes at most 15 minutes. Other runs choose tests by impact, so find out why they are slow. |
| r5 | No: no agent plays a day before each cockpit. Such agents run only at an overhaul, perhaps at a release. |
| r6 | Yes, each issue tells its story first, in four lines. But the owner wants to discuss it in detail before it is built. |

## What the trials found

| ID | Decision |
| --- | --- |
| s1 | Yes: one sentinel for warnings and blocks. |
| s2 | No: the ten features do not go out. |
| s3 | Yes: the faster check on GitHub stays. |
| s4 | Yes: no "all good" without a look. |
| s5 | Yes: Git itself checks what an agent commits. |
| s6 | Yes: the changes for a slow laptop stay. |
| s7 | Yes: agents play the owner's day. When they run: see r5. |
| s8 | Yes: count the functions that are not pure, and keep answers only where it is measured to help. |
| s9 | Yes: drop this way to split SE smaller. A change stays local to its module. Each overhaul looks at the connections with many elements, and reduces them. |

## A yes, and what it covers

| ID | Decision |
| --- | --- |
| q1 | A yes in the chat counts for designs and results. The agent writes it on the issue. |
| q3 | The owner does not confirm each check of a dependent place. They see only what does not fit. |
| q11 | SE does not ask about old designs after a changed requirement: the design follows it. An unwanted consequence is shown. |
| q18 | A changed requirement does not bring a blessed issue back. The agent decides and leaves a note. |
| q19 | A yes to a result still counts after an agent solved a merge conflict in it. |
| q20 | A result with a change that the yes did not cover goes in without a second yes. |
| q21 | A yes in the chat is enough to release a version. |
| q22 | Bless works on a folded row of the list. |
| q23 | Issues that are loaded can be blessed without a network. |
| q43 | The about 750 small choices that agents made before the bless count as blessed. |
| q46 | A second agent reads each new design before the owner does. |

## Push, Git and GitHub

| ID | Decision |
| --- | --- |
| q4 | SE switches its check of a push on by itself, in each project that it leads. |
| q5 | An error stops the owner's own push too. |
| q10 | An error stops a push. |
| q12 | The old test program of 6 MB and the old retro go out of the history, at a quiet time. |
| q26 | A text that looks private is stopped before it goes to GitHub. Use the privacy check that exists. |
| q27 | A merge that loses a requirement or a test does not stop the push, if the trace is right after the merge. |
| q34 | Both: GitHub deletes a branch after its merge, and SE cleans up. |
| q38 | SE's own code that wrote issues on GitHub stays out. |
| q44 | Agents may delete every branch. |
| q45 | It is not enough that SE tells of a changed settings file. A safer way to put it back is built. |
| q47 | The trial work of obs-html goes to its main as one commit. Test recordings are no source and are not kept, in any project. |
| q48 | The clean second branch of LN2.4 takes the place of the old one. |

## Process, retro and forms

| ID | Decision |
| --- | --- |
| q6 | A retro deletes the notes that it has read. |
| q7 | An agent may close a note when it writes down what became of it. |
| q13 | No file in the project says which steps are done. |
| q16 | One small issue is enough for the gate of a chapter, with the report of a reviewer in it. |
| q17 | In the first four chapters the agent stops after each step. |
| q24 | Where only one way is good, the retro's agent decides alone. |
| q28 | A requirement in the backlog stands in no review. The gate confirms that the backlog is as the owner wants it. |
| q29 | From chapter five on, the agent asks only what it cannot answer in a form. What a form lacks is a note for the retro. |
| q30 | A form as a file is not good enough. The web server comes back, with its use case and its place in the model. When something is deleted, SE says what is lost. |
| q36 | Yes in general to the changed stories. The new line about a tool of one's own says too little: the SE developer agent explains how to add modules and tools. |
| q37 | A saved requirement or risk that does not fit its form is an error, and the editor shows it. |
| q39 | The requirements say that the flow tool hands out the work, without too much detail. That it also runs alone is a detail of the build. |
| q40 | Tests that start a paid agent run only when somebody switches them on. |
| q41 | Paid agents test SE at an overhaul, without a question. A plain retro starts none. |

## What the owner notices

| ID | Decision |
| --- | --- |
| q8 | SE draws its documentation pages with obs. |
| q9 | SE writes none of its rules into other projects. The agent keeps to them there, unless the project has others. |
| q14 | Findings show in the editor while one types, not only at a save. |
| q15 | SE builds a part that somebody tries out from a folder of their own. |
| q25 | An agent that does by hand what SE has a command for gets a warning, and is not stopped. |
| q31 | The agent gives the point first, and explains more when asked. |
| q32 | A remark for the notes is only noted. In general the agent finishes what it does, unless the owner says otherwise. |
| q33 | The old list of ideas is saved before the old board goes. |
| q35 | None of the five parts of the flow page goes for now: the end day, the documents page, the time estimates, dictation, swiping. Ask about each one alone. What serves nothing in the trace needs a requirement. |
