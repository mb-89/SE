# Documentation: the direction (the person, 9 Dec 2026)

Agreed in talk; it goes into the method of chapter 8 when we reach its last steps. Chapters 9 and 10 are not needed if this holds: the output of chapter 8 is the deliverable, the artifact and its documentation, and gate 8 judges both.

- The concept book is the documentation. Its chapter order is the argument a newcomer follows: vision and value propositions, functions and usage, requirements, candidates, architecture, design, tests, implementation.
- Each chapter has a short introduction written by hand; it rarely changes. The rest is queries over what the steps produced (never copies): stories, requirements, options, decisions, contracts, designs, the case matrix, a trace view. Plus a glossary, links and a little boilerplate.
- The book starts with the README. "Start here" links to the user stories, ordered and named by what a person wants to do. The stories are the tutorial and the how-to. Each story row is an acceptance case, so the tutorial is tested.
- Reference material sits where it belongs, as queries: big tables mostly in design and implementation.
- Slideshows come back, as queries over existing content, never copies.
- Format: Markdown, rendered through obs and obs-html. The board was for bootstrapping and goes in a later iteration.
- The build is deterministic. Review: a tool for drift, links and terms used before their glossary entry; an agent cross-reads the written introductions against the queried content; a cold-read agent with only the book checks that a newcomer can follow it (an eval case).
