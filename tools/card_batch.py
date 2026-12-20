#!/usr/bin/env python3
"""The batch engine (BAT1, mb-89/SE#2831): SE's one sweep mechanism for one-step requests.

A request is one step: prompt in, answer out. The caller gives its requests and a check; the engine sends
them, judges each answer with the check, and sends the refused ones again as a smaller round, with their
problems. Nothing waits for more items: `run` sends what it has, also one request alone.

Three doors have the same three methods, `submit(requests, round) -> Batch`, `wait(batch) -> bool` and
`results(batch) -> list[Answer]`:

- `BatchDoor`: the Message Batches API, at half the price. The answer comes within 24 hours.
- `StandardDoor`: one streamed request per item, at once, at the full price. For urgent cards.
- `ListDoor`: no API sign-in. `requests.jsonl` for a session, which answers in `answers.jsonl`.

The rules `urgent`, `depth` and `in_reach` read the GitHub dependencies of the open cards. They compute,
and write nothing into a body: a write would break the hash of a blessed input. The settings are the table
`SETTINGS`, read from the environment.
"""
from __future__ import annotations

import concurrent.futures
import hashlib
import json
import math
import os
import re
import sys
import threading
import time
from dataclasses import dataclass, field
from pathlib import Path
from typing import Callable

sys.path.insert(0, str(Path(__file__).resolve().parent))
from card_runner import front_value  # noqa: E402

#: The engine's settings: name, default, meaning. Each is read from the environment (a repository variable
#: of the same name in the workflow); an empty value takes the default.
SETTINGS = (
    ("SE_BATCH_URGENT_DEPENDENTS", 5, "A card with at least this many open cards behind it in the GitHub "
     "dependencies, also through other cards, is urgent: it goes on the standard API at the full price."),
    ("SE_BATCH_DESIGN_DEPTH", 3, "A design is written only for a card at most this many dependency steps out."),
    ("SE_BATCH_ROUNDS", 3, "Rounds per request: the first round and the retry rounds of the refused answers."),
    ("SE_BATCH_POLL_S", 60, "Seconds between two polls of a batch."),
    ("SE_BATCH_WAIT_MIN", 330, "Minutes a run waits for its batches. Then it keeps the state file and stops; "
     "`--resume` goes on."),
)

#: Dollars per million tokens of the default model: input, output, cache write, cache read.
PRICE = {"input": 4.0, "output": 20.0, "cache_write": 5.0, "cache_read": 0.2}
#: The Message Batches API takes half the price, cache tokens included.
BATCH_FACTOR = 0.5
#: The API's pattern of a custom id.
CUSTOM_ID = re.compile(r"^[a-zA-Z0-9_-]{1,64}$")
#: The errors of an entry that go again as the same request. A refusal and a cancel are final.
RETRIED = ("errored", "expired")
MAX_TOKENS = 32000


def settings(env: dict | None = None) -> dict[str, int]:
    """The settings, each from `env` (default: the environment) or its default."""
    env = os.environ if env is None else env
    out = {}
    for name, default, _ in SETTINGS:
        raw = str(env.get(name) or "").strip()
        if raw and not raw.isdigit():
            raise SystemExit(f"{name} must be a whole number, not {raw!r}")
        out[name] = int(raw) if raw else default
    return out


def cost_of(usage, factor: float = 1.0) -> float:
    """The dollars of one answer's usage; `factor` is BATCH_FACTOR on the batch door."""
    get = (lambda k: getattr(usage, k, 0) or 0)
    return factor * (get("input_tokens") * PRICE["input"] + get("output_tokens") * PRICE["output"]
                     + get("cache_creation_input_tokens") * PRICE["cache_write"]
                     + get("cache_read_input_tokens") * PRICE["cache_read"]) / 1e6


# ---------- the shapes ----------
@dataclass
class Request:
    """One step: prompt in, answer out. `id` is the item and the hash of its input, `c2831-1a2b3c4d`; the
    engine puts the round between them for the custom id."""
    id: str
    system: str
    messages: list[dict]
    urgent: bool = False


@dataclass
class Answer:
    """One entry's answer: its text, or its error (`errored: ...`, `expired`, `canceled`, `refusal: ...`)."""
    id: str
    text: str = ""
    cost: float = 0.0
    error: str = ""


