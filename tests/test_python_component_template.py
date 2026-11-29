"""The code template an ad hoc component is scaffolded from, `python-component`, as the se binary's
`se component add` renders it (its own tests are components/start/adhoc_test.go): the scaffold is a
valid kern component that answers its command (docs/go-core.md "Scripts are ad hoc, components are
long-term")."""

from __future__ import annotations

import importlib.util
import sys
from pathlib import Path

import se_modules
import template_door

ROOT = Path(__file__).resolve().parents[1]


def test_the_scaffolded_component_is_a_valid_kern_component_that_answers_its_command(tmp_path: Path):
    """The scaffold is a Python component over NATS: kern's SDK reads its declaration and the fake
    core runs its command, as the contract suite runs tally."""
    template_door.scaffold("python-component", ".se/components/my-probe",
                           "An ad hoc component: say what my-probe does.", into=tmp_path, name="my-probe",
                           **template_door.OWN)
    sys.path.insert(0, str(se_modules.kern_dir(ROOT) / "python"))
    try:
        from kern import declaration
        from kern.fake import Fake

        folder = tmp_path / ".se" / "components" / "my-probe"
        decl = declaration.read(folder)
        assert decl.name == "my-probe" and "my-probe run" in decl.commands
        spec = importlib.util.spec_from_file_location("adhoc_my_probe", folder / "__init__.py")
        module = importlib.util.module_from_spec(spec)
        sys.path.insert(0, str(folder.parent))
        try:
            spec.loader.exec_module(module)
        finally:
            sys.path.remove(str(folder.parent))
        fake = Fake(module.my_probe)
        assert fake.run("my-probe run", "hi", "there") == "ad hoc my-probe ran: hi there"
    finally:
        sys.path.remove(str(se_modules.kern_dir(ROOT) / "python"))
