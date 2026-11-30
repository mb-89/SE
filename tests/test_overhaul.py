"""The overhaul's run (retro.py overhaul-new, overhaul-read, overhaul-deck and overhaul-file) on a
fake door: the review's stages the retro shares. Its pruning facts are the Go component's
(components/overhaul), which these tests answer with FACTS."""

from __future__ import annotations

import json
import re
from datetime import datetime, timezone
from pathlib import Path

import fake_processes as fake_processes_module
import pytest

import child_environment
import fake_git
from fake_processes import Answer
import fake_review_filing
import issue_kinds
import git_door
import overhaul_run
import retro
import template_door
import work_tickets

ROOT = Path(__file__).resolve().parents[1]
#: The Go component's facts as retro.py asks them, before a test's checkout answers them with FACTS.
ASKED_FACTS = overhaul_run.overhaul_facts

# The facts the Go component answers an overhaul's draft (`se overhaul facts --draft`).
FACTS = {"counts": {"unreached": 3, "duplicates": 1, "near": 1, "lines": 60, "test_lines": 3, "unnamed": 1,
                    "slow": 0},
         "text": "# Overhaul facts\n\n## Reached by nothing but tests\n\n- scripts/app.py:26 function "
                 "nothing_reaches (not even tests)\n"}


def git(root: Path, *arguments: str, when: str = "2026-01-01T00:00:00Z") -> None:
    environment = child_environment.environment({"GIT_AUTHOR_DATE": when, "GIT_COMMITTER_DATE": when})
    done = git_door.run("-c", "user.name=alice", "-c", "user.email=alice@example.com", *arguments,
                        root=root, env=environment)
    assert done.returncode == 0, done.stderr


@pytest.fixture
def checkout(tmp_path: Path, fake_git_door, monkeypatch) -> Path:
    """A checkout in the fake git, its facts FACTS."""
    root = tmp_path / "checkout"
    fake_git.init(root)
    (root / "se.toml").write_text('[project]\nauthored_content = ["README.md"]\n', encoding="utf-8")
    (root / "README.md").write_text("# Fixture\n", encoding="utf-8")
    git(root, "add", ".")
    git(root, "commit", "-q", "-m", "The fixture", when="2026-03-01T00:00:00Z")
    monkeypatch.setattr(overhaul_run, "overhaul_facts", lambda root: FACTS)
    return root


def test_the_facts_are_the_go_components_answer(tmp_path, fake_processes):
    """overhaul-read asks the Go component for the draft's facts (`se overhaul facts --draft`), SE's
    own checkout its --se, and refuses, naming the checkout, where the component refuses."""
    asked = []

    def answer(invocation):
        asked.append(invocation.words)
        return json.dumps(FACTS)

    fake_processes.on(lambda invocation: invocation.words[1:3] == ["overhaul", "facts"], answer)
    assert ASKED_FACTS(tmp_path) == FACTS
    assert asked[0][1:] == ["overhaul", "facts", "--draft", "--repo", str(tmp_path), "--se", str(ROOT)]
    fake_processes.on(lambda invocation: invocation.words[1:3] == ["overhaul", "facts"],
                      lambda invocation: Answer(1, "", "error: se overhaul facts: no such checkout\n"))
    with pytest.raises(work_tickets.QueueError, match="The overhaul's facts of .* cannot be read: .*no such checkout"):
        ASKED_FACTS(tmp_path)


REPO = "github.com/owner/repo"
NOW = datetime(2026, 11, 12, 12, 0, tzinfo=timezone.utc)
THIS = 50


def issue(number: int, title: str, closed: str | None, body: str = "", reason: str = "completed",
          labels: tuple[str, ...] = ()) -> dict:
    return {"number": number, "title": title, "state": "closed" if closed else "open",
            "closed_at": closed, "state_reason": reason if closed else None, "body": body,
            "labels": [{"name": name} for name in labels]}


# The retro docs the retro reports link, by (commit, path): what `show` reads.
DOCS: dict[tuple[str, str], str] = {}


def show(sha: str, path: str) -> str | None:
    return DOCS.get((sha, path))


def retro_block(number: int, classes: list[str], broken: bool) -> str:
    """Retro `number`'s report: it links the committed retro doc, whose judged block holds two
    work findings and a decision."""
    def finding(controversial: bool) -> dict:
        return {"title": "Refuse a landing without its report", "body": "b", "class": classes[0],
                "home": "scripts/work_tickets.py", "controversial": controversial,
                **({"why": "unsure"} if controversial else {})}
    block = {"version": 1, "window": {"retro": number},
             "sizes": {"closed": 6, "landed": 5, "duplicates": 0, "escalated": 1},
             "rule_checks": [{"name": "field-report", "kept": not broken},
                             {"name": "check", "kept": True}],
             "classes": [{"name": name, "fix": "f"} for name in classes],
             "findings": [finding(False), finding(False), finding(True)], "went_well": ["w"],
             "previous": {"findings": [{"state": "closed", "recurred": False},
                                       {"state": "none", "recurred": True}]}}
    sha, path = f"{number:040x}", f"docs/retro-{number}.md"
    DOCS[(sha, path)] = f"# Retro draft\n\n{retro.BLOCK_MARKER}\n```yaml\n{json.dumps(block)}\n```\n"
    return f"Report.\n\n{retro.DOC_MARKER.format(sha=sha, path=path)}\n"


