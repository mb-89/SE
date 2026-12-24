# The contracts no longer carry the infos of the plan

- **What is different:** the field `hub.Contracts.Info` is gone.
- **For whom:** nobody. No code read it.
- **The harm that it prevents:** none.
- **The one rule that does it now:** `resolve.Check` gives the infos to who asks for them.
- **What is lost:** nothing. No place showed them before either.
- **How it comes back:** revert the change of `route.go`.
