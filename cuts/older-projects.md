# Bringing a project of another SE to the one that is here

- **Goes:** the part of `se new` with no name that lists what another SE changes, asks once, moves the documents to the templates of now, renews the
  old keys of `se.yaml` and writes the version (`se/internal/state/renew.go`, half of `here` in `new.go`), the line at the start of a session that
  the project is on another SE, the option `--yes`, and the request `doc/move` (`se/internal/sedoc/move.go`). 312 lines of program less here, and
  145 outside.
- **Level:** 2, "Moving a project to a newer SE" in `features.yaml`.
- **Who loses what:** the owner of a project that an older SE made. Nobody says that the versions differ. The agent writes the new version of a
  template into a document by hand; the refusal of an old document names the line. The old keys of `se.yaml` move with `se cfg renew`, as before.
- **Stays:** `se new` still adds what an SE project lacks in a repository, and a new project still names the SE that made it.
- **Sentences that no longer hold:** Q6.v on the way from one SE to the next (the cases Q6.va and Q6.vb now show only that the state of the steps
  is read on both), F4.d on the version of a project that comes along.
- **Comes back:** `git revert` of this commit.