def overhaul_block() -> str:
    block = {"version": 1, "overhaul": 40, "facts": {"unreached": 9, "lines": 100},
             "findings": [{"finding": 1, "title": "Prune the unused door", "rule": "des-015",
                           "kind": "work"},
                          {"finding": 2, "title": "Split the long command", "rule": "des-007",
                           "kind": "work"},
                          {"finding": 3, "title": "Add a rule on speed", "rule": "new",
                           "kind": "decision"}]}
    return f"Report.\n\n{overhaul_run.BLOCK_MARKER}\n```yaml\n{json.dumps(block)}\n```\n"


def answers() -> dict[str, object]:
    """Overhaul #40 closed 1 Oct; since then retros #42 and #43 closed with their blocks and #46
    without one; #41 closed before it. #44 took finding 1 and closed, open #45 takes finding 2."""
    return {
        "issues.json": [
            issue(40, "docs/overhaul-20260930", "2026-10-01T00:00:00Z"),
            issue(41, "docs/retro-20260920", "2026-09-20T00:00:00Z"),
            issue(42, "docs/retro-20261020", "2026-10-20T00:00:00Z"),
            issue(43, "retro: fleet 20261101", "2026-11-01T00:00:00Z", labels=("retro",)),
            issue(44, "feat/prune-20261010", "2026-10-11T00:00:00Z", "Takes overhaul #40 finding 1.",
                  labels=("work",)),
            issue(46, "docs/retro-20261105", "2026-11-05T00:00:00Z"),
            issue(47, "fix/other-20261012", "2026-10-12T00:00:00Z", "Overhaul #39 finding 1.",
                  reason="not_planned"),
        ],
        "open-issues.json": [
            issue(45, "feat/split-20261102", None, "Refs overhaul #40 finding 2."),
            issue(THIS, "docs/overhaul-20261112", None)],
        "comments-40.json": [{"body": overhaul_block()}],
        "comments-42.json": [{"body": retro_block(42, ["Lost reports", "Slow suite"], True)}],
        "comments-43.json": [{"body": "Hello."}, {"body": retro_block(43, ["Lost reports"], False)}],
        "comments-41.json": [], "comments-46.json": [],
    }


class FakeDoor:
    """The read's GitHub reads, recorded, from `given`."""

    def __init__(self, given: dict[str, object]) -> None:
        self.given, self.reads, self.missing = given, [], []

    def read(self, name: str) -> object:
        self.reads.append(name)
        return self.given[name]

    def closed_issues(self):
        return self.read("issues.json")

    def open_issues(self):
        return self.read("open-issues.json")

    def issue(self, number):
        return self.read(f"issue-{number}.json")

    def comments(self, number):
        return self.read(f"comments-{number}.json")


def gathered(checkout: Path, given: dict[str, object] | None = None,
             too_early: bool = False) -> overhaul_run.Gathered:
    door = FakeDoor(given or answers())
    found = overhaul_run.gather(THIS, door, overhaul_run.book_rules(ROOT),
                            FACTS, NOW, show, too_early)
    assert found is not None
    return found


class WindowDoor(FakeDoor):
    """The same reads server-side (retro.WINDOW_READS), as GitHub answers them: the closed issues
    by label, or updated (here: closed) since a time; records the issues it hands over."""

    def __init__(self, given: dict[str, object]) -> None:
        super().__init__(given)
        self.handed: list[int] = []

    def closed_issues_labelled(self, label):
        return [item for item in self.given["issues.json"] if label in retro.label_names(item)]

    def closed_issues_since(self, since):
        found = [item for item in self.given["issues.json"]
                 if since is None or retro.when(item["closed_at"]) >= retro.when(since)]
        self.handed += [item["number"] for item in found]
        return found

    def pulls_until(self, stop):
        raise AssertionError("an overhaul reads no pull requests")

    def pull(self, number):
        raise AssertionError("an overhaul reads no pull requests")


