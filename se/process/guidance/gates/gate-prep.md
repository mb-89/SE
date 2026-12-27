---
name: gate preparation
description: How to prepare a gate, the last step that changes the chapter.
kind: rule
tags: [gate-prep]
---

The form `se-std/form/gate-preparation` has the fields of the output: `se doc create` makes the file and checks each field. Say
`--state complete`, for the end of the step takes no draft with a field left out.

1. Check each item of the Passes-when list against the outputs, and fill the gaps.
2. Run the review rounds on your own work, and repair each finding.
3. Ask of every item in the chapter: what do we lose without it? An item with no answer goes, and so does a fact that stands twice.
   Ask the person before you fold or remove something, and wait for their yes. Write into the section Pruning what stays, what went
   and why. No draft stays.
4. Check that a fresh agent can go on from the written outputs alone.
5. End the preparation with `se`: SE names each open note. Give each one its answer, with the person, in the file that SE
   names. An open question goes to the reviewer: name its note in the section Handover.
6. List each point of an earlier gate for this chapter in a section "Points from earlier chapters": done, dropped or open.
   List there too what is done of the backlog, each with its name and its issue or commit: `gate-5 OP1: done, #12`, or `n-12: done, 3f2a91c`.
   SE shows it at this gate once more, and then no more.
7. A reviewer opens no other chapter. So write into the section Handover what they need from there: the goals and the value
   propositions that the chapter serves, what earlier chapters ask of it, and each open point of the last review with its state.
8. List each item with a link to the output that shows it. Then the gate starts a reviewer with a fresh context.
