# Two functions that no program called

**What is different:** `SetTrust` and `Accepts` are gone from `se/internal/sedoc/modules.go`. **For whom:** nobody. Only tests called them, and the list of unreached parts named no issue for them.

- `SetTrust` wrote the trust of a module into `se.yaml`. The person does that by hand, as the help of `se trust` says, and an agent may not.
- `Accepts` checked that a new version of a template takes the examples of an old one. Nothing asked it.
- **The harm that they prevent:** none, for nothing ran them.
- **What is lost:** the case "a trust recorded" in `se/internal/app/keeps_test.go`, `TestSetTrust` and `TestMinorVersionAcceptsOld`. No requirement names them.

`Registry.Code`, which refuses the code of a module that nobody trusts, stays: what only the person may allow is no cut.

**How it comes back:** take the two functions from 2af93f6e3.
