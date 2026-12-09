**CR-9: foreign projects and owned paths follow the requirements** (9 Dec 2026)

State: asked for by the person at the gate 8 preparation ("we need to be able to work on foreign projects"). The requirements do not change. The allocation, the design and the code drifted from them, and this CR brings them back.

## Decisions
| # | Requirement | Change | Decision |
|---|---|---|---|
| K1 | UC6, F13, Q3 | ch5 Q3 allocation; E6 principle and behaviours; C29 uses 4 and 9 | In a foreign project (a repository without `se.toml`), the agent works as usual: the guard does not fire, allows every call and logs nothing. SE writes no file of its own there and makes no commit unless the person asks (Q3). SE's own writers (checkpoint, landing, release, house rules) still refuse there and name `se new` (C02, C14, E8; unchanged). With no repository, the same holds. Replaces CR-7 G3 and CR-8 H3. |
| K2 | UC6, Q3 | C25 use 3 | The session start in a foreign project says once what SE does there: "foreign project: SE follows the house rules and writes nothing of its own here; se new makes it an SE project". |
| K3 | Q3 | E6, the fix-L guard | The agent may run `se new` in a foreign project, from the shell or over `se mcp`: it is the person's ask, passed on by the agent. `se new` in a folder that is not empty keeps the project's layout and adds only SE's missing files (CR-8 H2). Where SE's layout does not fit the project, the agent uses judgment and keeps to the house rules; it does not rewrite the project. |
| K4 | C36, Q3 | 6.2 designs (`owns` and the new `code`), the files module's owner table | Each design names two kinds of paths. `owns`: the paths it owns in the person's project (`se.toml`, `.se/...`, `docs/...`, `.gitignore`, `.vale.ini`, `registry/`, `process/`, `AGENTS.md`, `lefthook.yml`, `cliff.toml`, `modules.toml`). `code`: the folders of SE's own source and installation (`cli/`, `checks/`, `hooks/`, `land/`, `learn/`, `testsel/`, `skills/`, `rules/`, `agents/`, `templates/`, `styles/`, `install/`, `apm.yml`, `apm.lock`, `justfile`). The code folders are never paths in the person's project, so a file of the person in `cli/` has no SE owner. |

## Not decided here (backlog, next session)
- The number of SE code folders (12 plus 3 files) breaks the rule of 5. Group them.

## Ripple
| Chapter | Change |
|---|---|
| 5 | Q3 allocation text (`ch5/allocation.json`, `ch5/chapter5.md`) |
| 6.1 | C25 use 3; C29 uses 4 and 9, and its notes |
| 6.2 | E6 principle, behaviours and Q3; every design: `owns` and `code` (`ch6/designs.py`, `ch6/pages.py`, `ch6/check62.py`) |
| 7 | C25.u3, E6.b2 and E6.b3 rewritten for the new text (red); C29.u4 and C29.u9 kept (pass) |
| 8 | fix-N: the guard, the session start, `se new` from the agent, the owner table |
