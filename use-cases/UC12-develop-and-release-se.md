---
kind: use-case
id: UC12
title: "Develop and release SE"
traces: [Story 9]
---

# UC12 Develop and release SE

Main path: in SE's own repository, describe new work. SE works on itself as on any SE project and merges the work into the default branch when its checks pass. Start a release: SE runs the release suite, then publishes the release and its pages.
Variations: an overhaul instead of a release.
Failures: the release suite fails: SE names the failing cases, and the release waits.
From: story 9.
Relies on: DEP3.
Touches: SE developer, Agent, Version control and its host.
