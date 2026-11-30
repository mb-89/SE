---
# A Python library SE's projects take as a uv dependency, pinned to its release tag: what `se new
# repo <owner>/<name> --kind python-library` scaffolds beside the template `software` (scripts/se_new.py),
# its README, se.toml, package, tests, check and hot workflows, and its empty
# `templates/` for the language's templates. components/template/scaffold.go owns this note's
# format; docs/applications.md "New repository" owns what the command does.
name: software-python-library
version: 1.1.0
kind: code
reader: fleet
says: "A Python library: its README, se.toml, package with its command line, tests, check and hot workflows, and its templates folder."
tags: ["code", "python"]
applies:
  actions: ["file.write"]
  paths: ["src/*/__main__.py"]
  marker_pattern: "# se:template [\\w.-]+/software-python-library \\d+\\.\\d+\\.\\d+"
adapter:
  lines:
    - pattern: "# se:template [\\w.-]+/software-python-library 1\\.\\d+\\.\\d+"
      first: true
      says: "the template marker: the first line is `# se:template se/software-python-library <version>`, the template and version it derives from"
    - pattern: "def main\\(.*"
      says: "the library's command line: `main(argv)`, which `python -m <package>` runs"
---

## README.md

````markdown
# {{name}}

```sh
git clone https://github.com/<owner>/<repository> {{name}} && cd {{name}} && ./RUNME.sh --version
```

That line gets {{name}}, installs what the machine lacks and prints the library's version; it
exits non-zero when anything is broken. The [full documentation](docs/index.md) starts there;
`<owner>/<repository>` is where you got {{name}} from.

## What it is

{{says}} A project takes it as a uv dependency pinned to a release tag, so its scripts share one
library and depend on nothing above them.

## Read on

- [Upgrading](docs/upgrading.md): the steps across each major release.
- [The agent guide](AGENTS.md): everything here stays publishable.

License: MIT, see [LICENSE](LICENSE).
````

## se.toml

````toml
# se:template {{template}} {{version}}
# SE's settings for {{name}}, read when SE works on it: they pin no SE version, so SE works on
# {{name}} at the SE that runs.
[project]
# The commit identity sync sets where the machine sets no public_identity.
identity = "<name> <name>"
integration_branch = "main"
# Every push to the integration branch runs SE's public check first.
public_check = true

# {{name}}'s declaration for the generic RUNME: what it needs on a machine with only its package
# manager, and its command line. RUNME.sh's header owns the format.
[runme]
lines = [
    'path ~/.local/bin',
    'need git command git',
    'get git winget Git.Git',
    'get git apt git',
    'get git dnf git',
    'get git brew git',
    'need uv command uv',
    'get uv unix curl -LsSf https://astral.sh/uv/install.sh | sh',
    'get uv windows powershell -NoProfile -ExecutionPolicy Bypass -Command "irm https://astral.sh/uv/install.ps1 | iex"',
    'run uv run --quiet --project "$RUNME_ROOT" python -m {{ident}}',
]

# A landing moves main to the tested landing commit, the integrator's own.
[integrate]
landing = "fast-forward"

# The library's tests, with pytest through uv.
[tests]
command = ["uv", "run", "pytest", "-q"]
target_seconds = 30
limit_seconds = 60
````

## pyproject.toml

````toml
# se:template {{template}} {{version}}
# {{name}}: its version is release.toml's, which a test holds this one to.
[project]
name = "{{name}}"
version = "0.1.0"
description = "{{says}}"
readme = "README.md"
license = "MIT"
requires-python = ">=3.11"
dependencies = []

[project.scripts]
{{name}} = "{{ident}}.__main__:main"

[dependency-groups]
dev = ["pytest>=8"]

[build-system]
requires = ["uv_build>=0.8,<1"]
build-backend = "uv_build"

[tool.pytest.ini_options]
testpaths = ["tests"]
markers = ["hot: meets a real outside service; .github/workflows/hot.yml runs these alone"]
addopts = "-m 'not hot'"
````