@dataclass
class Outcome:
    """What `run` gives per request: the last answer, the check's problems on it, the cost of all rounds.
    `error` is final (a refusal, a changed card) or `waiting` with `batch`, the batch to resume."""
    id: str
    text: str = ""
    problems: list[str] = field(default_factory=list)
    cost: float = 0.0
    rounds: int = 0
    error: str = ""
    batch: str = ""


@dataclass
class Batch:
    """One submit of one door. `answers` holds the standard door's answers, which come at once."""
    id: str
    door: str
    round: int
    ids: list[str]
    answers: list[Answer] = field(default_factory=list)


def item_id(item: str, text: str) -> str:
    """The request id: the item and the first 8 hex digits of the SHA-256 of its input."""
    return f"{item}-{hashlib.sha256(text.encode()).hexdigest()[:8]}"


def custom_id(request: str, round: int) -> str:
    """`c2831-r1-1a2b3c4d`: the request id with its round."""
    stem, _, digest = request.rpartition("-")
    made = f"{stem}-r{round}-{digest}"
    if not CUSTOM_ID.match(made):
        raise ValueError(f"the custom id {made!r} does not match {CUSTOM_ID.pattern}")
    return made


def request_of(custom: str) -> str:
    """The request id of a custom id: the round taken out."""
    return re.sub(r"-r\d+-([0-9a-f]{8})$", r"-\1", custom)


def stem_of(request: str) -> str:
    """The item of a request id, without its hash."""
    return request.rpartition("-")[0]


def answer_of(custom: str, message, factor: float) -> Answer:
    """The answer of one Messages API message; a refusal is final."""
    cost = cost_of(message.usage, factor)
    if getattr(message, "stop_reason", "") == "refusal":
        return Answer(custom, cost=cost, error="refusal: the model declined")
    return Answer(custom, "".join(b.text for b in message.content if getattr(b, "type", "") == "text"), cost)


class Refused(Exception):
    """The model declined, on the standard door; `cost` is what the answer cost."""

    def __init__(self, cost: float = 0.0):
        super().__init__("the model declined")
        self.cost = cost


# ---------- the doors ----------
class BatchDoor:
    """The Message Batches API: `create`, `retrieve` until `ended`, `results`. Half the price. A batch
    request takes no `fallbacks` and no beta: those belong to streaming."""
    name = "batch"
    lasting = True  # a batch outlives the job: its state is kept

    def __init__(self, client, model: str, effort: str, max_tokens: int = MAX_TOKENS, poll_s: int = 60,
                 wait_min: int = 330, sleep: Callable[[float], None] = time.sleep,
                 clock: Callable[[], float] = time.monotonic):
        self.client, self.model, self.effort, self.max_tokens = client, model, effort, max_tokens
        self.poll_s, self.sleep, self.clock = poll_s, sleep, clock
        self.deadline = clock() + wait_min * 60

    def params(self, request: Request) -> dict:
        return {"model": self.model, "max_tokens": self.max_tokens, "output_config": {"effort": self.effort},
                "system": [{"type": "text", "text": request.system, "cache_control": {"type": "ephemeral"}}],
                "messages": request.messages}

    def submit(self, requests: list[Request], round: int = 1) -> Batch:
        ids = [custom_id(r.id, round) for r in requests]
        made = self.client.messages.batches.create(
            requests=[{"custom_id": i, "params": self.params(r)} for i, r in zip(ids, requests)])
        return Batch(made.id, self.name, round, ids)

    def wait(self, batch: Batch) -> bool:
        """Polls until the batch has ended; False when the run's wait is over first."""
        while True:
            if self.client.messages.batches.retrieve(batch.id).processing_status == "ended":
                return True
            if self.clock() + self.poll_s > self.deadline:
                return False
            self.sleep(self.poll_s)

    def results(self, batch: Batch) -> list[Answer]:
        out = []
        for entry in self.client.messages.batches.results(batch.id):
            result = entry.result
            if result.type == "succeeded":
                out.append(answer_of(entry.custom_id, result.message, BATCH_FACTOR))
            elif result.type == "errored":
                error = getattr(getattr(result, "error", None), "error", None)
                out.append(Answer(entry.custom_id, error=f"errored: {getattr(error, 'message', '') or 'no message'}"))
            else:
                out.append(Answer(entry.custom_id, error=result.type))
        return out


