# Six packages say what they ask of the doors, and take no more

**What is different.** These packages took all of `sio.IO` or the whole port of Git, and used a small part. Now each names its part, so a change of another part of
the port of Git does not reach it.

| Package | Took | Takes |
|---|---|---|
| `vc` | `sio.VersionControl`, 50 methods | `vc.Git`, the 26 that it calls (`vc/git.go`) |
| `settings`, for the components | `sio.IO` | `settings.Doors`: the files, and four calls of Git |
| `private` | `sio.VersionControl`, `sio.IO` | `private.Git`, one call; the files, the home folder and the environment |
| `sentinel/line`, `pages/data` | `sio.VersionControl` | one call each |
| `cli` | `sio.IO` for one path, `NotChecked` for one text | `sio.PathIn`, `sio.Missing`: pure functions |

**For whom.** For a developer only. The private check before a push reads the same commits and stops the same sends: only the types of its arguments changed.

- **The harm that the wide types prevented:** none. They spared the package a list of what it asks.
- **The one rule that would do:** a package names what it asks of Git, and only what hands the doors on takes `IO`.
- **What is lost:** a new question of `vc` to Git now stands in four places and not in three: `vc/git.go`, `io.go`, the real door and the fake. The compiler names the one that is missing.

**What the number does not say.** Who changes the arguments of a call that `vc` uses still changes `vc`. The reach no longer counts that. Of the 15 commits among
the last 200 that changed `io.go`, one also changed code of these packages, and that one gave a word another name everywhere.

**How it comes back.** `git revert` of the commit.
