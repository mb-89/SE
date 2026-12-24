# The rule of the example takes its level where each other rule does

- **What is different:** the level of `requirement.example` came from a second place, the value `settings/effective` on the hub, after the settings had given one already.
  Now the settings alone give it, as for each other rule. A run of the checks asks the hub once less.
- **For whom:** a person who sets the level of this one rule both in the project and, other than that, in a chat: in that chat the level of the chat counts now, as for each
  other rule. Nobody else notices it.
- **The harm that it prevents:** none that I found: the settings of the project are in both places.
- **The one rule:** one way gives the level of a rule.
- **What is lost:** nothing. `TestARunReadsTheSettingsOnce` asked for one read of the hub and takes none too now; it still fails when each file brings one.
- **How it comes back:** `checkRun.level` in `example.go`, and its call in `checkFile`.
