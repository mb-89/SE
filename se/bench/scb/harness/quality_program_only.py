"""Erosion and verbosity on program files only, per checkpoint (analysis of existing snapshots only, no model call).

Run it inside scb-check's own environment, the version SlopCodeBench pins:

    uvx --from scb-check==0.1.3 python quality_program_only.py <ledger.jsonl> <stage2-dir> <out.jsonl>

SlopCodeBench's erosion and verbosity cover every file scb-check analyses in the snapshot, test files included.
For each ledger row this script runs scb-check twice on the checkpoint's snapshot:
  - all files: the same call as `scb-check check --report --include-all <snapshot>` (checked against the ledger);
  - program files only: the same files without test files (test_*.py, *_test.py, conftest.py, anything under a
    folder named test or tests).
If scb-check cannot tokenize a file (see ODD_BREAKS), both runs use a copy with escaped line-break characters and
the row names the files in `escaped_line_breaks_in`.
It also counts the test files the agent wrote: their SLOC (scb-check's own count) and their test functions
(def/async def named test*, methods included).
"""

from __future__ import annotations

import ast
import json
import sys
import tempfile
from pathlib import Path
from tokenize import TokenError

from scb_check.config import load_config
from scb_check.pipeline import analyze_files, walk_python_files
from scb_check.reporting.score import compute_report

# Characters that str.splitlines() treats as line ends but Python's tokenizer does not. scb-check 0.1.3 splits a
# file with splitlines() before it tokenizes it, so a string literal that holds one of them makes scb-check fail
# (SlopCodeBench then stores no erosion or verbosity). In a copy they are written as escapes: same code, same lines.
ODD_BREAKS = {"\x1c": "\\x1c", "\x1d": "\\x1d", "\x1e": "\\x1e", "\x85": "\\x85",
              "\u2028": "\\u2028", "\u2029": "\\u2029"}


def is_test(rel: Path) -> bool:
    n = rel.name
    return (n.startswith("test_") and n.endswith(".py")) or n.endswith("_test.py") or n == "conftest.py" \
        or any(p in ("test", "tests") for p in rel.parts[:-1])


def test_functions(path: Path) -> int:
    try:
        tree = ast.parse(path.read_text(errors="replace"))
    except SyntaxError:
        return 0
    return sum(1 for n in ast.walk(tree)
               if isinstance(n, (ast.FunctionDef, ast.AsyncFunctionDef)) and n.name.startswith("test"))


def row_for(snapshot: Path, tmp: Path) -> dict:
    files = sorted(walk_python_files(snapshot, load_config(None, Path.cwd())))
    escaped = []
    try:
        full = analyze_files(tuple(files), include_all=True)
    except TokenError:
        copy = tmp / snapshot.relative_to(snapshot.anchor)
        new = []
        for f in files:
            text = f.read_text(errors="replace")
            if any(c in text for c in ODD_BREAKS):
                escaped.append(f.relative_to(snapshot).as_posix())
                for c, e in ODD_BREAKS.items():
                    text = text.replace(c, e)
            g = copy / f.relative_to(snapshot)
            g.parent.mkdir(parents=True, exist_ok=True)
            g.write_text(text)
            new.append(g)
        files, snapshot = new, copy
        full = analyze_files(tuple(files), include_all=True)
    rep = compute_report(full.flags)
    tests = [f for f in files if is_test(f.relative_to(snapshot))]
    prog = [f for f in files if f not in tests]
    out = {"files": len(files), "test_files": [f.relative_to(snapshot).as_posix() for f in tests],
           "erosion_all": rep.erosion, "verbosity_all": rep.verbosity, "loc_all": rep.total_loc,
           "escaped_line_breaks_in": escaped}
    if prog:
        p = compute_report(analyze_files(tuple(prog), include_all=True).flags)
        out.update({"erosion_program": p.erosion, "verbosity_program": p.verbosity, "loc_program": p.total_loc,
                    "verbosity_flagged_program": p.verbosity_flagged_loc})
    else:
        out.update({"erosion_program": None, "verbosity_program": None, "loc_program": 0})
    if tests:
        t = compute_report(analyze_files(tuple(tests), include_all=True).flags)
        out["test_loc"] = t.total_loc
        out["test_functions"] = sum(test_functions(f) for f in tests if f.suffix == ".py")
    else:
        out["test_loc"], out["test_functions"] = 0, 0
    return out


def main() -> None:
    ledger, stage2, dest = Path(sys.argv[1]), Path(sys.argv[2]), Path(sys.argv[3])
    rows = []
    for line in ledger.read_text().splitlines():
        r = json.loads(line)
        runs = sorted((stage2 / r["arm"] / f"run{r['repeat']}" / r["task"] / "opus-5.5").glob("*/"))
        snap = runs[-1] / r["task"] / r["step"] / "snapshot" if runs else None
        row = {k: r.get(k) for k in ("arm", "repeat", "half", "task", "step")}
        row.update({"erosion_scb": r.get("erosion"), "verbosity_scb": r.get("verbosity")})
        if snap is None or not snap.is_dir():
            row["note"] = "no snapshot"
        else:
            with tempfile.TemporaryDirectory() as tmp:
                row.update(row_for(snap, Path(tmp)))
        rows.append(row)
        print(row["arm"], row["repeat"], row["task"], row["step"], row.get("verbosity_all"), row.get("verbosity_program"),
              row.get("test_loc"), file=sys.stderr)
    dest.write_text("".join(json.dumps(x) + "\n" for x in rows))


if __name__ == "__main__":
    main()
