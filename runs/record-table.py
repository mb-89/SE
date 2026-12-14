# Writes the Results table of a benchmark record from a run ledger (one JSON object per line).
# Usage: python3 record-table.py icae|icaehalf|scb|scbhalf|scbspike|steps <ledger.jsonl> [split.json]
# icae: one row per ICAE task and arm. scb: one row per SlopCodeBench problem and arm. steps: one row per checkpoint.
import json, sys, collections
def rows(f): return [json.loads(l) for l in open(f)]
def k(n): return f"{n/1000:,.0f}k" if n < 1e6 else f"{n/1e6:.2f}M"
def tin(r): return (r.get('tokens_in') or 0)+(r.get('tokens_cache_read') or 0)+(r.get('tokens_cache_write') or 0)
def pct(a,b): return f"{a}/{b} ({100*a/b:.0f}%)" if b else "not kept"
HALF={}
def icae(f, label_runs=True):
    R = rows(f); g = collections.OrderedDict()
    for r in sorted(R, key=lambda r:(r['task'], r['arm'])): g.setdefault((r['task'], r['arm']), []).append(r)
    out = ["| Task | Arm | Runs | Hidden pass, strict | Hidden pass, lenient | Enhanced pass, strict | Agent tokens in / out | Minutes | USD |", "|---|---|---|---|---|---|---|---|---|"]
    tot = collections.OrderedDict()
    def line(name, arm, rs):
        s = lambda key: sum((r.get(key) or 0) for r in rs)
        return f"| {name} | {arm} | {len(rs)} | {pct(s('hidden_pass'), s('hidden_total'))} | {pct(s('hidden_pass_lenient'), s('hidden_total')) if all('hidden_pass_lenient' in r for r in rs) else 'not kept'} | {pct(s('enhanced_pass'), s('enhanced_total'))} | {k(sum(tin(r) for r in rs))} / {k(s('tokens_out'))} | {s('minutes'):.1f} | {s('total_usd'):.2f} |"
    for (t, a), rs in g.items():
        out.append(line(HALF.get(t, t), a, rs)); tot.setdefault(a, []).extend(rs)
    if len(g) > len(tot):
      for a, rs in tot.items(): out.append(line("**all**", a, rs).replace(f"| {a} |", f"| **{a}** |"))
    return "\n".join(out)
def scb(f, key=lambda r: (r['task'], r['arm'])):
    R = rows(f); g = collections.OrderedDict()
    for r in sorted(R, key=key): g.setdefault(key(r), []).append(r)
    out = ["| Problem | Arm | Checkpoints | Strict solved | Core solved | Tests passed | Tokens in / out | Minutes | USD |", "|---|---|---|---|---|---|---|---|---|"]
    tot = collections.OrderedDict()
    def line(name, arm, rs):
        s = lambda key: sum((r.get(key) or 0) for r in rs)
        return f"| {name} | {arm} | {len(rs)} | {sum(1 for r in rs if r['strict_solved'])} | {sum(1 for r in rs if r['core_solved'])} | {pct(s('hidden_pass'), s('hidden_total'))} | {k(sum(tin(r) for r in rs))} / {k(s('tokens_out'))} | {s('minutes'):.1f} | {s('usd'):.2f} |"
    for kk, rs in g.items():
        out.append(line(kk[0], kk[1], rs)); tot.setdefault(kk[1], []).extend(rs)
    if len(g) > len(tot):
        for a, rs in tot.items(): out.append(line("**all**", f"**{a}**", rs))
    return "\n".join(out)
def scb_steps(f):
    out = ["| Problem | Checkpoint | Arm | Strict solved | Tests passed | Tokens in / out | Minutes | USD |", "|---|---|---|---|---|---|---|---|"]
    for r in rows(f):
        out.append(f"| {r['task']} | {r['step']} | {r['arm']} | {'yes' if r['strict_solved'] else 'no'} | {pct(r['hidden_pass'], r['hidden_total'])} | {k(tin(r))} / {k(r['tokens_out'])} | {r['minutes']:.1f} | {r['usd']:.2f} |")
    return "\n".join(out)
mode, f = sys.argv[1], sys.argv[2]
if mode == 'icae': print(icae(f))
elif mode == 'icaehalf':
    sp = json.load(open(sys.argv[3]))
    for h in ('dev', 'held_out'):
        for t in sp[h]: HALF[t['task']] = f"{t['task']} ({h}, {t['bin']})"
    print(icae(f))
elif mode == 'scb': print(scb(f))
elif mode == 'scbhalf': print(scb(f, key=lambda r: (f"{r['task']} ({r['half']})", r['arm'])))
elif mode == 'scbspike':
    print(scb(f, key=lambda r: ("file_backup, no Git" if 'no Git' in r['notes'] else "file_backup, Git start", r['arm'])))
elif mode == 'steps': print(scb_steps(f))
