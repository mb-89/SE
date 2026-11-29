"""The door to SE's public check (scripts/public_check_door.py): `check` runs `se public-check`
through the process door with SE's own checkout named, and the text verbs ask `se public-check
text`, the local list's text in the request. Its contract holds the door's fake
(tests/fake_public_check.py) to the Go component (components/public-check), answer for answer.
Leaky sample values are assembled from fragments, so this file itself passes the check."""

from __future__ import annotations

import json
from pathlib import Path

import pytest

import fake_public_check
import process_door
import public_check_door
from fake_processes import Answer

ROOT = Path(__file__).resolve().parents[1]
AT, BS = "@", "\\"
HOME = "/" + "home/alice/repo"
LOCAL = "# made-up terms\nexample-hush\noff:email-address  # this source's addresses are generic\n"


def test_the_check_runs_se_public_check_naming_ses_checkout(fake_processes, tmp_path):
    asked = []
    fake_processes.on(lambda call: call.words[1:2] == ["public-check"],
                      lambda call: asked.append(call.words[2:]) or Answer(1, "x.txt:1:1: user-profile-path\n"))
    assert public_check_door.check(tmp_path, ["--rev", "HEAD"]) == (1, "x.txt:1:1: user-profile-path\n")
    assert asked == [["--repo", str(tmp_path), "--se", str(ROOT), "--rev", "HEAD"]]


def test_a_setup_error_of_the_check_is_its_exit_code_2(fake_processes, tmp_path):
    fake_processes.on(lambda call: call.words[1:2] == ["public-check"],
                      lambda call: Answer(2, "public-check: error (se 5e5e5e5): no such commit\n"))
    code, output = public_check_door.check(tmp_path, ["--rev", "nothing"])
    assert code == 2 and "no such commit" in output


def test_a_binary_older_than_the_verb_hands_the_check_to_go_run_in_ses_components(fake_processes, tmp_path):
    fake_processes.on(lambda call: call.words[1:2] == ["public-check"],
                      lambda call: Answer(2, "", 'se: no command "public-check"\n'))
    built = []
    fake_processes.on("go", lambda call: built.append((call.words[:3], call.cwd)) or Answer(0, "public-check: passed\n"))
    assert public_check_door.check(tmp_path, ["--staged"]) == (0, "public-check: passed\n")
    assert built == [(["go", "run", "./cmd/se"], ROOT / "components")]


def test_the_deprecated_script_hands_its_options_to_se_public_check(fake_processes, tmp_path, capsys):
    import public_check

    asked = []
    fake_processes.on(lambda call: call.words[1:2] == ["public-check"],
                      lambda call: asked.append(call.words[2:]) or Answer(1, "x.txt: user-profile-path\n"))
    assert public_check.main(["--repo", str(tmp_path), "--rev", "HEAD", "--range", "A..B", "--no-history"]) == 1
    assert asked == [["--repo", str(tmp_path), "--se", str(ROOT), "--rev", "HEAD", "--range", "A..B", "--no-history"]]
    out, err = capsys.readouterr()
    assert out == "x.txt: user-profile-path\n" and "public_check.py is deprecated" in err


def test_the_deprecated_rewrite_hands_its_options_to_se_public_check_rewrite(fake_processes, tmp_path, capsys):
    import rewrite_history

    asked = []
    fake_processes.on(lambda call: call.words[1:3] == ["public-check", "rewrite"],
                      lambda call: asked.append(call.words[3:]) or Answer(0, "rewrite-history: done\n"))
    assert rewrite_history.main(["--repo", str(tmp_path), "--identity", "mb <mb>"]) == 0
    assert asked == [["--repo", str(tmp_path.resolve()), "--identity", "mb <mb>"]]
    assert "rewrite_history.py is deprecated" in capsys.readouterr().err


