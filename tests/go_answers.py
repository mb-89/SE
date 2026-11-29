"""Recorded answers of SE's Go components' verbs, for tests that start no process.

A script asks a Go component through scripts/go_door.py (`se <verb> <lead>`, the request's JSON
on stdin). In a test the process door's fake answers it from the component's recording,
`components/<verb>/testdata/answers.json`: each request a test asked, keyed by its digest, with the
answer the component gave it (`answer`). The component's Go test answers every recorded request
again and fails where an answer differs (`components/fleet/answers_test.go`), so a recording
never lags the Go code it stands for, and no Python twin of the component answers in its place
(work issue "go-port-replaces-original").

A request no recording holds fails its test, naming the one command that records it:

    uv run python tests/go_answers.py record -- <pytest arguments>

runs those tests in this process with SE_RECORD set, where the fake notes each unrecorded request
(`pending`) and answers it as missing; it then asks the component each one once with `go run` in
SE's `components/`, through the process door, and writes the answers into the recording, a change
the pull request shows. Then the tests pass without it. Without pytest arguments it runs the whole
suite and also drops each recorded answer no test asked. `VERBS` names the verbs answered so.
"""

from __future__ import annotations

import hashlib
import json
import os
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
COMPONENTS = ROOT / "components"
VARIABLE = "SE_RECORD"
#: How many rounds `record` runs the tests at most.
ROUNDS = 10
GENERATOR = "tests/go_answers.py"
#: The verbs answered from a recording, each `(<verb>, <lead>)` with the flags its recording runs
#: with, its component the folder `<verb>`: the template engine's scaffold of SE's own code
#: templates (a dry run, which reads no file but the templates), as the working tree holds them.
VERBS = {("fleet", "check"): (), ("work-queue", "answer"): (), ("template", "scaffold"): ("--root", str(ROOT), "--tree"),
         ("render", "finding-note"): ("--se", str(ROOT))}
#: The verbs whose refusal of a request is recorded too, its exit code and what it said on stderr
#: (`refused`), as a test asks for the refusal: a judged finding without what others do.
REFUSING = {("render", "finding-note")}

#: The requests the fake was asked and found no recording of, while SE_RECORD is set.
pending: list[tuple[list[str], dict]] = []
#: The keys of the recorded requests the fake answered, while SE_RECORD is set.
used: set[str] = set()


def recording(verb: str) -> Path:
    return COMPONENTS / verb / "testdata" / "answers.json"


def key(words: list[str], request: dict) -> str:
    """The digest a request is recorded under: its verb words and its JSON, keys sorted."""
    text = json.dumps([words, request], sort_keys=True, separators=(",", ":"), ensure_ascii=False)
    return hashlib.sha256(text.encode("utf-8")).hexdigest()[:24]


def read(verb: str) -> dict:
    path = recording(verb)
    if not path.is_file():
        return {}
    return json.loads(path.read_text(encoding="utf-8")).get("answers", {})


def write(verb: str, answers: dict) -> None:
    head = (f"by {GENERATOR} record from components/{verb}: each request a test asked of `se {verb}`, "
            "with the component's answer; do not edit, record anew with "
            "`uv run python tests/go_answers.py record -- <pytest arguments>`")
    # An at sign is written `\u0040`, the same JSON: after an escaped newline the public check would
    # read an e-mail address in a decorator of the code a recorded answer carries.
    entries = [f"{json.dumps(name)}: {json.dumps(entry, sort_keys=True, ensure_ascii=False)}".replace("@", "\\u0040")
               for name, entry in sorted(answers.items())]
    text = (f'{{"generated": {json.dumps(head)},\n"answers": {{\n' + ",\n".join(entries) + "\n}}")
    recording(verb).parent.mkdir(parents=True, exist_ok=True)
    recording(verb).write_text(text + "\n", encoding="utf-8")


def recorded(words: list[str]) -> bool:
    """Whether `se <words>` is a verb answered from a recording."""
    return tuple(words[:2]) in VERBS


def answer(words: list[str], stdin: bytes) -> tuple[int, str, str]:
    """The exit code, stdout and stderr the component recorded for this request; where none is
    recorded, a failure naming the command that records it (and, with SE_RECORD set, the request
    noted for it)."""
    request = json.loads(stdin.decode("utf-8"))
    words = list(words[:2])
    found = read(words[0]).get(key(words, request))
    if found is not None:
        if os.environ.get(VARIABLE):
            used.add(key(words, request))
        if "refused" in found:
            return found["code"], "", found["refused"]
        return 0, json.dumps(found["answer"]) + "\n", ""
    if os.environ.get(VARIABLE):
        pending.append((words, request))
    return 1, "", (f"se {' '.join(words)}: no recorded answer of this request in "
                   f"{recording(words[0]).relative_to(ROOT).as_posix()}; record it with "
                   "`uv run python tests/go_answers.py record -- <this test>`\n")


def ran(stderr: str) -> str:
    """What the verb said on stderr, without the line `go run` adds for its exit code."""
    lines = stderr.splitlines(keepends=True)
    return "".join(lines[:-1] if lines and lines[-1].startswith("exit status ") else lines)


def record(pytest_args: list[str]) -> int:
    """Run the tests `pytest_args` with SE_RECORD set, then ask the component every request they
    left unrecorded and write its answer; exit code 0 where every one was answered."""
    import pytest

    sys.path.insert(0, str(ROOT / "scripts"))
    import process_door

    import go_answers  # the module the tests' fake imports, not this __main__

    os.environ[VARIABLE] = "1"
    recorded_now = failed = 0
    # A test stops at its first unrecorded request, so each round records what the last one reached.
    for _ in range(ROUNDS):
        go_answers.pending.clear()
        go_answers.used.clear()
        pytest.main(["-q", "-n0", "-p", "no:cacheprovider", *pytest_args])  # one process: the fake notes here
        asked = {key(words, request): (words, request) for words, request in go_answers.pending}
        if not asked:
            break
        for words, request in asked.values():
            done = process_door.run(["go", "run", "./cmd/se", *words, *VERBS[tuple(words)]], input=json.dumps(request),
                                    capture_output=True, text=True, encoding="utf-8", cwd=COMPONENTS)
            refused = done.returncode == 1 and tuple(words) in REFUSING
            if done.returncode and not refused:
                print(f"go_answers: se {' '.join(words)} refused: {done.stderr.strip()}", file=sys.stderr)
                failed += 1
                continue
            answers = read(words[0])
            answers[key(words, request)] = {"words": words, "request": request,
                                            **({"code": done.returncode, "refused": ran(done.stderr)} if refused
                                               else {"answer": json.loads(done.stdout)})}
            write(words[0], answers)
            recorded_now += 1
        if failed:
            break
    if not pytest_args and not failed:  # the whole suite ran: drop what no test asks any more
        for verb in sorted({verb for verb, _ in VERBS}):
            answers = read(verb)
            if set(answers) - go_answers.used:
                write(verb, {name: entry for name, entry in answers.items() if name in go_answers.used})
    print(f"go_answers: recorded {recorded_now} answer(s), {failed} refused")
    return 1 if failed else 0


if __name__ == "__main__":
    arguments = sys.argv[1:]
    if not arguments or arguments[0] != "record":
        print("usage: uv run python tests/go_answers.py record -- <pytest arguments>", file=sys.stderr)
        sys.exit(2)
    sys.exit(record([word for word in arguments[1:] if word != "--"]))
