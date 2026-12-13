---
kind: story
id: Story 2
title: "start a project"
---

# Story 2: start a project

**Want**
As a user, I want to hand SE an engineering problem in my own words, so that it leads me to good design input and output.

| You do | SE does |
|---|---|
| Start a new session in your harness and pick SE as the agent | Boots and identifies itself, so you see it is running |
| Describe your problem freely | Loads only the guidance and tools the work needs, so the session is not filled with the rest. For something new, it creates a Git repository for the project |
| Answer its questions and make the decisions it asks for | Guides you with its guidance and produces outputs, kept lean: no code or prose that no requirement needs. While you work, it warns where an output breaks a guardrail, but does not stop; work reaches the default branch only while no error is open |
| Ask how SE works, at any point | Explains the guidance it is following |
| Stop whenever you like | Has everything that must persist in the project's repository |

Assumes: your harness can load SE as an agent; today Claude Code.
