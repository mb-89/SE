# The record of the components and the host of a part stand apart

**Nobody notices it.** No text, no file and no message changes. A change of the hub now reaches 9 % of SE, before 38 %.

- **What is different:** `install` read `components.json` through the package of the hub. So each change of the hub reached the setup and the state.
  The record is now `se/internal/hub/record`.
- The modules took `Host` and `Part` from the package that also joins the hub. These two are now `se/internal/module/sdk`.
- **The harm** that the old place prevented: none. The words stood there because they were written there first.
- **The one rule:** a module imports what it names, and not who serves it.
- **What is lost:** nothing. `hub.Record`, `hub.Component`, `hub.ReadRecord`, `module.Host` and `module.Part` still have their names.
- **One test changed:** `TestRouterHasNoElements` lists what the hub may import. The list now has the two new packages. With the old test this one case is red.
  It still finds a hub that imports a module of SE.
- **How it comes back:** move the two files back into `supervise.go` and `host.go`, and undo the imports.
