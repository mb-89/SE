# Chapter 1 · 1.4 Prior art

## Our own: quack v1–v5 and SE

Worked: templates the agent fills; they enforce the shape and tell the agent what to do. Delegation to a few Claude sessions.

Unclear: the deterministic engine.

Failed: each ground down when we did too much with it. Guardrails slowed us and broke the tools (SE table at the top).

## External, to use or learn from

- Spec frameworks: Spec Kit, OpenSpec, Kiro, Tessl, BMAD. Closest to us: Kiro's EARS requirements, BMAD's architect agent.
- Their critics name our failures: heavy workflows, unread markdown, ignored specs.
- Agents assume instead of asking, and overbuild (Ambig-SWE; HumanEvalComm; 33k agent PRs, MSR 2026; Anthropic's own docs).
- Stating what the output must do helps; format alone barely does.
- Against rule bloat: re-test rules on each new model, delete dead ones.
