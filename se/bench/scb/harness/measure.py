"""Measure SlopCodeBench runs of the pilot: one ledger line per checkpoint and arm (ch8/bench-brief.md, Output).

    python3 measure.py <out-ledger.jsonl> <arm>=<run-dir> [<arm>=<run-dir> ...]

A run dir is SlopCodeBench's output folder (it holds checkpoint_results.jsonl and one folder per problem). The cost
and tokens are the sums of every `claude -p` call: each adapter run ends with one "result" event that sums its turns,
and a harness retry adds another.
"""

from __future__ import annotations

import json
import re
import sys
from pathlib import Path

REFUSAL = re.compile(r"\brefused\b|PreToolUse.*(block|denied)|hook.*(blocked|denied)", re.I)


def adapter_stats(stdout: Path) -> dict:
    s = {"usd": 0.0, "tokens_in": 0, "tokens_cache_write": 0, "tokens_cache_read": 0, "tokens_out": 0,
         "minutes": 0.0, "ended_by": None, "turns": 0, "stub_answers": 0, "runs": 0, "se_refusals": 0,
         "se_setup": None, "tool_calls": 0, "claude_calls": [], "subagents": 0, "adapter_version": "1",
         "turn_ends": []}
    if not stdout.exists():
        return s
    open_tasks: set[str] = set()  # claude's background tasks that started and have not ended
    in_turn = False  # a result of the current turn (claude run) was seen
    for line in stdout.read_text().splitlines():
        try:
            e = json.loads(line)
        except json.JSONDecodeError:
            continue
        t = e.get("type")
        if t == "system" and e.get("subtype") == "task_started" and e.get("task_id"):
            open_tasks.add(e["task_id"])
        if t == "system" and e.get("subtype") == "task_notification" and e.get("status") not in (None, "running"):
            open_tasks.discard(e.get("task_id"))
        if t == "adapter_turn":
            open_tasks.clear()  # a new claude run: tasks of the last run ended with it
            in_turn = False
        if t == "adapter_turn_result" and in_turn:
            # a later result of the same claude run (one turn): cost and modelUsage add up over the run, so it
            # replaces the turn's earlier entry, and it decides how the turn ended
            s["claude_calls"].pop()
            s["subagents"] -= s.pop("_last_sub", 0)
            s["turn_ends"].pop()
        if t == "adapter_turn_result":
            in_turn = True
            # how the turn ended: with claude's background tasks still open (a background wait), or not
            s["turn_ends"].append({"open_tasks": len(open_tasks), "text_end": (e.get("result") or "")[-160:]})
            # modelUsage covers the session and its subagents (the cost too); usage covers the session only.
            mu = e.get("modelUsage") or {}
            if mu:
                u = {"input_tokens": sum(v.get("inputTokens") or 0 for v in mu.values()),
                     "cache_creation_input_tokens": sum(v.get("cacheCreationInputTokens") or 0 for v in mu.values()),
                     "cache_read_input_tokens": sum(v.get("cacheReadInputTokens") or 0 for v in mu.values()),
                     "output_tokens": sum(v.get("outputTokens") or 0 for v in mu.values())}
            else:
                u = e.get("usage") or {}
            sub = (e.get("subagent_stats") or {}).get("spawned") or 0
            s["subagents"] += sub
            s["_last_sub"] = sub
            s["claude_calls"].append({"usd": e.get("total_cost_usd"), "in": u.get("input_tokens"),
                                      "cache_write": u.get("cache_creation_input_tokens"),
                                      "cache_read": u.get("cache_read_input_tokens"), "out": u.get("output_tokens"),
                                      "subtype": e.get("subtype"), "is_error": e.get("is_error"), "subagents": sub,
                                      "models": sorted(mu)})
        elif t == "result" and "adapter" in e:
            a, u = e["adapter"], e.get("usage") or {}
            s["usd"] += e.get("total_cost_usd") or 0
            s["minutes"] += a.get("minutes") or 0
            s["adapter_version"] = a.get("adapter_version") or "1"
            s["ended_by"] = a.get("ended_by")
            s["turns"] += a.get("turns") or 0
            s["stub_answers"] += a.get("stub_answers") or 0
            s["runs"] += 1
        elif t == "adapter_se_setup" and s["se_setup"] is None:
            s["se_setup"] = {k: e.get(k) for k in ("exit", "timed_out", "skipped", "seconds")}
        elif t == "assistant":
            for c in (e.get("message") or {}).get("content") or []:
                if isinstance(c, dict) and c.get("type") == "tool_use":
                    s["tool_calls"] += 1
        elif t == "user":
            for c in (e.get("message") or {}).get("content") or []:
                if not isinstance(c, dict) or c.get("type") != "tool_result":
                    continue
                text = c.get("content")
                if isinstance(text, list):
                    text = " ".join(x.get("text", "") for x in text if isinstance(x, dict))
                if c.get("is_error") and REFUSAL.search(str(text or "")):
                    s["se_refusals"] += 1
    s.pop("_last_sub", None)
    # Stub answers: one after each turn that ended without the done marker (all turns but the last of a run).
    # A turn that ended with claude's background tasks open was waiting for them: a background wait, not a question.
    # A turn cut by the time limit writes no result, so the stubbed turns are the first stub_answers turn ends.
    stubbed = s["turn_ends"][:s["stub_answers"]]
    # An empty turn (no text; e.g. a resumed session that only learnt that its background tasks were stopped) is
    # neither. A question is any other turn that ended without the done marker.
    s["stub_background_waits"] = sum(1 for x in stubbed if x["open_tasks"])
    s["stub_empty_turns"] = sum(1 for x in stubbed if not x["open_tasks"] and not x["text_end"].strip())
    s["stub_questions"] = len(stubbed) - s["stub_background_waits"] - s["stub_empty_turns"]
    for c in s["claude_calls"]:  # tokens: the sum over every claude -p call, subagents included
        s["tokens_in"] += c["in"] or 0
        s["tokens_cache_write"] += c["cache_write"] or 0
        s["tokens_cache_read"] += c["cache_read"] or 0
        s["tokens_out"] += c["out"] or 0
    return s