class StandardDoor:
    """One streamed request per item, all at once, at the full price, with the server-side fallback on a
    refusal. `submit` sends them, so `wait` returns at once. `ask(system, messages) -> (text, cost)` is the
    one turn; without one, the door asks the client."""
    name = "standard"
    lasting = False

    def __init__(self, client=None, model: str = "", effort: str = "", max_tokens: int = MAX_TOKENS,
                 jobs: int = 6, ask: Callable[[str, list[dict]], tuple[str, float]] | None = None):
        self.client, self.model, self.effort, self.max_tokens, self.jobs = client, model, effort, max_tokens, jobs
        self.ask = ask or self.claude

    def claude(self, system: str, messages: list[dict]) -> tuple[str, float]:
        params = dict(model=self.model, max_tokens=self.max_tokens, output_config={"effort": self.effort},
                      system=[{"type": "text", "text": system, "cache_control": {"type": "ephemeral"}}],
                      messages=messages, betas=["server-side-fallback-2026-07-01"])
        try:
            stream = self.client.beta.messages.stream(fallbacks="default", **params)
        except TypeError:  # an SDK that does not know the parameter yet
            stream = self.client.beta.messages.stream(extra_body={"fallbacks": "default"}, **params)
        with stream as s:
            message = s.get_final_message()
        answer = answer_of("", message, 1.0)
        if answer.error:
            raise Refused(answer.cost)
        return answer.text, answer.cost

    def submit(self, requests: list[Request], round: int = 1) -> Batch:
        ids = [custom_id(r.id, round) for r in requests]

        def one(pair: tuple[str, Request]) -> Answer:
            cid, request = pair
            try:
                text, cost = self.ask(request.system, request.messages)
                return Answer(cid, text, cost)
            except Refused as error:
                return Answer(cid, cost=error.cost, error=f"refusal: {error}")
            except Exception as error:  # one item's failure goes again; it never stops the others
                return Answer(cid, error=f"errored: {str(error)[:300]}")
        with concurrent.futures.ThreadPoolExecutor(max_workers=max(1, self.jobs)) as pool:
            answers = list(pool.map(one, zip(ids, requests)))
        return Batch(f"standard-r{round}", self.name, round, ids, answers)

    def wait(self, batch: Batch) -> bool:
        return True

    def results(self, batch: Batch) -> list[Answer]:
        return list(batch.answers)


class ListDoor:
    """No API sign-in: `submit` writes `<folder>/list-r<round>/requests.jsonl` (custom id, system, messages),
    and a session writes `answers.jsonl` beside it (custom id, text). `wait` looks for the answers until
    `wait_min` is over (default 0: it looks once). Cost 0 API dollars."""
    name = "list"
    lasting = True

    def __init__(self, folder: Path, wait_min: int = 0, poll_s: int = 60,
                 sleep: Callable[[float], None] = time.sleep, clock: Callable[[], float] = time.monotonic):
        self.folder, self.poll_s, self.sleep, self.clock = Path(folder), poll_s, sleep, clock
        self.deadline = clock() + wait_min * 60

    def submit(self, requests: list[Request], round: int = 1) -> Batch:
        batch = Batch(f"list-r{round}", self.name, round, [custom_id(r.id, round) for r in requests])
        path = self.folder / batch.id
        path.mkdir(parents=True, exist_ok=True)
        (path / "answers.jsonl").unlink(missing_ok=True)
        (path / "requests.jsonl").write_text("".join(
            json.dumps({"custom_id": i, "system": r.system, "messages": r.messages}) + "\n"
            for i, r in zip(batch.ids, requests)))
        return batch

    def wait(self, batch: Batch) -> bool:
        while True:
            if (self.folder / batch.id / "answers.jsonl").exists():
                return True
            if self.clock() + self.poll_s > self.deadline:
                return False
            self.sleep(self.poll_s)

    def results(self, batch: Batch) -> list[Answer]:
        found = {}
        for line in (self.folder / batch.id / "answers.jsonl").read_text().splitlines():
            if line.strip():
                entry = json.loads(line)
                found[entry["custom_id"]] = Answer(entry["custom_id"], entry.get("text") or "",
                                                   error=entry.get("error") or "")
        return [found.get(i) or Answer(i, error="errored: no answer in answers.jsonl") for i in batch.ids]


