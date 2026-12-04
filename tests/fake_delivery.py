"""The process door's answers for the Go delivery component (components/delivery), as
tests/fake_processes.py hands them out: `se delivery <command>` by a test's own answers
(`se_delivery`), and the one acceptance's reads and the delivered-tip record from the stores the
Go component reads (`delivery_verdict`)."""

from __future__ import annotations

import json
import subprocess
import sys
from pathlib import Path

import pytest

from fake_processes import OWNER, Answer, Handler, Invocation, is_se, se_template


def is_se_delivery(invocation: Invocation) -> bool:
    """A call of the Go delivery component's verb, `se delivery <command>` (components/delivery), as
    a `work_tickets.py` command that routes to it runs it (scripts/go_door.py `route`)."""
    return is_se(invocation) and invocation.words[1:2] == ["delivery"]


#: `se delivery guard`'s answer where the branch removes no test and no authored sentence.
GUARD_PASSES = "No removed protected content found.\n"


def se_delivery(answers: dict[str, "Answer | str | int | Handler"] | None = None) -> Handler:
    """A handler answering `se delivery <command>` for a test of what a Python caller does with a
    delivery command: the route's probe (`<command> --help`) with 0, each command from `answers` (an
    Answer, its stdout, its exit code, or a handler of the invocation). What a delivery command does
    is its Go tests' (components/delivery), so no Python twin computes it; a command `answers` does
    not name fails the test, naming it, but `identity`, which the Go command answers itself, in
    this process's host of the engine (components/cmd/engine-host), its git through the test's git door: what sync sets
    is what the test's repository holds; and the landing's guard (`guard`, which push's field
    report check and integrate ask), answered as a branch that removes nothing (GUARD_PASSES): a
    test of what a caller does with its refusal hands its own answer, which wins."""
    given = answers or {}

    def answer(invocation: Invocation) -> Answer | subprocess.CompletedProcess | int | str | None:
        lead = invocation.words[2] if len(invocation.words) > 2 else ""
        if invocation.words[3:] == ["--help"]:
            return Answer(0, f"usage: se delivery {lead}\n")
        if lead not in given and is_delivery_verdict(invocation):
            return delivery_verdict(invocation)  # the verdict store's answer, as without a handler
        if lead not in given and lead == "identity":
            return se_template(invocation)  # the engine's host runs it, as it runs the templates
        if lead not in given and lead == "guard":
            return Answer(0, GUARD_PASSES)  # what the guard finds is its Go tests' (guard_test.go)
        if lead not in given:
            pytest.fail(f"{OWNER}: no fake answers `{invocation.text()}`, a Go delivery command; give the test's "
                        "fake_processes fixture a handler: fake_processes.on(is_se_delivery, "
                        f"se_delivery({{{lead!r}: <answer>}})), both from {OWNER}", pytrace=False)
        reply = given[lead]
        return reply(invocation) if callable(reply) else reply

    return answer


def delivered_tip(work: Path) -> dict | None:
    """The delivered-tip record in the queue folder `work` (components/delivery/latepush.go), None
    where none is kept: what a test of deliver or push --redeliver reads back."""
    record = work / "delivered-tip.json"
    return json.loads(record.read_text(encoding="utf-8")) if record.is_file() else None


def is_delivery_verdict(invocation: Invocation) -> bool:
    """A call of the one acceptance's reads (`se delivery accept --json`, `guard-push`) or of the
    delivered-tip record (`se delivery delivered-tip`), as push, integrate, release and deliver ask
    them through scripts/work_tickets.py `delivery_answer`."""
    lead = invocation.words[2:3]
    return is_se_delivery(invocation) and lead in (["guard-push"], ["delivered-tip"], ["accept"])


def calling_work_tickets():
    """The functions of the copy of work_tickets.py whose `delivery_answer` asked the Go command
    (tests/test_work_tickets.py loads one of its own): the project's settings as the calling code
    reads them, its integration branch and whether it runs the public check, which a test sets on
    that copy."""
    import inspect
    import types

    for frame in inspect.stack(context=0):
        found = frame.frame.f_globals
        if frame.function == "delivery_answer" and "public_check_enabled" in found:
            return types.SimpleNamespace(integration_branch=found["integration_branch"],
                                         public_check_enabled=found["public_check_enabled"])
    import work_tickets
    return work_tickets


def delivery_verdict(invocation: Invocation) -> Answer:
    """`se delivery accept --json`, `guard-push` and `delivered-tip` answered from the stores the
    Go component reads: the verdicts the suite records (scripts/verdicts.py), composed as
    components/delivery/acceptance.go `Acceptance` composes them (a passing suite verdict on
    exactly the tree, and the public check's unless se.toml turns it off), and the delivered-tip
    record (latepush.go). What each decides beyond that, the integration branch's landing without
    CI among it, is the Go tests'; a test of it hands its own handler, which wins."""
    import verdicts

    work_tickets = calling_work_tickets()
    words = invocation.words
    given = {words[i]: words[i + 1] for i in range(2, len(words) - 1) if words[i].startswith("--")}
    root = Path(given["--worktree"])
    lead = words[2]
    if lead == "delivered-tip":
        record = root / ".se" / "work" / "delivered-tip.json"
        before = json.loads(record.read_text(encoding="utf-8")) if record.is_file() else None
        if "--restore" in given:
            restored = json.loads(given["--restore"])
            if restored is None:
                record.unlink(missing_ok=True)
            else:
                record.write_text(json.dumps(restored, indent=2) + "\n", encoding="utf-8")
            return Answer(0)
        record.parent.mkdir(parents=True, exist_ok=True)
        record.write_text(json.dumps({"branch": given["--branch"], "tip": given["--tip"]}, indent=2) + "\n",
                          encoding="utf-8")
        return Answer(0, json.dumps(before, separators=(",", ":")) + "\n")
    commit = given.get("--rev", "HEAD") if lead == "accept" else words[-1]
    try:
        sha = verdicts.git(root, "rev-parse", "--verify", "--quiet", f"{commit}^{{commit}}")
        refusals = []
        if lead != "guard-push" or "--publication" not in words:
            refusals.append(verdicts.refusal(
                root, "suite", sha, f"check out {sha[:12]} clean and run work_tickets.py suite --worktree "
                "<checkout> until it passes (deliver and push never run it), then push again; there is no other way past",
                verdicts.resolved_versions(root)))
        if work_tickets.public_check_enabled(root):
            refusals.append(verdicts.refusal(
                root, "public-check", sha, f"run se public-check --repo <checkout> --rev {sha[:12]} until "
                "it passes (deliver runs it where it misses), then push again"))
        refusals = [refusal for refusal in refusals if refusal]
    except ValueError as error:
        refusals = [f"cannot read the verdicts of {commit}: {error}"]
    if lead == "accept" and "--json" in words:
        return Answer(0, json.dumps({"refusals": refusals}, separators=(",", ":")) + "\n")
    branch = work_tickets.integration_branch(root)
    if lead == "accept" and not refusals:  # --run of a tree carrying its verdicts runs no check
        return Answer(0, f"Accepted: {commit} carries the verdicts the integration branch {branch} needs\n")
    if not refusals:
        return Answer(0)
    lines = "\n".join(f"  {refusal}" for refusal in refusals)
    return Answer(1, "", f"error: Refusing to push {commit}: its tree is not acceptable on the integration "
                         f"branch {branch}; nothing was pushed:\n{lines}\n")
