# The records, the gate push, the checkpoint and the IDs in fewer lines

- **What is different, inside `se/internal/vc/serve`:** a decision had three types with the same fields, one for the caller and two for its file: one is
  left. The gate push and the report of the resume build their lines in one place. Nothing that #2804 plans is gone, and the words are the same.
- **What a user can see:** when Git cannot say which files changed, the refusal of `se id` expects "an ID is unique in every local branch", as its three
  neighbours do, and no longer "Git says which files changed". A decision file with no front matter or with no end gives one text for both.
- **The harm it prevented:** none. **The one rule:** one type for one record. **What is lost:** which of the two is wrong with a broken
  decision file; no program reads one today.
- **How it comes back:** take this commit back for `records.go`, `gatepush.go`, `checkpoint.go`, `resume.go` and `ids.go`.
