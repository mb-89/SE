"""The code template an ad hoc component is scaffolded from, `python-component`, as the se binary's
`se component add` renders it (its own tests are components/start/adhoc_test.go): the scaffold is a
valid kern component that answers its command (docs/go-core.md "Scripts are ad hoc, components are
long-term")."""

from __future__ import annotations

import importlib.util
import sys
from pathlib import Path

import fake_processes as fake_programs
import se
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


def test_se_py_component_add_is_a_deprecated_forward_to_the_se_binary(tmp_path: Path, fake_processes, capsys):
    """`se.py component add` stands one release as a forward to the se binary's `se component add`,
    with SE's own checkout as `--se`; the verb's refusal is printed as it said it."""
    asked = []

    def answer(call: fake_programs.Invocation) -> fake_programs.Answer:
        asked.append(call.words[1:])
        if call.words[3] == "Bad":
            return fake_programs.Answer(1, "", "se component add: 'Bad' is no component name\n")
        return fake_programs.Answer(0, "Scaffolded the ad hoc component probe:\n")

    fake_processes.on(lambda call: fake_programs.is_se(call) and call.words[1:3] == ["component", "add"], answer)
    assert se.main(["component", "add", "probe", "--root", str(tmp_path)]) == 0
    assert capsys.readouterr().out == "Scaffolded the ad hoc component probe:\n"
    assert asked == [["component", "add", "probe", "--se", str(ROOT), "--root", str(tmp_path.resolve())]]
    assert se.main(["component", "add", "Bad"]) == 1
    assert capsys.readouterr().err == "se component add: 'Bad' is no component name\n"
