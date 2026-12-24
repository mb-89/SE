# Two small packages in front of the hub

- **What is different:** `se/internal/module/sdk` holds what a part needs of SE (`Host`, `Part`, `Caught`, `AtMost`). `se/internal/hub/record` holds the install
  record. 14 packages imported all of `module` for `Host`, and `install` imported all of the hub for the record.
- **For whom:** a developer who writes a part imports `module/sdk` in place of `module`. A user notices nothing.
- **The harm that it prevented:** none. The words only stood beside the program that serves them.
- **What stays:** `module.Host`, `module.Part`, `hub.Component`, `hub.Record`, `hub.ReadRecord` and `hub.VersionOf` are still there as other names of the same things.
- **What is lost:** nothing. The code moved with its comments. The field `parts` of `Component` is `Parts` now, and no file holds it.
- **How it comes back:** revert the commit.
- **A test that changed:** `TestRouterHasNoElements` allows the hub these two packages too. It forbids all others as before.
- **Left as it was:** `se/internal/app` and `se/internal/testsel` import `module` for `Turn`, since other sessions change them now. `testsel/part` follows, with one import.
