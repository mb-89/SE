# The two fakes say the same with less

- **What is different:** the fake of Git has one walk of a range and one search for what two commits share, where it had four and three. Its IDs of texts are
  the ones of Git. Its answers that need a repository go through one function (`inRepo`), and it finds what a commit builds on with the function of the real door (`behind`). The fake of the repository host keeps what it has in one place and finds a release in one way. Only tests use them.
- **The harm that they prevent:** a test that needs a real git or a real host.
- **What is lost:** nothing: the contract suites run against both as before.
- **How it comes back:** revert `se/internal/io/vcs/fake.go`, `search.go`, `carries.go`, `outgoing.go`, `joins.go` and `se/internal/issues`.
