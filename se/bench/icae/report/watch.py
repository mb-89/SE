# Status of stage 2: rows done, exits, faults to watch.
import json, glob, os, re, subprocess
D = '/home/user/SE/bench/results/2026-12-10-icae-stage2'
rows = [json.loads(l) for l in open(f'{D}/ledger.jsonl')] if os.path.exists(f'{D}/ledger.jsonl') else []
out = open('/home/user/bench/run/stage2.out').read()
exits = re.findall(r'^(\S+ \S+ \d) exit=(\d+)', out, re.M)
bad = [e for e in exits if e[1] != '0']
print(f"rows {len(rows)}/144, jobs ended {len(exits)}, failed exits {len(bad)}: {bad[:6]}", 'DONE' if 'STAGE2_DONE' in out else '')
lost = []; crit = []
for f in glob.glob(f'{D}/transcripts/*.jsonl'):
    s = open(f).read()
    if 'No such container' in s: lost.append(os.path.basename(f))
    for m in re.findall(r'critical: [^"\\]{0,80}', s): crit.append((os.path.basename(f), m))
print('lost containers', lost)
print('critical lines', crit[:5], len(crit))
print('docker denied', [(r['task'], r['arm'], r['repeat'], r['docker_denied']) for r in rows if r.get('docker_denied')])
print('permission denials', sum(r.get('permission_denials', 0) for r in rows))
nosteps = [(r['task'], r['repeat']) for r in rows if r['arm'] == 'se' and not any(p['part'] not in ('before steps', 'after steps') for p in (r.get('se_steps') or {}).get('from_transcript') or [])]
print('se runs without SE steps', len(nosteps), nosteps[:8])
print('ended_by', {k: sum(1 for r in rows if r['ended_by'] == k) for k in set(r['ended_by'] for r in rows)})
print('cost so far', round(sum(r['total_usd'] for r in rows), 2))
print('running', subprocess.run("pgrep -fc 'icae-bin run'", shell=True, capture_output=True, text=True).stdout.strip())
