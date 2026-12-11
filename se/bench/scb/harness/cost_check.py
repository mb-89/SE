"""Check a stage 2 ledger's cost against Claude Code's session logs (existing data only, no model call).

    python3 cost_check.py <stage2-dir> <ledger.jsonl>

For each ledger row it sums the usage of every assistant message (unique message id, subagents included) in the
job HOME's session logs of the checkpoint's sessions, at the list prices of stage2_ledger.PRICE, and compares the
sum with the row's usd plus usd_unreported_estimate. It prints the rows that differ by more than one cent.

This is how the stage 2 double count was found: a resumed claude process can report the earlier processes' cost
again in total_cost_usd. On single-process checkpoints the logs give total_cost_usd to the cent.
"""

from __future__ import annotations

import glob
import json
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from stage2_ledger import PRICE, jl  # noqa: E402


def log_cost(stdout: Path, home: str) -> float | None:
    sessions = [e["session_id"] for e in jl(stdout.read_text())
                if e.get("type") == "system" and e.get("subtype") == "init" and e.get("session_id")]
    usage: dict[str, dict] = {}
    found = False
    for sid in dict.fromkeys(sessions):
        for f in glob.glob(f"{home}/.claude/projects/*/{sid}.jsonl") + \
                glob.glob(f"{home}/.claude/projects/*/{sid}/subagents/*.jsonl"):
            found = True
            for e in jl(Path(f).read_text()):
                m = e.get("message") or {}
                if e.get("type") == "assistant" and m.get("id"):
                    usage[m["id"]] = m.get("usage") or {}
    if not found:
        return None
    usd = 0.0
    for u in usage.values():
        cw = u.get("cache_creation") or {}
        w1, w5 = cw.get("ephemeral_1h_input_tokens"), cw.get("ephemeral_5m_input_tokens")
        if w1 is None and w5 is None:
            w1 = u.get("cache_creation_input_tokens") or 0
        usd += ((u.get("input_tokens") or 0) * PRICE["input"] + (u.get("output_tokens") or 0) * PRICE["output"]
                + (u.get("cache_read_input_tokens") or 0) * PRICE["cache_read"]
                + (w1 or 0) * PRICE["cache_write_1h"] + (w5 or 0) * PRICE["cache_write_5m"])
    return round(usd / 1e6, 4)


def main() -> None:
    base, ledger = Path(sys.argv[1]), Path(sys.argv[2])
    homes = glob.glob(f"{base}/lanes/*/homes/*/*/home")
    rows, bad = 0, []
    total_ledger = total_logs = 0.0
    for r in map(json.loads, ledger.read_text().splitlines()):
        a, k, p, s = r["arm"], r["repeat"], r["task"], r["step"]
        fs = sorted(base.glob(f"{a}/run{k}/{p}/opus-5.5/*/{p}/{s}/agent/stdout.jsonl"))
        if not fs:
            continue
        costs = [c for c in (log_cost(fs[-1], h) for h in homes if f"/{a}-r{k}/{p}" in h) if c is not None]
        logs = max(costs) if costs else None
        led = (r.get("usd") or 0) + (r.get("usd_unreported_estimate") or 0)
        rows += 1
        total_ledger += led
        total_logs += logs or 0
        if logs is None or abs(led - logs) > 0.01:
            bad.append((a, k, p, s, round(led, 4), logs, r.get("claude_processes")))
    print(f"{rows} rows; differ by more than 1 cent: {len(bad)}")
    for b in bad:
        print(" ", b)
    print(f"sum ledger (usd + estimate) {total_ledger:.2f}; sum session logs {total_logs:.2f}")


if __name__ == "__main__":
    main()
