"""work_tickets.py's ScriptSnapshot: a command keeps the scripts it started with.

`integrate` merges a branch into the checkout it runs from. A module first imported after the
merge must not come from the branch while the modules loaded before stay main's: a branch that
changes a door's API together with its callers would break the running landing."""

from __future__ import annotations

import importlib.util
import sys

import work_tickets


def load(snapshot: work_tickets.ScriptSnapshot, name: str):
    """Import `name` through `snapshot` as the running command's imports do."""
    sys.meta_path.insert(0, snapshot)
    try:
        spec = snapshot.find_spec(name)
        assert spec is not None
        module = importlib.util.module_from_spec(spec)
        sys.modules[name] = module
        spec.loader.exec_module(module)
        return module
    finally:
        sys.meta_path.remove(snapshot)


def test_a_door_and_its_caller_changed_on_disk_after_the_start_load_as_they_stood(tmp_path, monkeypatch):
    """The merge rewrites a door with a new function and its caller with a call to it; the
    command imports the caller only afterwards and gets the caller it started with, which asks the
    door it started with for what that door has."""
    door = tmp_path / "snapshot_door.py"
    caller = tmp_path / "snapshot_caller.py"
    door.write_text("def run():\n    return 'old'\n", encoding="utf-8")
    caller.write_text("import snapshot_door\n\ndef ask():\n    return snapshot_door.run()\n", encoding="utf-8")
    snapshot = work_tickets.ScriptSnapshot(tmp_path)
    for name in ("snapshot_door", "snapshot_caller"):
        monkeypatch.delitem(sys.modules, name, raising=False)
    load(snapshot, "snapshot_door")

    door.write_text("def output():\n    return 'new'\n", encoding="utf-8")
    caller.write_text("import snapshot_door\n\ndef ask():\n    return snapshot_door.output()\n", encoding="utf-8")
    module = load(snapshot, "snapshot_caller")

    assert module.ask() == "old"
    assert module.__file__ == str(caller)


def test_a_name_outside_the_snapshot_is_left_to_the_other_finders(tmp_path):
    """Only the scripts beside work_tickets.py are served; every other import finds its module
    as before."""
    (tmp_path / "beside.py").write_text("", encoding="utf-8")
    snapshot = work_tickets.ScriptSnapshot(tmp_path)
    assert snapshot.find_spec("json") is None
    assert snapshot.find_spec("beside", path=["somewhere"]) is None
    assert snapshot.find_spec("beside") is not None


def test_the_running_command_serves_its_own_scripts_from_the_snapshot():
    """work_tickets.py installs the snapshot of its own folder first, so sibling() and plain
    imports of a script beside it read what stood at the start."""
    assert sys.meta_path[0] is work_tickets.SNAPSHOT or work_tickets.SNAPSHOT in sys.meta_path
    assert "git_door" in work_tickets.SNAPSHOT.sources and "verdicts" in work_tickets.SNAPSHOT.sources