def test_the_read_takes_only_the_closed_issues_since_the_last_overhaul(checkout):
    """A door that reads server-side hands over the runs by their labels and then only the
    closed issues since overhaul #40 closed, not #41 before it: the draft of the whole read. With
    no labelled overhaul to start from, every closed issue is read, as nothing bounds the window."""
    given = answers()
    given["issues.json"][0]["labels"] = [{"name": "discovery"}]
    rules, facts = overhaul_run.book_rules(ROOT), FACTS
    door = WindowDoor(given)
    found = overhaul_run.gather(THIS, door, rules, facts, NOW, show)
    whole = overhaul_run.gather(THIS, FakeDoor(given), rules, facts, NOW, show)
    assert found is not None and whole is not None and found.data() == whole.data()
    assert sorted(door.handed) == [40, 42, 43, 44, 46, 47] and "issues.json" not in door.reads

    door = WindowDoor(answers())
    assert overhaul_run.gather(THIS, door, rules, facts, NOW, show).data() == gathered(checkout).data()
    assert sorted(door.handed) == [40, 41, 42, 43, 44, 46, 47]


@pytest.mark.distinct("asserts each rule with what checks it")
def test_the_draft_names_every_rule_with_what_checks_it(checkout):
    found = gathered(checkout)
    text = overhaul_run.draft(found)
    rules = overhaul_run.book_rules(ROOT)
    assert len(rules) > 40
    for rule in rules:
        assert f"- **{rule.id} {rule.name}** (checked by: " in text
    block = overhaul_run.read_block(text)
    assert [rule["id"] for rule in block["rules"]] == [rule.id for rule in rules]
    checks = {rule["id"]: rule["checked_by"] for rule in block["rules"]}
    assert checks["gen-002"] == ["test", "check", "judgment"]
    assert checks["gen-004"] == ["judgment"]
    assert checks["pub-001"] == ["check"]
    assert "p-go-001" not in checks, "a retired rule is no live rule"
    assert checks["doc-006"] == ["check"]
    assert block["looked_at"] == {part: "" for part in overhaul_run.LOOKED_AT}
    assert block["verdicts"] == block["findings"] == block["went_well"] == []


def test_the_draft_holds_the_retros_since_the_last_overhaul_and_its_findings(checkout):
    found = gathered(checkout)
    assert (found.since_overhaul, found.since) == (40, "2026-10-01T00:00:00Z")
    assert [row["retro"] for row in found.retros] == [42, 43, 46]
    assert found.retros[0]["broken"] == ["field-report"]
    assert found.retros[0]["findings"] == {"work": 2, "decision": 1}
    assert found.retros[0]["previous"] == {"scored": 2, "closed": 1, "recurred": 1}
    assert found.retros[2] == {"retro": 46, "closed_at": "2026-11-05T00:00:00Z", "block": False}
    assert [(item["finding"], item["issues"], item["state"])
            for item in found.previous["findings"]] == [(1, [44], "closed"), (2, [45], "open"),
                                                        (3, [], "none")]
    text = overhaul_run.draft(found)
    assert "Since overhaul #40 started, 2026-10-01T00:00:00Z" in text
    assert "| #42 | 6 | 5 | 1 | field-report | 2, 1 | 1 of 2, 1 |" in text
    assert "| #46 | no report block found | | | | | |" in text
    assert "Finding classes more than one retro named: Lost reports." in text
    assert "| 2. Split the long command | des-007 | work | #45 | open |" in text
    assert "Against overhaul #40: unreached 9 then, 3 now" in text
    assert "### Reached by nothing but tests" in text


@pytest.mark.distinct("asserts too early to score")
def test_with_the_countdown_on_a_finding_still_open_is_too_early_to_score(checkout):
    """Overhaul #40's finding 2, which open #45 takes, had no time to land: too early to score,
    not open; each retro row counts the previous findings it found too early apart from those it
    scored, here a third one retro #42 listed so."""
    given = answers()
    block = retro_block(42, ["Lost reports", "Slow suite"], True)
    sha, path = f"{42:040x}", "docs/retro-42.md"
    data = retro.read_block(DOCS[(sha, path)])
    data["previous"]["findings"].append({"state": retro.TOO_EARLY, "recurred": False})
    DOCS[(sha, path)] = f"# Retro draft\n\n{retro.BLOCK_MARKER}\n```yaml\n{json.dumps(data)}\n```\n"
    given["comments-42.json"] = [{"body": block}]
    found = gathered(checkout, given, too_early=True)
    assert found.retros[0]["previous"] == {"scored": 2, "closed": 1, "recurred": 1, "too_early": 1}
    assert [(item["finding"], item["issues"], item["state"])
            for item in found.previous["findings"]] == [(1, [44], "closed"),
                                                        (2, [45], "too early to score"),
                                                        (3, [], "none")]
    text = overhaul_run.draft(found)
    assert "| previous findings closed, recurred, too early |" in text
    assert "| #42 | 6 | 5 | 1 | field-report | 2, 1 | 1 of 2, 1, 1 |" in text
    assert "| 2. Split the long command | des-007 | work | #45 | too early to score |" in text
    off = gathered(checkout, given)  # off, the built-in: scored as before the countdown
    assert off.retros[0]["previous"] == {"scored": 3, "closed": 1, "recurred": 1}
    assert "| 2. Split the long command | des-007 | work | #45 | open |" in overhaul_run.draft(off)
    DOCS.pop((sha, path))


