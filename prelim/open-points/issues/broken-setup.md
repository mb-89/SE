---
template: work-item
template_version: 2
kind: change
element: Install
serves: [Q5.c, F10.b]
blocked_by: 
where: ["se/internal/install/", "se/internal/state/landing.go", "se/internal/settings/"]
refs: ["#3039: SE puts a settings file back"]
corrects:
inherited:
guidance: [work agent, Go code, error messages]
design_api: false
design_trivial: false
implementation_api: true
implementation_trivial: false
noticed: when SE is damaged it tells you what works from where you are
design_model:
implementation_model:
estimate_min: 90
---
# A damage in the installation of SE does not lock up your work

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-29 | Card |  | Written from the open points of 28 and 29 December. |

## Overview

**What happens.** At the start of a session SE looks at its own installed parts. When one is damaged, the finding is critical, and then every push is refused until somebody repairs the installation. On a phone nobody can: the repair is a command in a shell, and the permission check of a running session refuses an install.

**What is right about it.** A guard that is not there cannot guard. So a push without a word would be wrong, too.

**To design.** Which damage is so grave that nothing may go out, and which is not. What the message says in a session that cannot repair: start a new session, whose setup script installs SE anew. Whether you can let one push go with your word.

Outcome: a damaged installation names a way out that works in the session where it was found.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | A damaged SE names a way out. |
| O2 | Which checks show it is done? | yes |  | Q5.c: for a session in the cloud, one at a desk and one that may not install, the remedy of the finding works when it is followed. F10.b: a missing guard still stops a push into the shared branch. |
| O3 | Do the run flags follow the criteria? | yes |  | The design asks the person one thing: may their word let a push go. The implementation needs nobody. Neither is trivial. |

Bottom line: you are never stuck because a file of SE is broken.
