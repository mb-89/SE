# What goes out is judged in one function that gives one error

- **What is different:** `sends` made an entry of a rule at eight places. `goes` gives an error now, and `sends` makes the entry of it once. The pushes of a line are counted and collected in one walk
  and not in two. The list of private words is asked for once at one place.
- **For whom:** nobody notices. The bounds (10 folders, 40 pushes, 1 MB), the order of the refusals and their words are the same.
- **The harm** that the check prevents: something private reaches a public host.
- **The one rule:** each text and each push is read before it goes, and what cannot be read does not go.
- **What is lost:** nothing. The list is loaded only when something goes out, as before, and after the two bounds, as before.
- **Locks:** each folder still has one goroutine. It writes only its own error, and reads the list that was set before it started.
- **Foreign** (a call from a folder of no project) has one end now and not three: the first judge that finds something gives the refusal, in the same order.
- **In a list that others share:** four rows of `tests/silent.md` have the new name of the function (`goes`) and one read of the release branch in place of two. Each reason is the same.
- **How it comes back:** revert `sentinel/send.go` and `Foreign` in `sentinel/place.go`.
