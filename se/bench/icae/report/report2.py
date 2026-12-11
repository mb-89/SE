# report.md of ICAE stage 2. Usage: python3 report2.py <folder>
import json, statistics, sys, os, collections
D = sys.argv[1]
PART = json.load(open(f'{D}/partial-runs-cost.json')) if os.path.exists(f'{D}/partial-runs-cost.json') else []
PE = sum(p['usd_estimate'] for p in PART)
UNAS = json.load(open(f'{D}/run.json')).get('shim_usd_charged_to_no_row', 0)
GATE = sum(json.loads(l)['total_usd'] for l in open(f'{D}/gate/ledger.jsonl'))
L = [json.loads(l) for l in open(f'{D}/ledger.jsonl')]
F = [json.loads(l) for l in open(f'{D}/ledger-harness-fault.jsonl')] if os.path.exists(f'{D}/ledger-harness-fault.jsonl') else []
run = json.load(open(f'{D}/run.json'))
split = json.load(open('/home/user/SE/bench/results/stage2-split-icae.json'))
half = {t['task']: 'dev' for t in split['dev']} | {t['task']: 'held-out' for t in split['held_out']}
info = {t['task']: t for t in split['dev'] + split['held_out']}
ARMS = ('bare', 'se'); BINS = ('small', 'medium', 'large')
def pct(x): return '–' if x is None else f'{100*x:.0f}%'
def macro(rows, k='hidden_pass'):
    per = collections.defaultdict(list)
    for r in rows:
        if r['hidden_total']: per[r['task']].append(r[k] / r['hidden_total'])
    return statistics.mean(statistics.mean(v) for v in per.values()) if per else None
def micro(rows, k='hidden_pass'):
    t = sum(r['hidden_total'] or 0 for r in rows)
    return sum(r[k] or 0 for r in rows) / t if t else None
def ntasks(rows): return len({r['task'] for r in rows})
def sd_runs(rows):
    # spread over runs: per run number the macro rate, then the standard deviation of those
    xs = [macro([r for r in rows if r['repeat'] == k]) for k in (1, 2, 3)]
    xs = [x for x in xs if x is not None]
    return statistics.stdev(xs) if len(xs) > 1 else None
o = ['# ICAE-Bench stage 2: bare against SE (10 Dec 2026)', '',
     f"SE {run['se_commit'][:7]} (tag-free commit on concept-research), benchmark {run['benchmark_commit'][:7]}, Claude Code {run['claude_code_version']}. Tested model claude-opus-5-5, Oracle claude-haiku-5-5 (low effort), critic claude-sonnet-5-5. 24 tasks (12 dev, 12 held-out, split file `bench/results/stage2-split-icae.json`), 2 arms, 3 runs. Same prompt in both arms (ICAE's).",
     'Rule: learnings and change requests may use dev results only; held-out results go into numbers only.', '',
     'Hidden-test pass rate. Macro = mean over tasks of each task\'s rate (its 3 runs averaged first); micro = all passed cases over all cases. Strict = ICAE\'s byte-exact comparison; lenient = one trailing newline ignored.', '']
for title, sel in (('All 24 tasks', lambda r: True), ('Dev (12 tasks)', lambda r: half[r['task']] == 'dev'), ('Held-out (12 tasks)', lambda r: half[r['task']] == 'held-out')):
    o += [f'## {title}', '', '| Bin | Tasks | bare macro | se macro | bare micro | se micro | bare macro lenient | se macro lenient | bare spread over runs | se spread over runs |', '|---|---|---|---|---|---|---|---|---|---|']
    for b in BINS + ('all',):
        rows = [r for r in L if sel(r) and (b == 'all' or info[r['task']]['bin'] == b)]
        if not rows: continue
        A = {a: [r for r in rows if r['arm'] == a] for a in ARMS}
        o.append(f"| {b} | {ntasks(rows)} | {pct(macro(A['bare']))} | {pct(macro(A['se']))} | {pct(micro(A['bare']))} | {pct(micro(A['se']))} | "
                 f"{pct(macro(A['bare'], 'hidden_pass_lenient'))} | {pct(macro(A['se'], 'hidden_pass_lenient'))} | {pct(sd_runs(A['bare']))} | {pct(sd_runs(A['se']))} |")
    o.append('')
o += ['Held-out small has 1 task (realcode@041): its row says little. Spread over runs = standard deviation of the three per-run macro rates.', '']
x = [r for r in L if r['task'] != 'realcode@478']
o += ['## Without realcode@478', '', 'realcode@478 (microsoft/typescript-go, about 1 million golden lines, 813 hidden cases) dominates the micro rate of the large bin and of dev.', '',
      '| Arm | macro (23 tasks) | micro (23 tasks) | realcode@478 hidden, runs 1-3 |', '|---|---|---|---|']
for a in ARMS:
    t478 = sorted((r for r in L if r['task'] == 'realcode@478' and r['arm'] == a), key=lambda r: r['repeat'])
    o.append(f"| {a} | {pct(macro([r for r in x if r['arm']==a]))} | {pct(micro([r for r in x if r['arm']==a]))} | {', '.join(f'{r['hidden_pass']}/{r['hidden_total']}' for r in t478)} |")
