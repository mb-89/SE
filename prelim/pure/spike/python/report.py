"""Read the notes of OBS_PURE=measure: for each marked function, what keeping it in the process saves, and what the mark should say."""
import json, sys
from pathlib import Path
sums = {}
for file in Path(sys.argv[1]).glob("pure-*.json"):
    for name, note in json.loads(file.read_text()).items():
        s = sums.setdefault(name, {**note, "calls": 0, "body": 0, "again": 0, "hit": 0, "different": 0, "unhashable": 0})
        for k in ("calls", "body", "again", "hit", "different", "unhashable"): s[k] += note[k]
CALL = 0.4e-6   # what a kept function's wrapper costs per call
GAIN = 0.1      # seconds per run below which keeping is not worth a line: the limit of the proposal
rows = []
for name, s in sums.items():
    gain = s["again"] - s["hit"] - s["calls"] * CALL
    mean = s["body"] / max(1, s["different"])
    says = "keep" if gain > GAIN else "loses" if gain < -0.005 else "no matter"
    runs = "RUNS" if mean > 0.05 else ""
    rows.append((gain, name, s, mean, says, runs))
print(f"{'function':48}{'calls':>7}{'diff.':>7}{'ms each':>9}{'body s':>8}{'gain s':>8}  measured   mark now")
for gain, name, s, mean, says, runs in sorted(rows, reverse=True, key=lambda r: r[0]):
    if s["calls"] > 3 or mean > 0.01:
        print(f"{name:48}{s['calls']:7}{s['different']:7}{mean*1e3:9.3f}{s['body']:8.3f}{gain:8.3f}  {says+' '+runs:10} {s['keep']}{' UNHASHABLE ' + str(s['unhashable']) if s['unhashable'] else ''}")
