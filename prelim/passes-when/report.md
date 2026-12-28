# The lists "Passes when"

`provisional/passes-when`, from `provisional/all` (`832830bad`). It is a part of #2515 (PS5.1, gate steps), whose design hands these lists to the gate preparation. It stands for itself.

**What a person sees.** `se 1.10` names what the chapter has to show, line by line. Before, it said "each item of the chapter's list", and the list was nowhere. The gate asks for a verdict on each of the same lines.

```
ch1/gate-prep/ must have a heading "Passes when": each of these, with a link to the output that shows it: (every step
above has its outputs); (the problem is agreed; it may stay unsolved here); (each value proposition has a success
measure, without numbers); (each risk is in the RAID register)
```

## What is built

- Each chapter file has its list as data beside its steps: `passes: "1": [...]`. The words are the board's, from `board-export/work.md`. A test compares them, line by line.
- `gates.cue` puts the list into the words of the gate preparation and of the round "Verify". There is no new Go code.
- A project's own chapter with no list is asked for in general words, as before. A project's own rounds stay as they are.
- No step of a running project is open again: the definitions of all 60 steps have the same hash as before.

## Mine, not the board's

- The IDs of items of SE in brackets are left out, such as `(F61.g)`: they say nothing in another project. The rest of the brackets stays.

## For the person to decide

Some lines of chapters 6 and 7 speak of SE itself: "trace, cases, RAID, reuse and plan exit 0 (tools)", "no contract runs past the hub", "no block-list use outside its module", "the gate 6 tag". Another project cannot answer them. The board calls both lists a draft. I kept its words, for I was to invent nothing.

## Tests

`se test` by impact against `832830bad`, on `6fc784fff`, `claude` off the PATH: chosen 508, passed 503, failed 0, not run 5. Not run: four with real Git or real modules (`SE_REAL=1`), and one, as SE counts, with 236 cases that wait for their build, a walk or a paid agent.

## The second reader

It read an earlier state, in which this piece and the quality results stood together. Its finds on the lists are repaired: that state had all kickoffs and gates open again, replaced a project's own round "Verify", and lost "no estimate" from a bracket. Nobody read the repair.

## Not checked

- An agent that prepares a gate with it. SE checks that something stands below the heading, not that each line has its answer.

## Conflicts (git merge-tree)

None with `provisional/all`. `provisional/gates-on-main` is far from `provisional/all` itself and meets it in many files; this piece adds none of its own that I saw.

## Message for provisional/all

Provisional PS5.1 #2515

What the person sees: at the end of a chapter SE names each thing that the chapter must show, so nobody makes the list up.

Provisional decisions:
- OP1: the lists of chapters 6 and 7 keep the words of the board, also where they speak of SE itself; instead of new words for any project; why: you wrote them, and they are marked as a draft; if no: you get a proposal with words that fit every project
- the gate asks for a verdict on each line too; instead of asking only once, at the preparation; why: the one who reviews must judge the same things; if no: the gate asks in general words again
