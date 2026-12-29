---
id: IF1
template: se-std/item/requirement
kind: requirement
type: interface
qualities: ["compatibility: interoperability"]
phases: ["4", 5a, "8"]
from: [UC1 to UC9, UC11 to UC16, DEP1]
---

Agent. SE shall work with the person's agent (Claude Code, local or in the cloud) through its harness:

a. Tools: SE offers its tools through MCP, generated from the one registry.

b. Hooks: SE takes the harness's events: session start, before and after a tool call, compaction, session end.

c. Guidance: SE gives the agent only the guidance and agent files that the step needs (F8).

d. Child sessions: SE starts delegated work as child sessions with a brief, and takes back their DONE and field report.

e. Transcript: SE reads the harness's transcript for times, commands and tokens (F22.a).

f. Notes: SE keeps notes in a session artifact where the harness offers one (F54.b).

g. Registration: SE registers with the harness at install and removes itself at uninstall.

## Verification

Test per facet against the harness fake; one demonstration in a real session. Definitions: chapter 6.1

## Why

The agent does the work; SE steers it through the doors the harness has

## Adds

The harness channels SE uses: MCP, hooks, child sessions, transcript, registration

## Proposed, not decided

Agents changed the text in later commits. No person decided on what follows, so it is no part of the requirement above.

- `280ab2b08` (22 December), From: UC1 to UC9, UC11 to UC16, DEP1, every; c: UC4, Guidance; d: UC4, Efficiency. The commit says of itself that the person did not bless it.
