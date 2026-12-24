# The language server reads the parameters of a message in one place

- **What is different:** one type `params` for all methods, one way to say that something is due (`poke`), and a workspace ends when its last session goes, with no flag beside it.
  When a workspace opens, the paths with findings and the open documents are published in one pass.
- **For whom:** nobody sees it. The messages to the editor are the same.
- **The harm it prevents:** none; it stood twice.
- **The one rule:** `drop` closes a workspace under the lock that also says who shows it.
- **What is lost:** nothing.
- **How it comes back:** `server.go` of the start commit.
