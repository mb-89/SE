# The sixth batch, as the person sees it

Only the openings, with the count of words. The whole texts stand beside this page. Nothing of it stands on an issue. #2654 has no text for the person: the yes to #2662 closes it. The table at the end is the list to work from.

## PS2.7 The form of a requirement (2643)

*sent back; builds after #2768, 120 words*

**What it is.** A form for requirements. Today each is a row in a long table, and nothing names a gap.

**What changes for you.**

- Each has: ID, title, state, one sentence, kind, life phases, why, sources. Then its parts, each with a text and how it is verified. Optional: qualities, what it adds, "waits in the backlog".
- A wrong or missing field is an error. The editor shows it while you type, `se check` later.
- No requirement moves yet.

**What you decide.** Is this the right form? An example is folded below. It is built on trial. Your yes lets an agent finish it, after "One place for templates, also your own", also waiting. The result comes to you.

## PS2.8 The form of a risk (2644)

*sent back; built on trial, 120 words*

**What it is.** A form for the list of risks, assumptions, issues and dependencies. Today a broken line vanishes without a word.

**What changes for you.**

- Each entry has a type and a text. A risk also: how likely and how bad, 1 to 5; if bad is 4 or 5, the sign that it comes true. Optional: what to do then, source, test, state.
- A wrong entry is an error, shown after saving. It stops a release, and a push if new.
- `se raid` stays as it is.

**What you decide.** Is this the right form? The folded part below has an example. It is built on trial; your yes lets an agent finish it. You see the result.

## HND1 Each agent on SE has your rules from the start (2819)

*sent back; built on trial, 119 words*

**What it is.** Your standing rules for SE stand in a file that no agent loads by itself. Who does not think of it works without them.

**What changes for you.**

- Each session and worker on SE has your rules and design principles from its first word. Other projects get nothing.
- Claude's Auto mode then takes that file as your word, also what an agent writes into it. One new rule is an agent's: check before you claim.
- Handovers stay private. One that does not say what is open, done or next gets a warning.

**What you decide.** It is built on trial. Your yes lets an agent finish it. The result comes to you. Nothing else to decide.

## LN1.6 Open notes after an idle stop (2662)

*sent back; nothing left to build, takes in #2654, 120 words*

**What it is.** SE stops itself when nobody works. Your open notes, and SE's record of each step, now survive that and a restart of the computer.

**What changes for you.**

- In SE already: after a stop, N in the status bar counts the notes on this computer again.
- Not yet: notes on a private page that your other computers see. Until then a cloud session's notes go with its machine. A new issue brings it.
- Unlike your yes, no command `se log` shows the record; a retro reads it. Past 1 GB its oldest lines go.

**What you decide.** Your yes closes this issue and "Log and notes on JetStream"; nothing is left to build. Nothing else to decide.

## SET1.3 SE templates: modules on remotes (2744)

*sent back; nothing left to build here, 111 words*

**What it is.** A company can keep templates of its own beside SE's: new ones, or stricter forms of SE's.

**What changes for you.**

- In SE already: it works from a folder on the same computer.
- Missing, though it was the goal: SE cannot fetch them from another repository. A new issue brings that.
- To trust a company's programs, you copy a number into a settings file by hand; the new issue does that for you. SE runs no such program yet.

**What you decide.** An agent approved the plan; you have not read it. Your yes takes this part as it is and closes the issue. Nothing else to decide.

# What goes in, and in which order

The list for the moment when the yes to #3029 is there and its build is in `main`. Looked at on GitHub on 27 December, about 21:30 UTC. Look at each issue again before you change it.

**How it was checked.** Each text beside this page went through the check of both flow tools against the text on GitHub (`check --was`). The new tool (7791d3b) takes all of them. "Needs #3029" means that today's tool refuses the text, because an old point moved to "For the builder".

**Three rules for the order:**

1. First take the old links away, then set the new ones. Else two issues wait for each other: #2516 waits for #2515 today, and #2515 is to wait for #2516.
2. A text that names another issue by its title comes after the text, and the title, of that other issue.
3. Closed blockers (`closed` on GitHub) hold nothing. They can stay.

## 1. On GitHub already, waiting for the person

#2543, #2760, #2834, #2904, #2914, #2918, #2985, #3028 and #3029 have the text of this folder. Nothing to hand in now. Two of them change later:

| Issue | What changes | When |
| --- | --- | --- |
| #2914 | takes in #2521 and #2579: `2914-changes.md`, with a new opening | when an agent has joined the branches and the tests are green. If the yes comes first, it goes in as it is |
| #2985 | `2985-changes.md` | as that file says. **Now already:** set its links to #2516 and #2712. GitHub has none, and a yes would start its build before the gates. After the yes to #2516 its `blocked_by`, and that of #2712, name #2516 in place of the five gates |

## 2. For the person, once #3029 is in

Hand in from the top to the bottom.

