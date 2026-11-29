"""Every name a script reads through its sibling loader exists: `_load("<module>").<name>`.

A script loads a sibling at the moment it needs it (scripts/se_script.py `loader`), so a name that
moved to another module is found only when that line runs. SE v22.0.0 shipped a start whose
`se_binary` asked `template_door` for `binary` after it had moved to `go_door`, and every project's
trial start refused the release. This test reads each such lookup in `scripts/` and asks the module
for the name, so a move that leaves a caller behind fails here, before a release."""

from __future__ import annotations

import importlib
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
#: A lookup through the loader: `_load("<module>").<name>`.
LOOKUP = re.compile(r'_load\("(?P<module>[a-z_]+)"\)\.(?P<name>[A-Za-z_][A-Za-z0-9_]*)')


def lookups() -> list[tuple[str, str, str]]:
    """Each lookup in `scripts/*.py`: the file and line, the module and the name it reads."""
    found = []
    for path in sorted((ROOT / "scripts").glob("*.py")):
        for number, line in enumerate(path.read_text(encoding="utf-8").splitlines(), start=1):
            found += [(f"{path.name}:{number}", match["module"], match["name"]) for match in LOOKUP.finditer(line)]
    return found


def test_the_scripts_read_names_through_the_loader():
    """The pattern still matches the loader's lookups, so the check below checks something."""
    assert lookups()


def test_every_name_read_through_the_loader_is_defined_by_its_module():
    missing = [f"{where}: {module} has no {name}" for where, module, name in lookups()
               if not hasattr(importlib.import_module(module), name)]
    assert missing == [], missing
