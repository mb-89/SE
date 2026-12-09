# i6-start (session start, guidance, explain, answers)

- Built: the session start answers first "SE 7.2.0, a systematic engineering agent. Docs: <link>" (`state.Identity`,
  C25 use 1), then "mode: SE" and the state; the foreign-project answer is unchanged. `se explain` lists the chat's
  load ledger, or, with none, the guidance of the open steps (C15, no ledger written); no step open is the refusal
  "no step open; explain works once a step starts" (C27 error 1). It says "loaded for this step: ..." either way.
  A certain correction (F33) goes to stderr "se: corrected: X -> x", the answer of the corrected command to stdout.
- Choices: the docs link is `https://github.com/mb-89/SE` (`state.Docs`); no contract names one. With several open
  steps explain lists the notes of each.
- Stuck: Q15.v (suite, real) needs "se: progress: ..." every minute while an operation runs. `sio.Clock` has only
  `Sleep`, which moves the fake clock at once, so a progress ticker would spin and move the fake time under the
  command: the Clock module needs a wait that does not move time (an I/O module change, C8). Q11.v (suite, real)
  clones the `release` branch of mb-89/SE, which the remote does not have yet.
- Left as i3 left them: se-004 as a warning (internal/land TestReleaseIgnoresTheChat expects it; drop with i1-push),
  `learn.Confirms` unused (internal/learn). Neither is in my paths or touched by my cases.
- Counts (pass/fail): memory 50/36 -> 54/32; real 53/39 -> 57/35. Only F33.v, S2.r1, S2.r4, S3.r1 changed.
