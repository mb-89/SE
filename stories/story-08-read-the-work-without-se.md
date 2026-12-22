---
kind: story
id: Story 8
title: "read the work without SE"
traces: [Without an agent]
---

# Story 8: read the work without SE

**Want**
As a user, I want to read and pass on my work with any tool, so that it never depends on SE.

| You do | SE does |
|---|---|
| Open the project in Obsidian, or hand it to another agent or framework | Has written every document as Obsidian-compatible Markdown, linked, so nothing of SE is needed to read it |

## Usage

### Open the project in Obsidian, or hand it to another agent or framework
```shell
obs --source docs/manifest.md --adapter obs-html --destination out.html
# expect: exit 0 with SE removed from the machine
# expect: no broken link
```
