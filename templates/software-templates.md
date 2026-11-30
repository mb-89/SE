---
# A template repository, found and pinned as SE's template repositories are: what `se new repo
# <owner>/<name> --kind templates` scaffolds beside the template `software` (scripts/se_new.py), its
# README, se.toml, `templates/` and the test that holds each template there to the
# shape the engines load, and its check and hot workflows. It holds the language-neutral templates;
# a language's own live in that language's library. components/template/scaffold.go owns this
# note's format; docs/applications.md "New repository" owns what the command does.
name: software-templates
version: 1.1.0
kind: code
reader: fleet
says: "A template repository: its README, se.toml, templates folder with the test of its shape, and its check and hot workflows."
tags: ["code", "python"]
applies:
  actions: ["file.write"]
  paths: ["tests/test_template_shape.py"]
  marker_pattern: "# se:template [\\w.-]+/software-templates \\d+\\.\\d+\\.\\d+"
adapter:
  lines:
    - pattern: "# se:template [\\w.-]+/software-templates 1\\.\\d+\\.\\d+"
      first: true
      says: "the template marker: the first line is `# se:template se/software-templates <version>`, the template and version it derives from"
    - pattern: "TEMPLATES = .*"
      says: "the test of the shape of every template under `templates/`"
---

## README.md

````markdown
# {{name}}

```sh
git clone https://github.com/<owner>/<repository> {{name}} && cd {{name}} && ./RUNME.sh
```

That line gets {{name}}, installs what the machine lacks and checks the shape of every template it
holds; it exits non-zero when anything is broken. The [full documentation](docs/index.md) starts
there; `<owner>/<repository>` is where you got {{name}} from.

## What it is

{{says}} A project lists it in its se.toml as a template repository pinned to a release tag, and
SE's engine resolves a template's name there after the project's own.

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
# manager, and its command line, the check of its templates' shape. RUNME.sh's header owns the
# format.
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
    'run uv run --quiet --project "$RUNME_ROOT" pytest -q "$RUNME_ROOT/tests"',
]

# A landing moves main to the tested landing commit, the integrator's own.
[integrate]
landing = "fast-forward"

# The test of the templates' shape, with pytest through uv.
[tests]
command = ["uv", "run", "pytest", "-q"]
target_seconds = 30
limit_seconds = 60
````

## pyproject.toml

````toml
# se:template {{template}} {{version}}
# {{name}}'s test environment: pytest, for the test of its templates' shape.
[project]
name = "{{name}}"
version = "0.1.0"
description = "{{says}}"
requires-python = ">=3.11"
dependencies = []

[dependency-groups]
dev = ["pytest>=8"]

[tool.uv]
package = false

[tool.pytest.ini_options]
testpaths = ["tests"]
````

## templates/README.md

````markdown
# Templates

Each template is one note here, `<name>.md`, or a folder `<name>/` with its manifest; SE's
documentation on templates owns the format.
````

## tests/test_template_shape.py

````python
# se:template {{template}} {{version}}
"""The shape of every template under templates/: a note `<name>.md` opens with front matter whose
`name` is its file's and whose `version` is semantic; a folder `<name>/` holds its `manifest.md`.
SE's engines check the rest when they load a template from here."""

from __future__ import annotations

import re
from pathlib import Path

TEMPLATES = Path(__file__).resolve().parents[1] / "templates"
NOTES = sorted(path for path in TEMPLATES.glob("*.md") if path.name != "README.md")
FOLDERS = sorted(path for path in TEMPLATES.iterdir() if path.is_dir())
FRONT = re.compile(r"\A---\n(.*?)\n---\n", re.DOTALL)
SEMANTIC = re.compile(r"\d+\.\d+\.\d+")


def front_value(front: str, key: str) -> str:
    found = re.search(rf"(?m)^{key}:\s*\"?([^\"\n]+?)\"?\s*$", front)
    return found[1] if found else ""


def test_the_templates_folder_is_there():
    assert TEMPLATES.is_dir()


def test_each_template_note_names_itself_and_its_version():
    for note in NOTES:
        front = FRONT.match(note.read_text(encoding="utf-8"))
        assert front, f"{note.name} opens with no front matter"
        assert front_value(front[1], "name") == note.stem, f"{note.name} names another template"
        assert SEMANTIC.fullmatch(front_value(front[1], "version")), f"{note.name} has no semantic version"


def test_each_template_folder_holds_its_manifest():
    for folder in FOLDERS:
        assert (folder / "manifest.md").is_file(), f"{folder.name}/ holds no manifest.md"
````

## .github/workflows/check.yml

````yaml
# se:template {{template}} {{version}}
# {{name}}'s CI, the one check main's ruleset requires by its name `check`: on every pull request,
# every push to main and nightly. It runs the test of the templates' shape through the README's one
# command, as a person would on a fresh machine.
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
      - name: The README's one command runs, the templates' shape among it
        run: ./RUNME.sh
````

## .github/workflows/hot.yml

````yaml
# se:template {{template}} {{version}}
# {{name}}'s hot run: nightly and by hand, the templates' shape on a fresh runner. No required
# check: a failure blocks no unrelated work, and opens an issue, or comments on the one still open.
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
      - name: The templates' shape holds
        run: ./RUNME.sh
      - name: A failure opens an issue
        if: failure()
        env:
          GH_TOKEN: ${{ github.token }}
          RUN: ${{ github.server_url }}/${{ github.repository }}/actions/runs/${{ github.run_id }}
        run: |
          title="hot test failed"
          body="The hot run failed: ${RUN}."
          open=$(gh issue list --repo "$GITHUB_REPOSITORY" --state open --search "\"$title\" in:title" --json number --jq '.[0].number')
          if [ -n "$open" ]; then
            gh issue comment "$open" --repo "$GITHUB_REPOSITORY" --body "$body"
          else
            gh issue create --repo "$GITHUB_REPOSITORY" --title "$title" --body "$body"
          fi
````
