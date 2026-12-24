# Two functions that no program calls yet, and that stay

`SetTrust` and `Accepts` in `se/internal/sedoc/modules.go` were gone for a while on this branch. They are back, with their tests and the case in `keeps_test.go`: issue #2744 plans both.

So nothing is cut here. `Registry.Code`, which refuses the code of a module that nobody trusts, was never cut.