## src/{{ident}}/__init__.py

````python
# se:template {{template}} {{version}}
"""{{says}}

Slot: say here what the library offers and who imports it.
"""

from importlib.metadata import version as _version

__version__ = _version("{{name}}")
````

## src/{{ident}}/__main__.py

````python
# se:template {{template}} {{version}}
"""The library's command line, `python -m {{ident}}`: `--version` prints its version.

Slot: the library's own commands, one subcommand each.
"""

from __future__ import annotations

import argparse

from {{ident}} import __version__


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(prog="{{name}}", description="{{says}}")
    parser.add_argument("--version", action="version", version=f"{{name}} {__version__}")
    parser.parse_args(argv)
    parser.print_help()
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
````

## tests/test_{{ident}}.py

````python
# se:template {{template}} {{version}}
"""The library's own tests. Slot: one test file per module."""

from __future__ import annotations

import tomllib
from pathlib import Path

import pytest

from {{ident}} import __version__
from {{ident}}.__main__ import main

ROOT = Path(__file__).resolve().parents[1]


def test_its_version_is_the_one_release_toml_names():
    release = tomllib.loads((ROOT / "release.toml").read_text(encoding="utf-8"))
    project = tomllib.loads((ROOT / "pyproject.toml").read_text(encoding="utf-8"))
    assert __version__ == release["version"] == project["project"]["version"]


def test_its_command_line_prints_its_version(capsys):
    with pytest.raises(SystemExit) as done:
        main(["--version"])
    assert done.value.code == 0
    assert capsys.readouterr().out.strip() == f"{{name}} {__version__}"
````

## templates/README.md

````markdown
# Templates

The templates of this library's language live here, found and pinned as SE's template
repositories are.
````

## .github/workflows/check.yml

````yaml
# se:template {{template}} {{version}}
# {{name}}'s CI, the one check main's ruleset requires by its name `check`: on every pull request,
# every push to main and nightly. It runs the library's tests and its README's one command, as a
# person would on a fresh machine.
name: check

on:
  pull_request:
  push:
    branches: [main]
  schedule:
    - cron: "23 3 * * *"

permissions:
  contents: read

jobs:
  check:
    runs-on: ubuntu-26.04
    steps:
      - uses: actions/checkout@v7
      - uses: astral-sh/setup-uv@v7
      - name: The library's tests pass
        run: uv run pytest -q
      - name: The README's one command runs
        run: ./RUNME.sh --version
````

## .github/workflows/hot.yml

````yaml
# se:template {{template}} {{version}}
# {{name}}'s hot tests: each test marked `hot` meets its real outside service, nightly and by hand.
# No required check: a failure blocks no unrelated work, and opens an issue, or comments on the one
# still open. While the library has none, the run passes.
name: hot

on:
  schedule:
    - cron: "41 2 * * *"
  workflow_dispatch:

permissions:
  contents: read
  issues: write

jobs:
  hot:
    runs-on: ubuntu-26.04
    steps:
      - uses: actions/checkout@v7
      - uses: astral-sh/setup-uv@v7
      - name: The hot tests pass
        run: |
          status=0
          uv run pytest -q -m hot || status=$?
          # pytest's 5 is "no test collected": no hot test yet.
          [ "$status" -eq 0 ] || [ "$status" -eq 5 ]
      - name: A failure opens an issue
        if: failure()
        env:
          GH_TOKEN: ${{ github.token }}
          RUN: ${{ github.server_url }}/${{ github.repository }}/actions/runs/${{ github.run_id }}
        run: |
          title="hot test failed"
          body="The hot tests failed: ${RUN}."
          open=$(gh issue list --repo "$GITHUB_REPOSITORY" --state open --search "\"$title\" in:title" --json number --jq '.[0].number')
          if [ -n "$open" ]; then
            gh issue comment "$open" --repo "$GITHUB_REPOSITORY" --body "$body"
          else
            gh issue create --repo "$GITHUB_REPOSITORY" --title "$title" --body "$body"
          fi
````
