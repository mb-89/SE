---
name: gate preparation
description: How to prepare a gate, the last step that changes the chapter.
kind: rule
tags: [gate-prep]
---

The template `se-std/form/gate-preparation` has the form of the output: `se doc create` makes the file and checks each field.

1. Check each item of the Passes-when list against the outputs, and fill the gaps. List each item with a link to the output that shows it.
2. Run the review rounds on your own work, and repair each finding.
3. Ask of every item in the chapter: what do we lose without it? Fold or remove each item with no answer, and each fact that
   stands twice. Write the answers in the section Pruning. No draft stays.
4. Check that a fresh agent can go on from the written outputs alone.
5. End the preparation with `se`: SE names each open note. Give each one its answer, with the person, in the file that SE
   names. An open question goes to the reviewer: name its note in the section Handover. A note for the next retro has the
   answer `retro` and stays open; a note on a gap in a form has it by itself.
6. List each point of an earlier gate for this chapter in a section "Points from earlier chapters": done, dropped or open.
7. The answer of `se` then tells you to start one reviewer with a fresh context. That reviewer is another agent:
   your own rounds of step 2 do not take its place.
8. When the review says passed with fixes or failed, run `se state`: it names what the review asks for, and what comes next. Start a new
   review only when `se` asks for one.
