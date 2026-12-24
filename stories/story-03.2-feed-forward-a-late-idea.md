---
kind: story
id: Story 3.2
title: "feed forward a late idea"
traces: [Efficiency]
---

# Story 3.2: feed forward a late idea

**Want**

As a user, I want to bring in an idea that belongs to an earlier chapter while I work on a later one. The goal is that it reaches the work without a new iteration.

| You do | SE does |
|---|---|
| Name an idea that belongs to an earlier chapter | Records it as a change request at once; the current work goes on |
| Agree to feed it forward, now or at the next gate | Writes the change in the earliest chapter it touches |
| Wait, or go on with other work | Marks what the change makes suspect in the later chapters, from the traces, and reworks only those |
| Read the rework | Lists what no requirement needs any more, code or prose, and removes it on your yes |
| Read what changed at each gate it crosses | Gives each such gate a delta review. A change that touches no requirement, interface, budget or decision gets the tools only |
| Go on with the current chapter | Goes on with the change in |

## Usage

### Name an idea that belongs to an earlier chapter
```session
the rig also needs a cold start test
# expect: the agent places it in chapter 3 and records it as CR-4 at once; the step in work goes on
# expect: the cockpit's process view shows CR-4 at chapter 3
/se:note check whether the cold start test needs a climate chamber
# expect: says "noted"; nothing else happens, and the work goes on
# expect: the status bar's N count goes up; a click on it opens the open notes
```
Recording a change request is plain words; the agent writes the CR. There is no `se idea`: an idea for later is a note. A note is
the quick, mechanical dump for later: `/se:note` in a session, `se note` in the shell. The next
retro or gate takes it, whichever comes first. A retro takes the note into its report. A gate does not pass while an open note has no answer.
An idea that must reach the work is a CR, for no retro takes that.

### Agree to feed it forward, now or at the next gate
```session
feed it in now
# expect: the agent writes CR-4 into chapter 3, the earliest chapter it touches
at the next gate
# expect: CR-4 waits; the cockpit's process view shows it at chapter 3 until the next gate
```
Plain words; there is no `se feed`.

### Wait, or go on with other work
```page
cockpit: open the process view
# expect: CR-4 at chapter 3; each step and item it makes suspect is marked out of date, from the trace
```
```session
/se:next
# expect: proposes the earliest out-of-date step, to rework only the suspect items
# expect: the status bar's S count includes the suspects; a click opens them in the cockpit
```
There is no `se suspects`.

### Read the rework
```session
/se:next
# expect: after the rework, names what no requirement needs any more, code or prose; each counts under S
yes, remove them
# expect: the agent removes them; the S count goes down
```
There is no `se unneeded`.

### Read what changed at each gate it crosses
At each gate that the change crosses, the reviewer reads only what changed since the last review there. What changed is
read through the trace filter:
```page
cockpit: open the trace, filter "iteration: 2 and downstream: CR-4"
# expect: only the items that changed in iteration 2 and lie downstream of CR-4
```
The gates and their reviews are in the cockpit's process view. There is no `se review`.

### Go on with the current chapter
```session
/se:next
# expect: proposes the step in work again, with CR-4 in
```
