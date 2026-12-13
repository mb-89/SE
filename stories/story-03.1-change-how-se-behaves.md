---
kind: story
id: Story 3.1
title: "change how SE behaves"
---

# Story 3.1: change how SE behaves

**Want**
As a user, I want to change how SE behaves while I work, for this chat or for the project, so that a half-finished or wrong part never blocks me.

| You do | SE does |
|---|---|
| Type a settings command in the chat for this chat: the level of a monitor's finding, a rule, or a value | Changes it at once, logs it, and keeps it until this chat ends |
| Type the same command for the project | Writes it into the project's marker file, records who changed it, when and why, and lists it at each session start |
| Ask what is set | Shows each setting that differs from SE's default, and where it comes from |
| Change any setting, also to override a guard, or every guard at once | Does it. Only your command changes a setting, never the agent. The defaults are SE's advice; a change is your call. Each override is logged, and the retro reads it |
| Add a component for the project, or switch one off that it does not use | Loads only the components the project chose. Your own components stay in your own repository |
