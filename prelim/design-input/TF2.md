---
id: TF2
title: "Tool files as modules: one wrapper"
status: planned
element: Hub
kind: port
serves: [F65, F66, F67]
in: []
---
# TF2 Tool files as modules: one wrapper

## Bottom line

A tool file is a whole tool in one HTML file. SE reads its manifest, checks its hash and offers its commands. One
wrapper does this for every tool file. It is planned: the design waits for the person, and nothing is built in SE.

## What it covers

- F65: the flow tool is the first tool file. Its builder refuses a file that breaks a rule, and so does SE.
- F66: a tool gets its commands in the shell, in the session and for the agent from the manifest of its file. An entry in
  `se.yaml` pins the file by version and hash, and the hub starts it.
- F67: the settings and roles of a tool are planned with TF2, and are not yet in its design.

Of F66.c it covers one half: a tool in the list of the project
starts with the hub. That SE has no built-in modules is other work.

The design stands in the issue of this package (#2936).
