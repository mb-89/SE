"""Ledger of a stage 2 run (stage2.py): one line per task, checkpoint, arm and run (ch8/bench-brief.md, Output).

    python3 stage2_ledger.py <out-dir> <ledger.jsonl>

Per job it runs measure.py (every brief field, cost and tokens of every claude -p call with subagents),
regressions.py (new / carried / never-passed regressions with test ids) and, for the se arm, se_steps.py (SE steps,
SE calls and refusals, minutes and tokens of SE work, from SE's op.log and Claude Code's session logs in the kept
HOME). A checkpoint that SlopCodeBench did not reach gets a line with ended_by "error" and the reason.
"""

from __future__ import annotations

import json
import subprocess
import sys
import tempfile
from pathlib import Path

def jl(text: str):
    """The JSON objects of a JSON-lines text; a line cut off by a stopped process is skipped."""
    for line in text.splitlines():
        try:
            yield json.loads(line)
        except json.JSONDecodeError:
            continue

HERE = Path(__file__).resolve().parent
# lane-claude.sh got its second isolation fix (also /root/.cache, /root/.config, /var/lib/docker and the Docker
# socket hidden) at this time; a checkpoint that started before ran under the first fix only (/home/user and
# /root/.claude hidden).
SECOND_FIX = "2026-12-10T21:57:02"


def isolation(cp: Path) -> str | None:
    f = cp / "inference_result.json"
    if not f.exists():
        return None
    started = str(json.loads(f.read_text()).get("started") or "")[:19]
    return "second fix" if started >= SECOND_FIX else "first fix"


# Opus 5.5 list prices per million tokens (run.json): input, output, cache read, cache write 1 h, cache write 5 min.
PRICE = {"input": 4.0, "output": 20.0, "cache_read": 0.20, "cache_write_1h": 8.0, "cache_write_5m": 5.0}


def claude_processes(stdout: Path) -> int:
    """How many claude processes wrote this transcript (one init event each)."""
    return sum(1 for e in jl(stdout.read_text()) if e.get("type") == "system" and e.get("subtype") == "init") \
        if stdout.exists() else 0


def unreported_estimate(stdout: Path, home: Path | None, everything: bool = False) -> dict | None:
    """A turn cut by the time limit writes no result, so claude reports no cost for it. Estimate that cost from Claude
    Code's session logs in the kept HOME: the messages (subagents included) that the stream had not reported before
    its last result, at list prices. None when nothing is unreported or there are no logs."""
    if home is None or not stdout.exists():
        return None
    reported, seen, sessions = set(), set(), []
    for e in jl(stdout.read_text()):
        if e.get("type") == "system" and e.get("subtype") == "init" and e.get("session_id"):
            sessions.append(e["session_id"])
        if e.get("type") == "assistant":
            seen.add((e.get("message") or {}).get("id"))
        if e.get("type") == "adapter_turn_result" and not everything:
            reported |= seen
    files = []
    for sid in dict.fromkeys(sessions):
        files += list(home.glob(f".claude/projects/*/{sid}.jsonl"))
        files += list(home.glob(f".claude/projects/*/{sid}/subagents/*.jsonl"))
    if not files:
        return None
    usage = {}
    for f in files:
        for e in jl(f.read_text()):
            if e.get("type") == "assistant":
                m = e.get("message") or {}
                if m.get("id") and m["id"] not in reported:
                    usage[m["id"]] = m.get("usage") or {}
    if not usage:
        return None
    t = {"input": 0, "output": 0, "cache_read": 0, "cache_write_1h": 0, "cache_write_5m": 0}
    for u in usage.values():
        cw = u.get("cache_creation") or {}
        t["input"] += u.get("input_tokens") or 0
        t["output"] += u.get("output_tokens") or 0
        t["cache_read"] += u.get("cache_read_input_tokens") or 0
        w1, w5 = cw.get("ephemeral_1h_input_tokens"), cw.get("ephemeral_5m_input_tokens")
        if w1 is None and w5 is None:
            w1 = u.get("cache_creation_input_tokens") or 0
        t["cache_write_1h"] += w1 or 0
        t["cache_write_5m"] += w5 or 0
    usd = sum(t[k] * PRICE[k] for k in t) / 1e6
    return {"messages": len(usage), "tokens": t, "usd_estimate": round(usd, 4),
            "source": "Claude Code session logs at list prices (not total_cost_usd)"}


def home_for(stdouts: list[Path], homes: list[Path]) -> Path | None:
    """The job's HOME: the one whose Claude Code session logs hold the transcripts' sessions (a lane can keep the
    homes of earlier runs of the same problem)."""
    sids = {e["session_id"] for f in stdouts if f.exists() for e in jl(f.read_text())
            if e.get("type") == "system" and e.get("subtype") == "init" and e.get("session_id")}
    for h in homes:
        if any(list(h.glob(f".claude/projects/*/{sid}.jsonl")) for sid in sids):
            return h
    return None


def run(script: str, *args: str) -> list[dict]:
    with tempfile.NamedTemporaryFile(suffix=".jsonl", delete=False) as t:
        out = Path(t.name)
    subprocess.run([sys.executable, str(HERE / script), str(out), *args], check=True, capture_output=True)
    return list(jl(out.read_text()))


