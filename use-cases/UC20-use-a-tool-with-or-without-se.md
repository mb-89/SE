---
kind: use-case
id: UC20
title: "Use a tool with or without SE"
traces: [Story 16]
---

# UC20 Use a tool with or without SE

Main path: get the tool as one file. Open it in a browser or run it with Node. Set its settings in the project's YAML file; give each agent its role from the tool. In an SE project, add the tool to the dependencies. SE starts it with the hub and offers its commands in the shell, in the session and as the agent's tools. They are generated from the tool's manifest.
Variations: a project without SE uses the file alone. Another project uses the same file with its own settings and its own additions to the roles. The tool is set up for Claude from its own setup chapter.
Failures: the file breaks the tool contract: the builder or the wrapper refuses it and names the rule. The file's hash differs from the one the project pinned: SE refuses to start it. A setting has the wrong type: the tool names the setting and the type. A part of the setup is missing: the setup check names it.
From: Story 16, use a tool with or without SE (day 2, side story).
Relies on: DEP3.
Touches: You, SE developer, Agent, Version control and its host.