# ---------- the round loop ----------
def load_state(path: Path) -> dict | None:
    """The state file of an earlier run, or None."""
    return json.loads(Path(path).read_text()) if Path(path).exists() else None


def default_retry(request: str, problems: list[str]) -> str:
    return "The check refused the answer:\n" + "\n".join(f"- {p}" for p in problems) + "\nFix each problem and answer again."


def run(requests: list[Request], check: Callable[[str, str], list[str]], doors: dict, config: dict | None = None,
        state_path: Path | None = None, state: dict | None = None,
        retry: Callable[[str, list[str]], str] = default_retry, meta: dict | None = None) -> list[Outcome]:
    """Sends the requests at once, urgent ones to `doors["standard"]`, the others to `doors["batch"]`; checks
    each answer with `check(id, text) -> problems`; sends the refused ones again, at most `SE_BATCH_ROUNDS`
    rounds. The state of each lasting door's batch is written to `state_path` after each submit. With
    `state`, the earlier run's batches are read again instead of sent; a request whose input changed while
    it waited is skipped. The outcomes are in the order of `requests`, then the ones only the state named."""
    config = config or settings({})
    rounds = config["SE_BATCH_ROUNDS"]
    by_id = {r.id: r for r in requests}
    by_stem = {stem_of(r.id): r for r in requests}
    outcomes = {r.id: Outcome(r.id) for r in requests}
    lock = threading.Lock()
    kept = {"batches": list((state or {}).get("batches", [])), **(meta or {})}
    if state:
        kept.update({k: v for k, v in state.items() if k != "batches"})

    def save() -> None:
        if state_path is not None:
            with lock:
                Path(state_path).write_text(json.dumps(kept, indent=1))

    # Each group: one door, its pending (request, messages so far), the round it starts in, and a batch
    # that is out already (from the state).
    groups: list[tuple[object, list[tuple[Request, list[dict]]], int, Batch | None]] = []
    named = {door.name: door for door in doors.values()}
    resumed = set()
    for entry in (state or {}).get("batches", []):
        door = named[entry["door"]]
        pending = []
        for rid, item in entry["items"].items():
            current = by_id.get(rid) or by_stem.get(stem_of(rid))
            if current is None:
                outcomes[rid] = Outcome(rid, cost=item.get("cost", 0.0), rounds=item.get("rounds", 0),
                                        error="not asked again: the item is no longer given")
                continue
            resumed.add(current.id)
            if current.id != rid:
                outcomes[current.id].error = "changed while it waited: skipped, not written"
                outcomes[current.id].cost = item.get("cost", 0.0)
                continue
            outcomes[rid].cost, outcomes[rid].rounds = item.get("cost", 0.0), item.get("rounds", 0)
            pending.append((current, current.messages[:1] + item.get("tail", [])))
        batch = Batch(entry["id"], door.name, entry["round"], [custom_id(r.id, entry["round"]) for r, _ in pending])
        groups.append((door, pending, entry["round"], batch))
    fresh: dict[int, tuple[object, list]] = {}
    for r in requests:
        if r.id in resumed:
            continue
        door = doors["standard"] if r.urgent else doors["batch"]
        fresh.setdefault(id(door), (door, []))[1].append((r, r.messages))
    groups += [(door, pending, 1, None) for door, pending in fresh.values()]

    def rounds_of(door, pending: list[tuple[Request, list[dict]]], start: int, batch: Batch | None) -> None:
        entry = None
        for n in range(start, rounds + 1):
            if not pending:
                return
            if batch is None:
                batch = door.submit([Request(r.id, r.system, m, r.urgent) for r, m in pending], n)
            if door.lasting:
                entry = {"door": door.name, "round": n, "id": batch.id, "items": {
                    r.id: {"urgent": r.urgent, "tail": m[1:], "cost": outcomes[r.id].cost, "rounds": n - 1}
                    for r, m in pending}}
                with lock:
                    kept["batches"] = [b for b in kept["batches"] if b["id"] != batch.id] + [entry]
                save()
            if not door.wait(batch):
                for r, _ in pending:
                    outcomes[r.id].error = f"waiting: the {door.name} batch {batch.id} has not ended; resume it"
                    outcomes[r.id].batch = batch.id
                return
            answers = {request_of(a.id): a for a in door.results(batch)}
            following = []
            for r, messages in pending:
                o = outcomes[r.id]
                a = answers.get(r.id) or Answer(r.id, error="errored: the batch gave no result for it")
                o.rounds, o.cost = n, o.cost + a.cost
                if a.error:
                    o.problems = [a.error]
                    if a.error.split(":")[0] in RETRIED:
                        following.append((r, messages))
                    else:
                        o.error = a.error
                    continue
                o.text, o.problems = a.text, check(r.id, a.text)
                if o.problems:
                    following.append((r, messages + [{"role": "assistant", "content": a.text},
                                                     {"role": "user", "content": retry(r.id, o.problems)}]))
            if entry is not None:
                with lock:
                    kept["batches"] = [b for b in kept["batches"] if b is not entry]
                save()
            pending, batch, entry = following, None, None

    save()
    with concurrent.futures.ThreadPoolExecutor(max_workers=max(1, len(groups))) as pool:
        for done in [pool.submit(rounds_of, *group) for group in groups]:
            done.result()
    return [outcomes[r.id] for r in requests] + [o for k, o in outcomes.items() if k not in by_id]


