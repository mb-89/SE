# fix-r2: round 2 review findings 3, 4, 5, 6 (part), 8

- #3: `se push dev` with uncommitted tracked changes puts them aside (new git operation `Stash`/`Unstash`, contract
  test on fake and real), checks and pushes the committed state, gives them back, and ends "; N files stay
  uncommitted: ...". A refusal gives them back too. `se push release` still refuses uncommitted changes (C32 says
  nothing of them).
- #4: a push the remote refuses answers "merged <id> into main: checks ..." plus the warning "...; not pushed: ...".
  Go tests for C18 e1 (behind) and e3.
- #5: `refuseRelease` logs `suite-only=<ids>` on the findings refusal too.
- #8: `install.Upgrades` (shared with `RUNME setup list`); the session start adds "upgrades: ...; run RUNME setup
  upgrade". No release source (nil) or an error: no line.
- #6, only in part: the session start skips the OS suite when an se-009 of `os/<name>` is kept (E6.open_findings).
  Parked: the background run. It needs E7's `se test --suite os --background` (not built; testsel and the registry
  are outside this item) and a programs fake whose Detach runs the detached se command before the start returns
  (the notes of S1.r4 and F40.vb say the fake's background suite ends first); a Detach now turns 7 memory cases red.
  The kept result is keyed by OS only: the finding se-009 does not name the release.
- Real mode: F15.v, F15.vb, F15.vg, F32.v, F40.vd, S5.r3 fail before and after this item (same set on the base).
