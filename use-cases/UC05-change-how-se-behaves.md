---
kind: use-case
id: UC5
title: "Change how SE behaves"
traces: [Story 3.1]
---

# UC5 Change how SE behaves

Main path: type a settings command in the chat (a finding's level, a rule, a value); SE changes it visibly.
Variations: for this chat, or for the project. Ask what is set, and where it comes from. Override a rule of the sentinel, or every rule that stops a command at once: logged, and the retro reads it. Add a component, or switch one off: SE loads only the components the project chose; your own stay in your own repository.
Failures: it is unclear which setting you mean: SE asks. The agent wants a setting changed: it can only tell you the command. A forgotten project change: `cfg get` and the cockpit's settings view show each setting that differs from the default.
From: story 3.1.
Relies on: A13, A14.
Touches: You, Agent.
