# The build of STEP1 (#2985): the steps in the chat, and the real choices

Branch `provisional/2985-shown`, above `provisional/2516-more` 840778ce1, which goes in first. It takes the place of the build on `provisional/2985-now`; from there it has only the tags of the five steps, and `End()` with a new meaning.

Open, and nobody can prove it here:

- No row that a person really typed was at hand. See `2516-more.md`.
- What the person saw is lost in a squash of the flow tool (`SE-Seen` is a line that it does not keep). The yes to a choice is kept. A seen step then stands as "not seen" in the text of the gate; nothing else hangs on it.

## What it does

- `process.with-person`, 0 to 7, stays at 4: up to that chapter SE gives a short text of each step as it ends, and the agent puts it into its next message. Nothing waits. SE finds in the record of the chat what was shown before the person typed something, and the next checkpoint keeps it.
- 5.1, 5.2, 5.5, 6.1 and 6.7 are real choices. SE gives a text with a number. The work goes on, with the mark "on an open choice". SE finds the yes at the next step that ends, or when the step is run again.
- Both texts are short, as the one of a gate: the name of the step, at most four lines without IDs and paths, one line that says where the rest is. A test holds the text of a choice to 120 words.
- Where SE cannot read the chat, the text of a choice names the terminal, and no number.
- The yes to the gate takes each step and each open choice. Its text names both. The proposals stand in the lines for the agent, and in the issue of a gate as choices.
- In a project on GitHub the issue of the gate shows both, and no worker is told to ask in its chat.
- A changed choice is asked again. A yes stands while its text is the same.

## The texts, as the person gets them

A step that is shown:

> **As-is** is written. Nothing waits for you; say it when something is wrong.
>
> - Today: Each rider turns the light on by hand. In the last winter the three forgot it on about one ride in ten (own count over 40 rides of all three together), and three times a car came close.
>
> All the rest is in ch1/as-is/ (step 1.2, text 26847ef2).

A real choice, from the test:

> **What it is.** Pugh matrix: a real choice of yours. An agent made a proposal, and the work goes on with it.
>
> - Winner: The sensor beats the switch.
>
> **What you decide.** Your yes takes the proposal. Say what you want instead when it is not right.
>
> All the rest is in ch5/a/ (text 3f2a91bc).
>
> To take this proposal, type: yes 5142

## The second reader

13 finds. Repaired with tests: 1 to 11, and 12 but for one part. Open:

- 13: a yes to 5.1 stays when the criteria in 4.2 change and 5.1 keeps its text. Nobody is told. The text of the gate could name it.
- 12, a part: SE shows the first lines of each part of a choice. Whether the options stand there is up to the step.

## What of #2985 is not built, on purpose

A yes to each step of chapters 1 to 4 as a stop; free words with `--decided` and `--yes`; `settings/words.go`; the walls `steps.decided` and `shell.own-terminal`; an issue for each step. The issue text of #2985 is older than this and needs new words.

## Joining

Tried against `provisional/all` 659021cb3. Six files stop, and each keeps both sides:

- `se/internal/app/target.go`: the line `b.Read` of the gate and the call of `wstate.HoldLines`.
- `se/internal/state/checkpoint.go`: `HoldLines` moved to `se/internal/work/state` on provisional/all. Its new form for a review goes with it: one line for each thing that a report must have.
- `se/internal/state/model.go`: the fields `Model` and `End`.
- `se/internal/state/status.go`: the block on what was not seen, then the one on what is not pushed.
- `se/internal/work/module.go`: `Name` and `Asks`.
- `se/internal/msg/msg_test.go`: the fields of both.

## Tests

Green: app, state, work, process, msg, settings, agent, checks, learn, vc, cli, resolve, land, install, pages, guard, help, items, cmd and the end-to-end cases; with real Git: state, work/state, and the gate, the hand-in and the steps of app. After the short form came in, app, state, work, process, msg, cli, help and the end-to-end cases ran once more. Not run: paid ones.

## Message for provisional/all

Provisional STEP1 #2985

What the person sees: In the first four chapters you see each step in the chat as it ends, at five real choices you answer with a number, and nothing waits for you.

Provisional decisions:
- In chapters 1 to 4 you see each step as it ends, and one yes at the end takes them all; instead of a yes for each step, as you answered on 24 December; why: you want few questions; if no: each step waits for its own yes
- At the five real choices the work goes on with the proposal of the agent until you answer; instead of a stop; why: nobody waits for you; if no: the work stops at each of the five
- Your yes at the end of a chapter also takes a choice that you did not answer, and the text says so; instead of asking for it again; why: one question less; if no: each choice needs its own answer
- A choice is asked again when its text changes; instead of only once; why: then it is not what you said yes to; if no: your first yes holds for each later text
- A later message takes your yes back only when it is short or names the choice; instead of after any "but" or "not"; why: the work goes on, and you write about other things; if no: you answer again more often
- In a project on GitHub the issue at the end of the chapter asks for the choices; instead of the chat of a worker; why: nobody reads that chat; if no: the worker asks there
