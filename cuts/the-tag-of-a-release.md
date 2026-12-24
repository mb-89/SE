# Only v<major>.<minor>.<patch> is the tag of a release

- **What is different:** a tag such as `vv1.2.3` is no release of a component any more. The same holds for a version in `se.lock` that begins with a `v`: SE chooses it again.
- **For whom:** nobody today. Only `Components` and `Pin` read release tags, and no program calls them yet (issue #2500).
- **The harm:** two tags of one version. `vv1.2.3` counted as 1.2.3, but SE then asked the remote for `v1.2.3`. Where only `vv1.2.3` was there, the setup stopped with "couldn't
  find remote ref".
- **The one rule:** a tag counts when it is what SE itself writes for the version.
- **What is lost:** nothing that worked.
- **How it comes back:** take the comparison out of `parseVersion`. Then two tags can be of one version again, and `best` has to try both.
- **Test:** `TestOnlyTheTagOfAReleaseCounts`.