| Issue | New title on GitHub | Links to take away | Links to set | Must stand on GitHub before it |
| --- | --- | --- | --- | --- |
| #3030 | none | none | none | nothing |
| #2516 | PS5.2 A chapter ends only with your yes | #2515, #2512 | #3029 | nothing |
| #2768 | SET1.5 One place for templates, also your own | none | none | nothing |
| #2505 | none | none | none | #2768: its opening promises what #2768 brings |
| #2643 | PS2.7 The form of a requirement | none | #2768 | #2768, with its new title |
| #2644 | PS2.8 The form of a risk | none | none | nothing |
| #2510 | PS3.3 An open error stops your own push | none | #3030 | #3030 |
| #2902 | none | #2510 | #3030 | #3030 |
| #2575 | none | none | none | nothing. Its build needs the tag `se-docs-1` in three repositories (OP6) |
| #2597 | WQ5.6 Give a fix to a later issue | none | none | nothing |
| #2601 | WQ7.2 The program stays as you planned it | #2503, #2918 | none | nothing |
| #2620 | IN1.4 A warning on a system that nobody tested | none | none | nothing |
| #2819 | HND1 Each agent on SE has your rules from the start | none | none | nothing |
| #2662 | none | none | none | the new issue from `new-notes-page.md`. Its yes closes #2654 |
| #2527 | none | none; #2524 stays | none | nothing. No build before the yes to #2985 |
| #2526 | none | #2512; #2524 and #2527 stay | #3029 | #2527. No build before the yes to #2985 |
| #2528 | none | #2527, #2597 | #2516, #3029 | #2516 |
| #2714 | none | none | none | #2528, which holds its work. Its yes only closes it |
| #2572 | none | none; #2614 stays | the issue in se-flow that only asks | that issue. Its opening says that two works come first, so it need not wait for them |
| #2593 (backlog) | none | #2512 | none | nothing: its yes only closes it, because the lock is in #3029. Then out of the backlog |

This one does not need #3029, for today's tool takes it too:

| Issue | Links to take away | Links to set | Must stand on GitHub before it |
| --- | --- | --- | --- |
| #2744 | none | none | the new issue from `new-templates-remote.md` |

## 3. For the person, but something else comes first

| Issue | What comes first | Then |
| --- | --- | --- |
| #2524 | an agent joins `work/CK2.2` with `main` and fills each `[JOIN: ...]` in the text | hand in the result; needs #3029 |
| #2574 (backlog) | the yes to #2985, and an issue for its OP5 (nothing red gets out with a release) | take "and for your open decision that every step goes through an issue" out of the opening; new title "PG14 Release a version with one yes on its issue"; links to #3030, #3029 and that issue; then out of the backlog; needs #3029 |
| #2573 (backlog) | the yes to #2985, and an issue for the start of an agent (its OP5) | take "and your decision on issues for every step" out of the opening; new title "PG13 Run a benchmark after your yes on its issue"; links to #2574 and that issue; then out of the backlog; needs #3029 |
| #2617 (backlog) | nothing has to be done first: its opening says that at least four other issues do. #2913, one of them, is sent back and has no new text yet | set the links to #2614, #2572 and #2913; #2610 stays; the person takes it out of the backlog; hand in. Today's tool takes it |
| #2568 (backlog) | #2575, and the trial of one chapter in #2985 | take away #2564 and #2516, set #2575; the agent asks in the chat with the page in view; needs #3029 |

## 4. Not for the person: write the text, do not hand it in

No text here asks the person for anything. Each is closed by an agent after the yes to its host. The text goes on the issue after the text of the host. Its state stays, so the cockpit does not ask.

| Issue | Links to take away | Link to set | Closed by the yes to |
| --- | --- | --- | --- |
| #2515 | #2503 | #2516, after #2516 lost its link to #2515 | #2516 |
| #2517 | #2515, #2816 | #2516 is there | #2516 |
| #2518 | #2515, #2517, #2527 | #2516 is there | #2516 |
| #2519 | #2515 | #2516 | #2516 |
| #2816 | none | #2516 | #2516 |
| #2521 | none | #2914 | #2914, with its new opening |
| #2579 | none | #2914 | #2914, with its new opening |
| #2632 | none | #2573 | #2573. Before it closes, `new-BM1.4.md` needs its issue |
| #2553 | none | none | #3030. No text of its own; its result gets DV2 and DV4 by the point in #3030 |
| #2654 | none | none | #2662. No text of its own; the points of the closing comment stand in #2662 |

Do not start a worker for these, and claim those of the gates until #2516 has its answer, as #2516 says.

## 5. New issues that must be there first

| Text | What | Needed before |
| --- | --- | --- |
| `prelim/sweep/new-notes-page.md` | notes on a private page (OP4 of #2662) | #2662 closes |
| `prelim/sweep/new-templates-remote.md` | templates from the repository of a company (OP6 and OP7 of #2744) | #2744 closes |
| `prelim/sweep/new-BM1.4.md` | the benchmark with the hub off (F55.e) | #2632 closes |
| `prelim/whose-yes/design.md` in se-flow, `provisional/whose-yes` at `34b68b2` | a yes of a session is no press of the person (OP5 of #2516) | the trial of #2516; its number goes into the links there |
| `prelim/sweep/new-settings-put-back.md` | a safer way to put a changed settings file back (CH6 of #3030) | #3030 closes |
| none yet, for se-flow | an issue that only asks | #2572 |
| none yet, for se-flow | a project adds its own text to a role (OP2 of #2819) | nothing waits for it |
| none yet | nothing red gets out with a release (OP5 of #2574) | #2574 |
| `new-agent-start.txt` on `work/process-in-issues` | SE starts an agent in one way only (OP5 of #2573) | #2573 |

## 6. Not in this list

These are sent back too and have no text on this page yet: #2759, #2862, #2863, #2864, #2907, #2913, #2915, #2916, #2917, #2986 and #2995. OP5 of #2986 ("Do your notes stay on this computer only?") looks answered by s2 of the record: it goes when #2662 goes in. #2903 waits for the person with its own text.
