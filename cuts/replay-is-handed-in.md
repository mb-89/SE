# The package state no longer imports the owner of the settings

**A user notices nothing.** After a restart the settings that a person typed in a chat come back as before.

- **What is different:** `state.Restored` takes the function `settings.Replay` as an argument. Its one caller, `Desk.restored` in `app.go`, hands it in.
- **For whom:** a developer. `se/internal/app/testdata/pending.yaml` names the package `settings` at the command `hook` now, because `app.go` imports it itself. `app` needed it
  before too, by way of `state`, where the list did not show it. The list is one package longer, and it should only get shorter: that is the price.
- **The harm** of the old import: one function drew the whole owner into `state`, and so into the checks, the test runner and the landing.
- **The one rule:** the caller that knows both packages puts them together.
- **What is lost:** nothing.
- **What it brings:** a change of `se cfg` reaches 10 % of SE. With the old import it reaches 33 %, and 44 % at the start.
- **How it comes back:** let `Restored` call `settings.Replay` itself, drop the argument, and take `settings` off the list again. The other parts of this branch stay.
