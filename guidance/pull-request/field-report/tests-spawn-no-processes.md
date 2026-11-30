---
name: tests-spawn-no-processes
description: 'Tests start no processes: code under test runs in-process, each door is real in one contract test only. Load it before writing or changing a test.'
---

The person's requirement of 23 Nov:

> A test suite is not supposed to spawn a lot of processes. It's supposed to run via a test
> framework.

- **In-process.** A test calls the code under test through the test framework: a script through
  its `main(argv)`, a hook through its logic. Its output is read with `capsys`, its environment
  and working directory set with `monkeypatch`. A planted pytest suite runs with
  `pytester.runpytest_inprocess`.
- **Doors are faked.** git, `gh`, a shell, a project's suite command and the network are doors:
  each is called for real at most once in the suite, in the one contract test that proves the
  real program behaves as its fake assumes. Every other test uses the fake. In SE that is git's
  `fake_git_door` and the process door's `fake_processes` (`<se>/scripts/process_door.py`).
- **The shell is a door.** "The shell is a door, like git, gh and the network; a test never starts a
  shell." Product code reaches `sh`, `bash`, PowerShell or a command line (`shell=True`) only
  through the shell door, `<se>/scripts/shell_door.py`, and a test gets its fake (in SE,
  `fake_shell`). Only the shell door's contract, marked `@pytest.mark.spawns("contract: shell, <what
  it proves>")`, and a shell script's one entry-point test start a real shell; the guard refuses a
  shell start in every other test.
- **A real tool is a door.** obs, a browser, a toolchain or a test runner a test would start is
  a door like git: a test of the code around it uses a fake, and the tool runs for real only in a
  contract test, `@pytest.mark.spawns("contract: <tool>, <what it proves>")`. Cases that read one
  real run share it in a module-scoped fixture. A browser that Playwright launches from its own
  driver counts too: the guard refuses it outside `contract: browser, <what it proves>`.
- **Fake data is copied from a real answer.** What a fake hands in for a service it does not
  start, such as the session tools' JSON, keeps the spellings and wrappers of one real answer of
  that service. Right: `"status_bucket": "SESSION_STATUS_BUCKET_BLOCKED"`, as `list_sessions`
  answers; wrong: `"status_bucket": "blocked"`, which no answer holds and which hid that the
  check never matched one.
- **One environment builder.** A test that starts a child with a changed environment builds it
  with the suite's one helper (in SE, `tests/child_environment.py`), from the test's own
  environment, never from scratch: a child built by hand loses the doors' fakes. SE's conftest
  refuses a start whose environment lacks the git door's variable.
- **Lean adapters.** A shell script keeps only what cannot live in-process (finding the binary or
  the interpreter, and handing over); its decisions are code the tests call in-process.
- **No repository per test.** A test builds its repositories on the fake git door, or shares one
  session-scoped repository built once.
- **One fake per door.** A test that answers its programs itself wraps its stand-in for
  `process_door.run` in `tests/fake_processes.py` `templates_or`, so the Go verbs a command asks on
  the way keep their fake's answers. Wrong: a stand-in that answers every other program with exit code 1, as
  the next verb a command learns to ask then fails tests that never meant it.
- **One entry-point test.** A script or hook keeps one test that starts the real thing, to prove its
  wiring, marked `@pytest.mark.spawns("entry: <script>")`. A door's contract is marked
  `@pytest.mark.spawns("contract: <door>")`. No other reason lets a test start a process.
- **No session state.** A contract or entry-point test that starts a project's real hooks or
  scripts runs them from a root of its own, beside links to the code, never from the checkout: a
  live session's state there (SE's `.se/.runtime/kern.path`) answers first in a session and is
  absent on CI, so the test passes on one and fails on the other.
- **The check.** SE's spawn guard, the pytest plugin `<se>/scripts/spawn_guard.py`, counts the
  processes each test starts and refuses each start outside a contract or entry-point test, and a
  shell outside the shell door's contract and a shell script's entry-point test, naming each call.
  It keeps no baseline. Its level is the `spawn_guard` ini value: `error` fails the test, `warn`
  only names it, while a suite converts its tests; once none is refused, the suite sets `error`.
- **In a Python project.** A project that holds se as a module loads the guard from its
  top-level `conftest.py`, with `<se>/scripts` on `sys.path`:

```python
import spawn_guard


def pytest_addoption(parser, pluginmanager):
    spawn_guard.register(pluginmanager)
```

  It starts at `spawn_guard = "warn"` in the project's pytest settings, until every test is converted.

Not picked: raising time bounds, or leaving folders out of the count. A slow suite is fixed by
starting fewer processes.