def test_an_overhaul_is_due_after_three_retros_or_thirty_days_and_resets_at_its_start(tmp_path):
    """The overhaul countdown, by SE's one review trigger (components/review-due, through
    scripts/review_door.py): the retros closed since the newest overhaul started, a duplicate
    retro not among them; the next overhaul resets it at its start, open or closed. Due at 3
    retros or 30 days after that start with a retro closed; each rule is off at 0."""
    given = answers()
    given["issues.json"].append(issue(48, "docs/retro-20261106", "2026-11-06T00:00:00Z",
                                      reason="duplicate"))
    closed = [retro.issue_of(item) for item in given["issues.json"]]
    built_in = retro.settings(tmp_path, "overhaul")
    assert built_in == {"due_after": 3, "days": 30, "budget": 3} and overhaul_run.countdown_on(tmp_path)

    def counted(closed, opened=(), now=NOW, root=tmp_path):
        return retro.ask_due(retro.due_request(closed, list(opened), [], "", "main", root,
                                               now))["overhaul"]

    found = counted(closed)
    assert (found.since_run, found.count, found.due) == (40, 3, True)  # #42, #43 and #46
    assert found.reason == "3 retros closed since the last overhaul (due at 3)"
    for title in ("docs/overhaul-20261107", "overhaul-20261107"):
        found = counted(closed + [retro.issue_of(issue(49, title, "2026-11-07T00:00:00Z"))])
        assert (found.since_run, found.count, found.due) == (49, 0, False)
    # A work ticket whose name starts like an overhaul's is no overhaul.
    assert counted(closed + [retro.issue_of(issue(49, "overhaul-the-docs",
                                                  "2026-11-07T00:00:00Z"))]).count == 3
    without = [item for item in closed if not overhaul_run.is_overhaul(item)]
    open_overhaul = retro.issue_of({**issue(THIS, "docs/overhaul-20261112", None),
                                    "created_at": "2026-10-25T00:00:00Z"})
    found = counted(without, [open_overhaul])
    assert (found.count, found.open, found.due) == (2, [THIS], False)  # #43 and #46
    found = counted(without, [open_overhaul], datetime(2026, 11, 24, 0, tzinfo=timezone.utc))
    assert found.due and found.reason == ("30 days since the last overhaul with 2 retros closed "
                                          "(due after 30 days)")
    assert counted(without).count == 4  # the whole history: #41 too
    off = tmp_path / "off"
    off.mkdir()
    (off / "se.toml").write_text("[overhaul]\ndue_after = 0\ndays = 0\n", encoding="utf-8")
    assert not counted(without, root=off).due
    assert not overhaul_run.countdown_on(off)
    (tmp_path / "se.toml").write_text("[overhaul]\ndue_after = -1\n", encoding="utf-8")
    with pytest.raises(work_tickets.QueueError, match="overhaul.due_after is -1; it must be a whole number"):
        overhaul_run.countdown_on(tmp_path)


def test_without_a_closed_overhaul_the_window_is_the_whole_history(checkout):
    given = answers()
    given["issues.json"] = [item for item in given["issues.json"] if item["number"] != 40]
    found = gathered(checkout, given)
    assert found.since is None and found.previous is None
    assert [row["retro"] for row in found.retros] == [41, 42, 43, 46]
    assert "no overhaul has run" in overhaul_run.draft(found)


def test_without_gh_read_prints_its_reads_round_by_round_and_takes_the_answers(
        checkout, tmp_path, monkeypatch, capsys):
    monkeypatch.setattr(work_tickets, "hand_off", lambda: True)
    monkeypatch.setattr(retro, "git_show", lambda root: show)  # the linked retro docs
    directory, out = tmp_path / "answers", tmp_path / "draft.md"
    directory.mkdir()
    arguments = ["overhaul-read", str(THIS), "--answers", str(directory), "--out", str(out), "--repo", REPO,
                 "--worktree", str(checkout)]
    given = answers()
    # The host's list_issues names no close time: each retro and overhaul is read one by one.
    listed = {name: [{key: value for key, value in item.items() if key != "closed_at"}
                     for item in given[name]] for name in ("issues.json", "open-issues.json")}
    # The overhaul issue itself is read first, for its kind (issue_kinds.check).
    this = next(item for item in given["open-issues.json"] if item["number"] == THIS)
    rounds = [{**listed, f"issue-{THIS}.json": this},
              {f"issue-{item['number']}.json": item for item in given["issues.json"]
               if item["number"] in (40, 41, 42, 43, 46)},
              {name: value for name, value in given.items() if name.startswith("comments-")}]
    expected = [["issue_read", "list_issues", "list_issues"], ["issue_read"] * 5, ["issue_read"] * 4]
    for answer, tools in zip(rounds, expected):
        assert retro.main(arguments) == 0
        output = capsys.readouterr().out
        steps = [line.split(" ", 2)[1] for line in output.splitlines() if line[:1].isdigit()]
        assert steps == tools, output
        assert f"Then: retro.py overhaul-read {THIS} --answers {directory}" in output
        for name, value in answer.items():
            (directory / name).write_text(json.dumps(value), encoding="utf-8")
    assert retro.main(arguments) == 0
    assert "Wrote the overhaul draft of #50" in capsys.readouterr().out
    assert overhaul_run.read_block(out.read_text(encoding="utf-8"))["since_overhaul"] == 40


