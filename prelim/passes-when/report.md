# The lists "Passes when"

`provisional/passes-when`, from `provisional/all` (`832830bad`). It is a part of #2515 (PS5.1, gate steps), whose design hands these lists to the gate preparation. It stands for itself.

**What a person sees.** `se 1.10` names what the chapter has to show, line by line. Before, it said "each item of the chapter's list", and the list was nowhere. The gate asks for a verdict on each of the same lines.

```
ch1/gate-prep/ must have a heading "Passes when": each of these, with a link to the output that shows it: (every step
above has its outputs); (the problem is agreed; it may stay unsolved here); (each value proposition has a success
measure, without numbers); (each risk is in the RAID register)
```

## What is built

- Each chapter file has its list as data beside its steps: `passes: "1": [...]`. But for six lines, the words are the board's, from `board-export/work.md`. A test compares them, line by line.
- `gates.cue` puts the list into the words of the gate preparation and of the round "Verify". There is no new Go code.
- A project's own chapter with no list is asked for in general words, as before. A project's own rounds stay as they are.
- No step of a running project is open again: the definitions of all 60 steps have the same hash as before.

## Mine, not the board's

- Six lines of chapters 6 and 7, see below.
- The IDs of items of SE in brackets are left out, such as `(F61.g)`: they say nothing in another project. The rest of the brackets stays.

## Lines that differ from the board on purpose

Decided provisionally by the integrator: another project must be able to answer each line. Six lines say the same thought for any project:

| Chapter | The board | The list |
| --- | --- | --- |
| 6 | runs through the runner | runs as a test |
| 6 | each message type ...; no contract runs past the hub | each kind of message between the parts ...; no part reaches another past the ways they agreed on |
| 6 | trace, cases, RAID, reuse and plan exit 0 | the checks of the trace, the test cases, the risks, the reuse and the plan find nothing open |
| 7 | no block-list use outside its module; no code region that traces to nothing | what the design allows in one part only is used in no other part; no code that traces to nothing |
| 7 | carried to chapter 8 as a named gap | carried on as a named gap (the installed process ends with chapter 7) |
| 7 | (tool: diff against the gate 6 tag) | changed since gate 6 |

The mark "(tool)" is left out in both chapters: it says that a tool of SE checks the line. The test holds these six lines, and compares all others with the board word by word. It also fails when the board no longer has one of the six.

No line went out as a whole. A project cannot add a line to the installed list: only a project with its own process files has lists of its own. So the words that only SE has (the hub, the block list, the tag of gate 6) are in no list now. SE's own project works in the installed process, so it has lost them too.

## Tests

`se test` by impact against `832830bad`, on `6fc784fff` (the first commit), `claude` off the PATH: chosen 508, passed 503, failed 0, not run 5. Not run: four with real Git or real modules (`SE_REAL=1`), and one, as SE counts, with 236 cases that wait for their build, a walk or a paid agent.

Second commit (the six lines): `se test` by impact against `33202ade1`, on `3e363af7a`: chosen 483, passed 478, failed 0, not run 5, for the same reasons.

## The second reader

It read an earlier state, in which this piece and the quality results stood together. Its finds on the lists are repaired: that state had all kickoffs and gates open again, replaced a project's own round "Verify", and lost "no estimate" from a bracket. Nobody read the repair, nor the six lines.

## Not checked

- An agent that prepares a gate with it. SE checks that something stands below the heading, not that each line has its answer.

## Conflicts (git merge-tree)

None with `provisional/all`. `provisional/gates-on-main` is far from `provisional/all` itself and meets it in many files; this piece adds none of its own that I saw.

## Message for provisional/all

Provisional PS5.1 #2515

What the person sees: at the end of a chapter SE names each thing that the chapter must show, so nobody makes the list up.

Provisional decisions:
- OP1: six lines of chapters 6 and 7 say your thought in words for any project; instead of the words of the board; why: another project cannot answer them, for they name inner parts of SE; if no: your words come back
- the gate asks for a verdict on each line too; instead of asking only once, at the preparation; why: the one who reviews must judge the same things; if no: the gate asks in general words again
