---
id: ST1
title: Settings
status: preliminary
element: Settings
serves: [F11, Q10, DEC-7a, C10]
in: [IT1]
review: person
---
# ST1 Settings

## Bottom line

Settings become their own infrastructure element with a lean interface: an element registers the parameters it
needs, anyone reads them with their source, and only actors on the write list change them. Project settings move
from `se.toml` (TOML, against C10) to `se.yaml` at the top level; chat overrides stay local to the chat
and survive compaction.

## Decisions to bless

| # | Proposal | Because | Instead (rejected) |
|---|---|---|---|
| D1 | `Register(Param{Key, Type, Default, Help, Reserved})` at start by each element; `Get(key) (Value, Source)`; `Set(key, value, by, why)`; nothing else | "Register a parameter, read, write; none sees how it stores" (the person) | Today's schema maps with defaults only: no type, help or reserved flag |
| D2 | Project settings are key-value pairs in one YAML file at the top level, `se.yaml`, which also marks an SE project; per-step overrides nest under `steps:`. The description of each parameter is Markdown, one per parameter | "The values are just configuration" (the person, CR-19); YAML (C10) | `se/settings.md` with the values in front matter: settings are no prose. `se.toml`: TOML is a second data language |
| D3 | Layers, highest first: chat override, project, the registered default; each value reports its layer as its source | F11.e, F11.f, kept from iteration 1 | More layers (user, machine): no requirement asks |
| D4 | Reserved parameters (F11.d) can be set only by a person; an agent's `Set` is refused with the command the person can run; the write list of 7a decides who may write the settings item at all | F64, DEC-7a | Trust the agent and log it |
| D5 | Chat overrides live in the chat's local state outside the repository, keyed by the chat id, and are re-read after compaction, resume or restart | F11.b | Overrides in the repository: one chat's choice would reach everyone |
| D6 | Migration: on first start of this version, `se.toml` is read once, written as `se.yaml`, and removed in the same checkpoint | No manual migration (Q6) | Keep reading both |

## Open points

1. **Who is on the write list by default.** Problem: 7a protects settings with a write list in the warm model.
   Risk: medium. Confidence: medium. Proposal: the person, and the Settings element itself acting on the person's
   confirmed request (PG4); no agent.
2. **Typed values.** Problem: today values are bool, int or string. Proposal: add duration and enum, each with a
   CUE schema generated from the registry, so the settings item is checked like any item (PS2).

## What this package covers

Declared: the Settings element, its three calls, the `settings` message on change (MSG1), the settings item's
template. Reused: Items (IT1) for reading and writing the item; the Log for every change (F11.c).

## Settled inputs

DEC-7a, F11 (all facets), F64, Q6, Q10, C10; today's `se/internal/state/setting.go` and `config.go` (layers, chat
layer, the old `/se-config` command) and each element's `Settings()` map (checks, delegate, learn, land, testsel).

## Story

The checks register `rule.links.level` with default `error`. The person lowers it to `warning` for this chat
(`/se:cfg set rule.links.level warning`). After a compaction the chat still sees `warning (chat)`. An agent tries
to set the reserved `push.dev.guard` and is refused with the command for the person.

## Example

```yaml
---
template: settings/1
rule:
  links:
    level: warning
workers:
  cap: 1
steps:
  "3.2":
    tools-first: refuse
---
Lowered link checks while the old book is migrated (decided 14 Dec).
```

## Goals and non-goals

- G1: a registered parameter resolves with its value and source in every layer.
- G2: an agent's change of a reserved parameter is refused with the person's command (Q5); the person's change is
  logged with who, when and why.
- G3: a chat override holds after a compaction, a resume and a restart.
- G4: `se.toml` migrates once, and its values are unchanged after the move.
- G5: removing a guard's parameter changes no other guard (Q10).
- Non-goals: the page for setting changes (PG4); settings of side tools.

## How

`se/internal/settings/` (registry, layers, migration); elements call `settings.Register` in place of their
`Settings()` maps; `cfg` (`/se:cfg`, `se cfg`) is the one settings command and calls the element (DEC-U6).

## Test plan

- G1: a table over the three layers. G2: agent and person callers through the fake harness. G3: compaction, resume
  and restart events in the fake harness. G4: a sample `se.toml` before, `se.yaml` after. G5: remove one
  registered guard parameter and run the other guards' tests.

## Builds on

- **quack5 src/q (layers.go, q.Cfg), src/modules/config, src/modules/settings, spec/design_output/config.md.** Keys declared off the registrations with type, built-in, help and shared; layers built-in, tracked, per box, environment; config show with origin. quack5 keeps the tracked layer in JSON; our pick keeps settings as Markdown items. Keep quack5's resolver, put a Markdown reader under its tracked layer.
- **se1 internal/state (se.toml chat/project/default).** Nothing beyond the layer names; quack5's resolver covers it.

## Sources

DEC-7a, F11, F64, Q6, Q10, C10, `se/internal/state/setting.go`, `config.go`, `se/internal/app/app.go` (schema join).