def answered(text: str) -> str:
    """The draft `text` with every standing question and every question of the overhaul's own
    answered: the first "The suite stays fast.", each "None" does not answer "The tests.", the rest
    None."""
    open_ended = {item["name"] for item in work_tickets.standing_fields() if not item["none_ok"]}
    text = re.sub(r"^(### [^\n]+\n\n)<!-- (\w+): [^\n]*-->$",
                  lambda match: match[1] + ("The tests." if match[2] in open_ended else "None."),
                  text, flags=re.MULTILINE)
    return text.replace("None.", "The suite stays fast.", 1)


def judged_draft(checkout: Path, **changes: object) -> str:
    """The draft of overhaul #50 with its questions answered and its block judged; `changes`
    replace parts of the judgment."""
    text = answered(overhaul_run.draft(gathered(checkout)))
    data = overhaul_run.read_block(text)
    data.update({
        "verdicts": [{"rule": rule["id"], "strays": "none", "how": "Holds."}
                     for rule in data["rules"]],
        "looked_at": {part: "Nothing to change." for part in overhaul_run.LOOKED_AT},
        "findings": [
            {"title": "Prune the three functions only tests reach", "body": "See the facts.",
             "rule": "des-015", "place": "scripts/retro.py", "controversial": False, "others": "Gerrit and GitHub both gate a merge on its checks."},
            {"title": "Name the speed of the suite as a rule", "body": "The suite grows.",
             "rule": "tst-002", "place": overhaul_run.BOOK.as_posix(), "controversial": False, "others": "Gerrit and GitHub both gate a merge on its checks."},
            {"title": "Add a rule that every overhaul compares itself", "body": "None compares.",
             "rule": "new", "place": "src/agents/se.md", "controversial": False,
             "sources": ["https://example.com/practice"], "others": "Gerrit and GitHub both gate a merge on its checks."}],
        "went_well": ["The retros kept their blocks."]})
    data.update(changes)
    return text[:text.rfind(overhaul_run.BLOCK_MARKER)] + overhaul_run.BLOCK_MARKER + "\n```yaml\n" + \
        json.dumps(data, indent=2) + "\n```\n"


def finding(**changes: object) -> dict:
    return {"title": "Prune the three functions only tests reach", "body": "See the facts.",
            "rule": "des-015", "place": "scripts/retro.py", "controversial": False, **changes}


def verdicts(**changes: object) -> list[dict]:
    rules = overhaul_run.book_rules(ROOT)
    return [{"rule": rule.id, "strays": "none", "how": "Holds.", **changes} for rule in rules]


@pytest.mark.parametrize(("changes", "refusal"), [
    ({"verdicts": verdicts()[1:]}, "gen-001 has no verdict"),
    ({"verdicts": [*verdicts(), verdicts()[0]]}, "gen-001 has two verdicts"),
    ({"verdicts": verdicts(strays="a bit")}, "the verdict on gen-001: strays is one of none"),
    ({"verdicts": verdicts(how=" ")}, "the verdict on gen-001 has no how"),
    ({"verdicts": [*verdicts(), {"rule": "gen-999", "strays": "none", "how": "x"}]},
     "the verdict on gen-999 names no rule of the book"),
    ({"looked_at": {**{part: "x" for part in overhaul_run.LOOKED_AT}, "speed": ""}},
     '`looked_at.speed` is empty ("nothing to change" is an answer)'),
    ({"looked_at": {part: "x" for part in overhaul_run.LOOKED_AT[1:]}}, "`looked_at.outside` is empty"),
    ({"findings": [finding(rule="")]}, "has no rule: a rule's id, or new"),
    ({"findings": [finding(rule="des-999")]}, 'names the rule "des-999", which is not in the book'),
    ({"findings": [finding(place="")]}, "has no place: the file it changes"),
    ({"findings": [finding(body="")]}, "has no body"),
    ({"findings": [finding(title="Prune it")]}, "needs a title of 5 words or more"),
    ({"findings": [finding(controversial=True)]}, "is controversial without a why"),
    ({"findings": [finding(issue=60)]}, "has the unknown field issue"),
    ({"went_well": [" "]}, "`went_well` is empty: record what went well"),
])
def test_file_refuses_an_incomplete_judgment_and_writes_nothing(checkout, tmp_path, monkeypatch,
                                                                changes, refusal):
    writes = []
    monkeypatch.setattr(work_tickets, "hand_off", lambda: False)
    monkeypatch.setattr(work_tickets, "run_plan", lambda plan, actions: writes.append(plan))
    draft = tmp_path / "draft.md"
    draft.write_text(judged_draft(checkout, **changes), encoding="utf-8")

    assert retro.main(["overhaul-file", str(THIS), "--draft", str(draft), "--repo", REPO,
                          "--worktree", str(checkout)]) == 1
    assert writes == []
    with pytest.raises(work_tickets.QueueError) as raised:
        overhaul_run.judged(draft.read_text(encoding="utf-8"), THIS)
    assert "The judgment of overhaul #50 is not complete, so nothing was written" in str(raised.value)
    assert refusal in str(raised.value)


