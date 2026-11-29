"""The render scripts, deprecated for one release (docs/upgrading.md "SE 24"): each hands its arguments to
the se binary's `se render` verb of the same job with `--se` this SE's root, says so in one line on stderr
and answers with the verb's output and exit code (scripts/go_door.py `deprecated`)."""
from __future__ import annotations

import importlib.util
import subprocess
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[1]


def script(name: str):
    spec = importlib.util.spec_from_file_location(name, ROOT / "scripts" / f"{name}.py")
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


@pytest.mark.parametrize(("name", "argv", "verb"), (
    ("build_docs", ["--destination", "site/index.html"], ["docs", "--destination", "site/index.html"]),
    ("build_docs", ["--install-html"], ["docs", "--install-html"]),
    ("deck", ["build", "notes", "--destination", "d.html", "--host", "local"],
     ["deck", "build", "notes", "--destination", "d.html", "--host", "local"]),
    ("deck", ["answers", "a.json"], ["deck", "answers", "a.json"]),
    ("research_report", ["build", "--fields", "f.json", "--destination", "r.html"],
     ["research-report", "build", "--fields", "f.json", "--destination", "r.html"]),
    ("story_check", ["deck.md"], ["story-check", "deck.md"]),
    ("deck_look", ["look", "page.html", "--shots", "shots"], ["look", "page.html", "--shots", "shots"]),
    ("timeline", ["--destination", "t.html", "--snapshot", "s.json"],
     ["timeline", "--destination", "t.html", "--snapshot", "s.json"]),
), ids=["docs", "install-html", "deck-build", "deck-answers", "research-report", "story-check", "look", "timeline"])
def test_each_deprecated_script_hands_its_arguments_to_the_se_binarys_render_verb(name, argv, verb, fake_processes,
                                                                                  monkeypatch, capsys):
    module = script(name)
    monkeypatch.setattr(module._load("go_door"), "binary", lambda root=None: "se")
    fake_processes.on("se", lambda call: subprocess.CompletedProcess(call.words, 3, "answered\n", "said\n"))
    assert module.main(argv) == 3
    [call] = fake_processes.calls
    assert call.words == ["se", "render", *verb, "--se", str(ROOT)]
    out, err = capsys.readouterr()
    assert out == "answered\n"
    assert err.startswith(f"{name}.py is deprecated and goes in the next major release; run: se render {verb[0]} ")
    assert err.endswith("said\n")


def test_the_python_template_engine_still_resolves_the_pugh_checker_the_deck_script_names():
    """templates/pugh.md names `deck:pugh_problems`, which the Python engine resolves in scripts/deck.py while
    both stand; the check is the engine's own, as the Go engine's is (components/template)."""
    assert script("deck").pugh_problems("No fence.\n") == ["no `pugh` fence: write the options as obs's ```pugh fence"]
