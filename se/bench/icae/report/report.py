# Writes report.md of a result folder from ledger.jsonl and run.json. Usage: python3 report.py <folder> <extra-md-file>
import json, statistics, sys
folder, extra = sys.argv[1], sys.argv[2]
L = [json.loads(l) for l in open(f'{folder}/ledger.jsonl')]
run = json.load(open(f'{folder}/run.json'))
bins = {t['task']: (t['bin'], t['language'], t['golden_loc']) for t in run['tasks']}
def rate(p, t): return f"{p}/{t} ({100*p/t:.0f}%)" if t else "-"
def med(xs):
    xs = [x for x in xs if x is not None]
    return round(statistics.median(xs), 3) if xs else None
out = [f"# ICAE-Bench {run['stage']}: bare against SE (10 Dec 2026)", "",
       "Arms: " + "; ".join(f"`{k}`: {v}" for k, v in run['arms'].items()), "",
       "Workspace: " + "; ".join(f"{k}: {v}" for k, v in run['workspace_setup'].items()), "",
       f"Benchmark {run['benchmark_commit'][:7]}, SE {run['se_commit'][:7]} (tag iteration-1, SE 7.2.0), Claude Code {run['claude_code_version']}.",
       "Tested model claude-opus-5-5 in every arm; Oracle claude-haiku-5-5 (low effort); critic claude-sonnet-5-5. One run per task and arm.",
       "Fuzzy level L1 (ICAE's 'normal' PRDs). Strict = ICAE's byte-exact comparison. Lenient = the same, but one trailing newline is ignored.", "",
       "## Per arm", "",
       "| Arm | Tasks | Hidden strict | Hidden lenient | Enhanced strict | Enhanced lenient | Median coverage % | Median questions | Median design score | Agent USD | Person USD | Critic USD | Total USD | Median minutes | SE refusals | Hidden strict, task mean | Hidden lenient, task mean |",
       "|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|"]
for arm in [a for a in ('bare', 'se', 'se-foreign') if any(e['arm'] == a for e in L)]:
    A = [e for e in L if e['arm'] == arm]
    s = lambda k: sum(e.get(k) or 0 for e in A)
    out.append(f"| {arm} | {len(A)} | {rate(s('hidden_pass'), s('hidden_total'))} | {rate(s('hidden_pass_lenient'), s('hidden_total'))} | "
               f"{rate(s('enhanced_pass'), s('enhanced_total'))} | {rate(s('enhanced_pass_lenient'), s('enhanced_total'))} | "
               f"{med([e['coverage'] for e in A])} | {med([e['questions'] for e in A])} | {med([e['judged'] for e in A])} | "
               f"{s('usd'):.2f} | {s('person_usd'):.2f} | {sum((e.get('critic_usd') or 0) for e in A):.2f} | {s('total_usd'):.2f} | "
               f"{med([e['minutes'] for e in A])} | {s('se_refusals') if arm != 'bare' else '-'} | "
               f"{100*statistics.mean(e['hidden_pass']/e['hidden_total'] for e in A):.0f}% | {100*statistics.mean(e['hidden_pass_lenient']/e['hidden_total'] for e in A):.0f}% |")
out += ["", "Pass rates over all cases of the tasks (micro); task mean = the mean of the per-task rates (macro). Medians over tasks. One run per task and arm.", "",
        "## Per task", "",
        "| Task | Bin | Lang | Golden LOC | Arm | Hidden strict | Hidden lenient | Enhanced strict | Enhanced lenient | Coverage % | Questions | Person turns | Design | Agent USD | Total USD | Minutes | Ended by |",
        "|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|"]
order = {'bare': 0, 'se': 1, 'se-foreign': 2}
for e in sorted(L, key=lambda e: (bins[e['task']][2], e['task'], order[e['arm']])):
    b = bins[e['task']]
    out.append(f"| {e['task']} | {b[0]} | {b[1]} | {b[2]} | {e['arm']} | {rate(e['hidden_pass'], e['hidden_total'])} | {rate(e['hidden_pass_lenient'], e['hidden_total'])} | "
               f"{rate(e['enhanced_pass'], e['enhanced_total'])} | {rate(e['enhanced_pass_lenient'], e['enhanced_total'])} | {e['coverage']} | {e['questions']} | {e['person_turns']} | "
               f"{e['judged']} | {e['usd']:.3f} | {e['total_usd']:.3f} | {e['minutes']:.1f} | {e['ended_by']} |")
out += ["", open(extra).read()]
open(f'{folder}/report.md', 'w').write('\n'.join(out) + '\n')
