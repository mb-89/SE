---
id: IF3
template: se-std/item/requirement
kind: requirement
type: interface
qualities: ["compatibility: interoperability"]
phases: [5a, "8"]
from: [UC10]
---

Other tools and agents. SE shall keep its work readable without SE:

a. Documents: Obsidian-compatible Markdown with YAML front matter and wiki links, each link resolving to an existing document.

b. Templates and data: YAML files (C10) that another tool can read with the template alone.

c. Logs: plain text lines with timestamps (Q14).

As defined in chapter 6.1.

## Verification

Test: a link check over a project; open a sample project in Obsidian (demonstration)

## Why

The work outlives SE and any one tool

## Adds

The formats other tools read: Obsidian Markdown, YAML, plain-text logs
