---
name: delivery-release-kind
description: 'delivery: Release kind.'
---

## Release kind

A release's kind follows what changed, never the branch name: the worker declares it in the field
report's "Release kind" (patch, minor or major, with a one-line reason), and
[releases](../../../docs/settings.md#project-settings) bump by it. `field-report --draft` only proposes a
kind, which the worker keeps or replaces by what changed.

- **Breaking means major**, as Semantic Versioning 2.0.0 (item 8) defines it: removing or
  renaming a public command, option, field or format, or making an optional field required,
  breaks what depends on it.
- **Below 1.0.0, breaking means minor**, as its item 4 allows: while `se.toml`'s
  `[project] version` (or `release.toml`'s, where it owns the version) is 0.y.z, a breaking
  change raises y, and only the person sets 1.0.0, by hand.
- **The check**: such a report lists each as a `**Breaking:**` line under "Removed behaviour", and
  `field-report --check` refuses it, or a work issue whose "Package kind" says "breaking", as
  patch or minor. Below 1.0.0 it refuses only patch.
- **Public** is what a user of the project relies on: its command-line interfaces, its file formats
  and schemas, and its documented module APIs.
- Otherwise new behaviour is minor and a fix that changes no public interface is patch.
- **Every way in states the kind, and nothing defaults it**: nothing lands on the integration
  branch without stating its kind, whichever way it is merged.
  - A work pull request states it in its field report's Release kind; a landing pull request
    (`integrate`) and a release pull request (`release`) in a `Release-kind: <patch|minor|major>`
    line of their descriptions; the merge itself in its message's one `Release-kind:` trailer.
  - CI's required `check` refuses a pull request into the integration branch whose description
    states none, naming the line to add (`se delivery pr-issues --release-kind`, through SE's
    own action `release-kind`), so GitHub's merge button cannot land it either; a project's own CI
    runs no SE check, so there `integrate` is the one that writes and states the kind.
  - SE's hook judges every merge call against the template `merge-message`, a call without a
    message as the description GitHub takes (the template gate, components/template's package doc, Merges).
  - A landing whose kind is major is refused unless its tree holds the upgrade guide's section for
    the next major version, naming the section to write; `release` refuses the same.
  - No command defaults a kind: `release` refuses an integration that states none and takes a kind
    for it only from `release --kind`, stated with its reason.
- **A change to these rules declares its own kind**: a package that changes how release kinds are
  derived states its kind in its work issue's "Package kind", because its integration runs under
  the rules it replaces (one such package was major by its own new rule, but the old `release-trailer` would
  have released it as a patch).
