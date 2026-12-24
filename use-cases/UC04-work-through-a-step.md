---
kind: use-case
id: UC4
title: "Work through a step"
traces: [Story 2, Story 3]
---

# UC4 Work through a step

Main path: SE loads only what the step needs. It does the work itself or through agents of its own while it stays free to talk to you. It asks where it lacks something instead of assuming (for example, for concrete examples of what you expect). It records design decisions and produces outputs. It speaks simple technical English and gets to the point.
Variations: you overrule a proposal: SE follows it. You ask how it works: help shows its guidance. SE stops you and you ask why: it gives the reason and the book section. You meet a term you do not know: SE explains it and links the glossary. You correct SE: the correction holds for the rest of the session, and SE notes it. The next retro decides whether it becomes a rule. Name a value once and use it everywhere; derive other values from it; change it, and every use follows. At a gate, the review writes review notes about later chapters. The next chapter's review reads them, and gate preparation lists each with its state.
Failures: an output breaks a guardrail while you work: SE warns, and keeps going. While an error is open, nothing reaches the default branch, also not a plain push by you or your agent. SE's Git hook refuses, and says how many findings are open. You can override a rule of the sentinel through the settings (UC5). A value links to a name that does not exist: SE reports the broken link.
From: stories 2, 3; ask why (day 3); Gate 1.
Relies on: A1, A5, DEP4.
Touches: You, Agent.