def test_the_local_list_is_the_sources_own_else_its_main_checkouts(tmp_path):
    main, linked = tmp_path / "main", tmp_path / "linked"
    (main / ".git" / "worktrees" / "linked").mkdir(parents=True)
    (main / ".git" / "worktrees" / "linked" / "commondir").write_text("../..\n", encoding="utf-8")
    linked.mkdir()
    (linked / ".git").write_text(f"gitdir: {main / '.git' / 'worktrees' / 'linked'}\n", encoding="utf-8")
    assert public_check_door.local_text(linked) is None
    (main / public_check_door.LOCAL_FILE).write_text(LOCAL, encoding="utf-8")
    assert public_check_door.local_text(linked) == LOCAL
    (linked / public_check_door.LOCAL_FILE).write_text("own\n", encoding="utf-8")
    assert public_check_door.local_text(linked) == "own\n"


def test_a_text_verb_sends_the_local_list_and_names_no_folder(fake_processes, tmp_path):
    (tmp_path / public_check_door.LOCAL_FILE).write_text(LOCAL, encoding="utf-8")
    asked = []
    fake_processes.on(lambda call: call.words[1:3] == ["public-check", "text"],
                      lambda call: asked.append(json.loads(call.stdin)) or Answer(0, '{"found": []}'))
    assert public_check_door.find(tmp_path, "text") == []
    assert asked == [{"ask": "find", "text": "text", "local": LOCAL}]


def cases() -> dict[str, dict]:
    """The requests the contract sends: every ask, a hit of each list and of none, a label
    switched off, and the refusals."""
    profile = HOME + " and C:" + BS + "Users" + BS + "alice" + BS + "x"
    address = "alice" + AT + "corp.test"
    message = ("Fix it (#12), see obs#627 and GH-3\n\nCo-Authored-By: Bot <bot" + AT + "example.com>\n"
               "Claude-Session: https://example.com/s\nby 1+acct" + AT + "users.noreply.github.com and "
               + address + "\n")
    body = "## Goal\n\nShip it for Example-Hush.\n\n## Approach\n\nMail " + address + ".\n"
    spans = [{"field": "goal", "first": 1, "lines": 4}, {"field": "approach", "first": 5, "lines": 3}]
    return {
        "patterns": {"ask": "patterns"},
        "a message": {"ask": "message", "text": message},
        "a clean message": {"ask": "message", "text": "Add the parser\n"},
        "a squash commit GitHub made for the owner": {
            "ask": "github-owner", "author": "Acct <1+acct" + AT + "users.noreply.github.com>",
            "committer": fake_public_check.WEB_FLOW, "owner": "acct"},
        "a commit of another account": {
            "ask": "github-owner", "author": "Bob <bob" + AT + "users.noreply.github.com>",
            "committer": fake_public_check.WEB_FLOW, "owner": "acct"},
        "no local list": {"ask": "local"},
        "a local list": {"ask": "local", "local": LOCAL},
        "a local list switching off no public label": {"ask": "local", "local": "off:nothing  # why\n"},
        "a local list without a reason": {"ask": "local", "local": "off:email-address\n"},
        "a mask": {"ask": "mask", "text": profile + " for Example-Hush, " + address, "local": LOCAL},
        "a mask without a local list": {"ask": "mask", "text": profile + ", " + address},
        "find": {"ask": "find", "text": "x\n" + HOME + " " + address + " example-hush", "local": LOCAL},
        "find with the public list": {"ask": "find", "text": "x\n" + HOME + " " + address},
        "findings by field": {"ask": "findings", "title": "For Example-Hush", "body": body, "spans": spans,
                              "local": "example-hush\n"},
        "findings without spans": {"ask": "findings", "title": "", "body": body},
        "no such ask": {"ask": "nothing"},
    }


@pytest.mark.spawns("contract: public-check text, the fake answers every case as the Go component does")
def test_the_fake_answers_as_the_go_public_check(se_binary):
    for name, request in cases().items():
        stdin = json.dumps(request)
        done = process_door.run([str(se_binary), "public-check", "text"], input=stdin, capture_output=True,
                                text=True, encoding="utf-8")
        code, out, err = fake_public_check.answer_text(stdin)
        assert done.returncode == code, f"{name}: {done.stderr}"
        if code:
            assert done.stderr.strip() == err.strip(), name
        else:
            assert json.loads(done.stdout) == json.loads(out), name
