"""Which SE steps ran in each checkpoint, and the time and tokens spent on SE's process (existing data only).

    python3 se_steps.py <out.jsonl> <run-dir> [<claude-projects-dir>]

Sources per checkpoint: the snapshot's .se/op.log (SE's own log of each `se` call and hook verdict), .se/step.log,
and the agent's stream-json transcript. op.log is cumulative over the checkpoints; each checkpoint's part is the
lines after the previous checkpoint's last line.

- steps: per SE step, its `se <step>` starts, `se checkpoint --step` results (ok/refused) and `se step done`.
- se_calls / se_refusals: `se` command-line calls and those SE refused; hook verdicts (allowed/warned/refused).
- state_last: the last `se state` answer in the transcript.
- Effort split by model message: a message is SE work when one of its tool calls runs `se` or writes an SE file
  (ch6/, se.toml, .se/); else it is other work (code, tests, shell). Minutes run from the message to the next one
  (tool time included). This attributes a message, not a line. Tokens come from Claude Code's own session logs
  (<claude-projects-dir>, the scratch HOME's ~/.claude/projects, saved during the run): each message id once, with
  its final usage. A subagent's messages count as SE work when its agentType is one of SE's agents (se-*); their
  time is inside the parent's tool call, so they add tokens, not minutes. Without the logs, tokens come from the
  stream, whose per-message output counts are early snapshots (too low).
- step_windows: per step, the time from its first `se <step>` to its first successful checkpoint (op.log clock);
  step_effort: per step, that time and the tokens of the model messages inside it (a message of later rework counts
  for no step).
"""

from __future__ import annotations

import json
import re
import sys
from datetime import datetime
from pathlib import Path

def jl(text: str):
    """The JSON objects of a JSON-lines text; a line cut off by a stopped process is skipped."""
    for line in text.splitlines():
        try:
            yield json.loads(line)
        except json.JSONDecodeError:
            continue

STEP_CMD = re.compile(r"^se (kickoff|notes|\d+\.\d+|[a-z][a-z-]*)$")
SE_FILE = re.compile(r"(^|/)(ch\d+/|se\.toml|\.se/)")
SE_CALL = re.compile(r"(^|[;&|(]\s*|\s)se\s")


def ts(s: str) -> datetime:
    return datetime.fromisoformat(s.replace("Z", "+00:00"))


def op_lines(cp: Path) -> list[list[str]]:
    f = cp / "snapshot" / ".se" / "op.log"
    return [l.split("\t") for l in f.read_text().splitlines()[1:]] if f.exists() else []


def se_work(tool: dict) -> bool:
    i = tool.get("input") or {}
    if tool.get("name") in ("Write", "Edit", "MultiEdit", "NotebookEdit"):
        return bool(SE_FILE.search(str(i.get("file_path", ""))))
    if tool.get("name") == "Bash":
        return bool(SE_CALL.search(" " + str(i.get("command", ""))))
    return False


def _usage_add(o: dict, u: dict) -> None:
    o["tokens_in"] += u.get("input_tokens") or 0
    o["tokens_cache_write"] += u.get("cache_creation_input_tokens") or 0
    o["tokens_cache_read"] += u.get("cache_read_input_tokens") or 0
    o["tokens_out"] += u.get("output_tokens") or 0


def _messages(lines) -> tuple[dict, list]:
    msgs: dict[str, dict] = {}
    order: list[str] = []
    for e in lines:
        if e.get("type") != "assistant":
            continue
        m = e["message"]
        mid = m.get("id")
        if mid not in msgs:
            msgs[mid] = {"t": e.get("timestamp"), "usage": {}, "se": False}
            order.append(mid)
        msgs[mid]["usage"] = m.get("usage") or msgs[mid]["usage"]
        for c in m.get("content") or []:
            if isinstance(c, dict) and c.get("type") == "tool_use":
                msgs[mid]["se"] |= se_work(c)
    return msgs, order


