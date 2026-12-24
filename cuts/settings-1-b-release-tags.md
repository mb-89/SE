# A release tag has one form

**A person hardly sees it:** a tag of a component such as `vv1.2.3` or `v 1.2.3` counted as the release 1.2.3. It counts as none now.

- **The harm it prevents:** two tags with one version, of which SE takes either.
- **The one rule:** a release tag is `v<major>.<minor>.<patch>`, as the refusal and the comment say already.
- **What is lost:** a component whose only release has such a tag. Then SE could not read the release, for it asks for the tag `v1.2.3`.
- **Back:** `parseVersion` in `settings/components/components.go`.
