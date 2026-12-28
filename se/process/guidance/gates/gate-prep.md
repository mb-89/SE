---
name: gate preparation
description: The last step before every gate.
kind: rule
tags: [gate-prep]
---

The last step before every gate, always done: prune, read what the gate checks, and fix what can be fixed. List the open points and notes of the last review, each with its state. Run the trace tool: every requirement reaches the chapter's level, checked both ways, with no error. A trace error fails the gate. It is the last step that changes the work before the gate. The gate should find nothing.

Of every item in the gated work ask "what do we lose without it?", and fold or remove each item without an answer.
Before the gate opens, every open note has one disposition: applied, dropped, backlogged, or open point for a later chapter. Only open points enter the gate, and they do not block it.

Open, the person decides: what is the chapter's level of the trace, above all in chapters 1 and 2, which have no requirements yet? Until then the end of this step runs SE's checks on every file of the chapter, its links and traces too, and an error stops it.
Open, the person decides: may the reviewer of round 4 read the earlier chapters? Until then list below the heading "For round 4" the goals of the kickoff, the value propositions and what the earlier chapters ask of this one, each in its words and with its place.

How SE takes it: the person alone changes or removes a requirement, so ask them before you prune one. The end of this step names each open note, and the file that takes its disposition. A point of an earlier gate stands in a line with its name and its state, such as `gate-5 OP1: done, table 2`.
