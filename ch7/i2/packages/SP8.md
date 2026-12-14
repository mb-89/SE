---
id: SP8
title: Notes artifact spike
kind: spike
group: SP8
element: Agent binding
serves: [IF1.f]
in: []
where: [ch5/i2/spikes/notes-artifact/]
---
# SP8 Notes artifact spike

For the person:

- The spike tests the plan for your notes (DEC-U9). A note goes into one private notes artifact per project, so a
  retro on any machine can collect it and delete it afterwards.
- It checks this in the terminal and in a cloud session, for the main session and for a worker. Per case it counts
  the extra model turns and the approval prompts a note costs.
- Choice: SE keeps each note first in the local log at once. The agent copies open notes into the artifact on its
  next turn, several in one call. Rejected: one model turn per note, which is the tripwire of A28.
- Risk taken: a note that is never copied stays only in the local log. That is the accepted gap of DEC-U9.
- You do nothing during the run. If a delete asks you to confirm each time, the note says so. You then decide in
  the cockpit whether that cost is acceptable or the local log stays the store.

## What the package does

It tests RAID A28: SE keeps notes in the project's notes artifact through the agent's artifact tools. The claim
covers main and worker sessions, local and cloud, at an acceptable cost per note. The tripwire: each note needs its
own model turn, or a worker's harness has no artifact tools. The fallback is the local log (`notes/local`). The
note `ch5/i2/spikes/notes-artifact/note.md` marks each case held or failed, with the harness version and the counts.
AB7 (the notes artifact port) and LN1.2 (the store choice) build on it.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| N1 | The notes artifact is one private artifact per project, with a small database. One document per note, in collection `notes`, keyed by the note id. | The contract says one document per note. A database row is written, listed and deleted one at a time, and the page itself stays unchanged. | One page that SE republishes with all notes: every note rewrites the page, and two sessions conflict. One artifact per session: many artifacts to find and delete. |
| N2 | SE cannot call the artifact tools; only the agent can. So a note is kept in the local log first, at once, with no model turn. The `UserPromptSubmit` context of the next turn asks the agent to copy the open notes in one batch call. | `notes/add` must return at once. Piggybacking on a turn that runs anyway adds a tool call, not a turn. SP7 showed that this context reaches the model (t7). | Ask the agent at once: one model turn per note, the tripwire. A direct call from SE to the artifact service: no documented interface for a program, and it bypasses the harness. |
| N3 | The project finds its artifact by a fixed title (`SE notes: <project id>`), through the artifact list. The id is cached in the state folder. | A retro on another machine has no cache, so it must find the artifact by a name. The project id is no personal data. | The artifact address in `se.yaml`: it goes into Git, and the notes must stay out of the repository's reach. |
| N4 | Test notes are made-up sentences of the contract examples, with no personal data. The spike deletes its artifact at the end. | Standing rule on private data. | Real notes. |
| N5 | Cases run in this cloud container and in a child session I start for the worker case. The terminal case uses the CLI in a pseudo-terminal, as in SP7. | These are the surfaces I can reach. The person's own machine is not attached. | Ask the person to run the local case: no human tests. A local case that cannot run is marked "not run", with the reason. |
| N6 | "Cost" is counted, not timed: model turns, tool calls and approval prompts per note, from the transcript. | DEC-U38: only the benchmark measures time. A28's tripwire is about turns. | Seconds per note. |
| N7 | Copilot and the ACP route are answered from documentation and the ACP adapter's tool list, marked "from documentation". | Harness-neutral rule; no Copilot session here. | Leave them out: LN1.2 needs the answer per harness. |
| N8 | The code is throw-away and stays beside the note. Nothing goes into `se/`. | Brief: a spike's code may be thrown away. | |

## Ports and message types

None in SE. The spike checks the shape that AB7 will build behind `notes/artifact`. It asks and answers `note`,
with the ops `keep`, `return` and `delete`. Its refusal "no artifacts here" sends Learn to `notes/local`.

## Tests

A spike writes no contract tests. Each case is one run with its transcript extract in `results/`, and each can fail:

- A1 `create-private`: the agent makes the notes artifact; it is private and has the `notes` collection.
- A2 `keep-batch`: three notes in the local log reach the artifact in one tool call on the next turn. The case
  fails on any extra model turn.
- A3 `list`: the agent lists the open notes; the list has exactly the three ids.
- A4 `find-by-title`: a fresh session with no cache finds the artifact by its title.
- A5 `delete`: the agent deletes one note; a later list has two. The approval prompts per delete are counted.
- A6 `worker`: a child session started as a worker keeps and lists a note in the same artifact.
- A7 `other-machine`: a session in a new container (the retro case) reads and deletes the worker's note.
- A8 `no-tools`: in print mode with the artifact tools off, the agent finds no artifact tool. The case checks
  that the notes stay in the local log.
- A9 `terminal`: A2 and A3 in the terminal UI; "not run" if the CLI has no artifact tools there.
- A10 `copilot` and `acp`: from documentation.

The suite of `se/` stays green and unchanged.
