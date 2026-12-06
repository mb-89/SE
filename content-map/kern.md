# kern (the Go core SE builds on)

Repo: `/home/user/mb-89/kern` (`main` = `origin/main`, 99 commits, 2026-11-13 to 12-04).
Fetch: `git -C /home/user/mb-89/kern show <ref>:<path>`.

## Identity and history

- Born **inside SE** on 11-13 (first commits "Integrate feat/kern-index-from-go-line-20261113: The Go
  core, kern, starts with its index: the Go line's index from commit `ff01204`" — i.e. from SE's
  October Go line). While in SE it was tagged `kern-v0.1.0`..`kern-v0.14.0` in the SE repo.
- Stands alone at `v0.14.0` (`45c30ee`, 11-17 "Stand kern on its own: CI, release, se.toml and AGENTS.md").
- Its design document is SE's `docs/go-core.md` ("until kern owns its contract", README).
- Every commit is an "Integrate <branch>: <one-sentence outcome>" squash; the sentence is the change's requirement.

| Tag | Date | What made it a major |
|---|---|---|
| v1.0.0 | 11-22 | time is an I/O module (clock component), no timers in components |
| v2.0.0 | 11-23 | GitHub writes only via filled templates |
| v3.0.0 | 11-24 | an I/O module does no I/O unless wired; request/command name clash refused |
| v4.0.0 | 11-29 | module path carries the major (`kern/v4`) |
| v4.12.0 | 11-30 | pull-create/update pass the template gate |

Remote branches (side work): `fake-etag-hashes-body`, `github-reads-comments`, `hooks-door`,
`hot-test-through-proxy`, `release-proves-api-and-consumers`, `retro-due-20261129`, `ccr-*`.

## Documents (all `main:` unless noted)

- `README.md` — one-line smoke test; what kern is (index of names, NATS bus, host; one writer per name; fakes + contract suite).
- `AGENTS.md` (91) — rules for agents: Tests, Hooks, The neutral home, The release, The landing, What belongs in kern, **Learnings** (accumulated one-liners).
- `docs/layout.md` — folders.
- `docs/host.md` — the host process, start, **catalog check's budget**.
- `docs/mcp.md` (262) — the MCP door, served outputs, **the tool list's size**, agent tools, what is refused, hooks door.
- `docs/components.md` — filled templates, Python components, files.
- `docs/language-server.md` — one checker served over LSP; templates; generated files.
- `docs/tests.md` (308) — the suite, expectations, hot tests, pending expectations, forbid lists.
- `docs/release.md` — release, major in path, the battery, template, branch cleanup.
- `docs/upgrading.md` — per-major upgrade notes (kern 1..5).
- `docs/retro-2026-11-22-to-24.md` (975) and `docs/retro-2026-11-24-to-29.md` (1,203) — **retros** in SE's retro form:
  field feedback, collect (sizes, landed issues, rule checks, metrics), table of what happened,
  the standing questions (incl. "Has the process gone stale?"), classes and homes, the person decides.
- `components/*/README.md` (clock, files, github, hooks, lsp, session), `template/AGENTS.md`, `template/README.md` (new-application template).
- Config: `se.toml`, `release.toml`, `generated.yaml`.

## Worth knowing for the concept book

- Architecture of a "core with components reading/writing names" (ch. 4): `README.md`, `docs/layout.md`, `docs/components.md`, SE `docs/go-core.md`.
- Doors / I-O isolation: `docs/mcp.md#What is refused`, commits "io-modules-forbid-what-they-replace" (`7272d0a`), "io-defaults-and-name-clashes" (`f08764d`).
- Testing: `docs/tests.md` (expectations between modules, hot tests), commit `6e247b5` "No kern test waits on wall-clock time".
- Shipping: `docs/release.md`, `docs/upgrading.md`, commit `95c78fa` "A kern release refuses an unmarked break and passes its consumers' tests before its tag".
- Lessons: the two retros; `AGENTS.md#Learnings`; retro 11-24..29 "Has the process gone stale?" (worker still asked to time the suite although retro #56 decided against it).
