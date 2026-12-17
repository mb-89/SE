---
id: AB5.8
title: Band row shows no stray button labels
group: AB5
serves: [MS1]
in: [AB5, AB5.4]
where: [se/internal/agent/statusbar/mod/hooks/register.tsx]
estimate_min: 20
---
# AB5.8 Band row shows no stray button labels

Outcome: the status band row in a terminal shows only SE's text, with no stray `[+] [-]` labels.

Bottom line: there is no stray label. `[+]` is SE's dashboard button (DEC-U61). `[-]` is Claude Code's own collapse
mark for the band, drawn by the engine outside the mod's columns; no mod can remove it. I changed no code.

## For the person

- **Outcome not reached as written, and it cannot be:** the `[-]` belongs to Claude Code. The card allows "or name why
  they belong": that is the result.
- `[-]` collapses the whole band (also ctrl+x ctrl+a). SE's `[+]` opens SE's dashboard rows.
- If the pair reads badly to you, SE can change its own label (for example `more`), or drop the button and use the
  engine's collapse alone. Your call; I kept `[+]`, which you blessed in AB5.

## Evidence

- AB5.4's terminal test (`se/cmd/se-hook/live_test.go`, `TestRealBandShowsTheHubDown`, `SE_REAL=1`) with the screen
  kept (`SE_KEEP_LOG`): the row ends `… C??   [+] [-]`.
- With SE's button labelled `[SHUT]` (a test build, not committed): `… C??   [SHUT] [-]`.
- With SE's button removed (a test build, not committed): `… C??          [-]`.
- The mod API (Claude Code 2.1.351, `AbovePrompt`): "of its own the engine draws a `[-]` beside the tree"; "The person
  collapses the band (ctrl+x ctrl+a, `[-]`)"; `bodyColumns` is the width "less the engine's five at the right end
  … the five hold the `[-]`". No prop or hook hides it.

## Design output

### For the person

- No code change. The finding above is the output.

### Findings

1. The card's wording ("no stray labels") rests on a wrong guess about `[-]`. → no issue: answered here.
2. SE's own `[+]` beside the engine's `[-]` may read as a pair. → mb-89/SE#2748 (the person's call above)

### Decided without a person

- Keep SE's `[+]`. Sure: medium.

### Time

- **Work:** 15 min (three terminal runs, the API). **Overhead:** 5 min. **Lost:** 0.
