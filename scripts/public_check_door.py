# se:template se/python-module 1.0.0
"""The one door to the public check, SE's Go component `components/public-check` (AGENTS.md "Public
safety"): a Python script runs the check or asks one of its text verbs here and keeps no detector of
its own (work issue "go-port-replaces-original"; `components/ports.toml` names the port).

`check` runs `se public-check <flags>` on a checkout and answers its exit code and output, as the
hooks and CI's check job run it. The text verbs ask `se public-check text`, the request's JSON on
stdin (scripts/go_door.py): a commit message's tracker references, attribution trailers and
addresses, the regex sources a script composes (`patterns`), a squash commit GitHub made, a text
masked by the lists, a templated text's findings of a private term, and what a local list switches
off. A request names no folder: the door sends the local list's text (`local_text`), so a test
answers it from the component's recording (tests/go_answers.py).
"""

from __future__ import annotations

import functools
from pathlib import Path

import git_door
import go_door
import process_door

ROOT = Path(__file__).resolve().parents[1]
LOCAL_FILE = ".public-check.local"
ALLOW_FILE = ".public-check-allow"
#: The rule a finding of a private term in a templated text names (templates' rule `private`).
PRIVATE_RULE = "private"


class SetupError(Exception):
    """The check refused its input: a usage or configuration problem, its reason as it said it."""


def check(root: Path | str, arguments: list[str]) -> tuple[int, str]:
    """The exit code (0 passed, 1 hits, 2 usage or setup error) and output of the check of the
    checkout `root` with `arguments`, its verdict naming SE's own commit."""
    words = ["public-check", "--repo", str(Path(root).resolve()), "--se", str(ROOT), *arguments]
    done = None
    for placed in go_door.binaries(ROOT):
        try:
            done = process_door.run([placed, *words], capture_output=True, text=True,
                                    encoding="utf-8", errors="replace")
        except FileNotFoundError:
            done = None  # no se binary on this machine, as on a fresh CI runner
        # A binary older than the verb answers a usage error that is no line of the check's own; the
        # check's setup error, exit code 2 too, is one.
        if done is not None and (done.returncode != 2 or done.stdout.startswith("public-check:")):
            break
        done = None
    if done is None:
        if not (ROOT / "components" / "go.mod").is_file():
            return 2, (f"public-check: error (se commit unknown): no se binary answers se public-check, and "
                       f"{ROOT} holds no components/ to build it from; install SE's binary (docs/install.md)\n")
        done = process_door.run(["go", "run", "./cmd/se", *words], capture_output=True, text=True,
                                encoding="utf-8", errors="replace", cwd=ROOT / "components")
    return done.returncode, done.stdout + done.stderr


def se_commit() -> str | None:
    """The commit of the se checkout this script runs from, or None outside a git checkout."""
    result = git_door.run("rev-parse", "HEAD", root=ROOT)
    return result.stdout.strip().lower() if result.returncode == 0 else None


def local_text(root: Path | str) -> str | None:
    """The text of the local list of the source at `root`, None where it has none: its own, or, in
    a linked git worktree that has none, its main checkout's (the check's `LocalListPath`, whose
    rule this follows: only a linked worktree's git directory has a `commondir`)."""
    root = Path(root)
    own = root / LOCAL_FILE
    candidates = [own]
    dot_git = root / ".git"
    if not own.is_file() and dot_git.is_file():
        text = dot_git.read_text(encoding="utf-8").strip()
        if text.startswith("gitdir:"):
            gitdir = (root / text[len("gitdir:"):].strip()).resolve()
            commondir = gitdir / "commondir"
            if commondir.is_file():
                common = (gitdir / commondir.read_text(encoding="utf-8").strip()).resolve()
                candidates.append(common.parent / LOCAL_FILE)
    for path in candidates:
        if path.is_file():
            return path.read_text(encoding="utf-8")
    return None


def _text(request: dict) -> dict:
    try:
        return go_door.ask(["public-check", "text"], request)
    except go_door.GoDoorError as error:
        raise SetupError(str(error)) from error


def _with_local(request: dict, root: Path | str | None) -> dict:
    text = None if root is None else local_text(root)
    return request if text is None else {**request, "local": text}


@functools.lru_cache(maxsize=None)
def patterns() -> dict[str, str]:
    """The regex sources of the commit gates' rules and of the public list's email-address term, in
    Python's syntax, for a script that composes them: `tracker_reference`, `attribution_trailer`,
    `message_address`, `email_address`."""
    return _text({"ask": "patterns"})


@functools.lru_cache(maxsize=4096)
def message(text: str) -> dict:
    """What the commit gates read in a commit message: `references` and `trailers` (each
    `{line, text}`), `addresses` (the line of each address) and `emails` (each `{line, kind}`)."""
    return _text({"ask": "message", "text": text})


def tracker_references(text: str) -> list[tuple[int, str]]:
    """(line, reference) for every tracker reference in a commit message (pub-004)."""
    return [(item["line"], item["text"]) for item in message(text)["references"]]


def attribution_trailers(text: str) -> list[tuple[int, str]]:
    """(line, trailer key) for every `Co-Authored-By:` or `Claude-Session:` line, in any case."""
    return [(item["line"], item["text"]) for item in message(text)["trailers"]]


def message_addresses(text: str) -> list[int]:
    """The line of every e-mail address in a commit message, whatever the address."""
    return list(message(text)["addresses"])


def emails(text: str) -> list[tuple[int, str]]:
    """(line, kind) of every e-mail address of the public list's email-address term: `personal`
    where its filter flags it, `github-noreply` for a GitHub account's, `other` for the rest."""
    return [(item["line"], item["kind"]) for item in message(text)["emails"]]


def made_on_github_by_owner(author: str, committer: str, owner: str | None) -> bool:
    """A commit GitHub made (web-flow committer) for the repository's owning account, such as the
    squash merge of a pull request into main."""
    if not owner:
        return False
    return _text({"ask": "github-owner", "author": author, "committer": committer, "owner": owner})["made"]


def mask(root: Path | str, text: str) -> str:
    """`text` with each match of the public list's user-profile-path term as `~`, then each term of
    the lists (the public list, and the local list of `root` where it holds one) as `<label>`."""
    return _text(_with_local({"ask": "mask", "text": text}, root))["text"]


def find(root: Path | str, text: str) -> list[tuple[int, int, str]]:
    """(line, column, label) of every term of the lists (the public list, and the local list of
    `root` where it holds one) in `text`, sorted; a local term's label is `local-term:<line>`."""
    found = _text(_with_local({"ask": "find", "text": text}, root))["found"]
    return [(item["line"], item["column"], item["label"]) for item in found]


def private_findings(title: str, body: str, root: Path | str, spans: list[dict] | None = None) -> list[dict]:
    """A refused finding for every term of the check's lists in a templated text's `title` or
    `body`, each naming the field that holds it and the list's label, never the term."""
    request = {"ask": "findings", "title": title, "body": body}
    if spans:
        request["spans"] = [{"field": span["field"], "first": span["first"], "lines": span["lines"]} for span in spans]
    return _text(_with_local(request, root))["findings"]


def local_off(root: Path | str) -> set[str] | None:
    """The public labels the local list of `root` switches off, None where it has none; SetupError
    where it does not load."""
    answer = _text(_with_local({"ask": "local"}, root))
    return set(answer["off"]) if answer["found"] else None
