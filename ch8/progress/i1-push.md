# i1-push: push to dev and to release

- Built: `se push dev` (E8, `land.PushDev`, was `se land`): trailer `SE-Push-Dev: <n>`, "pushed <id> to <dev>: ...",
  "; no remote: the merge stays local", a failed push is the warning "merged <id> into <dev>; not pushed: ...";
  the work branch is checked out again. `se push release` (`land.PushRelease`, was `se release`): runs from any
  branch, merges the dev branch into `release.branch` (E8 setting, default `release`) on a detached commit, checks
  that tree with project settings, runs the release suite, prints the report (also when it refuses), asks
  "Push and tag? [y/N]"; on yes commits `.se/releases/<v>.toml` (release/1), moves and pushes the release branch,
  tags its tip, pushes the tag; then checks out the branch of the call again. `se land`/`se release` are gone.
- E6: rule doc-001 (broken Markdown link, warning; `checks/links.go`); Markdown files get the file rules after
  Vale. Guard: the hand push is step `push-dev` ("push to dev by hand: ...", remedy `se push dev`); A8 names
  `se push dev`. A hand push of the release branch is step `push-release` (default refuse, remedy `se push
  release`); the guard reads `release.branch` (declared by E6 and E8 with the same default). E7: `// se: suite-only` test files run only in the release suite (`-skip` at a push to dev);
  the release suite reuses passed results with the same inputs (`Outcome.Reused`, "tests: N run, M reused").
- Git port (integrator's go): `FastForward` makes a missing branch at id (the first release branch); the real
  `Commit` gives the C41 excludes only when a named folder holds a local path (git adds no file of a new folder
  named by itself when any exclude is given).
- Still red: F15.v and F15.vb (their `unchanged` lists lack `.se`, which every run writes: op log, findings,
  results), F15.vb and F15.vg (se-004 for se.toml committed without SE-Setting; i6 removes it, C04 use 6), S5.r3
  and S5.r3b (their `unchanged` lists lack refs/remotes/origin/release, which the push moves; C7.v names both
  forms), Q9.v (the shell door's chat rewrite, i5), F15.vh (se retro stops at "no session log", i4). A release stopped by a failed suite-only test logs suite-only=<ids> (E9 reads it for the overhaul). The release report ends with
  "tested on: <os>" from the OS door; the release branch is prepared before the question, also for a no.
- Next worker: E9 `learn.RetroDue` still counts `SE-Landing` (i4). Pushes with uncommitted changes (C18 use 4: needs a
  temp worktree in the git port) are not built; uncommitted tracked changes are still refused.
