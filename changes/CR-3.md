**CR-3: testability: modules behind contracts, I/O modules with block lists, fakes held by contract suites** (8 Dec 2026)

State: open. Enters at chapter 3; feeds forward through chapters 4 to 7 as part of the chapter 7 run.

## The idea
The person's words (8 Dec, during 7.2):
- "the way we write the system, we have modules, the modules have contracts, there are IO modules, these are the only modules that go into the real world."
- "every module can have a block list, so it can block working around the module. That's especially important for the IO modules."
- "the tests run against the modules, and the contracts ... if somebody requests something in a contract, that needs to be reflected in a test."
- "everything that is expensive is only tested once and then mocked ... The IO modules should help with that."
- "See how V5 did it? I think in principle it was good. Maybe it wasn't implemented properly ... if that change ripples, that's fine. We need to get this right the first time."
- "The whole impact-based testing, we have this in, right?"

## What we have
- Impact-based testing: yes. F29 (only affected tests; in doubt not affected; users of a part not affected while its contract tests keep their results), E7 with C19, DEC7 (testmon, Go test cache, Jest). Wave 0 ran A9 today: it holds.
- C6: tests need no person, no model, no wall clock.
- K6.6 "kern and quack test rules" (I/O modules faked, one contract suite per fake, hot tests) was chosen in DEC7, but no requirement asks for it and no design carries it. E7 says only "fakes for the slow parts (R17)".
- Board e380 (test tool layering: allow-list and contracts first) and e662 (design for testability, "use: chapter 5") were not used.
- Missing: I/O modules as the only way out; block lists and their check; a contract suite per contract, run against the module and its fake; the real outside thing tested once, in its I/O module's suite.

## How the earlier SE versions did it (read 8 Dec)
| Version | What it did | What went wrong | Source |
|---|---|---|---|
| quack v5 | Every part is a module. Only modules flagged `io` reach the outside; each holds its fake. A module test runs against a fake index: no disk, no git, no port. | "A fake cost code a person kept in step." A sidebar count passed over a fake; the owner found the wrong number. A test audit found 95% of fixture lines removable. | `quackitect origin/v5:spec/rationales/every-part-is-a-module.md`, `testing.md`; `idea-mining/quack-v5.md` |
| quack v5 | One door per outside thing (binary, disk, git, clock). Three checks: `WalksAroundADoor` (a name a door owns, used outside it), `FakeDoorsInTest` (a real door in a module test), `doors` (a door without a contract test). | Fifteen rules of test craft as guidance, none enforced: "the rules were right and the suite grew slow anyway, which is the whole argument for a check". | `testing.md` sections 1 and 2 |
| quack v5 | One contract test per door drives the real tool; everything above runs on the fake. A fake behaves (a map, a table that throws on an unknown command); it is not a scripted mock. | A door driven from many tests paid the real cost in each, and a loaded machine turned any of them red. | `testing.md` sections 3, 4, 13 |
| quack v5 | Measured: 8 tests that spawn a binary cost 862 ms; 33 in memory cost 43 ms. | The owner ruled tests at the outermost door (the command line); spawned, these are the slow fifth. | `testing.md` sections 1, 11 |
| kern (old SE core) | Only an I/O module reaches the outside; each declares a forbid list (calls, imports, commands, hosts), scanned before commit. Hot tests: an I/O module meets the real service and records the answers; fakes answer from the records; a record older than 30 days is stale. | Write verbs (push, release) could not be hot-tested. | `modularization.md` 6.4 |
| old SE | 91 Python scripts with no boundary between them; test selection followed the import graph. | A one-file change selected 84 of 124 test files; a 91-minute battery. The person asked: "no contract change, no retest across that boundary". | `modularization.md` 6.5 |

Lessons: the rule must be a check, not guidance; a fake must be held to the real thing by one suite run both ways; the
real thing runs once per change of its I/O module, not in every test; a test at the command line runs in memory, not
as a spawned binary; a write to a remote is tested against a local real stand-in (a bare repository), not the service.

## Proposed (for the person's look; trivial parts made, the scope is a choice)
Chapter 3, new requirements:
- **C8** In an SE project, the code shall be split into modules, each behind a contract. Only I/O modules shall reach the outside world: files outside the module's own store, git, other programs, the network, the clock and models. Each module may declare a block list of the calls, imports, commands and hosts that only it may use; each I/O module shall declare one.
- **F38** SE shall report as an error each use of an entry of a module's block list outside that module.
- **C9** Each contract shall have one suite of cases, with a case for each use and each error, that runs against the module and against its fake. A test shall reach a real outside thing only in the suite of its I/O module; every other test shall use the fakes.
- **F39** SE shall report as an error each contract use or error without a case, and each fake whose suite has not passed against the real module since the module or its contract last changed.

Scope, my choice (reversible): every SE project with code, so SE itself too, because F29 and C6 already speak for every SE project and E6/E7 enforce them there. A project without code has no modules; C8 does not apply.

## Ripple (plan)
| Chapter | Item | Change |
|---|---|---|
| 3 | C8, F38, C9, F39 | new; verification: F38, F39 test; C8, C9 inspection plus the F38/F39 checks |
| 3 | F29 | no change: its third bullet needs the C9 suites, which now exist |
| 4.1 | functions | the block-list check and the contract-suite check join the check functions (f-ids by the tool) |
| 4.3 | K6.6 | already an option; trace it to the new requirements |
| 5 | allocation | F38 on E6 (checks); F39 and C9 on E7 (tests); C8 on every element (inspection) |
| 6.1 | contracts | one I/O module per outside thing of SE (files, git, programs, harness events, clock), each with a contract, a fake and a block list |
| 6.2 | designs | every element takes its I/O modules as arguments; E6 adds the block-list check; E7 adds the contract-suite check and runs a real suite only when its I/O module or contract changed |
| 7.2 | runner | cases run in memory against fake I/O modules (the setup vocabulary seeds the fakes); only the I/O modules' suites touch the real world |