o += ['', '## Other measures per arm', '', '| Arm | Runs | Enhanced macro | Median coverage % | Median questions | Median person words | Median design score | Median minutes | Agent USD | Oracle USD | Critic USD | Total USD | SE refusals | Runs without SE steps | Permission denials | Docker denials | ended_by |', '|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|']
def med(v):
    v = [y for y in v if y is not None]
    return round(statistics.median(v), 2) if v else None
for a in ARMS:
    A = [r for r in L if r['arm'] == a]
    em = statistics.mean(statistics.mean(r['enhanced_pass'] / r['enhanced_total'] for r in A if r['task'] == t and r['enhanced_total']) for t in {r['task'] for r in A if r['enhanced_total']})
    nost = sum(1 for r in A if a == 'se' and not any(p['part'] not in ('before steps', 'after steps') for p in (r.get('se_steps') or {}).get('from_transcript') or []))
    eb = collections.Counter(r['ended_by'] for r in A)
    o.append(f"| {a} | {len(A)} | {pct(em)} | {med([r['coverage'] for r in A])} | {med([r['questions'] for r in A])} | {med([r['person_words'] for r in A])} | {med([r['judged'] for r in A])} | {med([r['minutes'] for r in A])} | "
             f"{sum(r['usd'] for r in A):.2f} | {sum(r['person_usd'] for r in A):.2f} | {sum(r.get('critic_usd') or 0 for r in A):.2f} | {sum(r['total_usd'] for r in A):.2f} | "
             f"{sum(r['se_refusals'] or 0 for r in A) if a == 'se' else '–'} | {nost if a == 'se' else '–'} | {sum(r.get('permission_denials', 0) for r in A)} | {sum(r.get('docker_denied') or 0 for r in A)} | {dict(eb)} |")
# SE steps
S = [r for r in L if r['arm'] == 'se']
agg = collections.defaultdict(lambda: [0, 0.0, 0, 0])
for r in S:
    for p in (r.get('se_steps') or {}).get('from_transcript') or []:
        g = agg[p['part']]; g[0] += 1; g[1] += p['minutes']; g[2] += p['tokens_out']; g[3] += p['tokens_cache_read']
o += ['', '## SE steps in the se arm (from the transcript, windows between se checkpoint commits)', '', '| Part | Occurrences (72 runs) | Minutes, mean per occurrence | Output tokens, mean | Cache-read tokens, mean |', '|---|---|---|---|---|']
for k, g in sorted(agg.items(), key=lambda kv: -kv[1][0]):
    o.append(f'| {k} | {g[0]} | {g[1]/g[0]:.2f} | {g[2]//g[0]} | {g[3]//g[0]} |')
o += ['', 'A part appears more than once per run when the agent checkpoints a step again.', '']
# per task
o += ['## Per task (hidden strict, runs 1/2/3)', '', '| Task | Half | Bin | Lang | Golden LOC | bare | se | bare USD (sum) | se USD (sum) |', '|---|---|---|---|---|---|---|---|---|']
for t in sorted(info, key=lambda t: (BINS.index(info[t]['bin']), half[t], info[t]['golden_loc'])):
    cell = {}
    for a in ARMS:
        rs = sorted((r for r in L if r['task'] == t and r['arm'] == a), key=lambda r: r['repeat'])
        cell[a] = (' / '.join(f"{r['hidden_pass']}/{r['hidden_total']}" for r in rs), sum(r['total_usd'] for r in rs))
    o.append(f"| {t} | {half[t]} | {info[t]['bin']} | {info[t]['language']} | {info[t]['golden_loc']} | {cell['bare'][0]} | {cell['se'][0]} | {cell['bare'][1]:.2f} | {cell['se'][1]:.2f} |")
# cost
tot = sum(r['total_usd'] for r in L); ft = sum(r['total_usd'] for r in F)
o += ['', '## Cost', '', '| Part | Runs | Agent | Oracle | Critic | Total |', '|---|---|---|---|---|---|',
      f"| Clean runs | {len(L)} | {sum(r['usd'] for r in L):.2f} | {sum(r['person_usd'] for r in L):.2f} | {sum(r.get('critic_usd') or 0 for r in L):.2f} | **{tot:.2f}** |",
      f"| Harness-fault runs | {len(F)} | {sum(r['usd'] for r in F):.2f} | {sum(r['person_usd'] for r in F):.2f} | {sum(r.get('critic_usd') or 0 for r in F):.2f} | {ft:.2f} |",
      f"| Partial runs without a row (agent, estimate) | {len(PART)} | {PE:.2f} | – | – | {PE:.2f} |",
      f"| Oracle and critic calls charged to no row | – | – | – | – | {UNAS:.2f} |",
      f"| Gate (folder gate/) | 1 | – | – | – | {GATE:.2f} |",
      f"| **Sum** | | | | | **{tot + ft + PE + UNAS + GATE:.2f}** |", '']
o.append(open(f'{D}/report-extra.md').read() if os.path.exists(f'{D}/report-extra.md') else '')
open(f'{D}/report.md', 'w').write('\n'.join(o) + '\n')
