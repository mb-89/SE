---
name: new-dependency-license
description: 'A branch that adds a dependency names its license in the field report: the SPDX id, the file and version it was read from, and what the binary links of it. Read it before you add a dependency.'
---

A branch that adds a dependency names, under Decisions, its license as an SPDX id and where it was
read (the `LICENSE` file at the pinned version), and that of each part the build links, such as a
grammar or a bundled library. Right: "`MIT`, read in its `LICENSE` at v0.57.0; only the Python
grammar is linked, the GPL ones are not". Wrong: naming the dependency and its age but not its
license, so the integrator has to ask before it can admit it.
