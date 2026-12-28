# The finds of the trial at the gate (#2516)

Bottom line: all ten are repaired, in one commit above `provisional/2516-more`. Open, as before: a yes that a real person typed in a real chat was never tried.

## The text that the person gets

This is gate 1 of a small sample project (a bike light), in a chat that SE can read. A fresh helper wrote the report from SE's own words alone. The text has about 120 words.

> **What it is.** The end of chapter 1. Three friends forget their bike light on about one ride in ten, and a small self-built box shall turn the front lamp on when it is dark and the bike moves.
> 
> **What changes for you.**
> 
> - A second agent read it and asked for 9 fixes. One of them is not done: the box goes dark only on a parked bike, which is no red light.
> 
> **What you decide.** Is this right? Your yes passes chapter 1.
> 
> **What stays open.** 7 points. The most important: How dark must it be before the light turns on? It goes to chapter 2.
> 
> All the rest is in ch1/gate/ (text 0dbcc6c5).
> 
> To pass chapter 1, type: yes 151

In a chat that SE cannot read, the last line is: "To pass chapter 1, open a terminal of your own in the folder of the project, type: se gate-1, and answer y". No number is asked for there.

## The ten finds

| Find | Now |
| --- | --- |
| the text has 60 lines, paths and numbers | the short text above. The rest stays in the folder of the gate. The reviewer writes a new line "In short:" for it. Changed texts and the backlog are only counted there. SE gives their names to the agent, for when the person asks |
| "5 texts changed, and no fix names it", though a fix named the folder | a fix that names a folder or a file of a step names all that is in it. The whole chapter as a folder names nothing |
| "8 fixs" | "8 fixes" |
| a number is asked for in a chat that SE cannot read | the text names the terminal, with the command |
| the first review began with the text for a later one | that text stands last, and its first sentence says that it is for a later review alone |
| the form OP1 is told by the refusal alone | it stands in the rating round and in the list of what SE asks for |
| a finding that blocks has no word for "repair now" | `now`, only in a review that says failed |
| `person` was offered and then refused | it is not offered any more. The reviewer names the place that they think is right, and the person sees it |
| a row for a finding with a line "Fix:"? | no. The rating round now says for each verdict where the findings go |
| "The problem is agreed" cannot be judged before the person read it | the reviewer judges that the text puts exactly this before the person. The yes is the agreement |

## How it was tried

Four fresh helpers got only what SE prints. The first stumbled at 15 places, and the last named three small ones. Two of the four reports went into SE, and it took both at the first try. What stays: the reviewer is not told which later chapters exist.

## The looks

- UC11 fits: it says already that each gate gets a review of the change.
- UC16 is changed: the yes to the gate leaves each item in the backlog that the person does not name. Beside "at the top rung an agent may sign off a gate" stands, provisional, that no agent does.
- F61.d, F61.f and F61.g keep their words, and the new ones stand beside them, marked provisional. This opened four looks at packages, all judged in the same piece.

## Tests

All folders that the change touches are green: app, state, work, process, msg, help, cli, install, checks, cmd and the end-to-end cases. The tests with real Git and the real flow tool are green for the gate too. The flow tool takes the shorter issue with no warning. Not run: paid ones.

## Message for provisional/all

Provisional PS5.2 #2516

What the person sees: the text at a gate is short, has no paths and no codes, and ends with the one line to type.

Provisional decisions:
- OP1: whether SE sees a yes that a real person typed; instead of a trial by an agent; why: no person typed one here; if no: they pass the gate in their own terminal
- the text at a gate has about 120 words and says where the rest is; instead of the whole report in the chat; why: they read it on a phone; if no: the report stands below the short text again
- the reviewer writes one or two sentences for the person that say what the chapter says; instead of a text that SE makes; why: a tool cannot say it in plain words; if no: the text only says which chapter ends
- SE warns when these sentences are missing; instead of refusing the report; why: SE warns and does not wall; if no: a report without them is refused
- where SE cannot read the chat, the person says yes in a terminal; instead of a number that nobody would see; why: the yes would be lost; if no: SE asks for the number all the same
- a repair that names a folder names all texts in it; instead of only texts named one by one; why: reviewers name folders; if no: each text that no repair names is counted for the person
- a finding that has to be repaired first gets the word "now"; instead of a place that is not meant; why: the reviewer had no word for it; if no: the place stays empty after a failed review
