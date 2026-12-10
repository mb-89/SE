# Adds hidden_pass_lenient and enhanced_pass_lenient to a ledger: ICAE's comparison, but one trailing newline at the
# end of the actual or the expected output is ignored. Usage: python3 lenient.py <ledger.jsonl> bare=<id> se=<id>
import json, re, sys
from pathlib import Path
ICAE = Path('/home/user/bench/ICAE-EVAL')
alias = json.load(open(ICAE / 'repo_alias.json'))
ledger = sys.argv[1]
ids = dict(a.split('=') for a in sys.argv[2:])
def count(aid, task, sub):
    key = alias[task]['key']
    cases = ICAE / 'rcb_tests_repos' / key / 'rcb_tests' / sub
    out = ICAE / 'results' / aid / '_eval' / task / f'outcap_{sub}'
    p = t = 0
    for f in sorted(cases.glob('*.json')):
        data = json.loads(f.read_text())
        outs = {}
        if out.is_dir():
            for q in out.iterdir():
                m = re.match(re.escape(f.stem) + r'@(\d+)\.txt$', q.name)
                if m: outs[int(m.group(1))] = q
        base = min(outs) if outs else 0
        for i, c in enumerate(data.get('cases', [])):
            t += 1
            exp = c.get('expected_output', '')
            if not isinstance(exp, str): exp = json.dumps(exp)
            q = outs.get(i + base)
            if q and q.read_text(errors='replace').removesuffix('\n') == exp.removesuffix('\n'):
                p += 1
    return p, t
lines = [json.loads(l) for l in open(ledger)]
for e in lines:
    aid = e.get('append_id') or ids[e['arm']]
    e['hidden_pass_lenient'], _ = count(aid, e['task'], 'test_cases')
    e['enhanced_pass_lenient'], _ = count(aid, e['task'], 'enhanced_test_cases')
open(ledger, 'w').write(''.join(json.dumps(e, sort_keys=True) + '\n' for e in lines))
for e in lines: print(e['task'], e['arm'], e['hidden_pass'], e['hidden_pass_lenient'], e['hidden_total'], e['enhanced_pass'], e['enhanced_pass_lenient'], e['enhanced_total'])
