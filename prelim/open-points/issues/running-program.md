---
template: work-item
template_version: 2
kind: defect
element: Install
serves: [Q3.a, Q5.c, Q8, F10.b]
blocked_by: ["#3059"]
where: ["se/internal/testkit/", "se/internal/install/", "se/internal/state/", "se/internal/hub/", "se/internal/agent/"]
refs: ["branch provisional/test-leftovers, commit a2bebe9f6", "branch provisional/MOD1.12-windows, commit f417358c5: the repair of the folder"]
corrects:
inherited:
guidance: [work agent, Go code, error messages]
design_api: true
design_trivial: false
implementation_api: true
implementation_trivial: false
noticed: a folder that you deleted stays away, and a damaged SE names a way out
design_model:
implementation_model:
estimate_min: 240
---
# SE leaves nothing behind and locks nothing up

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-29 | Card |  | Made from the open points. |

## Overview

**What it is.** Four small faults of the program that runs behind SE. One agent repairs them in one go.

**What changes for you.** A folder that you deleted stays away, and a damaged SE names a way out.

**What you decide.** Nothing now.

### For the builder

#### 1. A test run that was cut off

**What happens.** The tests with the real programs start a hub and folders of their own. When such a run is cut off, by a time limit or by a session that ends, the hub and the folders stay. The next run can meet them.

**What is built.** One commit on `provisional/test-leftovers` (a2bebe9f6): the next run of these tests ends what the last one left, and removes its folders. Its own test passed, and one try with a real hub worked.

**What is missing.** The run by impact, a second reader, and the join.

#### 2. A project folder that you deleted comes back

**What happens.** You delete a project folder in the moment in which the status bar looks at it. The bar then writes its small file and makes the folder again.

**What is known.** The fault is in `main`, on Linux too. The repair is about ten lines with a test, part of commit f417358c5, which was made for #2760. The rest of that commit is not needed.

#### 3. A damaged installation stops each push

**What happens.** At the start of a session SE looks at its own installed parts. When one is damaged, the finding is critical, and then every push is refused until somebody repairs the installation. On a phone nobody can: the repair is a command in a shell, and the permission check of a running session refuses an install.

**What is right about it.** A guard that is not there cannot guard. So a push without a word would be wrong, too.

**To design.** Which damage is so grave that nothing may go out, and which is not. What the message says in a session that cannot repair: start a new session, whose setup script installs SE anew. A push into the shared branch stays refused until the guard is there again.

#### 4. A copy of another program's requests

**What was found.** The hub is the part of SE that carries the messages between its parts. A program that has the token of a project can ask the hub to keep a copy of messages in a stream of its own, also of requests that are not meant for it. It could read there what another part of SE was asked.

**What this is not.** The token guards against a mistake and not against malice: whoever can read your files can read more than this. Nobody has seen it happen.

**What to find out first.** Which programs have the token today, which of them SE did not write, and whether the hub can forbid new streams to all but SE itself. When it can with one setting, that is the change. When it cannot, the help says so in one sentence, and the issue closes.

Outcome: each of the four is repaired with a test, or the help says why it stays.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | The running program is clean. |
| O2 | Which checks show it is done? | yes |  | Q3.a: after a cut run no hub and no folder of it is there, and a deleted project folder stays deleted. Q5.c: the remedy of a damaged installation works in the session where it stands. F10.b: a missing guard still stops a push into the shared branch. Q8: a stream that SE did not declare is refused. |
| O3 | Do the run flags follow the criteria? | yes |  | The design needs nothing from the person while it runs. Nor does the implementation. Not trivial: how far the hub can refuse a stream is not known. |

Bottom line: SE never makes a mess that you have to clear.
