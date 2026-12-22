---
kind: story
id: Story 15
title: "share for review and discuss in a call"
traces: [Without an agent]
---

# Story 15: share for review and discuss in a call

**Want**

As a user, I want to send my design to colleagues who do not use SE and get their comments back at their places. I also want to settle unclear comments in a call that the agent follows. The goal is that no comment is lost and the answers reach the work.

| You do | SE does |
|---|---|
| Export your design as a review copy and send it to two colleagues | Writes one HTML file that opens offline in a browser |
| The next day, put the two returned copies back | Puts each comment at its place as a review comment, not as an edit. Lists a comment whose place is gone, with the nearest place |
| Work in the clear comments with the agent | The agent proposes an answer for each; you take it or change it |
| Some comments are unclear: invite the two colleagues to a video call | Nothing; the call is outside SE |
| In the call, start the call listener and select its device in your dictation app | Offers one recording device with both sides of the call. Reminds you to tell the others |
| Discuss the unclear comments | The dictation app writes the text; the agent follows it |
| After the call, stop the call listener | Restores every audio default. The agent maps what was said to the open comments and proposes answers |
| Confirm each answer | The agent works it in |
| One change by hand breaks the build: go one step back | Undoes the last operation locally. Nothing is pushed |

## Usage

### Export your design as a review copy and send it to two colleagues
```session
export the architecture as a review copy
# expect: one HTML file in the project's review folder; it opens with the network off
```
You send the file by any channel. Your colleagues need only a browser (F59, IF5.a).

### The next day, put the two returned copies back
```session
bring back the review copies in my downloads
# expect: each comment sits at its place in the source as a review comment; no text is changed
# expect: one comment on a deleted paragraph is listed with the nearest place
```

### Work in the clear comments with the agent
```session
work in the clear comments
# expect: a proposed answer for each; you take it or change it
```

### Some comments are unclear: invite the two colleagues to a video call
Three comments need a talk. You invite both colleagues to a video call for the next morning.

### In the call, start the call listener and select its device in your dictation app
```shell
se tool call-listener start
# expect: offers one recording device that carries your microphone and the call's playback
# expect: reminds you to tell the others on the call that the agent follows it
```
The call listener is a side tool (F62): it runs from any folder, with or without an SE session. It runs on Windows only; elsewhere it says so and why. It needs no admin rights and installs no driver. It only routes audio; it stores nothing and sends nothing (F60).

### Discuss the unclear comments
```session
follow the call; the three unclear comments are the topic
# expect: the agent reads the dictated text as it comes and marks which comment each part is about
```

### After the call, stop the call listener
```shell
se tool call-listener stop
# expect: every audio default and level is as before the call
```
```session
propose the answers from the call
# expect: an answer for each of the three comments, each with the words from the call it comes from
```

### Confirm each answer
```session
yes to all three
# expect: the agent works the answers in and closes the three review comments
```

### One change by hand breaks the build: go one step back
```shell
se tool undo
# expect: the last operation is undone locally; nothing is pushed; the undo is logged
```
Undo is a side tool too (F62). It goes one step back through jj's operation log beside Git (DEC-4d). For a project state that is broken or in conflict, SE recovers on your yes (F4.e, Story 9).
