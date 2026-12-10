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


def run(script: str, *args: str) -> list[dict]:
    with tempfile.NamedTemporaryFile(suffix=".jsonl", delete=False) as t:
        out = Path(t.name)
    subprocess.run([sys.executable, str(HERE / script), str(out), *args], check=True, capture_output=True)
    return [json.loads(l) for l in out.read_text().splitlines()]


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
            if j["arm"] == "se":
                homes = sorted(Path(j["home_root"]).glob(f"{j['problem']}-*/home/.claude/projects"))
                steps = {r["step"]: r for r in run("se_steps.py", str(rd), *(map(str, homes[-1:])))}
            for r in led:
                g = reg.get(r["step"], {})
                r.update({"repeat": j["run"], "half": half.get(r["task"]), "person_usd": 0.0, "person_tokens": 0,
                          "isolation": isolation(rd / r["task"] / r["step"]),
                          "lane": j["lane"], "regress_new": g.get("new"), "regress_carried": g.get("carried"),
                          "regress_carried_never_passed": g.get("carried_never_passed"),
                          "regress_new_ids": g.get("new_ids")})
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
                "minutes": None, "se_refusals": None, "person_usd": 0.0, "person_tokens": 0, "lane": j["lane"],
                "notes": f"SlopCodeBench did not reach this checkpoint (job exit {j['exit']}); see harness.log"})
    ledger.write_text("".join(json.dumps(r) + "\n" for r in rows))
    print(f"{len(rows)} ledger lines -> {ledger}")


if __name__ == "__main__":
    main()