# ---------- the rules ----------
def graph(issues: list[dict], api, repo: str) -> dict[int, set[int]]:
    """The open blockers of each card. Only a card whose `issue_dependencies_summary` counts an open blocker
    is read: `GET repos/{repo}/issues/{n}/dependencies/blocked_by`."""
    out = {}
    for issue in issues:
        number = issue["number"]
        out[number] = set()
        if not (issue.get("issue_dependencies_summary") or {}).get("blocked_by"):
            continue
        page = 1
        while True:
            found = api("GET", f"repos/{repo}/issues/{number}/dependencies/blocked_by?per_page=100&page={page}",
                        None) or []
            out[number] |= {b["number"] for b in found if b.get("state") == "open"}
            if len(found) < 100:
                break
            page += 1
    return out


def dependents(number: int, graph: dict[int, set[int]]) -> set[int]:
    """The open cards that wait on `number`, directly or through other cards."""
    behind: dict[int, set[int]] = {}
    for card, blockers in graph.items():
        for blocker in blockers:
            behind.setdefault(blocker, set()).add(card)
    seen, todo = set(), [number]
    while todo:
        for card in behind.get(todo.pop(), ()):
            if card not in seen and card != number:
                seen.add(card)
                todo.append(card)
    return seen


def urgent(issue: dict, graph: dict[int, set[int]], config: dict) -> bool:
    """`urgent: true` in the front matter, or at least `SE_BATCH_URGENT_DEPENDENTS` open cards behind it.
    Computed, never written into the body."""
    if front_value(issue.get("body") or "", "urgent") == "true":
        return True
    return len(dependents(issue["number"], graph)) >= config["SE_BATCH_URGENT_DEPENDENTS"]


def depth(issue: dict, graph: dict[int, set[int]]) -> float:
    """The longest chain of open blockers: 0 for a card with none; infinite in a cycle."""
    memo: dict[int, float] = {}

    def walk(number: int, path: frozenset) -> float:
        if number in path:
            return math.inf
        if number not in memo:
            blockers = graph.get(number, set())
            memo[number] = 1 + max(walk(b, path | {number}) for b in blockers) if blockers else 0
        return memo[number]
    return walk(issue["number"], frozenset())


def in_reach(issue: dict, graph: dict[int, set[int]], config: dict) -> bool:
    """Whether a design is written for the card now: at most `SE_BATCH_DESIGN_DEPTH` steps out."""
    return depth(issue, graph) <= config["SE_BATCH_DESIGN_DEPTH"]
