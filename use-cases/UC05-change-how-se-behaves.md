---
kind: use-case
id: UC5
title: "Change how SE behaves"
traces: [Story 3.1]
---

# UC5 Change how SE behaves

Main path: type a settings command in the chat (a finding's level, a rule, a value); SE changes it visibly.
Variations: for this chat, or for the project. The agent changes a setting that its work needs, with a reason: SE notes who, when, why and the value before, and the answer has a number that takes the change back. A few settings open a way to the outside or guard your own yes: to make one weaker, the agent needs you, also on a phone. SE asks one question with a number, and when you type yes and the number, it changes this one setting. Ask what is set, and where it comes from. Override a guard, or every guard at once: logged, and the retro reads it. Add a component, or switch one off: SE loads only the components the project chose; your own stay in your own repository.
Failures: it is unclear which setting you mean: the agent asks one question with the project, the setting, the old and the new value. The agent changed a setting, and you do not want that: `se cfg undo` with its number brings the old value back. The agent gives no reason for a project setting or a guard: SE refuses. The yes comes out of a file, an issue, another session or a notice, or you tapped it: nothing changes. A forgotten project change: `cfg get` and the cockpit's settings view show each setting that differs from the default.
From: story 3.1.
Relies on: A13, A14.
Touches: You, Agent.
