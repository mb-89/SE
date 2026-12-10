# Re-attributes Oracle (person) cost one to one: each Oracle log entry takes the unused shim call with the same
# question SHA-1 that started closest to the entry's start time. Usage: python3 personcost.py <ledger>...
import hashlib, json, sys
calls = [json.loads(l) for l in open('/home/user/bench/run/shim-calls.jsonl')]
calls = [c for c in calls if c['role'] == 'oracle' and 'q_sha' in c]
used = set()
for p in sys.argv[1:]:
    L = [json.loads(l) for l in open(p)]
    for e in L:
        tot = {'usd': 0.0, 'in': 0, 'cache_write': 0, 'cache_read': 0, 'out': 0}
        for l in open(f"/home/user/bench/ICAE-EVAL/user_agent/logs/{e['task']}/{e['append_id']}.jsonl"):
            q = json.loads(l)
            if q.get('error'):
                continue
            sha = hashlib.sha1(q['question'].encode()).hexdigest()
            start = q['ts'] - q.get('elapsed_s', 0)
            best = min((i for i, c in enumerate(calls) if i not in used and c['q_sha'] == sha),
                       key=lambda i: abs(calls[i]['unix'] - start), default=None)
            if best is None or abs(calls[best]['unix'] - start) > 5:
                print('unmatched', e['task'], e['arm'], q['question'][:60]); continue
            used.add(best); c = calls[best]
            tot['usd'] += c['usd']; tot['in'] += c['tokens_in']; tot['out'] += c['tokens_out']
            tot['cache_write'] += c['tokens_cache_write']; tot['cache_read'] += c['tokens_cache_read']
        e['total_usd'] = round(e['total_usd'] - e['person_usd'] + tot['usd'], 3)
        e['person_usd'] = round(tot['usd'], 3)
        e['person_tokens'] = {k: tot[k] for k in ('in', 'cache_write', 'cache_read', 'out')}
    open(p, 'w').write(''.join(json.dumps(e, sort_keys=True) + '\n' for e in L))
    print(p, round(sum(e['person_usd'] for e in L), 3))