def effort(stdout: Path, projects: Path | None, windows: dict | None = None) -> dict:
    stream = list(jl(stdout.read_text()))
    sessions = list(dict.fromkeys(e["session_id"] for e in stream if e.get("type") == "system" and e.get("session_id")))
    state_ids, state_last = set(), None
    for e in stream:
        if e.get("type") == "assistant":
            for c in e["message"].get("content") or []:
                if c.get("type") == "tool_use" and c.get("name") == "Bash" and "se state" in str((c.get("input") or {}).get("command", "")):
                    state_ids.add(c["id"])
        elif e.get("type") == "user" and isinstance((e.get("message") or {}).get("content"), list):
            for c in e["message"]["content"]:
                if c.get("type") == "tool_result" and c.get("tool_use_id") in state_ids:
                    text = c.get("content")
                    if isinstance(text, list):
                        text = " ".join(x.get("text", "") for x in text if isinstance(x, dict))
                    hits = re.findall(r"((?:green|no steps done|out of date|open|next)[^\n|]*)", str(text))
                    if hits:
                        state_last = "; ".join(dict.fromkeys(h.strip() for h in hits))[:400]
    logs = []
    if projects:
        for sid in sessions:
            logs += list(projects.glob(f"*/{sid}.jsonl"))
    source = "session logs" if logs else "stream (output tokens too low)"
    lines = [e for f in logs for e in jl(f.read_text())] if logs else stream
    msgs, order = _messages(lines)
    out = {k: {"messages": 0, "tokens_in": 0, "tokens_cache_write": 0, "tokens_cache_read": 0, "tokens_out": 0,
               "minutes": 0.0} for k in ("se", "other")}
    order.sort(key=lambda m: msgs[m]["t"] or "")
    for n, mid in enumerate(order):
        m = msgs[mid]
        o = out["se" if m["se"] else "other"]
        o["messages"] += 1
        _usage_add(o, m["usage"])
        if n + 1 < len(order) and m["t"] and msgs[order[n + 1]]["t"]:
            o["minutes"] += (ts(msgs[order[n + 1]]["t"]) - ts(m["t"])).total_seconds() / 60
    per_step = {}
    for step, (a, b) in (windows or {}).items():
        o = {"messages": 0, "tokens_in": 0, "tokens_cache_write": 0, "tokens_cache_read": 0, "tokens_out": 0}
        for mid in order:
            t = msgs[mid]["t"]
            if t and ts(a) <= ts(t) <= ts(b):
                o["messages"] += 1
                _usage_add(o, msgs[mid]["usage"])
        o["minutes"] = round((ts(b) - ts(a)).total_seconds() / 60, 2)
        per_step[step] = o
    subagents = []
    if projects:
        for sid in sessions:
            for f in projects.glob(f"*/{sid}/subagents/*.jsonl"):
                meta = f.with_name(f.name.replace(".jsonl", ".meta.json"))
                kind = json.loads(meta.read_text()).get("agentType", "?") if meta.exists() else "?"
                sm, so = _messages(jl(f.read_text()))
                o = out["se" if kind.startswith("se") else "other"]
                u = {"tokens_in": 0, "tokens_cache_write": 0, "tokens_cache_read": 0, "tokens_out": 0}
                for mid in so:
                    _usage_add(u, sm[mid]["usage"])
                for k, v in u.items():
                    o[k] += v
                subagents.append({"agent": kind, "messages": len(so), **u})
    for o in out.values():
        o["minutes"] = round(o["minutes"], 2)
    return {"effort": out, "step_effort": per_step, "subagents": subagents, "token_source": source,
            "state_last": state_last}


def main() -> None:
    out, run = Path(sys.argv[1]), Path(sys.argv[2])
    projects = Path(sys.argv[3]) if len(sys.argv) > 3 else None
    rows = []
    for task in sorted(p.name for p in run.iterdir() if p.is_dir()):
        prev = 0
        for cp in sorted((run / task).glob("checkpoint_*"), key=lambda p: int(p.name.split("_")[1])):
            if not (cp / "agent" / "stdout.jsonl").exists():
                continue
            ops = op_lines(cp)
            mine, prev = ops[prev:], len(ops)
            steps: dict[str, dict] = {}
            calls = refused = 0
            hooks: dict[str, int] = {}
            first_start: dict[str, str] = {}
            first_ok: dict[str, str] = {}
            for f in mine:
                if len(f) < 4:
                    continue
                when, kind, what, verdict = f[0], f[1], f[2], f[3]
                if kind == "hook":
                    hooks[verdict] = hooks.get(verdict, 0) + 1
                    continue
                if kind != "cli":
                    continue
                calls += 1
                refused += verdict == "refused"
                m = STEP_CMD.match(what)
                if m and m.group(1) in ("kickoff", "notes") or (m and re.match(r"\d+\.\d+$", m.group(1))):
                    s = steps.setdefault(m.group(1), {"started": 0, "checkpoint_ok": 0, "checkpoint_refused": 0, "marked_done": 0})
                    s["started"] += 1
                    first_start.setdefault(m.group(1), when)
                c = re.match(r"^se checkpoint --step (\S+)", what)
                if c:
                    s = steps.setdefault(c.group(1), {"started": 0, "checkpoint_ok": 0, "checkpoint_refused": 0, "marked_done": 0})
                    s["checkpoint_ok" if verdict == "ok" else "checkpoint_refused"] += 1
                    if verdict == "ok":
                        first_ok.setdefault(c.group(1), when)
                d = re.match(r"^se step done (\S+)", what)
                if d:
                    s = steps.setdefault(d.group(1), {"started": 0, "checkpoint_ok": 0, "checkpoint_refused": 0, "marked_done": 0})
                    s["marked_done"] += verdict == "ok"
            spans = {k: (first_start[k], first_ok[k]) for k in first_start if k in first_ok}
            windows = {k: round((ts(b) - ts(a)).total_seconds() / 60, 2) for k, (a, b) in spans.items()}
            step_log = (cp / "snapshot" / ".se" / "step.log")
            rows.append({"task": task, "step": cp.name, "arm": "se-process", "steps": steps,
                         "se_calls": calls, "se_refusals_cli": refused, "hook_verdicts": hooks,
                         "step_windows_minutes": windows,
                         "step_log_rows": max(0, len(step_log.read_text().splitlines()) - 1) if step_log.exists() else 0,
                         **effort(cp / "agent" / "stdout.jsonl", projects, spans)})
    out.write_text("".join(json.dumps(r) + "\n" for r in rows))
    print(f"{len(rows)} lines -> {out}")


if __name__ == "__main__":
    main()
