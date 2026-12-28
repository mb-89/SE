# The 27 issues that wait for the person

State of 28 December, 16:53 UTC. "The joined branch" is `provisional/all` at `7814ca9cc`.

## Counts

- **Overtaken: 5.** Two whole (#2503, #2712), three in part (#2985 for the most part, #2512, #2904).
- **Built ahead: 6.** #3041, #2618, #2903, #2610, #3029, #2627.
- **Still good: 16.** #2918, #2564, #3028, #2760, #2914, #2541, #2717, #2543, #2559, #2560, #2834, #2906, #2634, #2622, #2475, #2490.
- Of the 27, **only three ask a real question**: #2618, #2541, #2627. **Four want "Send back" and no yes**: #2918, #2760, #2914, #2904. **Seven need no tap**: #3041, #2475, #2490 and the overtaken #2503, #2712, #2985, #2512.

## In the order to answer them

| | Issue | What it asks of you, in one line | Answer and proposal | Waits for | State | Why |
|---|---|---|---|---|---|---|
| 1 | #2918 | May we drop a finished build that saves needless Windows tests on GitHub? You already ended those tests. | **Send back, "close"** (proposal), or "keep" and what. Not Bless: it would put the old build in. | nothing | Still good | Your word of 27 December made it useless; the text says so itself. The joined branch has GitHub running no tests of its own. |
| 2 | #2564 | May we close an old plan for a menu that links all pages of SE? | **Yes** closes it. | nothing | Still good | Nothing is built. What is left of it stands in the text of #2560. |
| 3 | #3028 | May a repair go in that stops false alarms in SE's own tests? | **Yes.** | nothing | Still good | Built, not on the joined branch (it clashes there in one file, on `main` in none). The last Windows check was red; nobody wrote down why. |
| 4 | #2760 | Send back a rebuild of the check on each act of an agent: on Windows one act went through unchecked. | **Send back, "Windows"** (proposal). Not Bless. | nothing | Still good | The repair is built since (`f417358c5`), outside the joined branch, tried only with a stand-in for Windows. The send back lets it be handed in. |
| 5 | #2914 | New manners for your agent: answer first, no apologies, do itself what it can. | **Send back, "repair"** (my proposal; the issue itself says yes). | nothing | Still good | One sentence got lost: ask you only for what nothing else can tell. A repaired version stands ready (`provisional/2914-repair`); a yes now puts in the version without it. |
| 6 | #2904 | A paid speed test: does an agent get a tiny change in within 5 minutes? | **Send back, "repair"** (my proposal; the issue itself says yes). | the end of the new chapters | Overtaken in part | Its sample project is made with the small process of five steps, which goes out (`3e3e50778`). The aim holds. A repair of another fault stands ready too. |
| 7 | #2618 | Shall installing SE also install Claude Code? | **No** (proposal): SE tells you how, you install it and sign in. Or yes: SE installs it, you only sign in. | nothing | Built ahead | Built with "no" (`cd753a27f`). New on Windows: PowerShell 7 comes without a question. Not tried on a real Windows. |
| 8 | #2541 | When you release a version, may SE make GitHub's download page with your account? | **No** (proposal): SE prints a command, you run it. Or yes. | #2902 (check for private words), sent back | Still good | Built on an older trial, not on the joined branch. **"No" also drops the parts that make a new project's place on GitHub and open merge requests** (#2475, #2490); the question does not say so on top. |
| 9 | #2903 | Reports of SE's looks back at the work stay out of version control: is it right as built? | **Yes**, or ask for a private page of each report. | nothing | Built ahead | `9c74ed44f`. One part may change by your word of today: it refuses an agent's commit, and a commit is not the outside world. An agent's list makes that a warning and keeps the stop at the push. |
| 10 | #2610 | Shall small scripts that gave a result be kept in the project, with that result? | **Yes.** | its text names #2902; it was built without it | Built ahead | `68eec4410`. Nothing clears the folder yet. |
| 11 | #2717 | Shall SE check its small file about each release, and stop the release when it is wrong? | **Yes** (no separate release document). Send back if you want a document. | nothing | Still good | Built on an older trial only. It fits your word: a release goes outside. |
| 12 | #2559 | May SE take a form that you or a colleague filled in, and put the answers into the document? | **Yes.** | nothing (its forerunner is in) | Still good | On an older trial only. The 13 forms that went out today are samples, not this. Nothing of today speaks of forms in general. |
| 13 | #2560 | May agents finish the page where you fill in or speak such answers? | **Yes**, then you try it on Windows and your phone. | #2559 and #2760 | Still good | As #2559. With those 13 forms gone, the trial "a form of a step" needs another step, and its example (a project's goal) may not hold. |
| 14 | #3029 | May the newer tool that hands out and merges the agents' work come in? A yes of yours then lasts, and a button takes it back. | **Yes**; a second yes to the result comes later. | nothing | Built ahead | Exactly this version is on the joined branch (`efad1cb3f`, same checksum). A second agent reads each new plan, about 100,000 tokens each. Gates as issues need a still newer version (`173b5fe1f`). |
| 15 | #2627 | A Windows tool lets your dictation app hear everybody in a call: our new code, or your own file? | **New code** (proposal), or "your file" and attach it. | its frame, #2626, comes along | Built ahead | `b77a1d03f`. Never ran with real sound. It ends by itself after 5 seconds of loud echo, which your requirement does not name. Trying it needs your Windows computer; the answer does not. |
| 16 | #2543 | May your editor suggest allowed values while you write certain files of SE? | **Yes.** Little changes today. | nothing | Still good | Built, not on the joined branch, no clash. Not tried in a real editor; Windows check red. |
| 17 | #2834 | At SE's big look at itself, may a model read the recent issues and say what to change first? | **Yes** also covers the cost of each later reading (from your plan; amount unknown). | a free count in the other tool, not there as far as I found | Still good | No code yet. |
| 18 | #2906 | May each such big look start two small paid agent runs that check SE starts and a tiny change gets through? | **Yes** also starts one real paid run at the build. | nothing | Still good | No code yet. Costs unknown. |
| 19 | #2634 | May agents write a "Start here" for newcomers, and paid agents play the newcomer? | **Yes, but no paid runs before a release or overhaul** (my proposal), or yes to all. | nothing | Still good | As #2834 passes it on, you said on 27 December that paid agents start only in a release or an overhaul. This text wants paid runs before the result comes to you. |
| 20 | #2622 | After an update of SE, may it move your projects' documents to the new forms, asking once? | **Yes.** No hurry. | #2619, in the backlog | Still good | No code yet. In doubt: after your no, SE refuses the old documents; your word of today may make that a warning. |
| 21 | #2475 | Nothing. It made a new project's place on GitHub; the answer to #2541 decides it. | none | #2541 | Still good | Parked on 27 December. The code is in `main`; nothing uses it. |
| 22 | #2490 | Nothing. The parts for GitHub's download page; the answer to #2541 decides it. | none | #2541 | Still good | Parked on 27 December. The code is in `main`; nothing uses it. |
| 23 | #3041 | Nothing. Two tests of SE's error messages; it goes in by the rule for changes that nobody notices. | none | nothing | Built ahead | `ab796365a` is on the joined branch, not in `main`. |
| 24 | #2503 | Nothing any more. It asked which steps chapter 8 gets. | none | | Overtaken | You: "Chapter 8 is missing. Yeah, I guess that's acceptable." Chapters 5 to 7 come anew, word for word from your text. |
| 25 | #2712 | Nothing any more. It asked whether four questions are enough before a chapter's review. | none | #2519, sent back | Overtaken | Your own text says what is asked there. Two of the four questions, "Pruning" and "Handover", went out as headings (`8c6fa69d2`). |
| 26 | #2985 | Nothing until its text is new. It asked for your yes in the chat to each step of the first four chapters. | none; do not bless the text as it is | #2515 to #2519 and #2712 | Overtaken for the most part | A gate is one issue and no new mechanism; a step where you decide is an ordinary issue. Gone with it: the yes in the chat, its setting, the exception for the small process. What holds: every step goes through an issue. |
| 27 | #2512 | Nothing new. It asked whether a session may take out the block on agents closing issues. | "Agents can close issues" is your word of 24 December | nothing | Overtaken in part | Its rule that only you change a setting ended with your word of 11:20 (`0764149d2`). Its last version clashes in 7 files with the joined branch, where the same guard was rebuilt. **Not settled:** the block on closing issues is still there, and an agent's list of today even keeps it. |

## A sentence for each overtaken one

- **#2503:** Overtaken on 28 December: the person accepts that chapter 8 is left out for now ("Chapter 8 is missing. Yeah, I guess that's acceptable"), and chapters 5 to 7 are taken over anew, word for word, from their own text (7ed54e215), so OP7 needs no answer.
- **#2712:** Overtaken on 28 December: the preparation of a gate follows the person's own text word for word, and the headings Pruning and Handover that this form is built on are out (8c6fa69d2), so its four questions need no yes.
- **#2985:** Overtaken on 28 December: "A gate will just be mapped to an issue ... It's just a choke point. This is not a new mechanism", so the yes in the chat and the setting process.with-person go out, and a step where the person decides is an ordinary issue; what stays is that every step goes through an issue, and it needs a new text.
- **#2512:** Overtaken on 28 December in one part: "I really don't want any settings to be stopped for agents", so changing a setting is no act of the person alone any more (0764149d2); still to do are the person's words of 24 December, "Agents can close issues" and GitHub's GraphQL going through the door, on the guard as it is on provisional/all.
- **#2904:** Overtaken on 28 December in one part: the small process of five steps is gone (3e3e50778), and the sample project of the case Q2.vd is made of exactly these steps, so it needs a new sample; the aim, a small change within 5 minutes, holds.

## What is not certain

- **The simple gate is a word and not yet code that I could see.** `provisional/gate-simple` is not on the server. `canvas-gates` and `canvas-person` (16:39 and 16:47 UTC) still take a typed yes with a number. I judged #2985 by the person's words and by `prelim/canvas-questions/6-7.md`, point 17, on `provisional/overview`.
- **The person's words of today** are taken from the order for this list. I did not see the chat.
- **#2560, #2622 and #2903:** the parts in doubt stand in the table; I did not count them as overtaken.
- **Red on Windows** at #3028 and #2543: I did not read the logs.
- I ran no test and built nothing. "Clashes" comes from a dry join.