def main() -> None:
    out, ledger = Path(sys.argv[1]), Path(sys.argv[2])
    jobs = [json.loads(l) for l in (out / "jobs.jsonl").read_text().splitlines()]
    split = json.loads((Path("/home/user/SE/bench/results/stage2-split-scb.json")).read_text())
    half = {p: "dev" for p in split["dev"]} | {p: "held_out" for p in split["held_out"]}
    rows = []
    for j in jobs:
        runs = sorted(Path(j["save"]).glob("opus-5.5/*/"))
        n_cp = split["problems"][j["problem"]]["checkpoints"]
        have = {}
        if runs and (runs[-1] / "checkpoint_results.jsonl").exists():
            rd = runs[-1]
            led = run("measure.py", f"{j['arm']}={rd}")
            reg = {r["step"]: r for r in run("regressions.py", f"{j['arm']}={rd}")}
            steps = {}
            homes_all = sorted(Path(j.get("home_root") or "/nonexistent").glob(f"{j['problem']}-*/home"))
            home = home_for(list(rd.glob("*/checkpoint_*/agent/stdout.jsonl")), homes_all)
            if j["arm"] == "se":
                proj = [str(home / ".claude" / "projects")] if home else []
                steps = {r["step"]: r for r in run("se_steps.py", str(rd), *proj)}
            for r in led:
                g = reg.get(r["step"], {})
                r.update({"repeat": j["run"], "half": half.get(r["task"]), "person_usd": 0.0, "person_tokens": 0,
                          "isolation": isolation(rd / r["task"] / r["step"]),
                          "lane": j.get("lane"), "regress_new": g.get("new"), "regress_carried": g.get("carried"),
                          "regress_carried_never_passed": g.get("carried_never_passed"),
                          "regress_new_ids": g.get("new_ids")})
                sp = rd / r["task"] / r["step"] / "agent" / "stdout.jsonl"
                r["claude_processes"] = claude_processes(sp)
                logs = unreported_estimate(sp, home, everything=True) if r["claude_processes"] > 1 else None
                if logs:
                    # A resumed claude process can report the cost of the earlier processes again in total_cost_usd,
                    # so the sum over processes counts it twice. Take cost and tokens from the session logs instead:
                    # on single-process checkpoints the logs give total_cost_usd exactly (378 of 384 stage-2 rows).
                    t = logs["tokens"]
                    r.update({"usd_reported": r.get("usd"), "usd": logs["usd_estimate"],
                              "usd_source": "session logs (more than one claude process)",
                              "tokens_reported": [r.get(k) for k in ("tokens_in", "tokens_cache_write",
                                                                    "tokens_cache_read", "tokens_out")],
                              "tokens_in": t["input"], "tokens_cache_write": t["cache_write_1h"] + t["cache_write_5m"],
                              "tokens_cache_read": t["cache_read"], "tokens_out": t["output"]})
                elif r.get("ended_by") == "timeout":
                    est = unreported_estimate(rd / r["task"] / r["step"] / "agent" / "stdout.jsonl", home)
                    r["usd_unreported_estimate"] = est["usd_estimate"] if est else None
                    r["unreported_estimate"] = est
                t = steps.get(r["step"])
                if t:
                    r["se_refusals"] = t["se_refusals_cli"] + t["hook_verdicts"].get("refused", 0)
                    r.update({"se_refusals_cli": t["se_refusals_cli"],
                              "se_refusals_hook": t["hook_verdicts"].get("refused", 0), "se_steps": t["steps"],
                              "se_calls": t["se_calls"], "se_hook_verdicts": t["hook_verdicts"],
                              "se_state_last": t["state_last"], "se_step_windows_minutes": t["step_windows_minutes"],
                              "se_effort": t["effort"], "se_step_effort": t["step_effort"],
                              "se_subagents": t["subagents"],
                              "se_token_source": t["token_source"]})
                have[r["step"]] = r
        for i in range(1, n_cp + 1):
            step = f"checkpoint_{i}"
            rows.append(have.get(step) or {
                "benchmark": "slopcodebench", "task": j["problem"], "step": step, "arm": j["arm"], "repeat": j["run"],
                "half": half.get(j["problem"]), "ended_by": "error", "hidden_pass": None, "hidden_total": None,
                "regress_fail": None, "regress_total": None, "coverage": None, "questions": None,
                "person_words": None, "erosion": None, "verbosity": None, "judged": None, "tokens_in": None,
                "tokens_cache_write": None, "tokens_cache_read": None, "tokens_out": None, "usd": None,
                "minutes": None, "se_refusals": None, "person_usd": 0.0, "person_tokens": 0, "lane": j.get("lane"),
                "notes": f"SlopCodeBench did not reach this checkpoint (job exit {j.get("exit")}); see harness.log"})
    ledger.write_text("".join(json.dumps(r) + "\n" for r in rows))
    print(f"{len(rows)} ledger lines -> {ledger}")


if __name__ == "__main__":
    main()