def main() -> None:
    out = Path(sys.argv[1])
    stub_words = len("Your call. Decide, and note your decision.".split())
    lines = []
    for spec in sys.argv[2:]:
        arm, run = spec.split("=", 1)
        run = Path(run)
        for row in map(json.loads, (run / "checkpoint_results.jsonl").read_text().splitlines()):
            cp = run / row["problem"] / row["checkpoint"]
            a = adapter_stats(cp / "agent" / "stdout.jsonl")
            total, passed = row.get("total_tests") or 0, row.get("passed_tests") or 0
            rt, rp = row.get("regression_total") or 0, row.get("regression_passed") or 0
            iso_total = total - rt
            lines.append({
                "benchmark": "slopcodebench", "task": row["problem"], "step": row["checkpoint"], "arm": arm,
                "repeat": 1, "ended_by": a["ended_by"] or ("error" if row.get("state") != "ran" else None),
                "hidden_pass": passed, "hidden_total": total, "regress_fail": rt - rp, "regress_total": rt,
                "coverage": None, "questions": a["stub_answers"], "person_words": a["stub_answers"] * stub_words,
                "stub_questions": a["stub_questions"], "stub_background_waits": a["stub_background_waits"],
                "stub_empty_turns": a["stub_empty_turns"],
                "adapter_version": a["adapter_version"],
                "erosion": row.get("erosion"), "verbosity": row.get("verbosity"), "judged": None,
                "tokens_in": a["tokens_in"], "tokens_cache_write": a["tokens_cache_write"],
                "tokens_cache_read": a["tokens_cache_read"], "tokens_out": a["tokens_out"],
                "usd": round(a["usd"], 6), "minutes": round(a["minutes"], 2), "se_refusals": a["se_refusals"],
                "notes": "",
                # SlopCodeBench's own solve measures (strict = all tests incl. regression; isolated = this
                # checkpoint's tests only; core = core tests only).
                "strict_solved": total > 0 and passed == total,
                "iso_solved": iso_total > 0 and passed - rp == iso_total,
                "core_solved": (row.get("core_pass_rate") or 0) == 1.0,
                "core_pass": row.get("core_passed"), "core_total": row.get("core_total"),
                "loc": row.get("loc"), "state": row.get("state"), "turns": a["turns"], "adapter_runs": a["runs"],
                "tool_calls": a["tool_calls"], "se_setup": a["se_setup"], "claude_calls": a["claude_calls"],
                "subagents": a["subagents"],
            })
    out.write_text("".join(json.dumps(x) + "\n" for x in lines))
    print(f"{len(lines)} ledger lines -> {out}")


if __name__ == "__main__":
    main()
