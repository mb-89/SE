# The Git and the GitHub in memory are shorter

- **What is different:** the commits of a range, the ancestors, the commits that a remote has, and the newest common commit each have one function (`span`, `ancestors`, `there`, `meet`). Before,
  three to five calls each had their own loop. The GitHub in memory finds a pull request and a release in one place each.
- **For whom:** a developer who writes a test. Every name that a test calls is still there, with the same answers and the same errors.
- **What a test can see:** the ID of a text in `LogSince` is the one that Git gives (`BlobID`), as in the real door. The number of a file of a release follows the ones of the releases, and no
  longer begins at 9001. No test looked at either.
- **The harm that it prevents:** a double that answers one question in two ways.
- **The one rule:** one walk over the commits.
- **What is lost:** nothing.
- **How it comes back:** take back the changes of `fake.go`, `joins.go`, `carries.go`, `outgoing.go` and of `se/internal/issues`.