def test_the_judged_block_s_adapter_finds_what_judgment_problems_finds(checkout):
    """templates/overhaul-judgment.md checks the block through judgment_problems: on the drafts
    of the refusal test, and on the complete judgment, its problems are the same."""
    test = test_file_refuses_an_incomplete_judgment_and_writes_nothing
    drafts = [judged_draft(checkout, **case[0]) for mark in test.pytestmark
              if mark.name == "parametrize" for case in mark.args[1]] + [judged_draft(checkout)]
    for draft in drafts:
        assert retro.adapter_problems(overhaul_run.JUDGMENT_TEMPLATE, draft) == overhaul_run.judgment_problems(
            overhaul_run.read_block(draft))
    assert retro.adapter_problems(overhaul_run.JUDGMENT_TEMPLATE, drafts[-1]) == []


def test_file_refuses_another_overhauls_draft_and_a_draft_without_its_block(checkout):
    with pytest.raises(work_tickets.QueueError, match="The draft is overhaul #50's, not #51's"):
        overhaul_run.judged(judged_draft(checkout), 51)
    with pytest.raises(work_tickets.QueueError, match="The draft has no"):
        overhaul_run.judged("# Overhaul draft for #50\n", THIS)


def test_the_overhauls_deck_uses_the_retros_template_its_steps_then_a_decision_per_finding(
        checkout, tmp_path, fake_processes, capsys):
    """SE#1826: the overhaul's one output is a deck of the same template as the retro's, which the render
    component fills and builds (`se render run-deck`, components/render/report)."""
    asked = {}

    def run_deck(call):
        words = call.words
        asked.update(json.loads(call.stdin), host=words[words.index("--host") + 1])
        return Answer(0)

    fake_processes.on(lambda call: call.words[1:3] == ["render", "run-deck"], run_deck)
    text = judged_draft(checkout)
    steps, decisions = overhaul_run.deck_parts(text, overhaul_run.judged(text, THIS), THIS)
    assert [heading for heading, _ in steps] == [item["heading"] for item in overhaul_run.overhaul_template()["fields"]]
    body = dict(steps)
    assert "| gen-001 Mechanize first | none | Holds. |" in body["Verdicts"]
    assert body["Findings"].split("\n") == ["- 1. Prune the three functions only tests reach (work)",
                                            "- 2. Name the speed of the suite as a rule (decision)",
                                            "- 3. Add a rule that every overhaul compares itself (decision)"]
    assert overhaul_run.BLOCK_MARKER not in body["The facts"] and body["The facts"].strip()
    assert body[
        "The standing questions"].startswith("## What came back from real use since the last retro?\n\nThe suite stays fast.")
    assert [heading for heading, _ in decisions] == [
        "1. Prune the three functions only tests reach", "2. Name the speed of the suite as a rule",
        "3. Add a rule that every overhaul compares itself"]
    for _, note in decisions:
        assert re.findall(r"^## (.+)$", note, re.MULTILINE) == ["Current situation", "The problem", "What others do"]
        assert "\n```pugh\ncriteria:\n" in note
        assert template_door.refusals(template_door.check(note, template="decision")) == []
    assert decisions[1][1].startswith("## Current situation\n\nThe suite grows.")
    assert "It is the person's decision." in decisions[1][1]
    assert "Rule: tst-002 (a rule change)." in decisions[1][1]
    assert "Sources: https://example.com/practice." in decisions[2][1]
    draft = tmp_path / "draft.md"
    draft.write_text(text, encoding="utf-8")
    assert retro.main(["overhaul-deck", str(THIS), "--draft", str(draft), "--destination", str(tmp_path / "o.html"),
                          "--host", "claude-app"]) == 0
    assert asked["title"] == "Overhaul #50" and asked["host"] == "claude-app"
    assert asked["subtitle"] == "1 rules judged: 3 findings" or asked["subtitle"].endswith("3 findings")
    assert asked["kind"] == {"noun": issue_kinds.OVERHAUL.noun, "document_type": "Overhaul report", "anything_else": False}
    assert "a title page, 7 steps and 3 decision chapter(s)" in capsys.readouterr().out


