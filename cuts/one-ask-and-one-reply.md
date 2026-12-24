# The ask of a register and the reply of the hub are read in one place each

- **What is different:** The ask on `hub.register` was read in five places, each with its own words. `registerAsk` in `book.go` is the one form, for the hub and for the client. `answerIn` in `route.go` reads each reply; before,
  three functions did. `reach` in `start.go` dials the hub that stands.
- **For whom:** Nobody notices it: a user, an agent and a module see the same words and the same order.
- **The harm that it prevents:** the two sides of the hub do not read each other.
- **The one rule that does it now:** one form for both sides.
- **What is lost:** nothing: the fields and the refusals are the same.
- **How it comes back:** revert the change of `book.go`, `start.go`, `claims.go` and `route.go`.
