---
id: MOD1.15
title: Test module
group: MOD1
kind: test
serves: [DEC-U88, MOD1 T9, MOD1 T10]
in: [MOD1.9.3, MOD1.11, MOD1.12, MOD1.13]
where: [se/internal/module/testdata/echo/, se/tests/modules/]
estimate_min: 120
---
# MOD1.15 Test module

Outcome: an agent adds the `echo` module by writing one folder and one line under `components` in `se.yaml`, and
SE takes it in with no change to the core or to any shared file (MOD1's outcome).

Bottom line: `echo` lives in `se/internal/module/testdata/echo/`, as MOD1 describes. It has one command, one
parameter, one guard rule, four ports, one owned path, one help topic and one error ID. Two acceptance tests close
MOD1: T9 installs `echo` from its folder and drives it through the command line; T10 scans the core packages for
module names. Both need the move cards that are not built yet: MOD1.9.3 (commands send requests), MOD1.11
(installed module folders), MOD1.12 (module programs) and MOD1.13 (module entries in `se.yaml`). One point needs
you: P1.

## For the person

1. **P1 When to build it.** **Recommended:** build MOD1.15 last, after MOD1.9.3, MOD1.11, MOD1.12 and MOD1.13 are
   merged, so that T9 and T10 go green in the same commit that adds them. Rejected: add them now as red tests; the
   suite of night would stay red for several cards.

## The module

| Part | Value |
|---|---|
| Command | `echo` (places shell, session, tool); it calls the port `say` |
| Parameter | `prefix` (text, default `>`), set in `components.echo.config` |
| Guard rule | `echo --loud` is refused, with ID `echo.loud`, cause, expectation and remedy |
| Ports | `say` (answer request answer, `echo/say`), `last` (out state, `echo/last`), `settings` (in settings, `settings/effective`), `log` (call log answer, `log/append`, optional) |
| Owns | `.se/echo/`, format `echo/1`, local |
| Help | one topic, `echo` |
| Program | `echo`'s own program in its installed folder, started by the module host (MOD1.9.2) |

The catalog of the test adds `echo/say` and `echo/last` to SE's catalog with `contract.CompileWith`; a new name
is a core change (MOD1 D1), so SE's own catalog does not get them.

## Tests

- T9 `TestEchoFromItsFolder` (MOD1): `echo` is installed from its folder into a planted `~/.se/modules/echo/` and
  named in `components`. The hub starts it. `se echo hi` answers `> hi`; `se cfg get echo.prefix` gives `>`; `se echo
  --loud` is refused with `echo.loud`; `se help echo` shows the topic.
- T10 `TestCoreNamesNoModule` (MOD1): a source scan of `se-hub`'s packages finds no module's name and no import of a
  module package.
- Nothing outside `se/internal/module/testdata/echo/` and the two tests names `echo` (a scan in T10).

## Open

- P1 above.
