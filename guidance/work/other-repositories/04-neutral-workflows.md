---
name: other-repositories-neutral-workflows
description: 'other-repositories: Neutral workflows.'
---

## Neutral workflows

A project calls the workflows SE ships as its own plain local copies, `uses: ./.github/...`,
which SE copies into it once ([Workflows](../../../docs/running.md#workflows)); from then on
the project owns each copy and edits it like any other file, and no SE command regenerates or
checks it. No copy calls SE at run time, so no tracked line names SE's owner or ties the project
to SE's version.

The alternatives weighed:

- **Calls of SE's own files** (`uses: <owner>/SE/...@<tag>`), the form before: one host's owner in
  every project's tree, wrong on a second remote. Refused: it breaks the rule above.
- **A call built at run time**: the host reads `uses:` literally, so no expression or origin can
  name the repository, and a reusable workflow cannot be called from a checked-out path.
- **SE as a submodule**: a reusable workflow must live in the calling repository's own
  `.github/workflows`, so the submodule's cannot be called; its URL would name the owner too.
- **Generated copies regenerated at the project's SE pin**, the form until SE#1768: they tied the
  project to SE's version, and a project holds no SE pin (docs/method.md "The workflows").
- **Plain copies made once**, chosen: the project owns them; a later change to SE's file reaches it
  only as a change the project takes, like any outside fix.
