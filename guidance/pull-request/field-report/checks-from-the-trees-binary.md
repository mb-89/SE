---
name: checks-from-the-trees-binary
description: 'A check the se binary runs is judged from the tree''s own binary before its failure is blamed on the integration branch. Read it before you report a red integration branch or a failing check of the tree.'
---

A check that SE's scripts hand to the `se` binary (`se hygiene`, `se public-check`) runs the
session's release first, which can be older than the tree it checks. Right: before reporting the
integration branch red, run the check from the tree's own binary (`go run ./cmd/se <verb>` in
`components/`), as CI builds it. Wrong: blame the integration branch for findings only an older
release's checks make.