class FakeTracker:
    """The issue writes of the gh door, recorded."""

    def __init__(self) -> None:
        self.calls: list[tuple[str, dict]] = []

    def actions(self, root, repo):
        return {name: (lambda arguments, _, name=name: self.calls.append((name, arguments)))
                for name in ("comment_issue", "close_issue", "add_label", "remove_label")}

    def issue(self, number: int) -> dict:
        """The run's issue, read for its kind (issue_kinds.check) before anything is written."""
        return {"number": number, "title": "overhaul-20261112", "labels": ["discovery"], "state": "open"}

    def comments(self, number: int) -> list[dict]:
        return []


def test_file_marks_rule_changes_for_the_person_posts_the_report_and_files_nothing(
        checkout, tmp_path, monkeypatch, capsys):
    tracker = FakeTracker()
    monkeypatch.setattr(work_tickets, "hand_off", lambda: False)
    monkeypatch.setattr(work_tickets, "tracker_actions", tracker.actions)
    monkeypatch.setattr(work_tickets, "filing_door", lambda root, repo: tracker)
    draft = tmp_path / "draft.md"
    draft.write_text(judged_draft(checkout), encoding="utf-8")

    assert retro.main(["overhaul-file", str(THIS), "--draft", str(draft), "--repo", REPO,
                          "--worktree", str(checkout)]) == 0
    # The report, then its blessed state: the report is the overhaul's blessing, the gate open,
    # its three findings filed with `file --finding 50:<k>` until the last outcome closes it
    # (SE#2006).
    assert [name for name, _ in tracker.calls] == ["comment_issue", "comment_issue"]
    assert all(arguments["issue_number"] == THIS for _, arguments in tracker.calls)
    assert tracker.calls[1][1]["body"].startswith(fake_review_filing.state_marker("blessed", 3))
    comment = tracker.calls[0][1]["body"]
    assert comment.startswith(overhaul_run.REPORT_MARKER + "\n# Overhaul #50: the report\n")
    headings = [item["heading"] for item in overhaul_run.overhaul_template()["fields"] if item["in_body"]]
    at = [comment.index(f"\n## {heading}\n") for heading in headings]
    assert at == sorted(at)
    assert ("## The standing questions\n\n### What came back from real use since the last retro?"
            "\n\nThe suite stays fast.\n") in comment
    assert ("### What does the outside world do, and what can we learn from it?\n\nNone."
            in comment)
    assert template_door.refusals(template_door.check(comment, template=overhaul_run.TEMPLATE_NAME)) == []
    assert "| gen-001 Mechanize first | none | Holds. |" in comment
    assert "- **outside**: Nothing to change." in comment
    assert ("- **1. Prune the three functions only tests reach** (work, for SE to file; rule "
            "des-015; place `scripts/retro.py`)") in comment
    assert ("- **2. Name the speed of the suite as a rule** (decision, for the owner's decision "
            "list: it changes a rule; a rule change; rule tst-002; place "
            "`src/skills/work-model/references/rules.md`)") in comment
    assert ("- **3. Add a rule that every overhaul compares itself** (decision, for the owner's "
            "decision list: it changes a rule; a rule change; rule new;") in comment
    assert "  - Source: https://example.com/practice" in comment
    assert "This overhaul filed no issue." in comment and "`overhaul #50 finding <k>`" in comment
    assert "## The facts" in comment and "\n#### The rule book (" in comment
    assert "#### The standing questions" not in comment  # answered above, not repeated as facts
    assert overhaul_run.JUDGE_BEGIN not in comment and "## Judgment" not in comment
    block = overhaul_run.read_block(comment)
    assert [(item["finding"], item["kind"], item["rule_change"]) for item in block["findings"]] == [
        (1, "work", False), (2, "decision", True), (3, "decision", True)]
    out = capsys.readouterr().out
    assert "1 work and 2 decision finding(s), 2 of them rule changes; no issue filed" in out


def test_file_refuses_a_draft_that_leaves_a_question_open(checkout):
    question = template_door.show(overhaul_run.TEMPLATE_NAME, nested=["overhaul_questions"])["fields"][-1]["heading"]
    text = judged_draft(checkout)
    left = text.replace(f"### {question}\n\nNone.\n", f"### {question}\n\n")
    assert left != text
    with pytest.raises(work_tickets.QueueError,
                       match=re.escape(f"The overhaul's own questions: {question} is empty")):
        overhaul_run.judged(left, THIS)
    assert overhaul_run.judged(text, THIS)["overhaul"] == THIS


