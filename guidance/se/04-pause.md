---
name: se-pause
description: 'se: Pause.'
---

## Pause

The switch is the work model's [Pause](../work/scheduling/01-pause.md). While `paused` names
an open pause issue (exit code 1, or an issue its plan lists):

1. Start, dispatch, route and release nothing: no worker, integrator or reviewer session, no
   `start`, no `route`, no message that asks for work.
2. List every live session with the host's session tools, each with when it last wrote: in
   Claude's cloud `list_sessions` (with `mine`) and its timestamps, `list_triggers` for the
   scheduled tasks and the session each last run started (`last_run.session_id`), as trigger-started
   runs are not in `list_sessions`, and `get_session` for a session's status and last activity.
3. Interrupt every working one with `interrupt_session`: each session but this one whose
   `get_session` status bucket is `working`; an idle one is left alone.
4. Report the list to the owner: each session's title, kind (started by you, by a scheduled task),
   status, last write and whether you interrupted it. End with how to resume: close the pause
   issue, named with its link; the next turn then starts as usual.
