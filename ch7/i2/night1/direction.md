---
title: UI direction for SE's pages
---
# UI direction for SE's pages

> [!bluf]
> SE's first iteration builds its pages with obs and obs-html: semantic styles there, concrete values in the style
> repository. Agreed in principle; it becomes a decision when the person walks it.


Agreed with the person in principle, before the night run. To record as a decision when the person walks it.

## Iteration 1 uses obs and obs-html

- SE's first iteration uses the current obs and obs-html. Python, uv, Playwright and Chromium are accepted
  dependencies until the Go port replaces them.
- SE keeps its state readable as an obs vault: one Markdown note per item, with front matter.
- Bases queries stay, so the vault also renders in Obsidian. The filter language (IF4.e) becomes the Bases filter
  grammar plus the reader's global filter.

## A UI is not a document

- obs and obs-html grew around documents, because readers liked pages that look like the documents they know.
  The first idea was the other way round: the page is only one view of normal content.
- A UI page has no page frame. It uses the full width of the screen.
- Views are tabs, not chapters. obs-html already uses tabs in many places.
- The document view stays one view of the same content.

## Live server, else standalone

- When SE's server is there, the page connects to it and shows changes live. No static rebuild and reload.
- When no server is there, the page works standalone with the data it carries.

## Widgets

- Progress bars.
- Choice fields, and field edits that go back to SE.
- One tree renderer for every tree: the process, the dependencies, the skill tree and the learning path, and
  probably the trace.
- The queue stays a table.

## Open

- The bless gets reworked, in obs too. The person leads this; the night run does not change it.
- The page packages (PG1 to PG15) and IF4.e wait for this direction to be written into the plan.

## Later: the Go port

- obs and obs-html get ported to Go, spec-driven and run by SE itself.
- The port declares UIs in Markdown: a grid filled with widgets.
- Live hosting, with server first and standalone otherwise, is part of the port.
- Symbolic maths gets a small algebra core of our own, with the page's numeric solver as the fallback. Units and
  LaTeX to MathML use existing Go libraries.