def test_the_next_read_scores_the_findings_file_posted(checkout, tmp_path, monkeypatch):
    tracker = FakeTracker()
    monkeypatch.setattr(work_tickets, "hand_off", lambda: False)
    monkeypatch.setattr(work_tickets, "tracker_actions", tracker.actions)
    monkeypatch.setattr(work_tickets, "filing_door", lambda root, repo: tracker)
    draft = tmp_path / "draft.md"
    draft.write_text(judged_draft(checkout), encoding="utf-8")
    assert retro.main(["overhaul-file", str(THIS), "--draft", str(draft), "--repo", REPO,
                          "--worktree", str(checkout)]) == 0
    given = answers()
    given["issues.json"].append(issue(THIS, "docs/overhaul-20261112", "2026-11-12T13:00:00Z"))
    given["open-issues.json"] = [issue(51, "feat/rules-20261113", None, "overhaul #50 finding 2")]
    given[f"comments-{THIS}.json"] = [{"body": tracker.calls[0][1]["body"]}]

    found = overhaul_run.gather(60, FakeDoor(given), overhaul_run.book_rules(ROOT),
                            FACTS, NOW, show)
    assert found.since_overhaul == THIS and found.retros == []
    assert [(item["finding"], item["kind"], item["issues"], item["state"])
            for item in found.previous["findings"]] == [
        (1, "work", [], "none"), (2, "decision", [51], "open"), (3, "decision", [], "none")]


def test_file_without_gh_prints_the_report_and_its_state(checkout, tmp_path, monkeypatch, capsys):
    monkeypatch.setattr(work_tickets, "hand_off", lambda: True)
    draft = tmp_path / "draft.md"
    draft.write_text(judged_draft(checkout), encoding="utf-8")

    assert retro.main(["overhaul-file", str(THIS), "--draft", str(draft), "--repo", REPO,
                          "--worktree", str(checkout)]) == 0
    out = capsys.readouterr().out
    assert "GitHub plan: the report of overhaul #50" in out
    assert '1. add_issue_comment {"body": "<!-- se:overhaul-report -->' in out
    assert '2. add_issue_comment {"body": "<!-- se:retro-state blessed findings=3 -->' in out
    assert "issue_write {" not in out


def filed_through_se_issues(fake_processes) -> list[list[str]]:
    """The words of each `se issues file` the run filing asks (work_tickets.py file_run_issue), each
    with its body file's text last, answered as filed."""
    asked: list[list[str]] = []

    def answer(invocation):
        words = invocation.words
        asked.append([*words[1:], Path(words[words.index("--body-file") + 1]).read_text(encoding="utf-8")])
        return fake_processes_module.Answer(0, "Filed work issue https://github.com/o/repo/issues/9\n")
    fake_processes.on(lambda invocation: fake_processes_module.is_se(invocation)
                      and invocation.words[1:3] == ["issues", "file"], answer)
    return asked


def test_new_files_the_overhaul_issue_through_file_labelled_discovery(checkout, monkeypatch,
                                                                       capsys, fake_processes):
    """The run is filed through `se issues file` (components/delegation), labelled discovery and not
    ready, past the filing check, which is what files it first: no worker takes it."""
    asked = filed_through_se_issues(fake_processes)
    monkeypatch.setattr(work_tickets, "today_stamp", lambda: "20261112")

    assert retro.main(["overhaul-new", "--repo", REPO, "--worktree", str(checkout)]) == 0
    words, body = asked[0][:-1], asked[0][-1]
    assert words[:2] == ["issues", "file"] and words[words.index("--title") + 1] == "overhaul-20261112"
    assert words[words.index("--label") + 1] == "discovery" and words[words.index("--repo") + 1] == REPO
    assert {"--no-gate", "--not-ready"} <= set(words)
    assert body.startswith("<!-- se:fleet -->\n\n## Situation\n") and "---" not in body.split("\n")[0]
    assert "retro.py overhaul-read <this issue> --out <draft>" in body
    assert "retro.py overhaul-file <this issue> --draft <draft>" in body
    assert capsys.readouterr().out.strip() == "Filed work issue https://github.com/o/repo/issues/9"


def test_new_files_the_overhaul_template_while_the_work_template_refuses(checkout, monkeypatch,
                                                                       capsys, tmp_path):
    """The template passes the work template as it stands: with `[templates] enforce = "refuse"` on the
    integration branch, the template gate `se issues file` asks marks it with the work template and
    refuses nothing."""
    monkeypatch.setenv("HOME", str(tmp_path / "home"))
    (checkout / "se.toml").write_text('[project]\nauthored_content = ["README.md"]\n\n'
                                      '[templates]\nenforce = "refuse"\n', encoding="utf-8")
    git(checkout, "add", ".")
    git(checkout, "commit", "-q", "-m", "Templates refuse", when="2026-03-02T00:00:00Z")
    git(checkout, "update-ref", "refs/remotes/origin/main", "HEAD")
    _, text = overhaul_run.template_body()
    made = work_tickets.filing_gate(checkout, "body", {"template": "work", "command": "file",
                                                       "fields": None, "text": text})
    assert "<!-- se:template se/work " in made["body"]
    assert work_tickets.filing_gate(checkout, "check", {
        "repo": REPO, "command": "file", "title": "overhaul-20261116", "body": made["body"],
        "template": "work", "existing": None, "hold": False, "given": made["given"]})["held"] is False
    assert "the work template refuses" not in capsys.readouterr().err  # at most the title-shape warning
