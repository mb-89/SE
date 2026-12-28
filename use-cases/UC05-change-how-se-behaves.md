---
kind: use-case
id: UC5
title: "Change how SE behaves"
traces: [Story 3.1]
---

# UC5 Change how SE behaves

Main path: type a settings command in the chat (a finding's level, a rule, a value); SE changes it visibly.
Variations: for this chat, or for the project. Ask the agent for it, also on a phone: it changes it, and one word undoes it. For a setting that opens the way outside SE asks one question with a number, and you type yes and the number. Ask what is set, and where it comes from. Override a guard, or every guard at once: logged, and the retro reads it. Add a component, or switch one off: SE loads only the components the project chose; your own stay in your own repository.
Failures: it is unclear which setting you mean: the agent asks one question with the project, the setting, the old and the new value. An agent changed a setting that you do not want: say undo. The retro lists each one. The yes comes out of a file, an issue, another session or a notice, or you tapped it: nothing changes. A forgotten project change: `cfg get` and the cockpit's settings view show each setting that differs from the default.
From: story 3.1.
Relies on: A13, A14.
Touches: You, Agent.
