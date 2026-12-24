---
kind: use-case
id: UC9
title: "Improve SE from its own work"
traces: [Story 7]
---

# UC9 Improve SE from its own work

Main path: SE logs each step's time and commands. Say "make a note of this" at any time: SE writes the note in your words, with where it came from. When a worker's work is done, its notes become a field report; both pass the private check first. The notes of your own sessions stay private. They are in a notes artifact where the harness offers one, else on your machine, until a gate or a retro collects them. A retro takes the open notes into its report and deletes them. An agent may close a note when it writes down what became of it. Every 3* iterations, or when you ask, a retro reads the logs, notes and field reports since the last retro. It finds the costliest or most repeated steps and the overridden rules of the sentinel. It then proposes tools and changes. Each of them is a decision that you answer on the issue of the retro, or in the chat where the project has no issues. With issues, SE writes one for each decision that you bless, and builds it when you bless that issue.
Variations: every third* retro, the retro is an overhaul that proposes what to switch off. A session keeps its notes where its harness allows; elsewhere they stay local files.
Failures: a log is missing or unreadable: the retro says which, and works from the rest. A session ends without its field report (a crash, a timeout, an archive): the retro reads its notes where they are kept. Otherwise they are lost. The private check finds private content: it is removed before the note leaves the session.
From: story 7.
Relies on: A16, A19, DEP4.
Touches: You, Agent, Version control and its host.
