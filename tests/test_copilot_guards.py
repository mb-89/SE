"""The request guards under Copilot (scripts/copilot_guards.py, docs/copilot.md "What a session
costs"): stop refusal off by default, a project can override it, and each line names the behaviour
its setting causes."""
import re
import sys
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "scripts"))
import copilot_guards  # noqa: E402


def project(tmp_path: Path, text: str | None) -> Path:
    if text is not None:
        (tmp_path / "se.toml").write_text(text, encoding="utf-8")
    return tmp_path


@pytest.mark.parametrize("text", (None, "", "[project]\nversion = \"1.0.0\"\n", "[copilot]\n"))
def test_by_default_stop_refusal_is_off_and_the_line_names_its_behaviour(tmp_path, text):
    root = project(tmp_path, text)
    assert copilot_guards.settings(root) == {"refuse_stop": False}
    assert copilot_guards.guarded(root, "refuse_stop")
    assert copilot_guards.guarded(None, "refuse_stop")
    assert copilot_guards.state(root) == [
        "[copilot] refuse_stop = false (built in): the Stop hook never refuses a stop; it says what is undelivered"]


@pytest.mark.distinct("asserts each explicit setting")
@pytest.mark.parametrize("name", sorted(copilot_guards.GUARDS))
@pytest.mark.parametrize("value", (False, True))
def test_each_explicit_setting_overrides_its_default_and_names_its_behaviour(tmp_path, name, value):
    root = project(tmp_path, f"[copilot]\n{name} = {str(value).lower()}\n")
    expected = {**copilot_guards.DEFAULTS, name: value}
    assert copilot_guards.settings(root) == expected
    for guard, setting in expected.items():
        assert copilot_guards.guarded(root, guard) is not setting
    line = next(line for line in copilot_guards.state(root) if line.startswith(f"[copilot] {name} = "))
    assert line.endswith(f": {copilot_guards.GUARDS[name][value]}")
    assert ("(built in)" in line) is (value == copilot_guards.DEFAULTS[name])


def test_no_line_names_a_state_without_its_behaviour(tmp_path):
    """The 24 Nov greeting read `start_sessions = true: off, today's behaviour`, which a session took
    for "starting is off" (retro #1810): a line says what SE does, never only `on` or `off`."""
    for text in ("", "[copilot]\nrefuse_stop = true\n"):
        for line in copilot_guards.state(project(tmp_path, text)):
            assert ": on," not in line and ": off," not in line and "today's behaviour" not in line
            assert any(behaviour in line for guard in copilot_guards.GUARDS.values() for behaviour in guard.values())


@pytest.mark.parametrize("text", ('[copilot]\nrefuse_stop = "yes"\n', "[copilot\n", "copilot = false\n",
                                  'copilot = "refuse_stop"\n', "copilot = [true]\n"))
def test_an_unreadable_setting_keeps_every_guard_on_and_says_so(tmp_path, text):
    root = project(tmp_path, text)
    with pytest.raises(ValueError):
        copilot_guards.settings(root)
    assert all(copilot_guards.guarded(root, name) for name in copilot_guards.GUARDS)
    lines = copilot_guards.state(root)
    assert len(lines) == len(copilot_guards.GUARDS)
    assert all("every guard stays on" in line and "(built in)" not in line for line in lines)


def _note_skill(note: Path) -> str:
    """The built skill of a guidance note: `skills/<its name>/SKILL.md`."""
    head = note.read_text(encoding="utf-8").split("\n---\n", 1)[0]
    name = next(line.split(":", 1)[1].strip() for line in head.splitlines() if line.startswith("name:"))
    return f"skills/{name}/SKILL.md"


# The built procedures: the agents, and each skill built from the work model's and SE's notes.
PROCEDURES = ("agents/se.md", "agents/integrator.md", "agents/worker.md", *sorted(
    _note_skill(note) for folder in ("work", "se") for note in (ROOT / "guidance" / folder).rglob("*.md")))


@pytest.mark.parametrize("name", PROCEDURES)
def test_the_built_procedures_start_sessions_by_default_and_always_steer(name):
    """The person, 24 Nov: "just always start sessions ... always send steer commands and never
    queues": no built procedure keeps a setting that stops a role starting sessions, says it starts
    none, or sends a message as `queue` by choice."""
    text = " ".join((ROOT / name).read_text(encoding="utf-8").split())
    assert "start_sessions" not in text
    for inverted in ("start no session", "starts no session by itself", "start no worker session",
                     "queue otherwise"):
        assert inverted not in text, (name, inverted)


FIXED_MODE = re.compile(r"steer(?:s)? always|always steer|never queue|steer, never|"
                        r"every message steers", re.IGNORECASE)


def test_the_messaging_rule_picks_the_mode_by_the_receiving_chat_s_status():
    """#1862 requirement 5: idle is queued, running is steered, a refused steer is resent queued;
    no role or skill names a fixed mode, each cites the rule."""
    rule = " ".join((ROOT / "guidance/work/sessions/01-session-messages.md").read_text(encoding="utf-8").split())
    assert '**Idle:** queue it (`delivery: "queue"` under Copilot)' in rule
    assert '**Running:** steer it (`delivery: "steer"`)' in rule
    assert "a steer answered `cannotSteer` (the turn ended meanwhile) is resent, identical, with `queue`" in rule
    prose = [*(ROOT / "src").rglob("*.md"), *(ROOT / "guidance").rglob("*.md")]
    assert [str(path.relative_to(ROOT)) for path in prose
            if FIXED_MODE.search(" ".join(path.read_text(encoding="utf-8").split()))] == []
