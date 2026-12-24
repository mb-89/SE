# For the owner: state and keep

1. **Two readers of the settings.** `se/internal/state/setting.go` and `se/internal/settings/resolve.go` both work out which value of a key counts: 300 lines beside 360.
   The one in `state` is there because a hook has no time to compile the schemas in CUE. With one reader a rule on settings stands once. Lost: time at each hook,
   unless the types of the keys are kept beside the program. It is a build of its own, not a cut.
2. **The start of a step in the program.** The second half of `target` in `se/internal/app/target.go` says how a step begins, and `after` in `state/session` says nearly
   the same for the next step. Joined in `session`, the program would name seven things less of `state`. No line goes with it, so it is left.
