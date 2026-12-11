"""Where SE's known open items show in a stage 2 run (se arm), per checkpoint.

    python3 open_items.py <out-dir>    (prints JSON lines, one per se checkpoint, then a summary line)

- green_start_walked_again: SessionStart said "green" (nothing out of date) and the agent still started or
  checkpointed SE steps in that checkpoint (`se <step>`, `se checkpoint`, `se step done`).
- owner_refusals: `se` answers "... is outside the owned paths of step ...".
- trace_refusals: `se trace` answers "no item ..." or "name one requirement".
Text from the stream-json transcripts; the step calls from the transcript's Bash commands.
"""

from __future__ import annotations

import json
import re
import sys
from pathlib import Path

def jl(text: str):
    """The JSON objects of a JSON-lines text; a line cut off by a stopped process is skipped."""
    for line in text.splitlines():
        try:
            yield json.loads(line)
        except json.JSONDecodeError:
            continue

STEP_CALL = re.compile(r"(?:^|[;&|(]\s*|\s)se (?:kickoff|notes|\d+\.\d+|checkpoint --step \S+|step done \S+)")


def main() -> None:
    out = Path(sys.argv[1])
    jobs = [json.loads(l) for l in (out / "jobs.jsonl").read_text().splitlines()]
    total = {"checkpoints": 0, "green_start": 0, "green_start_walked_again": 0, "owner_refusals": 0,
             "trace_refusals": 0}
    for j in (j for j in jobs if j["arm"] == "se"):
        for f in sorted(Path(j["save"]).glob("opus-5.5/*/*/checkpoint_*/agent/stdout.jsonl"),
                        key=lambda p: int(p.parts[-3].split("_")[1])):
            start, calls, owner, trace = "", 0, 0, 0
            for e in jl(f.read_text()):
                t = e.get("type")
                if t == "system" and e.get("subtype") == "hook_response" and "SessionStart" in e.get("hook_name", ""):
                    start = str(e.get("output") or "")
                elif t == "assistant":
                    for c in e["message"].get("content") or []:
                        if c.get("type") == "tool_use" and c.get("name") == "Bash":
                            calls += len(STEP_CALL.findall(" " + str((c.get("input") or {}).get("command", ""))))
                elif t == "user" and isinstance((e.get("message") or {}).get("content"), list):
                    for c in e["message"]["content"]:
                        if c.get("type") == "tool_result":
                            x = json.dumps(c.get("content"))
                            owner += len(re.findall(r"outside the owned paths of step", x))
                            trace += len(re.findall(r"se: refused: (?:no item |name one requirement)", x))
            green = bool(re.search(r"^green", start, re.M))
            row = {"job": f"se-r{j['run']}-{j['problem']}", "checkpoint": f.parts[-3], "green_start": green,
                   "step_calls": calls, "green_start_walked_again": green and calls > 0,
                   "owner_refusals": owner, "trace_refusals": trace}
            print(json.dumps(row))
            total["checkpoints"] += 1
            total["green_start"] += green
            total["green_start_walked_again"] += row["green_start_walked_again"]
            total["owner_refusals"] += owner
            total["trace_refusals"] += trace
    print(json.dumps({"summary": total}))


if __name__ == "__main__":
    main()
